package service

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
	"spk-deposito/internal/model"
)

func TestSawEngine_ReferenceDataset(t *testing.T) {
	engine := NewSawEngine()

	alts := []model.AlternatifBank{
		{ID: 1, KodeAlternatif: "A1", NamaBank: "Bank BCA", NamaProduk: "Deposito Berjangka BCA", KategoriBank: "konvensional", DijaminLPS: true, IsActive: true},
		{ID: 2, KodeAlternatif: "A2", NamaBank: "Bank Mandiri", NamaProduk: "Mandiri Deposito Rupiah", KategoriBank: "konvensional", DijaminLPS: true, IsActive: true},
		{ID: 3, KodeAlternatif: "A3", NamaBank: "Bank CIMB Niaga", NamaProduk: "Deposito Berjangka OCTO", KategoriBank: "konvensional", DijaminLPS: true, IsActive: true},
	}

	krits := []model.Kriteria{
		{ID: 1, KodeKriteria: "C1", NamaKriteria: "Suku Bunga", Sifat: "benefit", Bobot: decimal.RequireFromString("0.4000"), Satuan: "% p.a.", Urutan: 1, IsActive: true},
		{ID: 2, KodeKriteria: "C2", NamaKriteria: "Setoran Minimum", Sifat: "cost", Bobot: decimal.RequireFromString("0.3000"), Satuan: "Juta Rupiah", Urutan: 2, IsActive: true},
		{ID: 3, KodeKriteria: "C3", NamaKriteria: "Tenor Maksimal", Sifat: "benefit", Bobot: decimal.RequireFromString("0.3000"), Satuan: "Bulan", Urutan: 3, IsActive: true},
	}

	nilai := []model.NilaiAlternatif{
		{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.RequireFromString("4.75")},
		{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.RequireFromString("8.00")},
		{AlternatifID: 1, KriteriaID: 3, Nilai: decimal.RequireFromString("12")},
		{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.RequireFromString("5.00")},
		{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.RequireFromString("5.00")},
		{AlternatifID: 2, KriteriaID: 3, Nilai: decimal.RequireFromString("6")},
		{AlternatifID: 3, KriteriaID: 1, Nilai: decimal.RequireFromString("4.50")},
		{AlternatifID: 3, KriteriaID: 2, Nilai: decimal.RequireFromString("2.00")},
		{AlternatifID: 3, KriteriaID: 3, Nilai: decimal.RequireFromString("12")},
	}

	res, err := engine.Compute(alts, krits, nilai)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(res.Hasil) != 3 {
		t.Fatalf("expected 3 results, got %d", len(res.Hasil))
	}

	// Verify exact ranking: 1. A3 (0.960), 2. A1 (0.755), 3. A2 (0.670)
	expectedOrder := []struct {
		kode     string
		vDisplay string
		kat      string
		rij      [3]string
	}{
		{"A3", "0.960", "Sangat Direkomendasikan", [3]string{"0.900", "1.000", "1.000"}},
		{"A1", "0.755", "Direkomendasikan", [3]string{"0.950", "0.250", "1.000"}},
		{"A2", "0.670", "Cukup Direkomendasikan", [3]string{"1.000", "0.400", "0.500"}},
	}

	for i, exp := range expectedOrder {
		got := res.Hasil[i]
		if got.Peringkat != i+1 {
			t.Errorf("rank %d: got peringkat %d", i+1, got.Peringkat)
		}
		if got.KodeAlternatif != exp.kode {
			t.Errorf("rank %d: expected %s, got %s", i+1, exp.kode, got.KodeAlternatif)
		}
		if got.NilaiPreferensiStr != exp.vDisplay {
			t.Errorf("%s: expected V=%s, got V=%s", exp.kode, exp.vDisplay, got.NilaiPreferensiStr)
		}
		if got.KategoriRekomendasi != exp.kat {
			t.Errorf("%s: expected category %q, got %q", exp.kode, exp.kat, got.KategoriRekomendasi)
		}
		for cIdx, rExp := range exp.rij {
			if got.Rincian[cIdx].RijDisplay != rExp {
				t.Errorf("%s C%d: expected Rij=%s, got Rij=%s", exp.kode, cIdx+1, rExp, got.Rincian[cIdx].RijDisplay)
			}
		}
	}
}

func TestSawEngine_WeightValidation(t *testing.T) {
	engine := NewSawEngine()
	alts := []model.AlternatifBank{
		{ID: 1, KodeAlternatif: "A1", NamaBank: "Bank 1"},
		{ID: 2, KodeAlternatif: "A2", NamaBank: "Bank 2"},
	}

	t.Run("total weight less than 1", func(t *testing.T) {
		krits := []model.Kriteria{
			{ID: 1, KodeKriteria: "C1", Sifat: "benefit", Bobot: decimal.RequireFromString("0.5000")},
			{ID: 2, KodeKriteria: "C2", Sifat: "cost", Bobot: decimal.RequireFromString("0.4000")},
		}
		nilai := []model.NilaiAlternatif{
			{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.NewFromInt(5)},
			{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.NewFromInt(2)},
			{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.NewFromInt(4)},
			{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.NewFromInt(3)},
		}
		_, err := engine.Compute(alts, krits, nilai)
		if !errors.Is(err, ErrTotalBobotNotOne) {
			t.Fatalf("expected ErrTotalBobotNotOne, got %v", err)
		}
	})

	t.Run("zero or negative weight", func(t *testing.T) {
		krits := []model.Kriteria{
			{ID: 1, KodeKriteria: "C1", Sifat: "benefit", Bobot: decimal.RequireFromString("1.0000")},
			{ID: 2, KodeKriteria: "C2", Sifat: "cost", Bobot: decimal.RequireFromString("0.0000")},
		}
		_, err := engine.Compute(alts, krits, nil)
		if !errors.Is(err, ErrBobotInvalid) {
			t.Fatalf("expected ErrBobotInvalid, got %v", err)
		}
	})
}

func TestSawEngine_AntiDivisionByZeroAndPreconditions(t *testing.T) {
	engine := NewSawEngine()

	krits := []model.Kriteria{
		{ID: 1, KodeKriteria: "C1", Sifat: "benefit", Bobot: decimal.RequireFromString("0.5000")},
		{ID: 2, KodeKriteria: "C2", Sifat: "cost", Bobot: decimal.RequireFromString("0.5000")},
	}
	alts := []model.AlternatifBank{
		{ID: 1, KodeAlternatif: "A1", NamaBank: "Bank 1"},
		{ID: 2, KodeAlternatif: "A2", NamaBank: "Bank 2"},
	}

	t.Run("minimum 2 alternatives", func(t *testing.T) {
		_, err := engine.Compute(alts[:1], krits, nil)
		if !errors.Is(err, ErrMinAlternatif) {
			t.Fatalf("expected ErrMinAlternatif, got %v", err)
		}
	})

	t.Run("minimum 2 criteria", func(t *testing.T) {
		_, err := engine.Compute(alts, krits[:1], nil)
		if !errors.Is(err, ErrMinKriteria) {
			t.Fatalf("expected ErrMinKriteria, got %v", err)
		}
	})

	t.Run("incomplete matrix", func(t *testing.T) {
		nilai := []model.NilaiAlternatif{
			{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.NewFromInt(5)},
			{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.NewFromInt(2)},
			{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.NewFromInt(4)},
		}
		_, err := engine.Compute(alts, krits, nilai)
		if !errors.Is(err, ErrMatriksIncomplete) {
			t.Fatalf("expected ErrMatriksIncomplete, got %v", err)
		}
	})

	t.Run("cost cell zero", func(t *testing.T) {
		nilai := []model.NilaiAlternatif{
			{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.NewFromInt(5)},
			{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.Zero},
			{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.NewFromInt(4)},
			{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.NewFromInt(2)},
		}
		_, err := engine.Compute(alts, krits, nilai)
		if !errors.Is(err, ErrCostZeroOrNegative) {
			t.Fatalf("expected ErrCostZeroOrNegative, got %v", err)
		}
	})

	t.Run("benefit max zero", func(t *testing.T) {
		nilai := []model.NilaiAlternatif{
			{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.Zero},
			{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.NewFromInt(2)},
			{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.Zero},
			{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.NewFromInt(3)},
		}
		_, err := engine.Compute(alts, krits, nilai)
		if !errors.Is(err, ErrBenefitMaxZero) {
			t.Fatalf("expected ErrBenefitMaxZero, got %v", err)
		}
	})
}

func TestSawEngine_DeterministicTieBreaker(t *testing.T) {
	engine := NewSawEngine()

	// Case 1: Tie on V, broken by Rij on largest-weight criterion
	krits := []model.Kriteria{
		{ID: 1, KodeKriteria: "C1", Sifat: "benefit", Bobot: decimal.RequireFromString("0.6000"), Urutan: 1},
		{ID: 2, KodeKriteria: "C2", Sifat: "benefit", Bobot: decimal.RequireFromString("0.4000"), Urutan: 2},
	}
	alts := []model.AlternatifBank{
		{ID: 1, KodeAlternatif: "A1", NamaBank: "Bank 1", DijaminLPS: true},
		{ID: 2, KodeAlternatif: "A2", NamaBank: "Bank 2", DijaminLPS: false},
	}
	// A1: C1=8, C2=10 => max C1=10, max C2=10 => R=(0.8, 1.0) => V = 0.48 + 0.40 = 0.8800
	// A2: C1=10, C2=7 => R=(1.0, 0.7) => V = 0.60 + 0.28 = 0.8800
	// Tie-breaker 1: A2 has higher Rij on C1 (largest weight 0.6000), so A2 ranks #1 even though DijaminLPS=false
	nilai := []model.NilaiAlternatif{
		{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.NewFromInt(8)},
		{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.NewFromInt(7)},
	}
	res, err := engine.Compute(alts, krits, nilai)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Hasil[0].KodeAlternatif != "A2" {
		t.Fatalf("expected A2 to win tie-breaker 1, got %s", res.Hasil[0].KodeAlternatif)
	}

	// Case 2: Exact same matrix values, broken by DijaminLPS = true then kode_alternatif
	alts2 := []model.AlternatifBank{
		{ID: 1, KodeAlternatif: "A1", NamaBank: "Bank 1", DijaminLPS: false},
		{ID: 2, KodeAlternatif: "A2", NamaBank: "Bank 2", DijaminLPS: true},
		{ID: 3, KodeAlternatif: "A3", NamaBank: "Bank 3", DijaminLPS: true},
	}
	nilai2 := []model.NilaiAlternatif{
		{AlternatifID: 1, KriteriaID: 1, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 1, KriteriaID: 2, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 2, KriteriaID: 1, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 2, KriteriaID: 2, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 3, KriteriaID: 1, Nilai: decimal.NewFromInt(10)},
		{AlternatifID: 3, KriteriaID: 2, Nilai: decimal.NewFromInt(10)},
	}
	res2, err := engine.Compute(alts2, krits, nilai2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res2.Hasil[0].KodeAlternatif != "A2" || res2.Hasil[1].KodeAlternatif != "A3" || res2.Hasil[2].KodeAlternatif != "A1" {
		t.Fatalf("unexpected tie-breaker order: %s, %s, %s",
			res2.Hasil[0].KodeAlternatif, res2.Hasil[1].KodeAlternatif, res2.Hasil[2].KodeAlternatif)
	}
}

func TestRoundHalfUp3AndInterestCalculator(t *testing.T) {
	if got := RoundHalfUp3(decimal.RequireFromString("0.7555")).StringFixed(3); got != "0.756" {
		t.Fatalf("expected 0.756, got %s", got)
	}
	if got := RoundHalfUp3(decimal.RequireFromString("0.7554")).StringFixed(3); got != "0.755" {
		t.Fatalf("expected 0.755, got %s", got)
	}

	// Tax exempt: <= 7.500.000
	est1, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(7500000),
		SukuBunga:  decimal.RequireFromString("5.00"),
		TenorBulan: 12,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if est1.KenaPajak || !est1.PPhFinal.Equal(decimal.Zero) {
		t.Fatalf("expected tax exempt for 7.5M, got tax %s", est1.PPhFinal)
	}
	if !est1.BungaBersih.Equal(decimal.NewFromInt(375000)) {
		t.Fatalf("expected net interest 375000, got %s", est1.BungaBersih)
	}

	// Taxable: > 7.500.000 (e.g. 10.000.000 @ 6% for 6 months => gross 300.000, tax 60.000, net 240.000)
	est2, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(10000000),
		SukuBunga:  decimal.RequireFromString("6.00"),
		TenorBulan: 6,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !est2.KenaPajak || !est2.PPhFinal.Equal(decimal.NewFromInt(60000)) || !est2.BungaBersih.Equal(decimal.NewFromInt(240000)) {
		t.Fatalf("unexpected taxed interest calculation: %+v", est2)
	}

	// Realistic principal, rate, and tenor bounds should fail cleanly
	if _, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(99000),
		SukuBunga:  decimal.RequireFromString("5.00"),
		TenorBulan: 12,
	}); err == nil {
		t.Fatal("expected error for principal < Rp 100.000")
	}
	if _, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.RequireFromString("1000000000001"),
		SukuBunga:  decimal.RequireFromString("5.00"),
		TenorBulan: 12,
	}); err == nil {
		t.Fatal("expected error for principal > 1 triliun")
	}
	if _, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(10000000),
		SukuBunga:  decimal.RequireFromString("0"),
		TenorBulan: 12,
	}); err == nil {
		t.Fatal("expected error for interest < 0.01%")
	}
	if _, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(10000000),
		SukuBunga:  decimal.RequireFromString("25.5"),
		TenorBulan: 12,
	}); err == nil {
		t.Fatal("expected error for unrealistic interest > 25%")
	}
	if _, err := CalculateInterest(model.InterestEstimationRequest{
		Pokok:      decimal.NewFromInt(10000000),
		SukuBunga:  decimal.RequireFromString("5.00"),
		TenorBulan: 61,
	}); err == nil {
		t.Fatal("expected error for tenor > 60 bulan")
	}
}
