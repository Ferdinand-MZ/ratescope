package handler

import (
	"net/http"
	"regexp"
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

var kodePattern = regexp.MustCompile(`^[A-Z0-9_-]{2,20}$`)

type MasterHandler struct {
	pool       *pgxpool.Pool
	alternatif *repository.AlternatifRepository
	kriteria   *repository.KriteriaRepository
	nilai      *repository.NilaiRepository
	audit      *service.AuditService
}

func NewMasterHandler(
	pool *pgxpool.Pool,
	alternatif *repository.AlternatifRepository,
	kriteria *repository.KriteriaRepository,
	nilai *repository.NilaiRepository,
	audit *service.AuditService,
) *MasterHandler {
	return &MasterHandler{
		pool:       pool,
		alternatif: alternatif,
		kriteria:   kriteria,
		nilai:      nilai,
		audit:      audit,
	}
}

// --- Alternatif Bank ---

func (h *MasterHandler) ListAlternatif(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	kategori := strings.TrimSpace(q.Get("kategori"))
	activeOnly := strings.EqualFold(q.Get("active_only"), "true")

	list, err := h.alternatif.List(r.Context(), search, kategori, activeOnly)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

type alternatifRequest struct {
	KodeAlternatif string `json:"kode_alternatif"`
	NamaBank       string `json:"nama_bank"`
	NamaProduk     string `json:"nama_produk"`
	KategoriBank   string `json:"kategori_bank"`
	DijaminLPS     bool   `json:"dijamin_lps"`
	Keterangan     string `json:"keterangan"`
	IsActive       bool   `json:"is_active"`
}

func validateAlternatifReq(req *alternatifRequest) string {
	req.KodeAlternatif = strings.ToUpper(strings.TrimSpace(req.KodeAlternatif))
	req.NamaBank = strings.TrimSpace(req.NamaBank)
	req.NamaProduk = strings.TrimSpace(req.NamaProduk)
	req.KategoriBank = strings.ToLower(strings.TrimSpace(req.KategoriBank))
	req.Keterangan = strings.TrimSpace(req.Keterangan)
	if !kodePattern.MatchString(req.KodeAlternatif) {
		return "kode alternatif harus 2–20 karakter (huruf, angka, '-' atau '_')"
	}
	if n := utf8.RuneCountInString(req.NamaBank); n < 3 || n > 150 {
		return "nama bank harus 3–150 karakter"
	}
	if n := utf8.RuneCountInString(req.NamaProduk); n < 3 || n > 150 {
		return "nama produk harus 3–150 karakter"
	}
	if utf8.RuneCountInString(req.Keterangan) > 500 {
		return "keterangan maksimal 500 karakter"
	}
	switch req.KategoriBank {
	case "konvensional", "syariah", "digital":
	default:
		return "kategori bank harus konvensional, syariah, atau digital"
	}
	return ""
}

func (h *MasterHandler) CreateAlternatif(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req alternatifRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload alternatif tidak valid")
		return
	}
	if msg := validateAlternatifReq(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	alt := &model.AlternatifBank{
		KodeAlternatif: req.KodeAlternatif,
		NamaBank:       req.NamaBank,
		NamaProduk:     req.NamaProduk,
		KategoriBank:   req.KategoriBank,
		DijaminLPS:     req.DijaminLPS,
		Keterangan:     strings.TrimSpace(req.Keterangan),
		IsActive:       req.IsActive,
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.alternatif.Create(r.Context(), tx, alt); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "CREATE", "alternatif_bank", &alt.ID, nil, alt, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "kode alternatif sudah digunakan")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": alt})
}

func (h *MasterHandler) UpdateAlternatif(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req alternatifRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload tidak valid")
		return
	}
	if msg := validateAlternatifReq(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	existing, err := h.alternatif.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	oldSnap := *existing

	existing.KodeAlternatif = req.KodeAlternatif
	existing.NamaBank = req.NamaBank
	existing.NamaProduk = req.NamaProduk
	existing.KategoriBank = req.KategoriBank
	existing.DijaminLPS = req.DijaminLPS
	existing.Keterangan = strings.TrimSpace(req.Keterangan)
	existing.IsActive = req.IsActive

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.alternatif.Update(r.Context(), tx, existing); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE", "alternatif_bank", &existing.ID, oldSnap, existing, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "kode alternatif sudah digunakan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": existing})
}

func (h *MasterHandler) DeleteAlternatif(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	existing, err := h.alternatif.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.alternatif.SoftDelete(r.Context(), tx, id); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "SOFT_DELETE", "alternatif_bank", &id, existing, map[string]any{"deleted": true}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "alternatif bank berhasil diarsipkan (soft delete)"})
}

// --- Kriteria & Bobot ---

func (h *MasterHandler) ListKriteria(w http.ResponseWriter, r *http.Request) {
	activeOnly := strings.EqualFold(r.URL.Query().Get("active_only"), "true")
	list, err := h.kriteria.List(r.Context(), activeOnly)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	totalBobot := decimal.Zero
	for _, k := range list {
		if k.IsActive {
			totalBobot = totalBobot.Add(k.Bobot)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":        list,
		"total_bobot": totalBobot.StringFixed(4),
	})
}

type kriteriaRequest struct {
	KodeKriteria string          `json:"kode_kriteria"`
	NamaKriteria string          `json:"nama_kriteria"`
	Sifat        string          `json:"sifat"`
	Bobot        decimal.Decimal `json:"bobot"`
	Satuan       string          `json:"satuan"`
	Deskripsi    string          `json:"deskripsi"`
	Urutan       int             `json:"urutan"`
	IsActive     bool            `json:"is_active"`
}

func validateKriteriaReq(req *kriteriaRequest) string {
	req.KodeKriteria = strings.ToUpper(strings.TrimSpace(req.KodeKriteria))
	req.NamaKriteria = strings.TrimSpace(req.NamaKriteria)
	req.Sifat = strings.ToLower(strings.TrimSpace(req.Sifat))
	req.Satuan = strings.TrimSpace(req.Satuan)
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)
	if !kodePattern.MatchString(req.KodeKriteria) {
		return "kode kriteria harus 2–20 karakter (huruf, angka, '-' atau '_')"
	}
	if n := utf8.RuneCountInString(req.NamaKriteria); n < 3 || n > 150 {
		return "nama kriteria harus 3–150 karakter"
	}
	if n := utf8.RuneCountInString(req.Satuan); n < 1 || n > 50 {
		return "satuan kriteria harus 1–50 karakter"
	}
	if utf8.RuneCountInString(req.Deskripsi) > 500 {
		return "deskripsi kriteria maksimal 500 karakter"
	}
	if req.Urutan < 1 || req.Urutan > 100 {
		return "urutan kriteria harus antara 1 hingga 100"
	}
	if req.Sifat != "benefit" && req.Sifat != "cost" {
		return "sifat kriteria harus benefit atau cost"
	}
	if req.Bobot.LessThan(decimal.NewFromFloat(0.0001)) || req.Bobot.GreaterThan(decimal.NewFromInt(1)) {
		return "bobot kriteria harus antara 0.0001 hingga 1.0000"
	}
	return ""
}

func (h *MasterHandler) CreateKriteria(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req kriteriaRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload kriteria tidak valid")
		return
	}
	if msg := validateKriteriaReq(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	k := &model.Kriteria{
		KodeKriteria: req.KodeKriteria,
		NamaKriteria: req.NamaKriteria,
		Sifat:        req.Sifat,
		Bobot:        req.Bobot.Round(4),
		Satuan:       req.Satuan,
		Deskripsi:    strings.TrimSpace(req.Deskripsi),
		Urutan:       req.Urutan,
		IsActive:     req.IsActive,
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.kriteria.Create(r.Context(), tx, k); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "CREATE", "kriteria", &k.ID, nil, k, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "kode kriteria sudah digunakan")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": k})
}

func (h *MasterHandler) UpdateKriteria(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req kriteriaRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload tidak valid")
		return
	}
	if msg := validateKriteriaReq(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	existing, err := h.kriteria.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	oldSnap := *existing

	existing.KodeKriteria = req.KodeKriteria
	existing.NamaKriteria = req.NamaKriteria
	existing.Sifat = req.Sifat
	existing.Bobot = req.Bobot.Round(4)
	existing.Satuan = req.Satuan
	existing.Deskripsi = strings.TrimSpace(req.Deskripsi)
	existing.Urutan = req.Urutan
	existing.IsActive = req.IsActive

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.kriteria.Update(r.Context(), tx, existing); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE", "kriteria", &existing.ID, oldSnap, existing, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "kode kriteria sudah digunakan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": existing})
}

type batchWeightItem struct {
	KriteriaID int64           `json:"kriteria_id"`
	Bobot      decimal.Decimal `json:"bobot"`
}

type batchWeightRequest struct {
	Weights []batchWeightItem `json:"weights"`
}

func (h *MasterHandler) BatchUpdateWeights(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req batchWeightRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload bobot tidak valid")
		return
	}

	activeKrits, err := h.kriteria.List(r.Context(), true)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	if len(activeKrits) < 2 {
		writeError(w, http.StatusBadRequest, service.ErrMinKriteria.Error())
		return
	}

	weightMap := make(map[int64]decimal.Decimal, len(req.Weights))
	for _, wItem := range req.Weights {
		weightMap[wItem.KriteriaID] = wItem.Bobot.Round(4)
	}

	oldWeights := make([]map[string]any, 0, len(activeKrits))
	updatedKrits := make([]model.Kriteria, len(activeKrits))
	copy(updatedKrits, activeKrits)
	for i := range updatedKrits {
		oldWeights = append(oldWeights, map[string]any{
			"kriteria_id": updatedKrits[i].ID,
			"kode":        updatedKrits[i].KodeKriteria,
			"bobot":       updatedKrits[i].Bobot.StringFixed(4),
		})
		newW, ok := weightMap[updatedKrits[i].ID]
		if !ok {
			writeError(w, http.StatusBadRequest, "semua kriteria aktif harus disertakan dalam pembaruan bobot")
			return
		}
		updatedKrits[i].Bobot = newW
	}

	if _, err := service.ValidateBobot(updatedKrits); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.kriteria.BatchUpdateWeights(r.Context(), tx, weightMap); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE_WEIGHTS", "kriteria", nil, oldWeights, req.Weights, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":     "bobot seluruh kriteria aktif berhasil diperbarui (total = 1.0000)",
		"total_bobot": "1.0000",
	})
}

func (h *MasterHandler) DeleteKriteria(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	existing, err := h.kriteria.GetByID(r.Context(), id)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.kriteria.SoftDelete(r.Context(), tx, id); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "SOFT_DELETE", "kriteria", &id, existing, map[string]any{"deleted": true}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "kriteria berhasil diarsipkan (soft delete)"})
}

// --- Matriks Keputusan X ---

func (h *MasterHandler) GetMatriks(w http.ResponseWriter, r *http.Request) {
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

	filled := make(map[int64]map[int64]bool)
	for _, v := range vals {
		if filled[v.AlternatifID] == nil {
			filled[v.AlternatifID] = make(map[int64]bool)
		}
		filled[v.AlternatifID][v.KriteriaID] = true
	}

	expectedCells := len(alts) * len(krits)
	missing := make([]string, 0)
	for _, a := range alts {
		for _, k := range krits {
			if !filled[a.ID][k.ID] {
				missing = append(missing, a.KodeAlternatif+"-"+k.KodeKriteria)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"alternatifs":    alts,
		"kriterias":      krits,
		"nilai":          vals,
		"expected_cells": expectedCells,
		"filled_cells":   expectedCells - len(missing),
		"is_complete":    len(missing) == 0 && len(alts) >= 2 && len(krits) >= 2,
		"missing_cells":  missing,
	})
}

type matriksCellReq struct {
	AlternatifID   int64           `json:"alternatif_id"`
	KriteriaID     int64           `json:"kriteria_id"`
	Nilai          decimal.Decimal `json:"nilai"`
	SumberData     string          `json:"sumber_data"`
	TanggalBerlaku string          `json:"tanggal_berlaku"`
}

type upsertMatriksRequest struct {
	Entries []matriksCellReq `json:"entries"`
}

func (h *MasterHandler) UpsertMatriks(w http.ResponseWriter, r *http.Request) {
	sess, _ := middleware.SessionFromContext(r.Context())
	var req upsertMatriksRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format payload matriks tidak valid")
		return
	}
	if len(req.Entries) == 0 {
		writeError(w, http.StatusBadRequest, "daftar entri matriks tidak boleh kosong")
		return
	}

	krits, err := h.kriteria.List(r.Context(), true)
	if err != nil {
		mapDBError(w, err, "")
		return
	}
	kritMap := make(map[int64]model.Kriteria, len(krits))
	for _, k := range krits {
		kritMap[k.ID] = k
	}

	minDate := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	maxDate := time.Now().AddDate(1, 0, 0)

	entries := make([]model.NilaiAlternatif, 0, len(req.Entries))
	for _, e := range req.Entries {
		if e.AlternatifID <= 0 || e.KriteriaID <= 0 {
			writeError(w, http.StatusBadRequest, "identitas alternatif dan kriteria tidak valid")
			return
		}
		k, ok := kritMap[e.KriteriaID]
		if !ok {
			writeError(w, http.StatusBadRequest, "kriteria pada matriks tidak ditemukan atau tidak aktif")
			return
		}
		if e.Nilai.IsNegative() {
			writeError(w, http.StatusBadRequest, "nilai matriks tidak boleh negatif")
			return
		}
		if k.Sifat == "cost" && e.Nilai.LessThan(decimal.NewFromFloat(0.0001)) {
			writeError(w, http.StatusBadRequest, "nilai kriteria cost ("+k.KodeKriteria+") minimal 0.0001")
			return
		}

		satuanLower := strings.ToLower(k.Satuan)
		switch {
		case strings.Contains(satuanLower, "%"):
			if e.Nilai.LessThan(decimal.NewFromFloat(0.01)) || e.Nilai.GreaterThan(decimal.NewFromInt(25)) {
				writeError(w, http.StatusBadRequest, "nilai "+k.KodeKriteria+" ("+k.NamaKriteria+") harus antara 0.01 hingga 25 "+k.Satuan)
				return
			}
		case strings.Contains(satuanLower, "bulan"):
			if e.Nilai.LessThan(decimal.NewFromInt(1)) || e.Nilai.GreaterThan(decimal.NewFromInt(60)) {
				writeError(w, http.StatusBadRequest, "nilai "+k.KodeKriteria+" ("+k.NamaKriteria+") harus antara 1 hingga 60 "+k.Satuan)
				return
			}
		case strings.Contains(satuanLower, "juta"):
			if e.Nilai.LessThan(decimal.NewFromFloat(0.1)) || e.Nilai.GreaterThan(decimal.NewFromInt(100_000)) {
				writeError(w, http.StatusBadRequest, "nilai "+k.KodeKriteria+" ("+k.NamaKriteria+") harus antara 0.1 hingga 100000 "+k.Satuan)
				return
			}
		default:
			if e.Nilai.GreaterThan(decimal.NewFromInt(1_000_000)) {
				writeError(w, http.StatusBadRequest, "nilai "+k.KodeKriteria+" maksimal 1000000")
				return
			}
		}

		sumber := strings.TrimSpace(e.SumberData)
		if n := utf8.RuneCountInString(sumber); n < 3 || n > 255 {
			writeError(w, http.StatusBadRequest, "sumber data wajib diisi (3–255 karakter)")
			return
		}

		tgl := time.Now()
		if rawTgl := strings.TrimSpace(e.TanggalBerlaku); rawTgl != "" {
			parsed, err := time.Parse("2006-01-02", rawTgl)
			if err != nil {
				writeError(w, http.StatusBadRequest, "format tanggal berlaku harus YYYY-MM-DD")
				return
			}
			if parsed.Before(minDate) || parsed.After(maxDate) {
				writeError(w, http.StatusBadRequest, "tanggal berlaku harus berada antara tahun 2000 hingga 1 tahun ke depan")
				return
			}
			tgl = parsed
		}
		uid := sess.UserID
		entries = append(entries, model.NilaiAlternatif{
			AlternatifID:   e.AlternatifID,
			KriteriaID:     e.KriteriaID,
			Nilai:          e.Nilai.Round(4),
			SumberData:     sumber,
			TanggalBerlaku: tgl,
			UpdatedBy:      &uid,
		})
	}

	if err := repository.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		if err := h.nilai.UpsertMatrix(r.Context(), tx, entries); err != nil {
			return err
		}
		h.audit.Log(r.Context(), tx, &sess.UserID, "UPDATE", "nilai_alternatif", nil, nil, map[string]any{
			"updated_cells": len(entries),
		}, r)
		return nil
	}); err != nil {
		mapDBError(w, err, "")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "matriks keputusan X berhasil disimpan",
		"count":   len(entries),
	})
}
