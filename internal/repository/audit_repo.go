package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"spk-deposito/internal/model"
)

type AuditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

func (r *AuditRepository) Insert(ctx context.Context, db DBTX, logEntry *model.AuditLog) error {
	if db == nil {
		db = r.pool
	}
	var lama, baru []byte
	if len(logEntry.DataLamaJSON) > 0 {
		lama = logEntry.DataLamaJSON
	}
	if len(logEntry.DataBaruJSON) > 0 {
		baru = logEntry.DataBaruJSON
	}
	const q = `
		INSERT INTO audit_logs (user_id, aksi, nama_tabel, record_id, data_lama_json, data_baru_json, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`
	return db.QueryRow(ctx, q,
		logEntry.UserID, logEntry.Aksi, logEntry.NamaTabel, logEntry.RecordID,
		lama, baru, logEntry.IPAddress, logEntry.UserAgent,
	).Scan(&logEntry.ID, &logEntry.CreatedAt)
}

func (r *AuditRepository) List(ctx context.Context, aksi, namaTabel string, limit, offset int) ([]model.AuditLog, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	const qCount = `
		SELECT COUNT(*)
		FROM audit_logs
		WHERE ($1 = '' OR aksi = $1)
		  AND ($2 = '' OR nama_tabel = $2)
	`
	var total int
	if err := r.pool.QueryRow(ctx, qCount, aksi, namaTabel).Scan(&total); err != nil {
		return nil, 0, err
	}

	const q = `
		SELECT l.id, l.user_id, COALESCE(u.email, ''), COALESCE(u.nama_lengkap, ''),
		       l.aksi, l.nama_tabel, l.record_id, l.data_lama_json, l.data_baru_json,
		       l.ip_address, l.user_agent, l.created_at
		FROM audit_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE ($1 = '' OR l.aksi = $1)
		  AND ($2 = '' OR l.nama_tabel = $2)
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.pool.Query(ctx, q, aksi, namaTabel, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	logs := make([]model.AuditLog, 0)
	for rows.Next() {
		var l model.AuditLog
		var lama, baru []byte
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.UserEmail, &l.UserNama,
			&l.Aksi, &l.NamaTabel, &l.RecordID, &lama, &baru,
			&l.IPAddress, &l.UserAgent, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if len(lama) > 0 {
			l.DataLamaJSON = json.RawMessage(lama)
		}
		if len(baru) > 0 {
			l.DataBaruJSON = json.RawMessage(baru)
		}
		logs = append(logs, l)
	}
	return logs, total, rows.Err()
}
