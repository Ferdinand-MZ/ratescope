package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

type EvaluasiRepository struct {
	pool *pgxpool.Pool
}

func NewEvaluasiRepository(pool *pgxpool.Pool) *EvaluasiRepository {
	return &EvaluasiRepository{pool: pool}
}

func (r *EvaluasiRepository) Publish(ctx context.Context, tx pgx.Tx, eval *model.EvaluasiSAW, details []model.EvaluasiSAWDetail) error {
	if _, err := tx.Exec(ctx, `UPDATE evaluasi_saw SET is_latest = FALSE WHERE is_latest = TRUE`); err != nil {
		return err
	}

	const qEval = `
		INSERT INTO evaluasi_saw (kode_evaluasi, judul_evaluasi, periode_evaluasi, dibuat_oleh, bobot_snapshot_json, nilai_ekstrem_json, is_latest, catatan)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7)
		RETURNING id, is_latest, created_at
	`
	if err := tx.QueryRow(ctx, qEval,
		eval.KodeEvaluasi, eval.JudulEvaluasi, eval.PeriodeEvaluasi, eval.DibuatOleh,
		eval.BobotSnapshotJSON, eval.NilaiEkstremJSON, eval.Catatan,
	).Scan(&eval.ID, &eval.IsLatest, &eval.CreatedAt); err != nil {
		return err
	}

	const qDetail = `
		INSERT INTO evaluasi_saw_detail (
			evaluasi_id, alternatif_id, kode_alternatif_snapshot, nama_bank_snapshot,
			kategori_bank_snapshot, nilai_preferensi, peringkat, kategori_rekomendasi, rincian_matriks_json
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`
	for i := range details {
		d := &details[i]
		d.EvaluasiID = eval.ID
		if err := tx.QueryRow(ctx, qDetail,
			d.EvaluasiID, d.AlternatifID, d.KodeAlternatifSnapshot, d.NamaBankSnapshot,
			d.KategoriBankSnapshot, d.NilaiPreferensi.StringFixed(4), d.Peringkat,
			d.KategoriRekomendasi, d.RincianMatriksJSON,
		).Scan(&d.ID, &d.CreatedAt); err != nil {
			return err
		}
	}
	eval.Details = details
	return nil
}

func (r *EvaluasiRepository) List(ctx context.Context) ([]model.EvaluasiSAW, error) {
	const q = `
		SELECT e.id, e.kode_evaluasi, e.judul_evaluasi, e.periode_evaluasi, e.dibuat_oleh,
		       COALESCE(u.nama_lengkap, '') AS dibuat_oleh_nama,
		       e.bobot_snapshot_json, e.nilai_ekstrem_json, e.is_latest, e.catatan, e.created_at
		FROM evaluasi_saw e
		LEFT JOIN users u ON u.id = e.dibuat_oleh
		ORDER BY e.created_at DESC, e.id DESC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.EvaluasiSAW, 0)
	for rows.Next() {
		var e model.EvaluasiSAW
		if err := rows.Scan(
			&e.ID, &e.KodeEvaluasi, &e.JudulEvaluasi, &e.PeriodeEvaluasi, &e.DibuatOleh,
			&e.DibuatOlehNama, &e.BobotSnapshotJSON, &e.NilaiEkstremJSON, &e.IsLatest,
			&e.Catatan, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *EvaluasiRepository) GetByID(ctx context.Context, id int64) (*model.EvaluasiSAW, error) {
	const q = `
		SELECT e.id, e.kode_evaluasi, e.judul_evaluasi, e.periode_evaluasi, e.dibuat_oleh,
		       COALESCE(u.nama_lengkap, '') AS dibuat_oleh_nama,
		       e.bobot_snapshot_json, e.nilai_ekstrem_json, e.is_latest, e.catatan, e.created_at
		FROM evaluasi_saw e
		LEFT JOIN users u ON u.id = e.dibuat_oleh
		WHERE e.id = $1
	`
	return r.fetchOneWithDetails(ctx, q, id)
}

func (r *EvaluasiRepository) GetLatest(ctx context.Context) (*model.EvaluasiSAW, error) {
	const q = `
		SELECT e.id, e.kode_evaluasi, e.judul_evaluasi, e.periode_evaluasi, e.dibuat_oleh,
		       COALESCE(u.nama_lengkap, '') AS dibuat_oleh_nama,
		       e.bobot_snapshot_json, e.nilai_ekstrem_json, e.is_latest, e.catatan, e.created_at
		FROM evaluasi_saw e
		LEFT JOIN users u ON u.id = e.dibuat_oleh
		WHERE e.is_latest = TRUE
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT 1
	`
	return r.fetchOneWithDetails(ctx, q)
}

func (r *EvaluasiRepository) fetchOneWithDetails(ctx context.Context, q string, args ...any) (*model.EvaluasiSAW, error) {
	var e model.EvaluasiSAW
	err := r.pool.QueryRow(ctx, q, args...).Scan(
		&e.ID, &e.KodeEvaluasi, &e.JudulEvaluasi, &e.PeriodeEvaluasi, &e.DibuatOleh,
		&e.DibuatOlehNama, &e.BobotSnapshotJSON, &e.NilaiEkstremJSON, &e.IsLatest,
		&e.Catatan, &e.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	const qDet = `
		SELECT id, evaluasi_id, alternatif_id, kode_alternatif_snapshot, nama_bank_snapshot,
		       kategori_bank_snapshot, nilai_preferensi, peringkat, kategori_rekomendasi,
		       rincian_matriks_json, created_at
		FROM evaluasi_saw_detail
		WHERE evaluasi_id = $1
		ORDER BY peringkat ASC
	`
	rows, err := r.pool.Query(ctx, qDet, e.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	details := make([]model.EvaluasiSAWDetail, 0)
	for rows.Next() {
		var d model.EvaluasiSAWDetail
		if err := rows.Scan(
			&d.ID, &d.EvaluasiID, &d.AlternatifID, &d.KodeAlternatifSnapshot, &d.NamaBankSnapshot,
			&d.KategoriBankSnapshot, &d.NilaiPreferensi, &d.Peringkat, &d.KategoriRekomendasi,
			&d.RincianMatriksJSON, &d.CreatedAt,
		); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	e.Details = details
	return &e, nil
}
