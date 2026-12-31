package practice

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/persistence/postgres"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

// TEST_DATABASE_URL=postgres://... go test -run Integration ./internal/application/practice/
func TestProgressReportsIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	box, _ := security.NewSecretBox("test")
	repo := postgres.NewCareerRepository(pool, box)
	svc := &Service{repo: repo, llm: fakeLLM{}}

	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`,
		userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}
	interviewID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO interviews (id, user_id, level, turns) VALUES ($1,$2,'advanced',
		'[{"interviewer":"Tell me about testing","answer":"I write unit and integration tests."}]')`,
		interviewID, userID); err != nil {
		t.Fatal(err)
	}

	// 23 interviews, each with one scored answer, saved like ScoreSession does.
	var last *ProgressCounter
	for i := 1; i <= 23; i++ {
		// Reports re-score answers from their text: the first cycle answers
		// poorly, the second one well.
		transcript := "I is writing unit tests for the payments service every sprint"
		if i > 10 {
			transcript = "I write unit and integration tests every sprint, and I use mocking to isolate the payments service."
		}
		eval := &career.AnswerEvaluation{ID: uuid.New(), UserID: userID, InterviewID: interviewID, TurnIndex: 0,
			Transcript: transcript, Score: 40 + i,
			Fluency: 70, Grammar: 55, Vocabulary: 60, Content: 30 + i, Topic: "testing",
			Covered: []string{"unit"}, Missed: []string{"Mocking"}, Tips: []string{`Say "I am", never "I is".`}}
		if err := repo.SaveEvaluation(ctx, eval); err != nil {
			t.Fatal(err)
		}
		if err := repo.SaveSession(ctx, &career.PracticeSession{ID: uuid.New(), UserID: userID,
			InterviewID: interviewID, Answers: 1, Score: 40 + i}); err != nil {
			t.Fatal(err)
		}
		last = svc.progressAfterSession(ctx, userID)
		if i == 10 && (last == nil || !last.JustCompleted || last.ReportID == "") {
			t.Fatalf("10th interview should create the first report: %+v", last)
		}
	}
	if last.InCycle != 3 || last.NextIn != 7 || last.JustCompleted {
		t.Fatalf("after 23: %+v", last)
	}

	ov, err := svc.Progress(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ov.Reports) != 2 || ov.Reports[0].Cycle != 2 || ov.Reports[0].Delta == nil || *ov.Reports[0].Delta <= 10 {
		t.Fatalf("expected 2 reports, newest first, cycle 2 clearly better: %+v", ov.Reports)
	}

	id, _ := uuid.Parse(ov.Reports[1].ID)
	rep, err := svc.ProgressReport(ctx, userID, id)
	if err != nil {
		t.Fatal(err)
	}
	st := rep.Stats
	if st.Version != career.ReportStatsVersion || st.Answers != 10 || st.RecurringIssues[0].Count != 10 || st.MissedPoints[0].Count != 10 ||
		st.Averages.Fluency > st.Averages.Content+60 {
		t.Fatalf("cycle 1 must hold exactly its 10 answers: %+v", st)
	}
	if st.Worst == nil || st.Worst.Question != "Tell me about testing" || st.Worst.ModelAnswer == "" {
		t.Fatalf("question/model answer should come from the script: %+v", st.Worst)
	}

	corr := &career.ReportCorrections{Summary: "ok", Corrections: []career.AnswerCorrection{}, Tips: []string{}, FocusNext: []string{}}
	if err := repo.SaveReportCorrections(ctx, userID, id, corr); err != nil {
		t.Fatal(err)
	}
	again, _ := svc.ProgressReport(ctx, userID, id)
	if again.Corrections == nil || again.Corrections.Summary != "ok" {
		t.Fatal("corrections not stored")
	}
	// An outdated report (made by the old scorer) is recomputed when read,
	// keeping its AI corrections.
	if _, err := pool.Exec(ctx, `UPDATE progress_reports SET stats = jsonb_set(stats, '{version}', '1') || '{"averages":{"score":99,"fluency":99,"grammar":99,"vocabulary":99,"content":1}}'::jsonb WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	up, err := svc.ProgressReport(ctx, userID, id)
	if err != nil || up.Stats.Version != career.ReportStatsVersion || up.Stats.Averages.Score == 99 || up.Corrections == nil {
		t.Fatalf("outdated report recomputed: %+v %v", up, err)
	}
	// Running again must not duplicate reports.
	if ov2, _ := svc.Progress(ctx, userID); len(ov2.Reports) != 2 {
		t.Fatalf("reports duplicated: %d", len(ov2.Reports))
	}
}
