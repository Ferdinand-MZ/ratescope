package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
	"spk-deposito/internal/model"
)

const (
	InternalPrecision int32 = 6
	DisplayPrecision  int32 = 3
	StoragePrecision  int32 = 4

	DisclaimerOJKLPSText = "Disclaimer Resmi OJK & LPS: Hasil perhitungan RateScope menggunakan metode Simple Additive Weighting (SAW) bersifat informatif sebagai alat bantu pengambilan keputusan investasi dan bukan merupakan nasihat keuangan atau jaminan imbal hasil. Pastikan bank pilihan Anda terdaftar dan diawasi oleh Otoritas Jasa Keuangan (OJK) serta merupakan peserta penjaminan Lembaga Penjamin Simpanan (LPS) sesuai ketentuan batas maksimal saldo dan tingkat bunga penjaminan yang berlaku."
)

var (
	ErrMinAlternatif      = errors.New("minimal diperlukan 2 alternatif bank aktif untuk evaluasi SAW")
	ErrMinKriteria        = errors.New("minimal diperlukan 2 kriteria aktif untuk evaluasi SAW")
	ErrBobotInvalid       = errors.New("setiap bobot kriteria harus bernilai lebih dari 0 dan maksimal 1")
	ErrTotalBobotNotOne   = errors.New("total bobot seluruh kriteria aktif wajib tepat 1.0000")
	ErrMatriksIncomplete  = errors.New("matriks keputusan X belum lengkap; masih terdapat sel nilai yang kosong")
	ErrCostZeroOrNegative = errors.New("nilai aktual pada kriteria bertipe cost wajib lebih besar dari 0 untuk menghindari pembagian nol")
	ErrBenefitMaxZero     = errors.New("nilai maksimum pada kriteria bertipe benefit wajib lebih besar dari 0")
)

type SawEngine struct{}

func NewSawEngine() *SawEngine {
	return &SawEngine{}
}

// RoundHalfUp3 rounds a decimal value half-up to 3 decimal places for final report display.
// For non-negative financial/SAW metrics, decimal.Decimal.Round(3) performs half-away-from-zero (half-up).
func RoundHalfUp3(d decimal.Decimal) decimal.Decimal {
	if d.IsNegative() {
		// Explicit half-up for negative values if ever needed
		shift := decimal.New(1, DisplayPrecision)
		scaled := d.Mul(shift)
		floored := scaled.Floor()
		frac := scaled.Sub(floored)
		if frac.GreaterThanOrEqual(decimal.NewFromFloat(0.5)) {
			return floored.Add(decimal.NewFromInt(1)).Div(shift)
		}
		return floored.Div(shift)
	}
	return d.Round(DisplayPrecision)
}

func KategoriRekomendasi(vi decimal.Decimal) string {
	v := RoundHalfUp3(vi)
	switch {
	case v.GreaterThanOrEqual(decimal.NewFromFloat(0.850)):
		return "Sangat Direkomendasikan"
	case v.GreaterThanOrEqual(decimal.NewFromFloat(0.700)):
		return "Direkomendasikan"
	case v.GreaterThanOrEqual(decimal.NewFromFloat(0.550)):
		return "Cukup Direkomendasikan"
	default:
		return "Kurang Direkomendasikan"
	}
}

func ValidateBobot(kriterias []model.Kriteria) (decimal.Decimal, error) {
	if len(kriterias) < 2 {
		return decimal.Zero, ErrMinKriteria
	}
	one := decimal.NewFromInt(1)
	weights := make([]decimal.Decimal, 0, len(kriterias))
	for _, k := range kriterias {
		if k.Bobot.LessThanOrEqual(decimal.Zero) || k.Bobot.GreaterThan(one) {
			return decimal.Zero, fmt.Errorf("%w (%s: %s)", ErrBobotInvalid, k.KodeKriteria, k.Bobot.StringFixed(4))
		}
		weights = append(weights, k.Bobot)
	}
	total := decimal.Sum(weights[0], weights[1:]...)
	if !total.Equal(one) {
		return total, fmt.Errorf("%w (saat ini: %s)", ErrTotalBobotNotOne, total.StringFixed(4))
	}
	return total, nil
}

// Compute executes the full SAW pipeline using fixed-precision shopspring/decimal arithmetic.
func (e *SawEngine) Compute(
	alternatifs []model.AlternatifBank,
	kriterias []model.Kriteria,
	nilaiList []model.NilaiAlternatif,
) (*model.SAWComputationResult, error) {
	if len(alternatifs) < 2 {
		return nil, ErrMinAlternatif
	}
	if len(kriterias) < 2 {
		return nil, ErrMinKriteria
	}

	// Copy and sort criteria deterministically by urutan ASC, kode_kriteria ASC
	sortedKrit := make([]model.Kriteria, len(kriterias))
	copy(sortedKrit, kriterias)
	sort.Slice(sortedKrit, func(i, j int) bool {
		if sortedKrit[i].Urutan != sortedKrit[j].Urutan {
			return sortedKrit[i].Urutan < sortedKrit[j].Urutan
		}
		return sortedKrit[i].KodeKriteria < sortedKrit[j].KodeKriteria
	})

	totalBobot, err := ValidateBobot(sortedKrit)
	if err != nil {
		return nil, err
	}

	// Copy and sort alternatives deterministically by kode_alternatif ASC
	sortedAlt := make([]model.AlternatifBank, len(alternatifs))
	copy(sortedAlt, alternatifs)
	sort.Slice(sortedAlt, func(i, j int) bool {
		return sortedAlt[i].KodeAlternatif < sortedAlt[j].KodeAlternatif
	})

	// Index decision matrix X[altID][kritID]
	matrix := make(map[int64]map[int64]decimal.Decimal, len(sortedAlt))
	for _, n := range nilaiList {
		if matrix[n.AlternatifID] == nil {
			matrix[n.AlternatifID] = make(map[int64]decimal.Decimal, len(sortedKrit))
		}
		matrix[n.AlternatifID][n.KriteriaID] = n.Nilai
	}

	// Validate completeness & compute extreme values (max for benefit, min for cost)
	ekstremMap := make(map[int64]model.SAWEkstremSnapshot, len(sortedKrit))
	ekstremList := make([]model.SAWEkstremSnapshot, 0, len(sortedKrit))

	for _, k := range sortedKrit {
		var ekstrem decimal.Decimal
		tipe := "max"
		if strings.EqualFold(k.Sifat, "cost") {
			tipe = "min"
		}

		for idx, a := range sortedAlt {
			row, ok := matrix[a.ID]
			if !ok {
				return nil, fmt.Errorf("%w (alternatif %s)", ErrMatriksIncomplete, a.KodeAlternatif)
			}
			val, exists := row[k.ID]
			if !exists {
				return nil, fmt.Errorf("%w (%s - %s)", ErrMatriksIncomplete, a.KodeAlternatif, k.KodeKriteria)
			}
			if val.IsNegative() {
				return nil, fmt.Errorf("nilai matriks tidak boleh negatif (%s - %s)", a.KodeAlternatif, k.KodeKriteria)
			}
			if tipe == "min" {
				if val.LessThanOrEqual(decimal.Zero) {
					return nil, fmt.Errorf("%w (%s - %s)", ErrCostZeroOrNegative, a.KodeAlternatif, k.KodeKriteria)
				}
				if idx == 0 || val.LessThan(ekstrem) {
					ekstrem = val
				}
			} else {
				if idx == 0 || val.GreaterThan(ekstrem) {
					ekstrem = val
				}
			}
		}

		if tipe == "max" && ekstrem.LessThanOrEqual(decimal.Zero) {
			return nil, fmt.Errorf("%w (%s)", ErrBenefitMaxZero, k.KodeKriteria)
		}

		snap := model.SAWEkstremSnapshot{
			KriteriaID:   k.ID,
			KodeKriteria: k.KodeKriteria,
			NamaKriteria: k.NamaKriteria,
			Sifat:        k.Sifat,
			Satuan:       k.Satuan,
			Bobot:        k.Bobot,
			TipeEkstrem:  tipe,
			NilaiEkstrem: ekstrem,
		}
		ekstremMap[k.ID] = snap
		ekstremList = append(ekstremList, snap)
	}

	// Normalize R and compute preference V
	hasil := make([]model.SAWAlternativeResult, 0, len(sortedAlt))
	for _, a := range sortedAlt {
		rincian := make([]model.SAWCriterionResult, 0, len(sortedKrit))
		vi := decimal.Zero

		for _, k := range sortedKrit {
			xij := matrix[a.ID][k.ID]
			eks := ekstremMap[k.ID]

			var rij decimal.Decimal
			if strings.EqualFold(k.Sifat, "cost") {
				rij = eks.NilaiEkstrem.DivRound(xij, InternalPrecision)
			} else {
				rij = xij.DivRound(eks.NilaiEkstrem, InternalPrecision)
			}

			kontribusi := k.Bobot.Mul(rij).Round(InternalPrecision)
			vi = vi.Add(kontribusi)

			rincian = append(rincian, model.SAWCriterionResult{
				KriteriaID:        k.ID,
				KodeKriteria:      k.KodeKriteria,
				NamaKriteria:      k.NamaKriteria,
				Sifat:             k.Sifat,
				Satuan:            k.Satuan,
				Bobot:             k.Bobot,
				NilaiAktual:       xij,
				NilaiEkstrem:      eks.NilaiEkstrem,
				Rij:               rij,
				RijDisplay:        RoundHalfUp3(rij).StringFixed(DisplayPrecision),
				Kontribusi:        kontribusi,
				KontribusiDisplay: RoundHalfUp3(kontribusi).StringFixed(DisplayPrecision),
			})
		}

		viStored := vi.Round(StoragePrecision)
		viDisplay := RoundHalfUp3(vi).StringFixed(DisplayPrecision)

		hasil = append(hasil, model.SAWAlternativeResult{
			AlternatifID:        a.ID,
			KodeAlternatif:      a.KodeAlternatif,
			NamaBank:            a.NamaBank,
			NamaProduk:          a.NamaProduk,
			KategoriBank:        a.KategoriBank,
			DijaminLPS:          a.DijaminLPS,
			NilaiPreferensi:     viStored,
			NilaiPreferensiStr:  viDisplay,
			KategoriRekomendasi: KategoriRekomendasi(vi),
			Rincian:             rincian,
		})
	}

	// Deterministic Tie-Breaker ranking
	// Find criterion with largest weight, and cost criterion with largest weight
	maxWeightKrit := sortedKrit[0]
	for _, k := range sortedKrit[1:] {
		if k.Bobot.GreaterThan(maxWeightKrit.Bobot) {
			maxWeightKrit = k
		}
	}

	var maxCostKrit *model.Kriteria
	for i := range sortedKrit {
		k := &sortedKrit[i]
		if strings.EqualFold(k.Sifat, "cost") {
			if maxCostKrit == nil || k.Bobot.GreaterThan(maxCostKrit.Bobot) {
				maxCostKrit = k
			}
		}
	}

	getRij := func(res model.SAWAlternativeResult, kritID int64) decimal.Decimal {
		for _, r := range res.Rincian {
			if r.KriteriaID == kritID {
				return r.Rij
			}
		}
		return decimal.Zero
	}
	getAktual := func(res model.SAWAlternativeResult, kritID int64) decimal.Decimal {
		for _, r := range res.Rincian {
			if r.KriteriaID == kritID {
				return r.NilaiAktual
			}
		}
		return decimal.Zero
	}

	sort.Slice(hasil, func(i, j int) bool {
		a, b := hasil[i], hasil[j]
		va := a.NilaiPreferensi.Round(StoragePrecision)
		vb := b.NilaiPreferensi.Round(StoragePrecision)
		if !va.Equal(vb) {
			return va.GreaterThan(vb)
		}
		// Tie-breaker 1: Highest Rij on the criterion with the largest weight
		ra := getRij(a, maxWeightKrit.ID)
		rb := getRij(b, maxWeightKrit.ID)
		if !ra.Equal(rb) {
			return ra.GreaterThan(rb)
		}
		// Tie-breaker 2: Superior actual value Xij (smaller is better) on the cost criterion with the largest weight
		if maxCostKrit != nil {
			xa := getAktual(a, maxCostKrit.ID)
			xb := getAktual(b, maxCostKrit.ID)
			if !xa.Equal(xb) {
				return xa.LessThan(xb)
			}
		}
		// Tie-breaker 3: dijamin_lps = TRUE first
		if a.DijaminLPS != b.DijaminLPS {
			return a.DijaminLPS
		}
		// Tie-breaker 4: kode_alternatif ascending
		return a.KodeAlternatif < b.KodeAlternatif
	})

	for idx := range hasil {
		hasil[idx].Peringkat = idx + 1
	}

	return &model.SAWComputationResult{
		Kriteria:     sortedKrit,
		NilaiEkstrem: ekstremList,
		Hasil:        hasil,
		TotalBobot:   totalBobot,
	}, nil
}

// CalculateInterest computes gross interest, 20% final income tax (if principal > Rp 7.500.000),
// net interest, and final payout using fixed-precision decimal arithmetic.
func CalculateInterest(req model.InterestEstimationRequest) (*model.InterestEstimationResult, error) {
	minPokok := decimal.NewFromInt(100_000)           // Rp 100.000
	maxPokok := decimal.NewFromInt(1_000_000_000_000) // Rp 1 triliun
	if req.Pokok.LessThan(minPokok) {
		return nil, errors.New("nominal pokok penempatan minimal Rp 100.000")
	}
	if req.Pokok.GreaterThan(maxPokok) {
		return nil, errors.New("nominal pokok penempatan maksimal Rp 1 triliun")
	}
	minRate := decimal.NewFromFloat(0.01)
	maxRate := decimal.NewFromInt(25)
	if req.SukuBunga.LessThan(minRate) || req.SukuBunga.GreaterThan(maxRate) {
		return nil, errors.New("suku bunga deposito harus antara 0,01% hingga 25% p.a.")
	}
	if req.TenorBulan <= 0 || req.TenorBulan > 60 {
		return nil, errors.New("tenor deposito harus antara 1 hingga 60 bulan")
	}

	hundred := decimal.NewFromInt(100)
	twelve := decimal.NewFromInt(12)
	tenorDec := decimal.NewFromInt(int64(req.TenorBulan))

	rate := req.SukuBunga.DivRound(hundred, InternalPrecision)
	yearFraction := tenorDec.DivRound(twelve, InternalPrecision)
	bungaKotor := req.Pokok.Mul(rate).Mul(yearFraction).Round(2)

	taxThreshold := decimal.NewFromInt(7500000)
	kenaPajak := req.Pokok.GreaterThan(taxThreshold)

	tarifPajak := decimal.Zero
	pphFinal := decimal.Zero
	if kenaPajak {
		tarifPajak = decimal.NewFromFloat(0.20)
		pphFinal = bungaKotor.Mul(tarifPajak).Round(2)
	}

	bungaBersih := bungaKotor.Sub(pphFinal)
	totalAkhir := req.Pokok.Add(bungaBersih)

	return &model.InterestEstimationResult{
		Pokok:          req.Pokok.Round(2),
		SukuBunga:      req.SukuBunga,
		TenorBulan:     req.TenorBulan,
		BungaKotor:     bungaKotor,
		TarifPajak:     tarifPajak,
		PPhFinal:       pphFinal,
		BungaBersih:    bungaBersih,
		TotalAkhir:     totalAkhir,
		KenaPajak:      kenaPajak,
		DisclaimerText: DisclaimerOJKLPSText,
	}, nil
}
