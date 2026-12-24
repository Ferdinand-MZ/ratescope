package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"spk-deposito/internal/middleware"
	"spk-deposito/internal/model"
	"spk-deposito/internal/repository"
	"spk-deposito/internal/service"
)

type SAWHandler struct {
	pool       *pgxpool.Pool
	alternatif *repository.AlternatifRepository
	kriteria   *repository.KriteriaRepository
	nilai      *repository.NilaiRepository
	evaluasi   *repository.EvaluasiRepository
	simulasi   *repository.SimulasiRepository
	auditRepo  *repository.AuditRepository
	engine     *service.SawEngine
	export     *service.ExportService
	audit      *service.AuditService
}

func NewSAWHandler(
	pool *pgxpool.Pool,
	alternatif *repository.AlternatifRepository,
	kriteria *repository.KriteriaRepository,
	nilai *repository.NilaiRepository,
	evaluasi *repository.EvaluasiRepository,
	simulasi *repository.SimulasiRepository,
	auditRepo *repository.AuditRepository,
	engine *service.SawEngine,
	export *service.ExportService,
	audit *service.AuditService,
) *SAWHandler {
	return &SAWHandler{
		pool:       pool,
		alternatif: alternatif,
		kriteria:   kriteria,
		nilai:      nilai,
		evaluasi:   evaluasi,
		simulasi:   simulasi,
		auditRepo:  auditRepo,
		engine:     engine,
		export:     export,
		audit:      audit,
	}
}

func (h *SAWHandler) computeLive(ctx interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}) (*model.SAWComputationResult, error) {
	alts, err := h.alternatif.List(ctx, "", "", true)
	if err != nil {
		return nil, err
	}
	krits, err := h.kriteria.List(ctx, true)
	if err != nil {
		return nil, err
	}
	vals, err := h.nilai.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	return h.engine.Compute(alts, krits, vals)
}

func (h *SAWHandler) PreviewSAW(w http.ResponseWriter, r *http.Request) {
	res, err := h.computeLive(r.Context())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       res,
		"disclaimer": service.DisclaimerOJKLPSText,
	})
}

type publishSAWRequest struct {
	JudulEvaluasi   string `json:"judul_evaluasi"`
	PeriodeEvaluasi string `json:"periode_evaluasi"`
	Catatan         string `json:"catatan"`
}

func (h *SAWHandler) PublishSAW(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req publishSAWRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload publikasi tidak valid")
		return
	}
	req.JudulEvaluasi = strings.TrimSpace(req.JudulEvaluasi)
	req.PeriodeEvaluasi = strings.TrimSpace(req.PeriodeEvaluasi)
	req.Catatan = strings.TrimSpace(req.Catatan)
	if n := utf8.RuneCountInString(req.JudulEvaluasi); n < 5 || n > 200 {
		writeError(w, http.StatusBadRequest, "judul evaluasi harus 5–200 karakter")
		return
	}
	if n := utf8.RuneCountInString(req.PeriodeEvaluasi); n < 3 || n > 100 {
		writeError(w, http.StatusBadRequest, "periode evaluasi harus 3–100 karakter")
		return
	}
	if utf8.RuneCountInString(req.Catatan) > 1000 {
		writeError(w, http.StatusBadRequest, "catatan evaluasi maksimal 1000 karakter")
		return
	}

	res, err := h.computeLive(r.Context())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	bobotSnap, _ := json.Marshal(res.Kriteria)
	ekstremSnap, _ := json.Marshal(res.NilaiEkstrem)

	eval := &model.EvaluasiSAW{
		KodeEvaluasi:      "SAW-" + time.Now().Format("20060102-150405"),
		JudulEvaluasi:     req.JudulEvaluasi,
		PeriodeEvaluasi:   req.PeriodeEvaluasi,
		DibuatOleh:        sess.UserID,
		BobotSnapshotJSON: bobotSnap,
		NilaiEkstremJSON:  ekstremSnap,
		Catatan:           strings.TrimSpace(req.Catatan),
	}

	details := make([]model.EvaluasiSAWDetail, 0, len(res.Hasil))
	for _, hItem := range res.Hasil {
		rincianJSON, _ := json.Marshal(hItem.Rincian)
		details = append(details, model.EvaluasiSAWDetail{
			AlternatifID:           hItem.AlternatifID,
			KodeAlternatifSnapshot: hItem.KodeAlternatif,
			NamaBankSnapshot:       hItem.NamaBank,
			KategoriBankSnapshot:   hItem.KategoriBank,
			NilaiPreferensi:        hItem.NilaiPreferensi,
			Peringkat:              hItem.Peringkat,
			KategoriRekomendasi:    hItem.KategoriRekomendasi,
			RincianMatriksJSON:     rincianJSON,
		})
	}

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.evaluasi.Publish(r.Context(), tx, eval, details); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "PUBLISH_SAW", "evaluasi_saw", &eval.ID, nil, map[string]any{
			"kode_evaluasi": eval.KodeEvaluasi,
			"judul":         eval.JudulEvaluasi,
			"total_bank":    len(details),
		}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":    "evaluasi SAW resmi berhasil dipublikasikan sebagai snapshot kekal",
		"data":       eval,
		"disclaimer": service.DisclaimerOJKLPSText,
	})
}

func (h *SAWHandler) ListEvaluasi(w http.ResponseWriter, r *http.Request) {
	list, err := h.evaluasi.List(r.Context())
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *SAWHandler) GetLatestEvaluasi(w http.ResponseWriter, r *http.Request) {
	eval, err := h.evaluasi.GetLatest(r.Context())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusOK, map[string]any{
				"data":       nil,
				"disclaimer": service.DisclaimerOJKLPSText,
			})
			return
		}
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       eval,
		"disclaimer": service.DisclaimerOJKLPSText,
	})
}

func (h *SAWHandler) GetEvaluasiByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	eval, err := h.evaluasi.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       eval,
		"disclaimer": service.DisclaimerOJKLPSText,
	})
}

// --- Simulasi Investor ---

type simulasiBobotInput struct {
	KriteriaID int64           `json:"kriteria_id"`
	Bobot      decimal.Decimal `json:"bobot"`
}

type simulasiRequest struct {
	NamaSkenario       string               `json:"nama_skenario"`
	FilterKategoriBank string               `json:"filter_kategori_bank"`
	FilterMaksSetoran  *decimal.Decimal     `json:"filter_maks_setoran"`
	Bobot              []simulasiBobotInput `json:"bobot"`
}

func (h *SAWHandler) runSimulationComputation(r *http.Request, req simulasiRequest) (*model.SAWComputationResult, []model.SimulasiInvestorBobot, error) {
	kategoriFilter := strings.ToLower(strings.TrimSpace(req.FilterKategoriBank))
	switch kategoriFilter {
	case "", "konvensional", "syariah", "digital":
	default:
		return nil, nil, errors.New("filter kategori bank harus kosong, konvensional, syariah, atau digital")
	}

	alts, err := h.alternatif.List(r.Context(), "", kategoriFilter, true)
	if err != nil {
		return nil, nil, err
	}
	krits, err := h.kriteria.List(r.Context(), true)
	if err != nil {
		return nil, nil, err
	}
	vals, err := h.nilai.ListAll(r.Context())
	if err != nil {
		return nil, nil, err
	}

	// Optional filter_maks_setoran against cost criterion representing Setoran Minimum (C2 or kode containing 'C2' / 'setoran')
	if req.FilterMaksSetoran != nil {
		minFilter := decimal.NewFromFloat(0.1)
		maxFilter := decimal.NewFromInt(100_000)
		if req.FilterMaksSetoran.LessThan(minFilter) || req.FilterMaksSetoran.GreaterThan(maxFilter) {
			return nil, nil, errors.New("batas maksimal setoran harus antara 0,1 hingga 100.000 Juta Rupiah")
		}
		var setoranKritID int64
		for _, k := range krits {
			if k.KodeKriteria == "C2" || strings.Contains(strings.ToLower(k.NamaKriteria), "setoran") {
				setoranKritID = k.ID
				break
			}
		}
		if setoranKritID > 0 {
			valLookup := make(map[int64]decimal.Decimal)
			for _, v := range vals {
				if v.KriteriaID == setoranKritID {
					valLookup[v.AlternatifID] = v.Nilai
				}
			}
			filtered := make([]model.AlternatifBank, 0, len(alts))
			for _, a := range alts {
				if minSet, ok := valLookup[a.ID]; ok && minSet.LessThanOrEqual(*req.FilterMaksSetoran) {
					filtered = append(filtered, a)
				}
			}
			alts = filtered
		}
	}

	if len(alts) < 2 {
		return nil, nil, fmt.Errorf("filter kamu menyisakan %d bank aktif. Minimal 2 bank diperlukan agar bisa dibandingkan dengan metode SAW, coba longgarkan filter kategori atau batas setoran", len(alts))
	}

	// Apply custom weights without altering master data
	bobotMap := make(map[int64]decimal.Decimal, len(req.Bobot))
	for _, b := range req.Bobot {
		bobotMap[b.KriteriaID] = b.Bobot.Round(4)
	}

	customKrits := make([]model.Kriteria, len(krits))
	copy(customKrits, krits)
	simBobots := make([]model.SimulasiInvestorBobot, 0, len(customKrits))
	for i := range customKrits {
		w, ok := bobotMap[customKrits[i].ID]
		if !ok {
			return nil, nil, errors.New("semua kriteria aktif wajib disertakan bobotnya dalam simulasi")
		}
		customKrits[i].Bobot = w
		simBobots = append(simBobots, model.SimulasiInvestorBobot{
			KriteriaID:  customKrits[i].ID,
			BobotKustom: customKrits[i].Bobot,
		})
	}

	comp, err := h.engine.Compute(alts, customKrits, vals)
	if err != nil {
		return nil, nil, err
	}

	// Attach rank delta against latest official evaluation
	latest, err := h.evaluasi.GetLatest(r.Context())
	if err == nil && latest != nil {
		officialRank := make(map[int64]int, len(latest.Details))
		for _, d := range latest.Details {
			officialRank[d.AlternatifID] = d.Peringkat
		}
		for i := range comp.Hasil {
			if rOff, ok := officialRank[comp.Hasil[i].AlternatifID]; ok {
				rankOffCopy := rOff
				delta := rOff - comp.Hasil[i].Peringkat // positive = rose in rank
				comp.Hasil[i].PeringkatResmi = &rankOffCopy
				comp.Hasil[i].DeltaPeringkat = &delta
			}
		}
	}

	return comp, simBobots, nil
}

func (h *SAWHandler) HitungSimulasi(w http.ResponseWriter, r *http.Request) {
	var req simulasiRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload simulasi tidak valid")
		return
	}
	comp, _, err := h.runSimulationComputation(r, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       comp,
		"disclaimer": service.DisclaimerOJKLPSText,
	})
}

func (h *SAWHandler) SaveSimulasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req simulasiRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload simulasi tidak valid")
		return
	}
	req.NamaSkenario = strings.TrimSpace(req.NamaSkenario)
	if n := utf8.RuneCountInString(req.NamaSkenario); n < 3 || n > 150 {
		writeError(w, http.StatusBadRequest, "nama skenario simulasi harus 3–150 karakter")
		return
	}

	comp, simBobots, err := h.runSimulationComputation(r, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ringkasan, _ := json.Marshal(comp)
	var bestID *int64
	skorTerbaik := decimal.Zero
	if len(comp.Hasil) > 0 {
		id := comp.Hasil[0].AlternatifID
		bestID = &id
		skorTerbaik = comp.Hasil[0].NilaiPreferensi
	}

	sim := &model.SimulasiInvestor{
		UserID:               sess.UserID,
		NamaSkenario:         req.NamaSkenario,
		FilterKategoriBank:   strings.ToLower(strings.TrimSpace(req.FilterKategoriBank)),
		FilterMaksSetoran:    req.FilterMaksSetoran,
		RekomendasiTerbaikID: bestID,
		SkorTerbaik:          skorTerbaik,
		HasilRingkasanJSON:   ringkasan,
	}

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.simulasi.Create(r.Context(), tx, sim, simBobots); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "CREATE", "simulasi_investor", &sim.ID, nil, map[string]any{
			"nama_skenario": sim.NamaSkenario,
			"skor_terbaik":  sim.SkorTerbaik.StringFixed(4),
		}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"data":        sim,
		"computation": comp,
	})
}

func (h *SAWHandler) ListSimulasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	list, err := h.simulasi.ListByUser(r.Context(), sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *SAWHandler) GetSimulasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sim, err := h.simulasi.GetByID(r.Context(), id, sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": sim})
}

func (h *SAWHandler) DeleteSimulasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.simulasi.Delete(r.Context(), tx, id, sess.UserID); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "DELETE", "simulasi_investor", &id, nil, nil, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "simulasi berhasil dihapus"})
}

// --- Dashboard & Kalkulator ---

func (h *SAWHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())

	alts, err := h.alternatif.List(r.Context(), "", "", true)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	krits, err := h.kriteria.List(r.Context(), true)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	vals, err := h.nilai.ListAll(r.Context())
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	latestEval, err := h.evaluasi.GetLatest(r.Context())
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		mapDBError(w, err, "")
		return
	}
	sims, err := h.simulasi.ListByUser(r.Context(), sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}

	totalBobot := decimal.Zero
	for _, k := range krits {
		totalBobot = totalBobot.Add(k.Bobot)
	}

	var livePreview *model.SAWComputationResult
	var liveSawError string
	if comp, err := h.engine.Compute(alts, krits, vals); err == nil {
		livePreview = comp
	} else {
		liveSawError = err.Error()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"role":              sess.Role,
		"total_alternatif":  len(alts),
		"total_kriteria":    len(krits),
		"total_bobot":       totalBobot.StringFixed(4),
		"jumlah_simulasi":   len(sims),
		"latest_evaluasi":   latestEval,
		"live_saw":          livePreview,
		"live_saw_error":    liveSawError,
		"alternatifs":       alts,
		"kriterias":         krits,
		"nilai":             vals,
		"disclaimer":        service.DisclaimerOJKLPSText,
	})
}

func (h *SAWHandler) CalculateInterest(w http.ResponseWriter, r *http.Request) {
	var req model.InterestEstimationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload kalkulator tidak valid")
		return
	}
	res, err := service.CalculateInterest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": res})
}

// --- Export Reports (PDF / XLSX / CSV) ---

func (h *SAWHandler) ExportEvaluasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.PathValue("format")))

	eval, err := h.evaluasi.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	report, err := service.BuildReportFromEvaluasi(eval)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.sendExportResponse(w, r, sess.UserID, "evaluasi_saw", eval.ID, eval.KodeEvaluasi, format, report)
}

func (h *SAWHandler) ExportSimulasi(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.PathValue("format")))

	sim, err := h.simulasi.GetByID(r.Context(), id, sess.UserID)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	report, err := service.BuildReportFromSimulasi(sim, sess.NamaLengkap)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.sendExportResponse(w, r, sess.UserID, "simulasi_investor", sim.ID, fmt.Sprintf("SIM-%d", sim.ID), format, report)
}

func (h *SAWHandler) sendExportResponse(
	w http.ResponseWriter,
	r *http.Request,
	userID int64,
	table string,
	recID int64,
	filePrefix string,
	format string,
	report *service.ReportData,
) {
	var (
		payload     []byte
		contentType string
		ext         string
		auditAksi   string
		err         error
	)

	switch format {
	case "pdf":
		payload, err = h.export.GeneratePDF(report)
		contentType = "application/pdf"
		ext = "pdf"
		auditAksi = "EXPORT_PDF"
	case "xlsx":
		payload, err = h.export.GenerateExcel(report)
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		ext = "xlsx"
		auditAksi = "EXPORT_XLSX"
	case "csv":
		payload, err = h.export.GenerateCSV(report)
		contentType = "text/csv; charset=utf-8"
		ext = "csv"
		auditAksi = "EXPORT_CSV"
	default:
		writeError(w, http.StatusBadRequest, "format ekspor harus pdf, xlsx, atau csv")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat dokumen ekspor: "+err.Error())
		return
	}

	h.audit.Log(r.Context(), nil, &userID, auditAksi, table, &recID, nil, map[string]string{
		"kode": filePrefix, "format": ext,
	}, r)

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, filePrefix, ext))
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

// --- Audit Logs (Admin) ---

func (h *SAWHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	aksi := strings.TrimSpace(q.Get("aksi"))
	tabel := strings.TrimSpace(q.Get("nama_tabel"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	logs, total, err := h.auditRepo.List(r.Context(), aksi, tabel, limit, offset)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":  logs,
		"total": total,
	})
}
