package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

type SimulasiRepository struct {
	pool *pgxpool.Pool
}

func NewSimulasiRepository(pool *pgxpool.Pool) *SimulasiRepository {
	return &SimulasiRepository{pool: pool}
}

func (r *SimulasiRepository) ListByUser(ctx context.Context, userID int64) ([]model.SimulasiInvestor, error) {
	const q = `
		SELECT id, user_id, nama_skenario, filter_kategori_bank, filter_maks_setoran,
		       rekomendasi_terbaik_id, skor_terbaik, hasil_ringkasan_json, created_at, updated_at
		FROM simulasi_investor
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SimulasiInvestor, 0)
	for rows.Next() {
		var s model.SimulasiInvestor
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.NamaSkenario, &s.FilterKategoriBank, &s.FilterMaksSetoran,
			&s.RekomendasiTerbaikID, &s.SkorTerbaik, &s.HasilRingkasanJSON, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *SimulasiRepository) GetByID(ctx context.Context, id, userID int64) (*model.SimulasiInvestor, error) {
	const q = `
		SELECT id, user_id, nama_skenario, filter_kategori_bank, filter_maks_setoran,
		       rekomendasi_terbaik_id, skor_terbaik, hasil_ringkasan_json, created_at, updated_at
		FROM simulasi_investor
		WHERE id = $1 AND user_id = $2
	`
	var s model.SimulasiInvestor
	err := r.pool.QueryRow(ctx, q, id, userID).Scan(
		&s.ID, &s.UserID, &s.NamaSkenario, &s.FilterKategoriBank, &s.FilterMaksSetoran,
		&s.RekomendasiTerbaikID, &s.SkorTerbaik, &s.HasilRingkasanJSON, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	const qBobot = `
		SELECT id, simulasi_id, kriteria_id, bobot_kustom, created_at
		FROM simulasi_investor_bobot
		WHERE simulasi_id = $1
		ORDER BY kriteria_id ASC
	`
	rows, err := r.pool.Query(ctx, qBobot, s.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var b model.SimulasiInvestorBobot
		if err := rows.Scan(&b.ID, &b.SimulasiID, &b.KriteriaID, &b.BobotKustom, &b.CreatedAt); err != nil {
			return nil, err
		}
		s.BobotList = append(s.BobotList, b)
	}
	return &s, rows.Err()
}

func (r *SimulasiRepository) Create(ctx context.Context, tx pgx.Tx, s *model.SimulasiInvestor, bobots []model.SimulasiInvestorBobot) error {
	var maksSetoranStr *string
	if s.FilterMaksSetoran != nil {
		v := s.FilterMaksSetoran.StringFixed(4)
		maksSetoranStr = &v
	}

	const qSim = `
		INSERT INTO simulasi_investor (
			user_id, nama_skenario, filter_kategori_bank, filter_maks_setoran,
			rekomendasi_terbaik_id, skor_terbaik, hasil_ringkasan_json
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	if err := tx.QueryRow(ctx, qSim,
		s.UserID, s.NamaSkenario, s.FilterKategoriBank, maksSetoranStr,
		s.RekomendasiTerbaikID, s.SkorTerbaik.StringFixed(4), s.HasilRingkasanJSON,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return err
	}

	const qBobot = `
		INSERT INTO simulasi_investor_bobot (simulasi_id, kriteria_id, bobot_kustom)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	for i := range bobots {
		b := &bobots[i]
		b.SimulasiID = s.ID
		if err := tx.QueryRow(ctx, qBobot, b.SimulasiID, b.KriteriaID, b.BobotKustom.StringFixed(4)).
			Scan(&b.ID, &b.CreatedAt); err != nil {
			return err
		}
	}
	s.BobotList = bobots
	return nil
}

func (r *SimulasiRepository) Delete(ctx context.Context, db DBTX, id, userID int64) error {
	if db == nil {
		db = r.pool
	}
	const q = `DELETE FROM simulasi_investor WHERE id = $1 AND user_id = $2`
	tag, err := db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
