package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

type NilaiRepository struct {
	pool *pgxpool.Pool
}

func NewNilaiRepository(pool *pgxpool.Pool) *NilaiRepository {
	return &NilaiRepository{pool: pool}
}

func (r *NilaiRepository) ListAll(ctx context.Context) ([]model.NilaiAlternatif, error) {
	const q = `
		SELECT n.id, n.alternatif_id, n.kriteria_id, n.nilai, n.sumber_data, n.tanggal_berlaku, n.updated_by, n.created_at, n.updated_at
		FROM nilai_alternatif n
		JOIN alternatif_bank a ON a.id = n.alternatif_id AND a.deleted_at IS NULL
		JOIN kriteria k ON k.id = n.kriteria_id AND k.deleted_at IS NULL
		ORDER BY n.alternatif_id ASC, n.kriteria_id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.NilaiAlternatif, 0)
	for rows.Next() {
		var item model.NilaiAlternatif
		if err := rows.Scan(
			&item.ID, &item.AlternatifID, &item.KriteriaID, &item.Nilai,
			&item.SumberData, &item.TanggalBerlaku, &item.UpdatedBy,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *NilaiRepository) UpsertMatrix(ctx context.Context, db DBTX, entries []model.NilaiAlternatif) error {
	const q = `
		INSERT INTO nilai_alternatif (alternatif_id, kriteria_id, nilai, sumber_data, tanggal_berlaku, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (alternatif_id, kriteria_id) DO UPDATE SET
			nilai = EXCLUDED.nilai,
			sumber_data = EXCLUDED.sumber_data,
			tanggal_berlaku = EXCLUDED.tanggal_berlaku,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()
	`
	for _, e := range entries {
		if _, err := db.Exec(ctx, q,
			e.AlternatifID, e.KriteriaID, e.Nilai.StringFixed(4),
			e.SumberData, e.TanggalBerlaku, e.UpdatedBy,
		); err != nil {
			return err
		}
	}
	return nil
}
