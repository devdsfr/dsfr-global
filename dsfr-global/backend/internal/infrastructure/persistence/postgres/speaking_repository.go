package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func (r *CareerRepository) GetDailyTeams(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `SELECT daily_teams FROM speech_settings WHERE user_id=$1`, userID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return append([]string(nil), career.DefaultDailyTeams...), nil
	}
	if err != nil {
		return nil, err
	}
	var teams []string
	if err := json.Unmarshal(raw, &teams); err != nil || len(teams) == 0 {
		return append([]string(nil), career.DefaultDailyTeams...), nil
	}
	return teams, nil
}

func (r *CareerRepository) SaveDailyTeams(ctx context.Context, userID uuid.UUID, teams []string) error {
	raw, err := json.Marshal(teams)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO speech_settings (user_id, daily_teams) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET daily_teams = EXCLUDED.daily_teams, updated_at = now()`, userID, raw)
	return err
}

const speechItemColumns = `id, user_id, module, kind, title, prompt, notes_pt, script, points, phrases, follow_ups,
	day, team, job_id, level, best_score, attempts, sort, created_at, updated_at`

func scanSpeechItem(row pgx.Row) (*career.SpeechItem, error) {
	var (
		it                         career.SpeechItem
		points, phrases, followUps []byte
	)
	if err := row.Scan(&it.ID, &it.UserID, &it.Module, &it.Kind, &it.Title, &it.Prompt, &it.NotesPT, &it.Script,
		&points, &phrases, &followUps, &it.Day, &it.Team, &it.JobID, &it.Level, &it.BestScore, &it.Attempts,
		&it.Sort, &it.CreatedAt, &it.UpdatedAt); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(points, &it.Points)
	_ = json.Unmarshal(phrases, &it.Phrases)
	_ = json.Unmarshal(followUps, &it.FollowUps)
	if it.Points == nil {
		it.Points = []string{}
	}
	if it.Phrases == nil {
		it.Phrases = []career.SpeechPhrase{}
	}
	if it.FollowUps == nil {
		it.FollowUps = []string{}
	}
	return &it, nil
}

func jsonOr(v any, empty string) []byte {
	raw, err := json.Marshal(v)
	if err != nil || string(raw) == "null" {
		return []byte(empty)
	}
	return raw
}

func (r *CareerRepository) UpsertDailyItem(ctx context.Context, it *career.SpeechItem) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO speech_items (id, user_id, module, kind, title, notes_pt, day, team, level, sort)
		VALUES ($1, $2, 'daily', 'daily', $3, $4, $5, $3, $6, $7)
		ON CONFLICT (user_id, day, team) WHERE module = 'daily'
		DO UPDATE SET notes_pt = EXCLUDED.notes_pt, sort = EXCLUDED.sort, updated_at = now()
		RETURNING id, level, created_at, updated_at`,
		it.ID, it.UserID, it.Team, it.NotesPT, it.Day, it.Level, it.Sort).
		Scan(&it.ID, &it.Level, &it.CreatedAt, &it.UpdatedAt)
}

func (r *CareerRepository) ListSpeechItems(ctx context.Context, userID uuid.UUID, module string, day *time.Time) ([]career.SpeechItem, error) {
	query := `SELECT ` + speechItemColumns + ` FROM speech_items WHERE user_id=$1 AND module=$2`
	args := []any{userID, module}
	if day != nil {
		query += ` AND day=$3`
		args = append(args, *day)
	}
	query += ` ORDER BY sort ASC, created_at ASC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.SpeechItem{}
	for rows.Next() {
		it, err := scanSpeechItem(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *it)
	}
	return list, rows.Err()
}

func (r *CareerRepository) FindSpeechItem(ctx context.Context, userID, id uuid.UUID) (*career.SpeechItem, error) {
	it, err := scanSpeechItem(r.pool.QueryRow(ctx, `SELECT `+speechItemColumns+`
		FROM speech_items WHERE user_id=$1 AND id=$2`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, career.ErrNotFound
	}
	return it, err
}

func (r *CareerRepository) CreateSpeechItem(ctx context.Context, it *career.SpeechItem) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO speech_items (id, user_id, module, kind, title, prompt, notes_pt, script, points, phrases,
		                          follow_ups, day, team, job_id, level, sort)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		RETURNING created_at, updated_at`,
		it.ID, it.UserID, it.Module, it.Kind, it.Title, it.Prompt, it.NotesPT, it.Script,
		jsonOr(it.Points, "[]"), jsonOr(it.Phrases, "[]"), jsonOr(it.FollowUps, "[]"),
		it.Day, it.Team, it.JobID, it.Level, it.Sort).Scan(&it.CreatedAt, &it.UpdatedAt)
}

func (r *CareerRepository) UpdateSpeechItem(ctx context.Context, it *career.SpeechItem) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE speech_items SET title=$3, prompt=$4, notes_pt=$5, script=$6, points=$7, phrases=$8,
		       follow_ups=$9, level=$10, best_score=$11, attempts=$12, sort=$13, updated_at=now()
		WHERE user_id=$1 AND id=$2`,
		it.UserID, it.ID, it.Title, it.Prompt, it.NotesPT, it.Script,
		jsonOr(it.Points, "[]"), jsonOr(it.Phrases, "[]"), jsonOr(it.FollowUps, "[]"),
		it.Level, it.BestScore, it.Attempts, it.Sort)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return career.ErrNotFound
	}
	return nil
}

func (r *CareerRepository) DeleteSpeechItem(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM speech_items WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return career.ErrNotFound
	}
	return nil
}

const speechAttemptColumns = `id, user_id, item_id, support, kind, prompt, transcript, duration_ms, long_pauses,
	longest_pause_ms, words, wpm, fillers, flow, coverage, grammar, score, xp, covered, missed, tips, correction, created_at`

func scanSpeechAttempt(row pgx.Row) (*career.SpeechAttempt, error) {
	var (
		a                                 career.SpeechAttempt
		covered, missed, tips, correction []byte
	)
	if err := row.Scan(&a.ID, &a.UserID, &a.ItemID, &a.Support, &a.Kind, &a.Prompt, &a.Transcript, &a.DurationMs,
		&a.LongPauses, &a.LongestPauseMs, &a.Words, &a.WPM, &a.Fillers, &a.Flow, &a.Coverage, &a.Grammar,
		&a.Score, &a.XP, &covered, &missed, &tips, &correction, &a.CreatedAt); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(covered, &a.Covered)
	_ = json.Unmarshal(missed, &a.Missed)
	_ = json.Unmarshal(tips, &a.Tips)
	if len(correction) > 0 {
		var c career.SpeechCorrection
		if json.Unmarshal(correction, &c) == nil {
			a.Correction = &c
		}
	}
	return &a, nil
}

func (r *CareerRepository) SaveSpeechAttempt(ctx context.Context, a *career.SpeechAttempt) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO speech_attempts (id, user_id, item_id, support, kind, prompt, transcript, duration_ms,
		       long_pauses, longest_pause_ms, words, wpm, fillers, flow, coverage, grammar, score, xp,
		       covered, missed, tips)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		RETURNING created_at`,
		a.ID, a.UserID, a.ItemID, a.Support, a.Kind, a.Prompt, a.Transcript, a.DurationMs, a.LongPauses,
		a.LongestPauseMs, a.Words, a.WPM, a.Fillers, a.Flow, a.Coverage, a.Grammar, a.Score, a.XP,
		jsonOr(a.Covered, "[]"), jsonOr(a.Missed, "[]"), jsonOr(a.Tips, "[]")).Scan(&a.CreatedAt)
}

func (r *CareerRepository) listAttempts(ctx context.Context, query string, args ...any) ([]career.SpeechAttempt, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.SpeechAttempt{}
	for rows.Next() {
		a, err := scanSpeechAttempt(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *CareerRepository) ListSpeechAttempts(ctx context.Context, userID, itemID uuid.UUID, limit int) ([]career.SpeechAttempt, error) {
	return r.listAttempts(ctx, `SELECT `+speechAttemptColumns+` FROM speech_attempts
		WHERE user_id=$1 AND item_id=$2 ORDER BY created_at DESC LIMIT $3`, userID, itemID, limit)
}

func (r *CareerRepository) RecentSpeechAttempts(ctx context.Context, userID uuid.UUID, module string, limit int) ([]career.SpeechAttempt, error) {
	return r.listAttempts(ctx, `SELECT a.id, a.user_id, a.item_id, a.support, a.kind, a.prompt, a.transcript,
		a.duration_ms, a.long_pauses, a.longest_pause_ms, a.words, a.wpm, a.fillers, a.flow, a.coverage,
		a.grammar, a.score, a.xp, a.covered, a.missed, a.tips, a.correction, a.created_at
		FROM speech_attempts a JOIN speech_items i ON i.id = a.item_id
		WHERE a.user_id=$1 AND i.module=$2 AND a.kind='main'
		ORDER BY a.created_at DESC LIMIT $3`, userID, module, limit)
}

func (r *CareerRepository) FindSpeechAttempt(ctx context.Context, userID, id uuid.UUID) (*career.SpeechAttempt, error) {
	a, err := scanSpeechAttempt(r.pool.QueryRow(ctx, `SELECT `+speechAttemptColumns+`
		FROM speech_attempts WHERE user_id=$1 AND id=$2`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, career.ErrNotFound
	}
	return a, err
}

func (r *CareerRepository) SaveSpeechCorrection(ctx context.Context, userID, id uuid.UUID, c *career.SpeechCorrection) error {
	tag, err := r.pool.Exec(ctx, `UPDATE speech_attempts SET correction=$3 WHERE user_id=$1 AND id=$2`,
		userID, id, jsonOr(c, "null"))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return career.ErrNotFound
	}
	return nil
}

func (r *CareerRepository) ListDailyDays(ctx context.Context, userID uuid.UUID, limit int) ([]career.DailyDay, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.day,
		       COUNT(*) FILTER (WHERE i.notes_pt <> '')        AS entries,
		       COUNT(*) FILTER (WHERE i.attempts > 0)          AS practiced,
		       COALESCE(SUM(i.attempts), 0)                    AS attempts,
		       COALESCE(AVG(i.best_score) FILTER (WHERE i.attempts > 0), 0)::int AS best_avg
		FROM speech_items i
		WHERE i.user_id=$1 AND i.module='daily'
		GROUP BY i.day ORDER BY i.day DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.DailyDay{}
	for rows.Next() {
		var d career.DailyDay
		if err := rows.Scan(&d.Day, &d.Entries, &d.Practiced, &d.Attempts, &d.BestAvg); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *CareerRepository) SpeechStats(ctx context.Context, userID uuid.UUID, module string, since time.Time, tz string) ([]career.SpeechDayStat, error) {
	query := `
		SELECT (a.created_at AT TIME ZONE $3)::date AS d,
		       COUNT(*), COALESCE(AVG(a.score),0)::int, COALESCE(AVG(a.flow),0)::int,
		       COALESCE(SUM(a.duration_ms),0)::int, COALESCE(SUM(a.long_pauses),0)::int, COALESCE(SUM(a.xp),0)::int
		FROM speech_attempts a JOIN speech_items i ON i.id = a.item_id
		WHERE a.user_id=$1 AND a.created_at >= $2`
	args := []any{userID, since, tz}
	if module != "" {
		query += ` AND i.module=$4`
		args = append(args, module)
	}
	query += ` GROUP BY d ORDER BY d ASC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []career.SpeechDayStat{}
	for rows.Next() {
		var s career.SpeechDayStat
		if err := rows.Scan(&s.Day, &s.Attempts, &s.AvgScore, &s.AvgFlow, &s.SpeakingMs, &s.LongPauses, &s.XP); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
