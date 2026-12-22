package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func (r *CareerRepository) SaveGapAnalysis(ctx context.Context, g *career.GapAnalysis) error {
	content, err := json.Marshal(g.Content)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO gap_analyses (id, user_id, job_id, content) VALUES ($1, $2, $3, $4)`,
		g.ID, g.UserID, g.JobID, content)
	return err
}

func (r *CareerRepository) FindLatestGapAnalysis(ctx context.Context, userID, jobID uuid.UUID) (*career.GapAnalysis, error) {
	var (
		g          career.GapAnalysis
		contentRaw []byte
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, job_id, content, created_at
		FROM gap_analyses WHERE user_id=$1 AND job_id=$2
		ORDER BY created_at DESC LIMIT 1`, userID, jobID).
		Scan(&g.ID, &g.UserID, &g.JobID, &contentRaw, &g.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, career.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(contentRaw, &g.Content); err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *CareerRepository) SaveCoachMessage(ctx context.Context, m *career.CoachMessage) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO coach_messages (id, user_id, role, content) VALUES ($1, $2, $3, $4)
		RETURNING created_at`, m.ID, m.UserID, m.Role, m.Content).Scan(&m.CreatedAt)
}

func (r *CareerRepository) ListCoachMessages(ctx context.Context, userID uuid.UUID, limit int) ([]career.CoachMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, role, content, created_at FROM (
			SELECT id, user_id, role, content, created_at
			FROM coach_messages WHERE user_id=$1
			ORDER BY created_at DESC, (role = 'assistant') DESC LIMIT $2
		) recent ORDER BY created_at ASC, (role = 'assistant') ASC`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []career.CoachMessage{}
	for rows.Next() {
		var m career.CoachMessage
		if err := rows.Scan(&m.ID, &m.UserID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *CareerRepository) ClearCoachMessages(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM coach_messages WHERE user_id=$1`, userID)
	return err
}
