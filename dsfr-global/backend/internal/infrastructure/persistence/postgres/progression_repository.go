package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func (r *CareerRepository) SaveFlowSamples(ctx context.Context, samples []career.FlowSample) error {
	if len(samples) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, s := range samples {
		if s.ID == uuid.Nil {
			s.ID = uuid.New()
		}
		if s.CreatedAt.IsZero() {
			s.CreatedAt = time.Now().UTC()
		}
		if s.Kind == "" {
			s.Kind = "main"
		}
		batch.Queue(`INSERT INTO flow_samples (id, user_id, module, level, kind, session_key, score, flow, duration_ms, long_pauses, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (id) DO NOTHING`,
			s.ID, s.UserID, s.Module, s.Level, s.Kind, s.SessionKey, s.Score, s.Flow, s.DurationMs, s.LongPauses, s.CreatedAt)
	}
	return r.pool.SendBatch(ctx, batch).Close()
}

func (r *CareerRepository) GetModuleProgress(ctx context.Context, userID uuid.UUID, module string) (*career.ModuleProgress, error) {
	p := &career.ModuleProgress{UserID: userID, Module: module, Level: 1, Unlocked: 1}
	err := r.pool.QueryRow(ctx, `SELECT level, unlocked, level_since, updated_at FROM module_progress WHERE user_id=$1 AND module=$2`,
		userID, module).Scan(&p.Level, &p.Unlocked, &p.LevelSince, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, err
}

func (r *CareerRepository) SaveModuleProgress(ctx context.Context, p *career.ModuleProgress) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO module_progress (user_id, module, level, unlocked, level_since, updated_at)
		VALUES ($1,$2,$3,$4,$5,now())
		ON CONFLICT (user_id, module) DO UPDATE SET level=EXCLUDED.level, unlocked=EXCLUDED.unlocked,
			level_since=EXCLUDED.level_since, updated_at=now()`,
		p.UserID, p.Module, p.Level, p.Unlocked, p.LevelSince)
	return err
}

func (r *CareerRepository) RecentFlowSamples(ctx context.Context, userID uuid.UUID, module string, level int, since time.Time, limit int) ([]career.FlowSample, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, module, level, kind, session_key, score, flow, duration_ms, long_pauses, created_at
		FROM flow_samples
		WHERE user_id=$1 AND module=$2 AND level=$3 AND kind='main' AND created_at > $4
		ORDER BY created_at DESC LIMIT $5`, userID, module, level, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.FlowSample{}
	for rows.Next() {
		var s career.FlowSample
		if err := rows.Scan(&s.ID, &s.UserID, &s.Module, &s.Level, &s.Kind, &s.SessionKey, &s.Score, &s.Flow,
			&s.DurationMs, &s.LongPauses, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *CareerRepository) FlowHistory(ctx context.Context, userID uuid.UUID, module string, since time.Time, tz string) ([]career.FlowDay, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT (created_at AT TIME ZONE $4)::date AS d, COUNT(*), AVG(flow)::int, AVG(score)::int,
		       SUM(duration_ms)::int, SUM(long_pauses)::int, MAX(level)
		FROM flow_samples
		WHERE user_id=$1 AND module=$2 AND kind='main' AND created_at >= $3
		GROUP BY d ORDER BY d`, userID, module, since, tz)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.FlowDay{}
	for rows.Next() {
		var d career.FlowDay
		if err := rows.Scan(&d.Day, &d.Samples, &d.AvgFlow, &d.AvgScore, &d.SpeakingMs, &d.LongPauses, &d.MaxLevel); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}
