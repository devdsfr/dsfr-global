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

func (r *CareerRepository) ListSessionsAsc(ctx context.Context, userID uuid.UUID, limit int) ([]career.PracticeSession, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id,
		       COALESCE(interview_id, '00000000-0000-0000-0000-000000000000'::uuid),
		       COALESCE(job_id, '00000000-0000-0000-0000-000000000000'::uuid),
		       job_title, answers, score, created_at
		FROM practice_sessions WHERE user_id=$1
		ORDER BY created_at ASC, id ASC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []career.PracticeSession{}
	for rows.Next() {
		var s career.PracticeSession
		if err := rows.Scan(&s.ID, &s.UserID, &s.InterviewID, &s.JobID,
			&s.JobTitle, &s.Answers, &s.Score, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *CareerRepository) ListEvaluationsInRange(ctx context.Context, userID uuid.UUID, after, until time.Time) ([]career.EvaluationDetail, error) {
	// The question and model answer live in the interview script (turns JSONB);
	// LEFT JOIN so answers whose script is gone are still counted.
	rows, err := r.pool.Query(ctx, `
		SELECT e.id, e.turn_index, e.transcript, e.score, e.fluency, e.grammar, e.vocabulary,
		       e.content, e.topic, e.covered, e.missed, e.tips, e.created_at,
		       COALESCE(i.turns -> e.turn_index ->> 'interviewer', ''),
		       COALESCE(i.turns -> e.turn_index ->> 'answer', '')
		FROM answer_evaluations e
		LEFT JOIN interviews i ON i.id = e.interview_id
		WHERE e.user_id = $1 AND e.created_at > $2 AND e.created_at <= $3
		ORDER BY e.created_at ASC`, userID, after, until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []career.EvaluationDetail{}
	for rows.Next() {
		var (
			d                     career.EvaluationDetail
			coveredRaw, missedRaw []byte
			tipsRaw               []byte
		)
		if err := rows.Scan(&d.ID, &d.TurnIndex, &d.Transcript, &d.Score, &d.Fluency, &d.Grammar,
			&d.Vocabulary, &d.Content, &d.Topic, &coveredRaw, &missedRaw, &tipsRaw, &d.CreatedAt,
			&d.Question, &d.ModelAnswer); err != nil {
			return nil, err
		}
		d.UserID = userID
		_ = json.Unmarshal(coveredRaw, &d.Covered)
		_ = json.Unmarshal(missedRaw, &d.Missed)
		_ = json.Unmarshal(tipsRaw, &d.Tips)
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *CareerRepository) SaveProgressReport(ctx context.Context, rep *career.ProgressReport) error {
	stats, err := json.Marshal(rep.Stats)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO progress_reports (id, user_id, cycle, period_start, period_end, stats)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, cycle) DO NOTHING`,
		rep.ID, rep.UserID, rep.Cycle, rep.PeriodStart, rep.PeriodEnd, stats)
	return err
}

// UpdateProgressReportStats rewrites a report's numbers (scoring upgrades);
// the AI corrections are kept.
func (r *CareerRepository) UpdateProgressReportStats(ctx context.Context, userID, id uuid.UUID, stats career.ReportStats) error {
	raw, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `UPDATE progress_reports SET stats=$3 WHERE user_id=$1 AND id=$2`, userID, id, raw)
	return err
}

const reportColumns = `id, user_id, cycle, period_start, period_end, stats, corrections, created_at`

func scanReport(row pgx.Row) (*career.ProgressReport, error) {
	var (
		rep               career.ProgressReport
		statsRaw, corrRaw []byte
	)
	if err := row.Scan(&rep.ID, &rep.UserID, &rep.Cycle, &rep.PeriodStart, &rep.PeriodEnd,
		&statsRaw, &corrRaw, &rep.CreatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(statsRaw, &rep.Stats); err != nil {
		return nil, err
	}
	if len(corrRaw) > 0 {
		var c career.ReportCorrections
		if err := json.Unmarshal(corrRaw, &c); err == nil {
			rep.Corrections = &c
		}
	}
	return &rep, nil
}

func (r *CareerRepository) ListProgressReports(ctx context.Context, userID uuid.UUID) ([]career.ProgressReport, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+reportColumns+`
		FROM progress_reports WHERE user_id=$1 ORDER BY cycle ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []career.ProgressReport{}
	for rows.Next() {
		rep, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rep)
	}
	return list, rows.Err()
}

func (r *CareerRepository) FindProgressReport(ctx context.Context, userID, id uuid.UUID) (*career.ProgressReport, error) {
	rep, err := scanReport(r.pool.QueryRow(ctx, `SELECT `+reportColumns+`
		FROM progress_reports WHERE user_id=$1 AND id=$2`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, career.ErrNotFound
	}
	return rep, err
}

func (r *CareerRepository) SaveReportCorrections(ctx context.Context, userID, id uuid.UUID, c *career.ReportCorrections) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, `UPDATE progress_reports SET corrections=$3 WHERE user_id=$1 AND id=$2`,
		userID, id, raw)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return career.ErrNotFound
	}
	return nil
}
