package ad

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/karabas/yakamoz/internal/platform/postgres"
	"github.com/karabas/yakamoz/internal/uuid"
)

type PostgresRepository struct {
	pool *postgres.Pool
}

func NewPostgresRepository(pool *postgres.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, value Request) error {
	_, err := r.pool.ExecContext(ctx, `INSERT INTO ad_requests
		(id, contact_email, contact_phone, link_url, logo_type, logo, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, value.ID, value.ContactEmail, value.ContactPhone, value.LinkURL,
		value.LogoType, value.Logo, value.Status, value.CreatedAt)
	return err
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (Request, error) {
	var value Request
	var reviewed sql.NullTime
	err := r.pool.QueryRowContext(ctx, `SELECT id,contact_email,contact_phone,link_url,logo_type,logo,status,created_at,reviewed_at
		FROM ad_requests WHERE id=$1`, id).Scan(&value.ID, &value.ContactEmail, &value.ContactPhone, &value.LinkURL,
		&value.LogoType, &value.Logo, &value.Status, &value.CreatedAt, &reviewed)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, ErrNotFound
	}
	if reviewed.Valid {
		value.ReviewedAt = &reviewed.Time
	}
	return value, err
}

func (r *PostgresRepository) List(ctx context.Context, status Status) ([]Request, error) {
	rows, err := r.pool.QueryContext(ctx, `SELECT id,contact_email,contact_phone,link_url,logo_type,status,created_at,reviewed_at
		FROM ad_requests WHERE ($1::text = '' OR status = $1::text) ORDER BY created_at DESC LIMIT 500`, string(status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]Request, 0)
	for rows.Next() {
		var value Request
		var reviewed sql.NullTime
		if err := rows.Scan(&value.ID, &value.ContactEmail, &value.ContactPhone, &value.LinkURL, &value.LogoType,
			&value.Status, &value.CreatedAt, &reviewed); err != nil {
			return nil, err
		}
		if reviewed.Valid {
			value.ReviewedAt = &reviewed.Time
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func (r *PostgresRepository) SetStatus(ctx context.Context, id uuid.UUID, status Status, at time.Time) error {
	result, err := r.pool.ExecContext(ctx, `UPDATE ad_requests SET status=$2, reviewed_at=$3 WHERE id=$1`, id, status, at)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
