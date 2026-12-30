package practice

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/persistence/postgres"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

func TestProgressionIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := WithLang(context.Background(), "pt")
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
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`, userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}

	all, err := svc.Progression(ctx, userID)
	if err != nil || len(all) != 3 || all[0].Module != "daily" || all[1].Module != "interview" || all[2].Module != "resume" {
		t.Fatalf("three modules: %+v %v", all, err)
	}
	if all[0].Level != 1 || all[0].NextLevel != 2 || len(all[0].Requirements) != 6 {
		t.Fatalf("fresh module: %+v", all[0])
	}

	// Four good daily answers over two days: not yet (5 sessions needed).
	at := func(daysAgo int) time.Time {
		return time.Now().UTC().Add(-time.Duration(daysAgo)*24*time.Hour - time.Hour)
	}
	good := func(daysAgo int) career.FlowSample {
		return career.FlowSample{ID: uuid.New(), Level: 1, Kind: "main", Score: 82, Flow: 84, DurationMs: 45000, LongPauses: 0, CreatedAt: at(daysAgo)}
	}
	v, err := svc.recordFlow(ctx, userID, "daily", []career.FlowSample{good(1), good(1), good(0), good(0)})
	if err != nil || v.Event != nil || v.SamplesAtLevel != 4 || v.Requirements[0].Met {
		t.Fatalf("4 of 5: %+v %v", v, err)
	}
	// A follow-up never counts toward the level.
	fu := good(0)
	fu.Kind = "follow_up"
	if v, _ = svc.recordFlow(ctx, userID, "daily", []career.FlowSample{fu}); v.Event != nil || v.SamplesAtLevel != 4 {
		t.Fatalf("follow-up counted: %+v", v)
	}
	// The fifth answer unlocks level 2, automatically, with an event to celebrate.
	v, err = svc.recordFlow(ctx, userID, "daily", []career.FlowSample{good(0)})
	if err != nil || v.Event == nil || !v.Event.LevelUp || !v.Event.NewUnlock || v.Event.From != 1 || v.Event.To != 2 ||
		v.Level != 2 || v.Unlocked != 2 || v.SamplesAtLevel != 0 {
		t.Fatalf("level up: %+v %+v %v", v, v.Event, err)
	}
	// Other modules keep their own level.
	if iv, _ := svc.ModuleProgression(ctx, userID, "interview"); iv.Level != 1 {
		t.Fatalf("interview level is separate: %+v", iv)
	}

	// Flow collapses at level 2 → suggest stepping back, no penalty.
	bad := func() career.FlowSample {
		return career.FlowSample{ID: uuid.New(), Level: 2, Kind: "main", Score: 50, Flow: 45, DurationMs: 30000, LongPauses: 4, CreatedAt: time.Now().UTC()}
	}
	v, _ = svc.recordFlow(ctx, userID, "daily", []career.FlowSample{bad(), bad(), bad()})
	if !v.StepDown || v.Level != 2 {
		t.Fatalf("step-down suggestion: %+v", v)
	}
	// Going back keeps level 2 unlocked; level 3 is still locked.
	v, err = svc.SetModuleLevel(ctx, userID, "daily", SetLevelInput{Level: 1})
	if err != nil || v.Level != 1 || v.Unlocked != 2 || v.StepDown || v.Event != nil {
		t.Fatalf("manual back: %+v %v", v, err)
	}
	var locked *LevelLockedError
	if _, err = svc.SetModuleLevel(ctx, userID, "daily", SetLevelInput{Level: 3}); !errors.As(err, &locked) {
		t.Fatalf("level 3 must be locked, got %v", err)
	}
	if v, _ = svc.SetModuleLevel(ctx, userID, "daily", SetLevelInput{Level: 2}); v.Level != 2 || v.SamplesAtLevel != 0 {
		t.Fatalf("climb back up whenever wanted; fresh window: %+v", v)
	}

	h, err := svc.FlowHistory(ctx, userID, "daily", "America/Sao_Paulo", 30)
	if err != nil || len(h.Days) < 2 {
		t.Fatalf("history by day: %+v %v", h, err)
	}
	last := h.Days[len(h.Days)-1]
	if last.MaxLevel != 2 || last.Samples < 3 {
		t.Fatalf("today's history: %+v", last)
	}

	// Interview: a timed session at level 1 records one sample per answer (one
	// session) and grades follow-ups apart.
	job := &career.Job{ID: uuid.New(), UserID: userID, Title: "Backend Engineer", RawText: "Go"}
	if err := repo.CreateJob(ctx, job); err != nil {
		t.Fatal(err)
	}
	iv := &career.Interview{ID: uuid.New(), UserID: userID, JobID: job.ID, Level: "intermediate", Turns: []career.InterviewTurn{
		{Interviewer: "Tell me about yourself.", Answer: "I am a backend engineer working with Java and Go on microservices.", ExpectedPoints: []string{"backend engineer", "Java and Go"}},
		{Interviewer: "Why us?", Answer: "Because your platform team works on observability at scale."},
	}, CreatedAt: time.Now().UTC()}
	if err := repo.SaveInterview(ctx, iv); err != nil {
		t.Fatal(err)
	}
	rep, err := svc.ScoreSession(ctx, userID, ScoreSessionInput{InterviewID: iv.ID.String(), Level: 1,
		Answers: []SessionAnswerInput{
			{TurnIndex: 0, Transcript: "I am a backend engineer working with Java and Go on microservices.", DurationMs: 5000},
			{TurnIndex: 1, Transcript: "Because um your platform team works on observability at scale.", DurationMs: 9000, LongPauses: 2, LongestPauseMs: 3000},
		},
		FollowUps: []FollowUpAnswerInput{{TurnIndex: 0, Question: "Can you give me a concrete example?", Transcript: "Sure, last year I split a monolith into five services.", DurationMs: 4500}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Answers[0].Flow < 80 || rep.Answers[1].Flow >= rep.Answers[0].Flow || rep.Answers[1].LongPauses != 2 || rep.Flow == 0 {
		t.Fatalf("timed flow per answer: %+v", rep.Answers)
	}
	if len(rep.FollowUps) != 1 || rep.FollowUps[0].Score == 0 || rep.FollowUps[0].Question == "" {
		t.Fatalf("follow-up graded: %+v", rep.FollowUps)
	}
	if rep.Progression == nil || rep.Progression.Module != "interview" || rep.Progression.SamplesAtLevel != 2 ||
		rep.Progression.Requirements[0].Current != 1 {
		t.Fatalf("2 answers, 1 session at level 1: %+v", rep.Progression)
	}
}
