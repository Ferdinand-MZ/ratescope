package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"spk-deposito/internal/service"
)

func TestRouter_SecurityHeadersAndSPAFallback(t *testing.T) {
	distFS := fstest.MapFS{
		"index.html":        &fstest.MapFile{Data: []byte("<!doctype html><html><body>SPK SPA</body></html>")},
		"assets/app.js":     &fstest.MapFile{Data: []byte("console.log('ok');")},
	}
	sessions := service.NewSessionStore()
	router := NewRouter(&AuthHandler{}, &MasterHandler{}, &SAWHandler{}, sessions, distFS)

	// 1. Check health & security headers
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on health, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing nosniff header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("missing X-Frame-Options header")
	}
	if rec.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Errorf("missing Referrer-Policy header")
	}
	if rec.Header().Get("Content-Security-Policy") != "default-src 'self'" {
		t.Errorf("missing CSP header")
	}

	// 2. Check SPA fallback on client route
	req2 := httptest.NewRequest(http.MethodGet, "/simulasi", nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), "SPK SPA") {
		t.Fatalf("expected SPA fallback index.html, got status=%d body=%s", rec2.Code, rec2.Body.String())
	}

	// 3. Check unauthenticated protected API route returns 401
	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	rec3 := httptest.NewRecorder()
	router.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on protected endpoint, got %d", rec3.Code)
	}
}
