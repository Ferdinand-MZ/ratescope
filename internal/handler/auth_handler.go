package handler

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/middleware"
	"spk-deposito/internal/model"
	"spk-deposito/internal/repository"
	"spk-deposito/internal/service"
)

type UserStore interface {
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
	List(ctx context.Context) ([]model.User, error)
	Create(ctx context.Context, db repository.DBTX, u *model.User) error
	Update(ctx context.Context, db repository.DBTX, u *model.User) error
	UpdateLastLogin(ctx context.Context, id int64) error
	CountActiveAdmins(ctx context.Context) (int, error)
	IsUserActive(ctx context.Context, id int64) (bool, error)
	UpdateSelfProfile(ctx context.Context, db repository.DBTX, id int64, namaLengkap string) (*model.User, error)
	UpdatePasswordHash(ctx context.Context, db repository.DBTX, id int64, passwordHash string) error
	CountUserSimulations(ctx context.Context, userID int64) (int, error)
}

type AuthHandler struct {
	pool         *pgxpool.Pool
	users        UserStore
	sessions     *service.SessionStore
	loginLimiter *service.KeyedRateLimiter
	regLimiter   *service.KeyedRateLimiter
	audit        *service.AuditService
	cookieSecure bool
}

func isValidEmail(email string) bool {
	if len(email) < 5 || len(email) > 255 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	parts := strings.Split(email, "@")
	return len(parts) == 2 && strings.Contains(parts[1], ".")
}

func NewAuthHandler(
	pool *pgxpool.Pool,
	users UserStore,
	sessions *service.SessionStore,
	loginLimiter *service.KeyedRateLimiter,
	regLimiter *service.KeyedRateLimiter,
	audit *service.AuditService,
	cookieSecure bool,
) *AuthHandler {
	return &AuthHandler{
		pool:         pool,
		users:        users,
		sessions:     sessions,
		loginLimiter: loginLimiter,
		regLimiter:   regLimiter,
		audit:        audit,
		cookieSecure: cookieSecure,
	}
}

type registerRequest struct {
	NamaLengkap string `json:"nama_lengkap"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ip := service.ExtractClientIP(r)
	if !h.regLimiter.AllowRequest("reg|" + ip) {
		writeError(w, http.StatusTooManyRequests, "terlalu banyak percobaan registrasi; coba lagi dalam 1 menit")
		return
	}

	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload registrasi tidak valid")
		return
	}
	req.NamaLengkap = strings.TrimSpace(req.NamaLengkap)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if n := utf8.RuneCountInString(req.NamaLengkap); n < 3 || n > 150 {
		writeError(w, http.StatusBadRequest, "nama lengkap harus 3–150 karakter")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "format email tidak valid atau melebihi 255 karakter")
		return
	}
	if err := service.ValidatePasswordStrength(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := service.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Self-registration is strictly restricted to 'investor' role
	user := &model.User{
		NamaLengkap:  req.NamaLengkap,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         model.RoleInvestor,
		IsActive:     true,
	}

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.users.Create(r.Context(), tx, user); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &user.ID, "REGISTER", "users", &user.ID, nil, map[string]any{
			"email": user.Email, "role": user.Role,
		}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "email sudah terdaftar")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "registrasi akun investor berhasil",
		"user":    user,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload login tidak valid")
		return
	}
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email dan kata sandi wajib diisi")
		return
	}

	ip := service.ExtractClientIP(r)
	rateKey := ip + "|" + email
	if h.loginLimiter.IsBlocked(rateKey) {
		writeError(w, http.StatusTooManyRequests, "terlalu banyak percobaan login gagal (maksimal 5x/menit); silakan tunggu sebentar")
		return
	}

	user, err := h.users.FindByEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.loginLimiter.RecordFailure(rateKey)
			h.audit.Log(r.Context(), nil, nil, "LOGIN_FAILED", "users", nil, nil, map[string]string{
				"email": email, "reason": "user_not_found",
			}, r)
			writeError(w, http.StatusUnauthorized, "email atau kata sandi salah")
			return
		}
		writeError(w, http.StatusInternalServerError, "gagal memproses autentikasi")
		return
	}

	if !user.IsActive {
		h.loginLimiter.RecordFailure(rateKey)
		h.audit.Log(r.Context(), nil, &user.ID, "LOGIN_FAILED", "users", &user.ID, nil, map[string]string{
			"email": email, "reason": "inactive",
		}, r)
		writeError(w, http.StatusForbidden, "akun Anda sedang dinonaktifkan oleh administrator")
		return
	}

	if !service.VerifyPassword(req.Password, user.PasswordHash) {
		allowed := h.loginLimiter.RecordFailure(rateKey)
		h.audit.Log(r.Context(), nil, &user.ID, "LOGIN_FAILED", "users", &user.ID, nil, map[string]string{
			"email": email, "reason": "wrong_password",
		}, r)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "terlalu banyak percobaan login gagal; akun dibatasi sementara")
			return
		}
		writeError(w, http.StatusUnauthorized, "email atau kata sandi salah")
		return
	}

	h.loginLimiter.Reset(rateKey)
	_ = h.users.UpdateLastLogin(r.Context(), user.ID)

	sess, err := h.sessions.Create(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat sesi login")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     service.SessionCookieName,
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(service.SessionIdleTTL.Seconds()),
	})

	h.audit.Log(r.Context(), nil, &user.ID, "LOGIN_SUCCESS", "users", &user.ID, nil, map[string]any{
		"email": user.Email, "role": user.Role,
	}, r)

	writeJSON(w, http.StatusOK, map[string]any{
		"user":       user,
		"csrf_token": sess.CSRFToken,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(service.SessionCookieName)
	if err == nil && cookie.Value != "" {
		h.sessions.Delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     service.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"message": "logout berhasil"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	sess, ok := middleware.SessionFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}
	user, err := h.users.FindByID(r.Context(), sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "pengguna tidak ditemukan")
		return
	}
	simCount, _ := h.users.CountUserSimulations(r.Context(), sess.UserID)
	writeJSON(w, http.StatusOK, map[string]any{
		"user":            user,
		"csrf_token":      sess.CSRFToken,
		"jumlah_simulasi": simCount,
	})
}

type updateProfileRequest struct {
	NamaLengkap string `json:"nama_lengkap"`
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req updateProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload profil tidak valid atau memuat kolom yang tidak diizinkan")
		return
	}
	nama := strings.TrimSpace(req.NamaLengkap)
	if n := utf8.RuneCountInString(nama); n < 3 || n > 150 {
		writeError(w, http.StatusBadRequest, "nama lengkap harus antara 3 hingga 150 karakter")
		return
	}

	existing, err := h.users.FindByID(r.Context(), sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}

	var updated *model.User
	if h.pool != nil {
		if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
			var txErr error
			updated, txErr = h.users.UpdateSelfProfile(r.Context(), tx, sess.UserID, nama)
			if txErr != nil {
				return txErr
			}
			if h.audit != nil {
				h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE_PROFILE", "users", &sess.UserID,
					map[string]any{"nama_lengkap": existing.NamaLengkap},
					map[string]any{"nama_lengkap": updated.NamaLengkap}, r)
			}
			return nil
		}); err != nil {
			mapDBError(w, err, "")
			return
		}
	} else {
		updated, err = h.users.UpdateSelfProfile(r.Context(), nil, sess.UserID, nama)
		if err != nil {
			mapDBError(w, err, "")
			return
		}
	}

	if h.sessions != nil {
		h.sessions.UpdateSessionName(sess.UserID, updated.NamaLengkap)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "profil berhasil diperbarui",
		"user":    updated,
	})
}

type updatePasswordRequest struct {
	PasswordLama       string `json:"password_lama"`
	PasswordBaru       string `json:"password_baru"`
	KonfirmasiPassword string `json:"konfirmasi_password"`
}

func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req updatePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload ubah kata sandi tidak valid")
		return
	}
	if req.PasswordLama == "" || req.PasswordBaru == "" || req.KonfirmasiPassword == "" {
		writeError(w, http.StatusBadRequest, "semua kolom kata sandi wajib diisi")
		return
	}
	if req.PasswordBaru != req.KonfirmasiPassword {
		writeError(w, http.StatusBadRequest, "konfirmasi kata sandi baru tidak cocok")
		return
	}
	if err := service.ValidatePasswordStrength(req.PasswordBaru); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	existing, err := h.users.FindByID(r.Context(), sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	if !service.VerifyPassword(req.PasswordLama, existing.PasswordHash) {
		writeError(w, http.StatusBadRequest, "kata sandi lama yang kamu masukkan salah")
		return
	}
	if req.PasswordBaru == req.PasswordLama {
		writeError(w, http.StatusBadRequest, "kata sandi baru tidak boleh sama dengan kata sandi lama")
		return
	}

	newHash, err := service.HashPassword(req.PasswordBaru)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.pool != nil {
		if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
			if err := h.users.UpdatePasswordHash(r.Context(), tx, sess.UserID, newHash); err != nil {
				return err
			}
			if h.audit != nil {
				h.audit.Log(r.Context(), tx, &sess.UserID, "CHANGE_PASSWORD", "users", &sess.UserID,
					nil, map[string]any{"status": "password_updated"}, r)
			}
			return nil
		}); err != nil {
			mapDBError(w, err, "")
			return
		}
	} else {
		if err := h.users.UpdatePasswordHash(r.Context(), nil, sess.UserID, newHash); err != nil {
			mapDBError(w, err, "")
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "kata sandi berhasil diperbarui",
	})
}

// Admin User Management
func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": users})
}

type adminCreateUserRequest struct {
	NamaLengkap string     `json:"nama_lengkap"`
	Email       string     `json:"email"`
	Password    string     `json:"password"`
	Role        model.Role `json:"role"`
	IsActive    bool       `json:"is_active"`
}

func (h *AuthHandler) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req adminCreateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload pengguna tidak valid")
		return
	}
	if req.Role != model.RoleAdmin && req.Role != model.RoleAnalis && req.Role != model.RoleInvestor {
		writeError(w, http.StatusBadRequest, "role harus admin, analis, atau investor")
		return
	}
	req.NamaLengkap = strings.TrimSpace(req.NamaLengkap)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if n := utf8.RuneCountInString(req.NamaLengkap); n < 3 || n > 150 {
		writeError(w, http.StatusBadRequest, "nama lengkap harus 3–150 karakter")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "format email tidak valid atau melebihi 255 karakter")
		return
	}
	if err := service.ValidatePasswordStrength(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := service.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	u := &model.User{
		NamaLengkap:  req.NamaLengkap,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role,
		IsActive:     req.IsActive,
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.users.Create(r.Context(), tx, u); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "CREATE", "users", &u.ID, nil, u, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "email sudah terdaftar")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": u})
}

type adminUpdateUserRequest struct {
	NamaLengkap string     `json:"nama_lengkap"`
	Role        model.Role `json:"role"`
	IsActive    bool       `json:"is_active"`
}

func (h *AuthHandler) AdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req adminUpdateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload tidak valid")
		return
	}
	if req.Role != model.RoleAdmin && req.Role != model.RoleAnalis && req.Role != model.RoleInvestor {
		writeError(w, http.StatusBadRequest, "role harus admin, analis, atau investor")
		return
	}

	existing, err := h.users.FindByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	oldSnapshot := *existing

	// Self-lockout & self-demotion guard
	if id == sess.UserID {
		if !req.IsActive {
			writeError(w, http.StatusUnprocessableEntity, "kamu tidak bisa menonaktifkan akunmu sendiri saat sedang login")
			return
		}
		if req.Role != existing.Role {
			writeError(w, http.StatusUnprocessableEntity, "kamu tidak bisa mengubah peran akunmu sendiri demi mencegah terkunci dari sistem")
			return
		}
	}

	// Last active admin protection
	if existing.Role == model.RoleAdmin && existing.IsActive && (req.Role != model.RoleAdmin || !req.IsActive) {
		activeAdmins, err := h.users.CountActiveAdmins(r.Context())
		if err != nil {
			mapDBError(w, err, "")
			return
		}
		if activeAdmins <= 1 {
			writeError(w, http.StatusUnprocessableEntity, "tidak bisa menonaktifkan atau menurunkan peran admin aktif terakhir di sistem")
			return
		}
	}

	existing.NamaLengkap = strings.TrimSpace(req.NamaLengkap)
	if n := utf8.RuneCountInString(existing.NamaLengkap); n < 3 || n > 150 {
		writeError(w, http.StatusBadRequest, "nama lengkap harus 3–150 karakter")
		return
	}
	existing.Role = req.Role
	existing.IsActive = req.IsActive

	if h.pool != nil {
		if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
			if err := h.users.Update(r.Context(), tx, existing); err != nil {
				return err
			}
			if h.audit != nil {
				h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE", "users", &existing.ID, oldSnapshot, existing, r)
			}
			return nil
		}); err != nil {
			mapDBError(w, err, "")
			return
		}
	} else {
		if err := h.users.Update(r.Context(), nil, existing); err != nil {
			mapDBError(w, err, "")
			return
		}
	}

	// Immediately invalidate active sessions if target user was deactivated or had role changed
	if (!existing.IsActive || existing.Role != oldSnapshot.Role) && h.sessions != nil {
		h.sessions.DeleteByUserID(existing.ID)
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": existing})
}
