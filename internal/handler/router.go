package handler

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"spk-deposito/internal/middleware"
	"spk-deposito/internal/model"
	"spk-deposito/internal/service"
)

func NewRouter(
	authH *AuthHandler,
	masterH *MasterHandler,
	sawH *SAWHandler,
	sessions *service.SessionStore,
	distFS fs.FS,
) http.Handler {
	var userChecker middleware.UserActiveChecker
	if authH != nil && authH.users != nil {
		userChecker = authH.users
	}
	return newRouterWithChecker(authH, masterH, sawH, sessions, distFS, userChecker)
}

func NewRouterWithNoCheckerForTest(authH *AuthHandler, sessions *service.SessionStore) http.Handler {
	return newRouterWithChecker(authH, &MasterHandler{}, &SAWHandler{}, sessions, nil, nil)
}

func newRouterWithChecker(
	authH *AuthHandler,
	masterH *MasterHandler,
	sawH *SAWHandler,
	sessions *service.SessionStore,
	distFS fs.FS,
	userChecker middleware.UserActiveChecker,
) http.Handler {
	mux := http.NewServeMux()

	authMW := middleware.Authenticate(sessions, true, userChecker)
	adminOnly := middleware.RequireRoles(model.RoleAdmin)
	analystOrAdmin := middleware.RequireRoles(model.RoleAdmin, model.RoleAnalis)

	wrapAuth := func(fn http.HandlerFunc) http.Handler {
		return authMW(fn)
	}
	wrapAnalyst := func(fn http.HandlerFunc) http.Handler {
		return authMW(analystOrAdmin(fn))
	}
	wrapAdmin := func(fn http.HandlerFunc) http.Handler {
		return authMW(adminOnly(fn))
	}

	// Health
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Public Auth
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)

	// Authenticated Auth & Self-Service Profile
	mux.Handle("POST /api/v1/auth/logout", wrapAuth(authH.Logout))
	mux.Handle("GET /api/v1/auth/me", wrapAuth(authH.Me))
	mux.Handle("PUT /api/v1/profil", wrapAuth(authH.UpdateProfile))
	mux.Handle("PUT /api/v1/profil/password", wrapAuth(authH.UpdatePassword))

	// Admin Users & Audit
	mux.Handle("GET /api/v1/admin/users", wrapAdmin(authH.ListUsers))
	mux.Handle("POST /api/v1/admin/users", wrapAdmin(authH.AdminCreateUser))
	mux.Handle("PUT /api/v1/admin/users/{id}", wrapAdmin(authH.AdminUpdateUser))
	mux.Handle("GET /api/v1/admin/audit-logs", wrapAdmin(sawH.ListAuditLogs))

	// Alternatif Bank
	mux.Handle("GET /api/v1/alternatif", wrapAuth(masterH.ListAlternatif))
	mux.Handle("POST /api/v1/alternatif", wrapAnalyst(masterH.CreateAlternatif))
	mux.Handle("PUT /api/v1/alternatif/{id}", wrapAnalyst(masterH.UpdateAlternatif))
	mux.Handle("DELETE /api/v1/alternatif/{id}", wrapAnalyst(masterH.DeleteAlternatif))

	// Kriteria & Bobot
	mux.Handle("GET /api/v1/kriteria", wrapAuth(masterH.ListKriteria))
	mux.Handle("POST /api/v1/kriteria", wrapAnalyst(masterH.CreateKriteria))
	mux.Handle("PUT /api/v1/kriteria/bobot", wrapAnalyst(masterH.BatchUpdateWeights))
	mux.Handle("PUT /api/v1/kriteria/{id}", wrapAnalyst(masterH.UpdateKriteria))
	mux.Handle("DELETE /api/v1/kriteria/{id}", wrapAnalyst(masterH.DeleteKriteria))

	// Matriks Keputusan X
	mux.Handle("GET /api/v1/matriks", wrapAuth(masterH.GetMatriks))
	mux.Handle("PUT /api/v1/matriks", wrapAnalyst(masterH.UpsertMatriks))

	// SAW Preview & Official Evaluasi
	mux.Handle("GET /api/v1/saw/preview", wrapAnalyst(sawH.PreviewSAW))
	mux.Handle("POST /api/v1/saw/publish", wrapAnalyst(sawH.PublishSAW))
	mux.Handle("GET /api/v1/evaluasi", wrapAuth(sawH.ListEvaluasi))
	mux.Handle("GET /api/v1/evaluasi/latest", wrapAuth(sawH.GetLatestEvaluasi))
	mux.Handle("GET /api/v1/evaluasi/{id}", wrapAuth(sawH.GetEvaluasiByID))

	// Simulasi Investor (isolated per user_id)
	mux.Handle("POST /api/v1/simulasi/hitung", wrapAuth(sawH.HitungSimulasi))
	mux.Handle("POST /api/v1/simulasi", wrapAuth(sawH.SaveSimulasi))
	mux.Handle("GET /api/v1/simulasi", wrapAuth(sawH.ListSimulasi))
	mux.Handle("GET /api/v1/simulasi/{id}", wrapAuth(sawH.GetSimulasi))
	mux.Handle("DELETE /api/v1/simulasi/{id}", wrapAuth(sawH.DeleteSimulasi))

	// Dashboard, Kalkulator & Export
	mux.Handle("GET /api/v1/dashboard", wrapAuth(sawH.Dashboard))
	mux.Handle("POST /api/v1/kalkulator/bunga", wrapAuth(sawH.CalculateInterest))
	mux.Handle("GET /api/v1/export/evaluasi/{id}/{format}", wrapAuth(sawH.ExportEvaluasi))
	mux.Handle("GET /api/v1/export/simulasi/{id}/{format}", wrapAuth(sawH.ExportSimulasi))

	// Embedded SPA Static & Fallback Routing
	if distFS != nil {
		mux.Handle("/", spaHandler(distFS))
	}

	return middleware.PanicRecovery(middleware.SecurityHeaders(mux))
}

func spaHandler(distFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(distFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "endpoint API tidak ditemukan")
			return
		}
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" || cleanPath == "." {
			cleanPath = "index.html"
		}

		// Serve static asset if it exists and is not a directory
		if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		// SPA fallback to index.html
		f, err := distFS.Open("index.html")
		if err != nil {
			http.Error(w, "SPA index.html tidak ditemukan", http.StatusNotFound)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, f)
	})
}
