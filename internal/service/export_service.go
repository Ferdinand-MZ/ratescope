package service

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"spk-deposito/internal/model"
)

type ReportData struct {
	Judul        string
	Kode         string
	Periode      string
	Pembuat      string
	TanggalCetak string
	Catatan      string
	Ekstrem      []model.SAWEkstremSnapshot
	Hasil        []model.SAWAlternativeResult
}

func BuildReportFromEvaluasi(e *model.EvaluasiSAW) (*ReportData, error) {
	var ekstrem []model.SAWEkstremSnapshot
	if len(e.NilaiEkstremJSON) > 0 {
		if err := json.Unmarshal(e.NilaiEkstremJSON, &ekstrem); err != nil {
			return nil, fmt.Errorf("gagal parse nilai_ekstrem_json: %w", err)
		}
	}

	hasil := make([]model.SAWAlternativeResult, 0, len(e.Details))
	for _, d := range e.Details {
		var rincian []model.SAWCriterionResult
		if len(d.RincianMatriksJSON) > 0 {
			if err := json.Unmarshal(d.RincianMatriksJSON, &rincian); err != nil {
				return nil, fmt.Errorf("gagal parse rincian_matriks_json: %w", err)
			}
		}
		hasil = append(hasil, model.SAWAlternativeResult{
			AlternatifID:        d.AlternatifID,
			KodeAlternatif:      d.KodeAlternatifSnapshot,
			NamaBank:            d.NamaBankSnapshot,
			KategoriBank:        d.KategoriBankSnapshot,
			NilaiPreferensi:     d.NilaiPreferensi,
			NilaiPreferensiStr:  RoundHalfUp3(d.NilaiPreferensi).StringFixed(3),
			Peringkat:           d.Peringkat,
			KategoriRekomendasi: d.KategoriRekomendasi,
			Rincian:             rincian,
		})
	}

	return &ReportData{
		Judul:        e.JudulEvaluasi,
		Kode:         e.KodeEvaluasi,
		Periode:      e.PeriodeEvaluasi,
		Pembuat:      e.DibuatOlehNama,
		TanggalCetak: e.CreatedAt.Format("02 Jan 2006 15:04 MST"),
		Catatan:      e.Catatan,
		Ekstrem:      ekstrem,
		Hasil:        hasil,
	}, nil
}

func BuildReportFromSimulasi(s *model.SimulasiInvestor, userNama string) (*ReportData, error) {
	var comp model.SAWComputationResult
	if len(s.HasilRingkasanJSON) > 0 {
		if err := json.Unmarshal(s.HasilRingkasanJSON, &comp); err != nil {
			return nil, fmt.Errorf("gagal parse hasil_ringkasan_json: %w", err)
		}
	}
	return &ReportData{
		Judul:        "Simulasi Investor: " + s.NamaSkenario,
		Kode:         fmt.Sprintf("SIM-%d", s.ID),
		Periode:      "Simulasi Kustom",
		Pembuat:      userNama,
		TanggalCetak: s.CreatedAt.Format("02 Jan 2006 15:04 MST"),
		Catatan:      fmt.Sprintf("Filter kategori: %s", fallbackStr(s.FilterKategoriBank, "Semua Kategori")),
		Ekstrem:      comp.NilaiEkstrem,
		Hasil:        comp.Hasil,
	}, nil
}

func fallbackStr(v, fb string) string {
	if v == "" {
		return fb
	}
	return v
}

type ExportService struct{}

func NewExportService() *ExportService {
	return &ExportService{}
}

func (s *ExportService) GeneratePDF(data *ReportData) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 26)

	pdf.SetFooterFunc(func() {
		pdf.SetY(-22)
		pdf.SetDrawColor(203, 213, 225)
		pdf.Line(14, pdf.GetY(), 196, pdf.GetY())
		pdf.Ln(1.5)
		pdf.SetFont("Arial", "I", 7)
		pdf.SetTextColor(71, 85, 105)
		pdf.MultiCell(0, 3.2, DisclaimerOJKLPSText, "", "L", false)
		pdf.SetFont("Arial", "", 7)
		pdf.CellFormat(0, 4, fmt.Sprintf("Halaman %d/{nb} | Dicetak: %s", pdf.PageNo(), time.Now().Format("02/01/2006 15:04")), "", 0, "R", false, 0, "")
	})
	pdf.AliasNbPages("")
	pdf.AddPage()

	// Corporate Navy Banner
	pdf.SetFillColor(15, 41, 66) // #0F2942
	pdf.Rect(14, 14, 182, 22, "F")
	pdf.SetXY(18, 17)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 12.5)
	pdf.Cell(0, 6, "RATESCOPE: LAPORAN EVALUASI DEPOSITO BANK (METODE SAW)")
	pdf.Ln(6.5)
	pdf.SetX(18)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("%s  |  Kode: %s  |  Periode: %s", data.Judul, data.Kode, data.Periode))
	pdf.Ln(12)

	// Metadata info
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(90, 5, fmt.Sprintf("Disusun oleh: %s", fallbackStr(data.Pembuat, "-")), "", 0, "L", false, 0, "")
	pdf.CellFormat(92, 5, fmt.Sprintf("Tanggal Evaluasi: %s", data.TanggalCetak), "", 1, "R", false, 0, "")
	if data.Catatan != "" {
		pdf.SetFont("Arial", "I", 8.5)
		pdf.SetTextColor(71, 85, 105)
		pdf.MultiCell(0, 4.5, "Catatan: "+data.Catatan, "", "L", false)
	}
	pdf.Ln(3)

	// Section 1: Ranking Table
	pdf.SetTextColor(15, 41, 66)
	pdf.SetFont("Arial", "B", 10.5)
	pdf.Cell(0, 6, "1. Peringkat & Nilai Preferensi Akhir (Pembulatan Half-Up 3 Desimal)")
	pdf.Ln(7)

	pdf.SetFillColor(15, 41, 66)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 8.5)
	widths := []float64{15, 18, 56, 26, 25, 42}
	headers := []string{"Rank", "Kode", "Nama Bank", "Kategori", "Skor (V)", "Rekomendasi"}
	for i, h := range headers {
		align := "L"
		if i == 0 || i == 1 || i == 4 {
			align = "C"
		}
		pdf.CellFormat(widths[i], 7, h, "1", 0, align, true, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 8.5)
	pdf.SetTextColor(15, 23, 42)
	for idx, row := range data.Hasil {
		if idx%2 == 1 {
			pdf.SetFillColor(248, 250, 252)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		pdf.CellFormat(widths[0], 6.5, fmt.Sprintf("#%d", row.Peringkat), "1", 0, "C", true, 0, "")
		pdf.CellFormat(widths[1], 6.5, row.KodeAlternatif, "1", 0, "C", true, 0, "")
		pdf.CellFormat(widths[2], 6.5, truncateStr(row.NamaBank, 30), "1", 0, "L", true, 0, "")
		pdf.CellFormat(widths[3], 6.5, row.KategoriBank, "1", 0, "L", true, 0, "")
		pdf.CellFormat(widths[4], 6.5, row.NilaiPreferensiStr, "1", 0, "C", true, 0, "")
		pdf.CellFormat(widths[5], 6.5, row.KategoriRekomendasi, "1", 0, "L", true, 0, "")
		pdf.Ln(-1)
	}
	pdf.Ln(5)

	// Section 2: Criteria Weights & Extreme Values
	if len(data.Ekstrem) > 0 {
		pdf.SetTextColor(15, 41, 66)
		pdf.SetFont("Arial", "B", 10.5)
		pdf.Cell(0, 6, "2. Bobot Kriteria (W) & Nilai Ekstrem (Max / Min)")
		pdf.Ln(7)

		pdf.SetFillColor(15, 118, 110) // #0F766E
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Arial", "B", 8.5)
		w2 := []float64{18, 52, 22, 30, 25, 35}
		h2 := []string{"Kode", "Kriteria", "Sifat", "Satuan", "Bobot (W)", "Ekstrem"}
		for i, h := range h2 {
			pdf.CellFormat(w2[i], 6.5, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)

		pdf.SetFont("Arial", "", 8.5)
		pdf.SetTextColor(15, 23, 42)
		for _, k := range data.Ekstrem {
			pdf.SetFillColor(255, 255, 255)
			pdf.CellFormat(w2[0], 6, k.KodeKriteria, "1", 0, "C", false, 0, "")
			pdf.CellFormat(w2[1], 6, truncateStr(k.NamaKriteria, 28), "1", 0, "L", false, 0, "")
			pdf.CellFormat(w2[2], 6, k.Sifat, "1", 0, "C", false, 0, "")
			pdf.CellFormat(w2[3], 6, k.Satuan, "1", 0, "L", false, 0, "")
			pdf.CellFormat(w2[4], 6, k.Bobot.StringFixed(4), "1", 0, "R", false, 0, "")
			pdf.CellFormat(w2[5], 6, fmt.Sprintf("%s: %s", k.TipeEkstrem, k.NilaiEkstrem.StringFixed(2)), "1", 0, "R", false, 0, "")
			pdf.Ln(-1)
		}
		pdf.Ln(5)
	}

	// Section 3: Normalized Matrix R
	if len(data.Hasil) > 0 && len(data.Hasil[0].Rincian) > 0 {
		pdf.SetTextColor(15, 41, 66)
		pdf.SetFont("Arial", "B", 10.5)
		pdf.Cell(0, 6, "3. Matriks Normalisasi (Rij) & Skor Preferensi (Vi)")
		pdf.Ln(7)

		kritCount := len(data.Hasil[0].Rincian)
		colBankW := 52.0
		colViW := 24.0
		remW := 182.0 - colBankW - colViW
		colCritW := remW / float64(kritCount)
		if colCritW > 30 {
			colCritW = 30
		}

		pdf.SetFillColor(15, 41, 66)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Arial", "B", 8)
		pdf.CellFormat(colBankW, 6.5, "Alternatif Bank", "1", 0, "L", true, 0, "")
		for _, r := range data.Hasil[0].Rincian {
			pdf.CellFormat(colCritW, 6.5, r.KodeKriteria+" (R)", "1", 0, "C", true, 0, "")
		}
		pdf.CellFormat(colViW, 6.5, "Vi", "1", 0, "C", true, 0, "")
		pdf.Ln(-1)

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(15, 23, 42)
		for _, row := range data.Hasil {
			pdf.CellFormat(colBankW, 6, truncateStr(row.KodeAlternatif+" - "+row.NamaBank, 28), "1", 0, "L", false, 0, "")
			for _, r := range row.Rincian {
				val := r.RijDisplay
				if val == "" {
					val = RoundHalfUp3(r.Rij).StringFixed(3)
				}
				pdf.CellFormat(colCritW, 6, val, "1", 0, "R", false, 0, "")
			}
			pdf.CellFormat(colViW, 6, row.NilaiPreferensiStr, "1", 0, "R", false, 0, "")
			pdf.Ln(-1)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func truncateStr(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-3]) + "..."
}

// GenerateExcel produces a 4-sheet .xlsx workbook using excelize/v2.
func (s *ExportService) GenerateExcel(data *ReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	// Sheet 1: Ringkasan & Peringkat
	const s1 = "Ringkasan & Peringkat"
	f.SetSheetName("Sheet1", s1)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#0F2942"}, Pattern: 1},
	})
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 13, Color: "#0F2942"},
	})

	_ = f.SetCellValue(s1, "A1", "RateScope: "+data.Judul)
	_ = f.SetCellStyle(s1, "A1", "A1", titleStyle)
	_ = f.SetCellValue(s1, "A2", fmt.Sprintf("Kode: %s | Periode: %s | Disusun oleh: %s | Tanggal: %s",
		data.Kode, data.Periode, fallbackStr(data.Pembuat, "-"), data.TanggalCetak))

	s1Headers := []string{"Peringkat", "Kode Alternatif", "Nama Bank", "Kategori Bank", "Nilai Preferensi (3 Desimal)", "Nilai Preferensi (4 Desimal)", "Kategori Rekomendasi"}
	for idx, h := range s1Headers {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 4)
		_ = f.SetCellValue(s1, cell, h)
	}
	_ = f.SetCellStyle(s1, "A4", "G4", headerStyle)

	for rIdx, row := range data.Hasil {
		r := rIdx + 5
		_ = f.SetCellValue(s1, fmt.Sprintf("A%d", r), row.Peringkat)
		_ = f.SetCellValue(s1, fmt.Sprintf("B%d", r), row.KodeAlternatif)
		_ = f.SetCellValue(s1, fmt.Sprintf("C%d", r), row.NamaBank)
		_ = f.SetCellValue(s1, fmt.Sprintf("D%d", r), row.KategoriBank)
		_ = f.SetCellValue(s1, fmt.Sprintf("E%d", r), row.NilaiPreferensiStr)
		_ = f.SetCellValue(s1, fmt.Sprintf("F%d", r), row.NilaiPreferensi.StringFixed(4))
		_ = f.SetCellValue(s1, fmt.Sprintf("G%d", r), row.KategoriRekomendasi)
	}
	footerRow := len(data.Hasil) + 7
	_ = f.SetCellValue(s1, fmt.Sprintf("A%d", footerRow), DisclaimerOJKLPSText)

	// Sheet 2: Matriks Keputusan (X)
	const s2 = "Matriks Keputusan (X)"
	_, _ = f.NewSheet(s2)
	_ = f.SetCellValue(s2, "A1", "Kode Alternatif")
	_ = f.SetCellValue(s2, "B1", "Nama Bank")
	if len(data.Hasil) > 0 {
		for cIdx, kr := range data.Hasil[0].Rincian {
			cell, _ := excelize.CoordinatesToCellName(cIdx+3, 1)
			_ = f.SetCellValue(s2, cell, fmt.Sprintf("%s - %s (%s)", kr.KodeKriteria, kr.NamaKriteria, kr.Satuan))
		}
		lastCol, _ := excelize.CoordinatesToCellName(len(data.Hasil[0].Rincian)+2, 1)
		_ = f.SetCellStyle(s2, "A1", lastCol, headerStyle)
	}
	for rIdx, row := range data.Hasil {
		r := rIdx + 2
		_ = f.SetCellValue(s2, fmt.Sprintf("A%d", r), row.KodeAlternatif)
		_ = f.SetCellValue(s2, fmt.Sprintf("B%d", r), row.NamaBank)
		for cIdx, kr := range row.Rincian {
			cell, _ := excelize.CoordinatesToCellName(cIdx+3, r)
			_ = f.SetCellValue(s2, cell, kr.NilaiAktual.StringFixed(4))
		}
	}

	// Sheet 3: Matriks Normalisasi (R)
	const s3 = "Matriks Normalisasi (R)"
	_, _ = f.NewSheet(s3)
	_ = f.SetCellValue(s3, "A1", "Kode Alternatif")
	_ = f.SetCellValue(s3, "B1", "Nama Bank")
	if len(data.Hasil) > 0 {
		for cIdx, kr := range data.Hasil[0].Rincian {
			cell, _ := excelize.CoordinatesToCellName(cIdx+3, 1)
			_ = f.SetCellValue(s3, cell, fmt.Sprintf("%s (Rij)", kr.KodeKriteria))
		}
		viCell, _ := excelize.CoordinatesToCellName(len(data.Hasil[0].Rincian)+3, 1)
		_ = f.SetCellValue(s3, viCell, "Skor Preferensi (Vi)")
		_ = f.SetCellStyle(s3, "A1", viCell, headerStyle)
	}
	for rIdx, row := range data.Hasil {
		r := rIdx + 2
		_ = f.SetCellValue(s3, fmt.Sprintf("A%d", r), row.KodeAlternatif)
		_ = f.SetCellValue(s3, fmt.Sprintf("B%d", r), row.NamaBank)
		for cIdx, kr := range row.Rincian {
			cell, _ := excelize.CoordinatesToCellName(cIdx+3, r)
			_ = f.SetCellValue(s3, cell, RoundHalfUp3(kr.Rij).StringFixed(3))
		}
		viCell, _ := excelize.CoordinatesToCellName(len(row.Rincian)+3, r)
		_ = f.SetCellValue(s3, viCell, row.NilaiPreferensiStr)
	}

	// Sheet 4: Bobot & Nilai Ekstrem
	const s4 = "Bobot & Nilai Ekstrem"
	_, _ = f.NewSheet(s4)
	s4Headers := []string{"Kode Kriteria", "Nama Kriteria", "Sifat", "Satuan", "Bobot (W)", "Tipe Ekstrem", "Nilai Ekstrem"}
	for idx, h := range s4Headers {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 1)
		_ = f.SetCellValue(s4, cell, h)
	}
	_ = f.SetCellStyle(s4, "A1", "G1", headerStyle)
	totalW := decimal.Zero
	for rIdx, ek := range data.Ekstrem {
		r := rIdx + 2
		totalW = totalW.Add(ek.Bobot)
		_ = f.SetCellValue(s4, fmt.Sprintf("A%d", r), ek.KodeKriteria)
		_ = f.SetCellValue(s4, fmt.Sprintf("B%d", r), ek.NamaKriteria)
		_ = f.SetCellValue(s4, fmt.Sprintf("C%d", r), ek.Sifat)
		_ = f.SetCellValue(s4, fmt.Sprintf("D%d", r), ek.Satuan)
		_ = f.SetCellValue(s4, fmt.Sprintf("E%d", r), ek.Bobot.StringFixed(4))
		_ = f.SetCellValue(s4, fmt.Sprintf("F%d", r), ek.TipeEkstrem)
		_ = f.SetCellValue(s4, fmt.Sprintf("G%d", r), ek.NilaiEkstrem.StringFixed(4))
	}
	totRow := len(data.Ekstrem) + 2
	_ = f.SetCellValue(s4, fmt.Sprintf("D%d", totRow), "Total Bobot")
	_ = f.SetCellValue(s4, fmt.Sprintf("E%d", totRow), totalW.StringFixed(4))

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateCSV outputs RFC 4180 CSV with UTF-8 BOM.
func (s *ExportService) GenerateCSV(data *ReportData) ([]byte, error) {
	var buf bytes.Buffer
	// UTF-8 BOM
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	w.UseCRLF = true // RFC 4180

	header := []string{"Aplikasi", "Peringkat", "Kode Alternatif", "Nama Bank", "Kategori Bank", "Nilai Preferensi (3 Desimal)", "Kategori Rekomendasi"}
	if len(data.Hasil) > 0 {
		for _, r := range data.Hasil[0].Rincian {
			header = append(header, fmt.Sprintf("%s_Aktual", r.KodeKriteria), fmt.Sprintf("%s_Rij", r.KodeKriteria))
		}
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}

	for _, row := range data.Hasil {
		rec := []string{
			"RateScope",
			fmt.Sprintf("%d", row.Peringkat),
			row.KodeAlternatif,
			row.NamaBank,
			row.KategoriBank,
			row.NilaiPreferensiStr,
			row.KategoriRekomendasi,
		}
		for _, r := range row.Rincian {
			rec = append(rec, r.NilaiAktual.StringFixed(4), RoundHalfUp3(r.Rij).StringFixed(3))
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
