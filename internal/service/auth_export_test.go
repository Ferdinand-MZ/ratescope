package service

import (
	"bytes"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"spk-deposito/internal/model"
)

func TestAuthPasswordHashAndRateLimit(t *testing.T) {
	hash, err := HashPassword("Admin123!")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("expected argon2id hash prefix, got %s", hash)
	}
	if !VerifyPassword("Admin123!", hash) {
		t.Fatal("expected password verification to succeed")
	}
	if VerifyPassword("WrongPass!", hash) {
		t.Fatal("expected wrong password verification to fail")
	}

	rl := NewLoginRateLimiter()
	key := "127.0.0.1|admin@spk-deposito.id"
	for i := 0; i < 5; i++ {
		if rl.IsBlocked(key) {
			t.Fatalf("should not be blocked on attempt %d", i+1)
		}
		if !rl.RecordFailure(key) {
			t.Fatalf("attempt %d should be allowed before limit", i+1)
		}
	}
	if !rl.IsBlocked(key) {
		t.Fatal("expected rate limiter to block after 5 failures")
	}
	rl.Reset(key)
	if rl.IsBlocked(key) {
		t.Fatal("expected reset to clear block")
	}
}

func TestSessionAndCSRF(t *testing.T) {
	store := NewSessionStore()
	u := &model.User{
		ID:          1,
		Email:       "admin@spk-deposito.id",
		NamaLengkap: "Admin",
		Role:        model.RoleAdmin,
	}
	sess, err := store.Create(u)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}
	if len(sess.ID) < 40 || len(sess.CSRFToken) < 40 {
		t.Fatalf("expected 256-bit tokens")
	}
	got, ok := store.Get(sess.ID)
	if !ok || got.UserID != 1 {
		t.Fatal("expected session lookup to succeed")
	}
	if !store.VerifyCSRF(got, sess.CSRFToken) {
		t.Fatal("expected valid CSRF token to verify")
	}
	if store.VerifyCSRF(got, "tampered-token") {
		t.Fatal("expected tampered CSRF token to fail")
	}
}

func TestExportService_PDF_XLSX_CSV(t *testing.T) {
	report := &ReportData{
		Judul:        "Evaluasi Uji",
		Kode:         "SAW-TEST-01",
		Periode:      "Q4 2026",
		Pembuat:      "Analis",
		TanggalCetak: "17 Dec 2026",
		Ekstrem: []model.SAWEkstremSnapshot{
			{KodeKriteria: "C1", NamaKriteria: "Suku Bunga", Sifat: "benefit", Satuan: "% p.a.", Bobot: decimal.RequireFromString("0.4000"), TipeEkstrem: "max", NilaiEkstrem: decimal.RequireFromString("5.00")},
		},
		Hasil: []model.SAWAlternativeResult{
			{
				KodeAlternatif:      "A3",
				NamaBank:            "Bank CIMB Niaga",
				KategoriBank:        "konvensional",
				NilaiPreferensi:     decimal.RequireFromString("0.9600"),
				NilaiPreferensiStr:  "0.960",
				Peringkat:           1,
				KategoriRekomendasi: "Sangat Direkomendasikan",
				Rincian: []model.SAWCriterionResult{
					{KodeKriteria: "C1", NamaKriteria: "Suku Bunga", Satuan: "% p.a.", NilaiAktual: decimal.RequireFromString("4.50"), Rij: decimal.RequireFromString("0.900"), RijDisplay: "0.900"},
				},
			},
		},
	}

	exp := NewExportService()

	pdfBytes, err := exp.GeneratePDF(report)
	if err != nil || !bytes.HasPrefix(pdfBytes, []byte("%PDF")) {
		t.Fatalf("expected valid PDF output, err=%v", err)
	}

	xlsxBytes, err := exp.GenerateExcel(report)
	if err != nil || len(xlsxBytes) < 100 || !bytes.HasPrefix(xlsxBytes, []byte("PK")) {
		t.Fatalf("expected valid XLSX zip output, err=%v", err)
	}

	csvBytes, err := exp.GenerateCSV(report)
	if err != nil || !bytes.HasPrefix(csvBytes, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM CSV output, err=%v", err)
	}
}
