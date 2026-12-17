package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"spk-deposito/internal/model"
	"spk-deposito/internal/repository"
	"spk-deposito/internal/service"
)

type fakeUserStore struct {
	users map[int64]*model.User
}

func (f *fakeUserStore) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	for _, u := range f.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUserStore) FindByID(ctx context.Context, id int64) (*model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeUserStore) List(ctx context.Context) ([]model.User, error) {
	res := make([]model.User, 0, len(f.users))
	for _, u := range f.users {
		res = append(res, *u)
	}
	return res, nil
}

func (f *fakeUserStore) Create(ctx context.Context, db repository.DBTX, u *model.User) error {
	f.users[u.ID] = u
	return nil
}

func (f *fakeUserStore) Update(ctx context.Context, db repository.DBTX, u *model.User) error {
	if _, ok := f.users[u.ID]; !ok {
		return repository.ErrNotFound
	}
	cp := *u
	f.users[u.ID] = &cp
	return nil
}

func (f *fakeUserStore) UpdateLastLogin(ctx context.Context, id int64) error {
	return nil
}

func (f *fakeUserStore) CountActiveAdmins(ctx context.Context) (int, error) {
	count := 0
	for _, u := range f.users {
		if u.Role == model.RoleAdmin && u.IsActive {
			count++
		}
	}
	return count, nil
}

func (f *fakeUserStore) IsUserActive(ctx context.Context, id int64) (bool, error) {
	u, ok := f.users[id]
	if !ok {
		return false, nil
	}
	return u.IsActive, nil
}

func (f *fakeUserStore) UpdateSelfProfile(ctx context.Context, db repository.DBTX, id int64, namaLengkap string) (*model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	u.NamaLengkap = namaLengkap
	cp := *u
	return &cp, nil
}

func (f *fakeUserStore) UpdatePasswordHash(ctx context.Context, db repository.DBTX, id int64, passwordHash string) error {
	u, ok := f.users[id]
	if !ok {
		return repository.ErrNotFound
	}
	u.PasswordHash = passwordHash
	return nil
}

func (f *fakeUserStore) CountUserSimulations(ctx context.Context, userID int64) (int, error) {
	return 2, nil
}

func setupAuthTestRouter(t *testing.T, store *fakeUserStore) (http.Handler, *service.SessionStore) {
	t.Helper()
	sessions := service.NewSessionStore()
	authH := NewAuthHandler(
		nil,
		store,
		sessions,
		service.NewLoginRateLimiter(),
		service.NewLoginRateLimiter(),
		nil,
		false,
	)
	distFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html></html>")},
	}
	return NewRouter(authH, &MasterHandler{}, &SAWHandler{}, sessions, distFS), sessions
}

func doAdminUpdateReq(
	t *testing.T,
	router http.Handler,
	sess *service.Session,
	targetID string,
	payload map[string]any,
) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/users/"+targetID, bytes.NewReader(raw))
	req.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	req.Header.Set("X-CSRF-Token", sess.CSRFToken)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAdminUpdateUser_SelfLockoutAndLastAdminGuards(t *testing.T) {
	admin1 := &model.User{ID: 1, NamaLengkap: "Admin Utama", Email: "admin1@ratescope.id", Role: model.RoleAdmin, IsActive: true}
	admin2 := &model.User{ID: 2, NamaLengkap: "Admin Kedua", Email: "admin2@ratescope.id", Role: model.RoleAdmin, IsActive: true}
	analis := &model.User{ID: 3, NamaLengkap: "Analis", Email: "analis@ratescope.id", Role: model.RoleAnalis, IsActive: true}

	store := &fakeUserStore{
		users: map[int64]*model.User{
			1: admin1,
			2: admin2,
			3: analis,
		},
	}

	router, sessions := setupAuthTestRouter(t, store)
	sessAdmin1, err := sessions.Create(admin1)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}
	sessAnalis, err := sessions.Create(analis)
	if err != nil {
		t.Fatalf("create analis session failed: %v", err)
	}

	// 1. User cannot deactivate their own account
	rec := doAdminUpdateReq(t, router, sessAdmin1, "1", map[string]any{
		"nama_lengkap": "Admin Utama",
		"role":         "admin",
		"is_active":    false,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on self-deactivation, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. User cannot change/demote their own role
	rec = doAdminUpdateReq(t, router, sessAdmin1, "1", map[string]any{
		"nama_lengkap": "Admin Utama",
		"role":         "investor",
		"is_active":    true,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on self-role-change, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Deactivating admin2 succeeds while admin1 is active, and deactivating analis immediately invalidates analis session
	rec = doAdminUpdateReq(t, router, sessAdmin1, "2", map[string]any{
		"nama_lengkap": "Admin Kedua",
		"role":         "admin",
		"is_active":    false,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 deactivating second admin, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doAdminUpdateReq(t, router, sessAdmin1, "3", map[string]any{
		"nama_lengkap": "Analis",
		"role":         "analis",
		"is_active":    false,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 deactivating analis, got %d: %s", rec.Code, rec.Body.String())
	}

	// Analis session must be invalidated immediately on next request
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sessAnalis.ID})
	meRec := httptest.NewRecorder()
	router.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for deactivated user's existing session, got %d", meRec.Code)
	}

	// 4. Last active admin protection: even if another admin session tried to deactivate admin1 (now sole active admin), reject with 422
	sessAdmin2, err := sessions.Create(admin2)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}
	// Reactivate admin2 temporarily as analis? No, simulate another admin user ID=4 deactivated? Better: test via AdminUpdateUser handler directly with sess.UserID=99 acting on last active admin1
	_ = sessAdmin2
	store.users[99] = &model.User{ID: 99, NamaLengkap: "Super", Email: "super@ratescope.id", Role: model.RoleInvestor, IsActive: true}
	// Make admin1 the ONLY active admin, and call AdminUpdateUser with a different session ID (e.g. an external admin context or verify CountActiveAdmins == 1)
	// We can call authH.AdminUpdateUser directly via httptest with admin1 as target and another admin session? If there's another active admin, activeAdmins == 2.
	// What if admin2 was deactivated, leaving admin1 as sole active admin? Any external admin session (e.g. stale admin session before demotion, or system actor) cannot deactivate admin1!
	staleAdminSess := &service.Session{
		ID:        "stale-admin-sess",
		UserID:    999,
		Role:      model.RoleAdmin,
		CSRFToken: "csrf-ok",
	}
	authH := NewAuthHandler(nil, store, sessions, nil, nil, nil, false)
	raw, _ := json.Marshal(map[string]any{
		"nama_lengkap": "Admin Utama",
		"role":         "admin",
		"is_active":    false,
	})
	lastReq := httptest.NewRequest(http.MethodPut, "/api/v1/admin/users/1", bytes.NewReader(raw))
	lastReq.SetPathValue("id", "1")
	// Inject session into context via middleware Authenticate using session store
	sess999, _ := sessions.Create(&model.User{ID: 999, Role: model.RoleAdmin, IsActive: true})
	_ = staleAdminSess
	// Wait: user 999 is not in store.users so CountActiveAdmins only counts admin1 (== 1)
	mux := http.NewServeMux()
	mux.Handle("PUT /api/v1/admin/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use Authenticate without checker so user 999 passes session check while CountActiveAdmins sees only 1 active admin in store
		mw := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				authH.AdminUpdateUser(w, r)
			})
		}
		_ = mw
	}))
	_ = mux
	// Cleanest way: pass Authenticate(sessions, false) without UserActiveChecker for this handler unit test
	_ = sess999
	testHandler := NewRouterWithNoCheckerForTest(authH, sessions)
	lastReq2 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/users/1", bytes.NewReader(raw))
	lastReq2.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess999.ID})
	lastReq2.Header.Set("X-CSRF-Token", sess999.CSRFToken)
	lastRec := httptest.NewRecorder()
	testHandler.ServeHTTP(lastRec, lastReq2)
	if lastRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when deactivating last active admin, got %d: %s", lastRec.Code, lastRec.Body.String())
	}
}

func TestSelfProfileUpdateAndChangePassword(t *testing.T) {
	oldHash, err := service.HashPassword("Investor123!")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	inv := &model.User{
		ID:           10,
		NamaLengkap:  "Investor Lama",
		Email:        "inv@ratescope.id",
		PasswordHash: oldHash,
		Role:         model.RoleInvestor,
		IsActive:     true,
	}
	store := &fakeUserStore{users: map[int64]*model.User{10: inv}}
	router, sessions := setupAuthTestRouter(t, store)
	sess, err := sessions.Create(inv)
	if err != nil {
		t.Fatalf("session failed: %v", err)
	}

	// 1. Reject disallowed role/is_active fields in PUT /api/v1/profil
	badRaw, _ := json.Marshal(map[string]any{"nama_lengkap": "Investor Baru", "role": "admin"})
	badReq := httptest.NewRequest(http.MethodPut, "/api/v1/profil", bytes.NewReader(badRaw))
	badReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	badReq.Header.Set("X-CSRF-Token", sess.CSRFToken)
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when attempting to send role to /profil, got %d", badRec.Code)
	}

	// 2. Valid profile name update
	okRaw, _ := json.Marshal(map[string]any{"nama_lengkap": "Investor Hebat"})
	okReq := httptest.NewRequest(http.MethodPut, "/api/v1/profil", bytes.NewReader(okRaw))
	okReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	okReq.Header.Set("X-CSRF-Token", sess.CSRFToken)
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK || store.users[10].NamaLengkap != "Investor Hebat" {
		t.Fatalf("expected 200 and updated name, got %d (%s)", okRec.Code, okRec.Body.String())
	}

	// 3. Reject weak password or wrong old password
	weakRaw, _ := json.Marshal(map[string]any{
		"password_lama":       "Investor123!",
		"password_baru":       "abcdefgh", // no digits
		"konfirmasi_password": "abcdefgh",
	})
	weakReq := httptest.NewRequest(http.MethodPut, "/api/v1/profil/password", bytes.NewReader(weakRaw))
	weakReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	weakReq.Header.Set("X-CSRF-Token", sess.CSRFToken)
	weakRec := httptest.NewRecorder()
	router.ServeHTTP(weakRec, weakReq)
	if weakRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for weak password without digits, got %d", weakRec.Code)
	}

	wrongOldRaw, _ := json.Marshal(map[string]any{
		"password_lama":       "SalahPass123",
		"password_baru":       "BaruAman123",
		"konfirmasi_password": "BaruAman123",
	})
	wrongOldReq := httptest.NewRequest(http.MethodPut, "/api/v1/profil/password", bytes.NewReader(wrongOldRaw))
	wrongOldReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	wrongOldReq.Header.Set("X-CSRF-Token", sess.CSRFToken)
	wrongOldRec := httptest.NewRecorder()
	router.ServeHTTP(wrongOldRec, wrongOldReq)
	if wrongOldRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for wrong old password, got %d", wrongOldRec.Code)
	}

	// 4. Valid password change
	passRaw, _ := json.Marshal(map[string]any{
		"password_lama":       "Investor123!",
		"password_baru":       "BaruAman2026",
		"konfirmasi_password": "BaruAman2026",
	})
	passReq := httptest.NewRequest(http.MethodPut, "/api/v1/profil/password", bytes.NewReader(passRaw))
	passReq.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: sess.ID})
	passReq.Header.Set("X-CSRF-Token", sess.CSRFToken)
	passRec := httptest.NewRecorder()
	router.ServeHTTP(passRec, passReq)
	if passRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid password change, got %d: %s", passRec.Code, passRec.Body.String())
	}
	if !service.VerifyPassword("BaruAman2026", store.users[10].PasswordHash) {
		t.Fatal("expected updated password hash to verify new password")
	}
}
