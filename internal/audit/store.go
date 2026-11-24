package audit

import (
	"context"
	"database/sql"
	"strings"
)

// AuditLog merepresentasikan satu baris catatan pada tabel api_audit_logs.
type AuditLog struct {
	ID         int64  `json:"id"`
	UserID     *int64 `json:"user_id"`
	Endpoint   string `json:"endpoint"`
	HTTPMethod string `json:"http_method"`
	StatusCode *int   `json:"status_code,omitempty"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Record menyimpan satu catatan audit log baru ke database.
func (s *Store) Record(ctx context.Context, userID *int64, endpoint, httpMethod string, statusCode *int) (AuditLog, error) {
	var log AuditLog
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO api_audit_logs (user_id, endpoint, http_method, status_code)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, COALESCE(endpoint, ''), COALESCE(http_method, ''), status_code`,
		userID, strings.TrimSpace(endpoint), strings.ToUpper(strings.TrimSpace(httpMethod)), statusCode,
	).Scan(&log.ID, &log.UserID, &log.Endpoint, &log.HTTPMethod, &log.StatusCode)
	return log, err
}

// ListByUserID mengambil riwayat audit log milik user tertentu.
func (s *Store) ListByUserID(ctx context.Context, userID int64, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, COALESCE(endpoint, ''), COALESCE(http_method, ''), status_code
		 FROM api_audit_logs
		 WHERE user_id = $1
		 ORDER BY id DESC
		 LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Endpoint, &l.HTTPMethod, &l.StatusCode); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []AuditLog{}
	}
	return logs, nil
}

// ListAll mengambil semua riwayat audit log terbaru.
func (s *Store) ListAll(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, COALESCE(endpoint, ''), COALESCE(http_method, ''), status_code
		 FROM api_audit_logs
		 ORDER BY id DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Endpoint, &l.HTTPMethod, &l.StatusCode); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []AuditLog{}
	}
	return logs, nil
}
