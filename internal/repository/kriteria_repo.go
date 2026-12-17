package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"spk-deposito/internal/model"
)

type KriteriaRepository struct {
	pool *pgxpool.Pool
}

func NewKriteriaRepository(pool *pgxpool.Pool) *KriteriaRepository {
	return &KriteriaRepository{pool: pool}
}

func (r *KriteriaRepository) List(ctx context.Context, activeOnly bool) ([]model.Kriteria, error) {
	const q = `
		SELECT id, kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active, created_at, updated_at, deleted_at
		FROM kriteria
		WHERE deleted_at IS NULL
		  AND ($1 = FALSE OR is_active = TRUE)
		ORDER BY urutan ASC, kode_kriteria ASC
	`
	rows, err := r.pool.Query(ctx, q, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Kriteria, 0)
	for rows.Next() {
		var k model.Kriteria
		if err := rows.Scan(
			&k.ID, &k.KodeKriteria, &k.NamaKriteria, &k.Sifat, &k.Bobot,
			&k.Satuan, &k.Deskripsi, &k.Urutan, &k.IsActive,
			&k.CreatedAt, &k.UpdatedAt, &k.DeletedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (r *KriteriaRepository) GetByID(ctx context.Context, id int64) (*model.Kriteria, error) {
	const q = `
		SELECT id, kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active, created_at, updated_at, deleted_at
		FROM kriteria
		WHERE id = $1 AND deleted_at IS NULL
	`
	var k model.Kriteria
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&k.ID, &k.KodeKriteria, &k.NamaKriteria, &k.Sifat, &k.Bobot,
		&k.Satuan, &k.Deskripsi, &k.Urutan, &k.IsActive,
		&k.CreatedAt, &k.UpdatedAt, &k.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *KriteriaRepository) Create(ctx context.Context, db DBTX, k *model.Kriteria) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		INSERT INTO kriteria (kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	return db.QueryRow(ctx, q,
		k.KodeKriteria, k.NamaKriteria, k.Sifat, k.Bobot.StringFixed(4),
		k.Satuan, k.Deskripsi, k.Urutan, k.IsActive,
	).Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt)
}

func (r *KriteriaRepository) Update(ctx context.Context, db DBTX, k *model.Kriteria) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE kriteria
		SET kode_kriteria = $2, nama_kriteria = $3, sifat = $4, bobot = $5,
		    satuan = $6, deskripsi = $7, urutan = $8, is_active = $9, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at
	`
	err := db.QueryRow(ctx, q,
		k.ID, k.KodeKriteria, k.NamaKriteria, k.Sifat, k.Bobot.StringFixed(4),
		k.Satuan, k.Deskripsi, k.Urutan, k.IsActive,
	).Scan(&k.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *KriteriaRepository) BatchUpdateWeights(ctx context.Context, db DBTX, weights map[int64]decimal.Decimal) error {
	const q = `
		UPDATE kriteria
		SET bobot = $2, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	for id, w := range weights {
		tag, err := db.Exec(ctx, q, id, w.StringFixed(4))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func (r *KriteriaRepository) SoftDelete(ctx context.Context, db DBTX, id int64) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE kriteria
		SET deleted_at = NOW(), is_active = FALSE, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	tag, err := db.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
