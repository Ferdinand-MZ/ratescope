package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"spk-deposito/internal/repository"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func parseIDParam(r *http.Request, name string) (int64, error) {
	raw := strings.TrimSpace(r.PathValue(name))
	if raw == "" {
		return 0, errors.New("parameter ID kosong")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("parameter ID tidak valid")
	}
	return id, nil
}

func mapDBError(w http.ResponseWriter, err error, conflictMsg string) {
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "data tidak ditemukan")
		return
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			if conflictMsg == "" {
				conflictMsg = "data dengan kode atau identitas tersebut sudah terdaftar"
			}
			writeError(w, http.StatusConflict, conflictMsg)
			return
		case "23503": // foreign_key_violation
			writeError(w, http.StatusConflict, "data masih direferensikan oleh evaluasi atau catatan lain")
			return
		case "23514": // check_violation
			writeError(w, http.StatusBadRequest, "nilai melanggar batasan aturan data: "+pgErr.Message)
			return
		}
	}
	writeError(w, http.StatusInternalServerError, "kesalahan basis data: "+err.Error())
}
