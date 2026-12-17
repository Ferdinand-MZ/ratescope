package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"spk-deposito/internal/model"
	"spk-deposito/internal/service"
)

type contextKey string

const sessionContextKey contextKey = "spk_session"

func SessionFromContext(ctx context.Context) (*service.Session, bool) {
	sess, ok := ctx.Value(sessionContextKey).(*service.Session)
	return sess, ok && sess != nil
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		next.ServeHTTP(w, r)
	})
}

func PanicRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[PANIC] %s %s: %v", r.Method, r.URL.Path, rec)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "terjadi kesalahan internal pada server",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type UserActiveChecker interface {
	IsUserActive(ctx context.Context, userID int64) (bool, error)
}

func Authenticate(sessions *service.SessionStore, requireCSRF bool, userChecker ...UserActiveChecker) func(http.Handler) http.Handler {
	var checker UserActiveChecker
	if len(userChecker) > 0 {
		checker = userChecker[0]
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(service.SessionCookieName)
			if err != nil || cookie.Value == "" {
				writeJSONError(w, http.StatusUnauthorized, "sesi tidak ditemukan atau telah berakhir")
				return
			}
			sess, ok := sessions.Get(cookie.Value)
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "sesi tidak valid atau telah kedaluwarsa (idle timeout)")
				return
			}

			if checker != nil {
				active, err := checker.IsUserActive(r.Context(), sess.UserID)
				if err != nil || !active {
					sessions.DeleteByUserID(sess.UserID)
					writeJSONError(w, http.StatusUnauthorized, "akun kamu telah dinonaktifkan sehingga sesi dihentikan")
					return
				}
			}

			if requireCSRF && isMutatingMethod(r.Method) {
				token := r.Header.Get("X-CSRF-Token")
				if !sessions.VerifyCSRF(sess, token) {
					writeJSONError(w, http.StatusForbidden, "token CSRF tidak valid atau tidak disertakan")
					return
				}
			}

			ctx := context.WithValue(r.Context(), sessionContextKey, sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRoles(roles ...model.Role) func(http.Handler) http.Handler {
	allowed := make(map[model.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, ok := SessionFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "autentikasi diperlukan")
				return
			}
			if !allowed[sess.Role] {
				writeJSONError(w, http.StatusForbidden, "anda tidak memiliki hak akses untuk fitur ini")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
