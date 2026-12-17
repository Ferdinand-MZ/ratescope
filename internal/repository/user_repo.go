package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	const q = `
		SELECT id, nama_lengkap, email, password_hash, role, is_active, last_login_at, created_at, updated_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`
	var u model.User
	err := r.pool.QueryRow(ctx, q, email).Scan(
		&u.ID, &u.NamaLengkap, &u.Email, &u.PasswordHash, &u.Role,
		&u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	const q = `
		SELECT id, nama_lengkap, email, password_hash, role, is_active, last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u model.User
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.NamaLengkap, &u.Email, &u.PasswordHash, &u.Role,
		&u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) List(ctx context.Context) ([]model.User, error) {
	const q = `
		SELECT id, nama_lengkap, email, password_hash, role, is_active, last_login_at, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(
			&u.ID, &u.NamaLengkap, &u.Email, &u.PasswordHash, &u.Role,
			&u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) Create(ctx context.Context, db DBTX, u *model.User) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		INSERT INTO users (nama_lengkap, email, password_hash, role, is_active)
		VALUES ($1, LOWER($2), $3, $4, $5)
		RETURNING id, email, created_at, updated_at
	`
	return db.QueryRow(ctx, q, u.NamaLengkap, u.Email, u.PasswordHash, string(u.Role), u.IsActive).
		Scan(&u.ID, &u.Email, &u.CreatedAt, &u.UpdatedAt)
}

func (r *UserRepository) Update(ctx context.Context, db DBTX, u *model.User) error {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE users
		SET nama_lengkap = $2, role = $3, is_active = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	err := db.QueryRow(ctx, q, u.ID, u.NamaLengkap, string(u.Role), u.IsActive).Scan(&u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id int64) error {
	const q = `UPDATE users SET last_login_at = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, q, id)
	return err
}

func (r *UserRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	const q = `SELECT COUNT(*) FROM users WHERE role = 'admin' AND is_active = TRUE`
	var count int
	err := r.pool.QueryRow(ctx, q).Scan(&count)
	return count, err
}

func (r *UserRepository) IsUserActive(ctx context.Context, id int64) (bool, error) {
	const q = `SELECT is_active FROM users WHERE id = $1`
	var active bool
	err := r.pool.QueryRow(ctx, q, id).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return active, nil
}

func (r *UserRepository) UpdateSelfProfile(ctx context.Context, db DBTX, id int64, namaLengkap string) (*model.User, error) {
	if db == nil {
		db = r.pool
	}
	const q = `
		UPDATE users
		SET nama_lengkap = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, nama_lengkap, email, password_hash, role, is_active, last_login_at, created_at, updated_at
	`
	var u model.User
	err := db.QueryRow(ctx, q, id, namaLengkap).Scan(
		&u.ID, &u.NamaLengkap, &u.Email, &u.PasswordHash, &u.Role,
		&u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, db DBTX, id int64, passwordHash string) error {
	if db == nil {
		db = r.pool
	}
	const q = `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`
	tag, err := db.Exec(ctx, q, id, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) CountUserSimulations(ctx context.Context, userID int64) (int, error) {
	const q = `SELECT COUNT(*) FROM simulasi_investor WHERE user_id = $1`
	var count int
	err := r.pool.QueryRow(ctx, q, userID).Scan(&count)
	return count, err
}

func (r *UserRepository) SeedDefaultUsers(ctx context.Context, hashFn func(string) (string, error)) error {
	defaults := []struct {
		Nama     string
		Email    string
		Password string
		Role     model.Role
	}{
		{"Administrator SPK", "admin@spk-deposito.id", "Admin123!", model.RoleAdmin},
		{"Analis Keuangan", "analis@spk-deposito.id", "Analis123!", model.RoleAnalis},
		{"Investor Ritel", "investor@spk-deposito.id", "Investor123!", model.RoleInvestor},
	}

	for _, d := range defaults {
		var exists bool
		err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($1))`, d.Email).Scan(&exists)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		hash, err := hashFn(d.Password)
		if err != nil {
			return err
		}
		u := &model.User{
			NamaLengkap:  d.Nama,
			Email:        d.Email,
			PasswordHash: hash,
			Role:         d.Role,
			IsActive:     true,
		}
		if err := r.Create(ctx, r.pool, u); err != nil {
			return err
		}
	}
	return nil
}
