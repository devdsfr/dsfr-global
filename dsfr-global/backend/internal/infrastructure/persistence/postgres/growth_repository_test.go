package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

// Runs only against a real database: TEST_DATABASE_URL=postgres://... go test ./...
// It checks that the boot migration is idempotent and that the GAP, coach and
// AI-settings queries work on the real schema.
func TestGrowthRepositoryIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for i := 0; i < 2; i++ { // the API runs it on every boot
		if err := Migrate(ctx, pool); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}

	box, _ := security.NewSecretBox("test")
	repo := NewCareerRepository(pool, box)
	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`,
		userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}
	job := &career.Job{ID: uuid.New(), UserID: userID, Title: "Go Dev", RawText: "Go", IsActive: true}
	if err := repo.CreateJob(ctx, job); err != nil {
		t.Fatal(err)
	}

	// GAP
	if _, err := repo.FindLatestGapAnalysis(ctx, userID, job.ID); err != career.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	gap := &career.GapAnalysis{ID: uuid.New(), UserID: userID, JobID: job.ID,
		Content: career.GapContent{TechnicalScore: 72, Summary: "ok",
			Skills: []career.GapSkill{{Skill: "Go", Status: "strong"}}}}
	if err := repo.SaveGapAnalysis(ctx, gap); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindLatestGapAnalysis(ctx, userID, job.ID)
	if err != nil || got.Content.TechnicalScore != 72 || got.Content.Skills[0].Skill != "Go" {
		t.Fatalf("gap round-trip: %+v %v", got, err)
	}

	// Coach: order and clear
	for _, m := range []career.CoachMessage{{Role: "user", Content: "1"}, {Role: "assistant", Content: "2"}, {Role: "user", Content: "3"}} {
		m.ID, m.UserID = uuid.New(), userID
		if err := repo.SaveCoachMessage(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}
	list, err := repo.ListCoachMessages(ctx, userID, 2)
	if err != nil || len(list) != 2 || list[0].Content != "2" || list[1].Content != "3" {
		t.Fatalf("expected the 2 latest in order, got %+v %v", list, err)
	}
	if err := repo.ClearCoachMessages(ctx, userID); err != nil {
		t.Fatal(err)
	}
	if list, _ := repo.ListCoachMessages(ctx, userID, 10); len(list) != 0 {
		t.Fatalf("clear left %d messages", len(list))
	}

	// DeepSeek accepted by the provider constraint
	if err := repo.UpsertAISettings(ctx, &career.AISettings{UserID: userID, Provider: "deepseek", APIKey: "sk-test"}); err != nil {
		t.Fatalf("deepseek provider rejected: %v", err)
	}

	// Scores expose grammar
	if _, err := repo.ComputeScores(ctx, userID); err != nil {
		t.Fatal(err)
	}
}
