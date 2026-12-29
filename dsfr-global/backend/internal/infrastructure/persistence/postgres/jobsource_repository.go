package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func (r *CareerRepository) FindJobSourceKey(ctx context.Context, userID uuid.UUID) (string, error) {
	var enc string
	err := r.pool.QueryRow(ctx, `SELECT api_key_enc FROM job_source_settings WHERE user_id=$1`, userID).Scan(&enc)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", career.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return r.box.Decrypt(enc)
}

func (r *CareerRepository) SaveJobSourceKey(ctx context.Context, userID uuid.UUID, key string) error {
	enc, err := r.box.Encrypt(key)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO job_source_settings (user_id, api_key_enc) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET api_key_enc = EXCLUDED.api_key_enc, updated_at = now()`,
		userID, enc)
	return err
}

func (r *CareerRepository) DeleteJobSourceKey(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM job_source_settings WHERE user_id=$1`, userID)
	return err
}

func (r *CareerRepository) SetJobSourceURL(ctx context.Context, userID, jobID uuid.UUID, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE jobs SET source_url=$3 WHERE id=$1 AND user_id=$2`, jobID, userID, url)
	return err
}

func (r *CareerRepository) ListJobSourceURLs(ctx context.Context, userID uuid.UUID) (map[string]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, `SELECT source_url, id FROM jobs WHERE user_id=$1 AND source_url <> ''`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]uuid.UUID{}
	for rows.Next() {
		var (
			url string
			id  uuid.UUID
		)
		if err := rows.Scan(&url, &id); err != nil {
			return nil, err
		}
		out[url] = id
	}
	return out, rows.Err()
}
