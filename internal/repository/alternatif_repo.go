package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

type AlternatifRepository struct {
	pool *pgxpool.Pool
}

func NewAlternatifRepository(pool *pgxpool.Pool) *AlternatifRepository {
	return &AlternatifRepository{pool: pool}
}

func (r *AlternatifRepository) List(ctx context.Context, search, kategori string, activeOnly bool) ([]model.AlternatifBank, error) {
	const q = `
		SELECT id, kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active, created_at, updated_at, deleted_at
		FROM alternatif_bank
		WHERE deleted_at IS NULL
		  AND ($1 = '' OR kode_alternatif ILIKE '%' || $1 || '%' OR nama_bank ILIKE '%' || $1 || '%' OR nama_produk ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR kategori_bank = $2)
		  AND ($3 = FALSE OR is_active = TRUE)
		ORDER BY kode_alternatif ASC
	`
	rows, err := r.pool.Query(ctx, q, search, kategori, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.AlternatifBank, 0)
	for rows.Next() {
		var a model.AlternatifBank
		if err := rows.Scan(
			&a.ID, &a.KodeAlternatif, &a.NamaBank, &a.NamaProduk, &a.KategoriBank,
			&a.DijaminLPS, &a.Keterangan, &a.IsActive, &a.CreatedAt, &a.UpdatedAt, &a.DeletedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AlternatifRepository) GetByID(ctx context.Context, id int64) (*model.AlternatifBank, error) {
	const q = `
		SELECT id, kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active, created_at, updated_at, deleted_at
		FROM alternatif_bank
		WHERE id = $1 AND deleted_at IS NULL
	`
	var a model.AlternatifBank
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&a.ID, &a.KodeAlternatif, &a.NamaBank, &a.NamaProduk, &a.KategoriBank,
		&a.DijaminLPS, &a.Keterangan, &a.IsActive, &a.CreatedAt, &a.UpdatedAt, &a.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AlternatifRepository) Create(ctx context.Context, db DBTX, a *model.AlternatifBank) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		INSERT INTO alternatif_bank (kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	return db.QueryRow(ctx, q,
		a.KodeAlternatif, a.NamaBank, a.NamaProduk, a.KategoriBank,
		a.DijaminLPS, a.Keterangan, a.IsActive,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *AlternatifRepository) Update(ctx context.Context, db DBTX, a *model.AlternatifBank) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE alternatif_bank
		SET kode_alternatif = $2, nama_bank = $3, nama_produk = $4, kategori_bank = $5,
		    dijamin_lps = $6, keterangan = $7, is_active = $8, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at
	`
	err := db.QueryRow(ctx, q,
		a.ID, a.KodeAlternatif, a.NamaBank, a.NamaProduk, a.KategoriBank,
		a.DijaminLPS, a.Keterangan, a.IsActive,
	).Scan(&a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *AlternatifRepository) SoftDelete(ctx context.Context, db DBTX, id int64) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE alternatif_bank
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
