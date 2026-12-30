package practice

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/persistence/postgres"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

// scriptedLLM answers each prompt by its shape, like the real model would.
type scriptedLLM struct{ calls *[]string }

func (f scriptedLLM) Configured() bool { return true }
func (f scriptedLLM) Complete(_ context.Context, prompt string, _ int) (string, error) {
	*f.calls = append(*f.calls, prompt)
	switch {
	case strings.Contains(prompt, `"dailies"`):
		return "```json\n" + `{"dailies":[
		 {"team":"Sefaz","yesterday":"Yesterday I finished the payment endpoint.","today":"Today I'm going to write the integration tests.","blockers":"I'm blocked by access to the staging database.",
		  "points":["payment endpoint","integration tests","staging access"],"phrases":[{"pt":"subir pra homologação","en":"deploy to staging"}],"follow_ups":["When will it be done?","Who can give you access?"]},
		 {"team":"rchl","yesterday":"Yesterday I reviewed two pull requests.","today":"Today I'm going to pair with Ana.","blockers":"No blockers on my side.",
		  "points":["reviewed pull requests"],"phrases":[],"follow_ups":["Anything risky in those PRs?"]}]}` + "\n```", nil
	case strings.Contains(prompt, "60 to 90 seconds"):
		return `{"pitch":{"title":"Base pitch","prompt":"Tell me about yourself.","script":"I'm Daniel, a Java backend engineer...","points":["Java","microservices"],"follow_ups":["Why now?"]},
		 "experiences":[{"title":"Sefaz","prompt":"Walk me through your work at Sefaz.","script":"At Sefaz I...","points":["tax platform"],"follow_ups":[]}],
		 "stars":[{"title":"DSFR Global","prompt":"Tell me about a project you're proud of.","script":"Situation... Task... Action... Result...","points":["built it"],"follow_ups":[]},
		          {"title":"DSFR Finance","prompt":"","script":"S T A R","points":[],"follow_ups":[]},
		          {"title":"Incident at Zup","prompt":"","script":"S T A R","points":[],"follow_ups":[]}],
		 "questions":[{"title":"Why do you want to work for an international company?","prompt":"Why do you want to work for an international company?","script":"Because...","points":[],"follow_ups":[]}]}`, nil
	case strings.Contains(prompt, "TARGET JOB") || strings.Contains(prompt, "Target job"):
		return `{"title":"x","prompt":"Tell me about yourself.","script":"I'm a Go engineer who loves observability.","points":["Go","observability"],"follow_ups":["Why us?"]}`, nil
	default:
		return `{"script":"I built a platform to train interviews.","points":["platform"],"follow_ups":["What was hard?"],"corrected":"I built it.","errors":[{"wrong":"I builded","right":"I built","why":"irregular verb"}],"tip":"Watch irregular verbs."}`, nil
	}
}

func TestSpeakingAIIntegration(t *testing.T) {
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
	var calls []string
	svc := &Service{repo: repo, llm: scriptedLLM{&calls}}
	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`, userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}

	// Daily: two notes → one AI call → both English versions; second prepare is free.
	_, _ = svc.SaveDailyTeams(ctx, userID, DailyTeamsInput{Teams: []string{"Sefaz", "Rchl", "Zup"}})
	in := DailyNotesInput{}
	for _, n := range [][2]string{{"Sefaz", "terminei o endpoint; hoje testes; bloqueio staging"}, {"Rchl", "revisei 2 PRs, hoje pareio com a Ana"}} {
		in.Notes = append(in.Notes, struct {
			Team    string `json:"team" binding:"required,max=40"`
			NotesPT string `json:"notes_pt" binding:"max=3000"`
		}{n[0], n[1]})
	}
	if _, err := svc.SaveDailyNotes(ctx, userID, "2026-12-28", in); err != nil {
		t.Fatal(err)
	}
	day, err := svc.PrepareDaily(ctx, userID, "2026-12-28", false)
	if err != nil {
		t.Fatal(err)
	}
	if !day.Prepared || len(day.Items) != 2 || len(calls) != 1 {
		t.Fatalf("prepare: prepared=%v items=%d calls=%d", day.Prepared, len(day.Items), len(calls))
	}
	sefaz, rchl := day.Items[0], day.Items[1]
	if !strings.HasPrefix(sefaz.Script, "Yesterday I finished") || len(sefaz.FollowUps) != 2 || sefaz.Phrases[0].EN != "deploy to staging" {
		t.Fatalf("sefaz: %+v", sefaz)
	}
	if !strings.Contains(rchl.Script, "pair with Ana") {
		t.Fatalf("rchl matched case-insensitively: %+v", rchl)
	}
	if _, err := svc.PrepareDaily(ctx, userID, "2026-12-28", false); err != nil || len(calls) != 1 {
		t.Fatalf("already prepared: no new AI call (calls=%d, %v)", len(calls), err)
	}

	// Attempt + AI correction is stored on the attempt.
	id, _ := uuid.Parse(sefaz.ID)
	out, err := svc.RecordAttempt(ctx, userID, id, AttemptInput{Support: 2, Transcript: "Yesterday I finish the payment endpoint and today I write tests, I'm blocked by staging", DurationMs: 9000})
	if err != nil {
		t.Fatal(err)
	}
	aid, _ := uuid.Parse(out.Attempt.ID)
	fixed, err := svc.CorrectAttempt(ctx, userID, aid)
	if err != nil || fixed.Correction == nil || fixed.Correction.Errors[0].Right != "I built" {
		t.Fatalf("correction: %+v %v", fixed, err)
	}
	if again, _ := svc.ListAttempts(ctx, userID, id); again[0].Correction == nil {
		t.Fatal("correction must be persisted")
	}

	// Resume Talk: needs a résumé, generates every section once, never twice.
	if _, err := svc.GenerateResumeTalk(ctx, userID); err == nil {
		t.Fatal("no résumé → error")
	}
	if err := repo.UpsertResume(ctx, &career.Resume{ID: uuid.New(), UserID: userID, Headline: "Java dev", RawText: "Java developer at Sefaz, Rchl and Zup. ADS + postgraduate."}); err != nil {
		t.Fatal(err)
	}
	rt, err := svc.GenerateResumeTalk(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rt.Pitches) != 1 || len(rt.Experiences) != 1 || len(rt.Stars) != 3 || len(rt.Questions) < 4 {
		t.Fatalf("generated: %d pitches %d exp %d stars %d questions", len(rt.Pitches), len(rt.Experiences), len(rt.Stars), len(rt.Questions))
	}
	if rt.Pitches[0].TargetMinSec != 60 || rt.Pitches[0].TargetMaxSec != 90 {
		t.Fatalf("pitch target: %+v", rt.Pitches[0])
	}
	rt2, _ := svc.GenerateResumeTalk(ctx, userID)
	if len(rt2.Stars) != 3 || len(rt2.Pitches) != 1 || len(rt2.Questions) != len(rt.Questions) {
		t.Fatalf("second generation must not duplicate: %+v", rt2)
	}

	// Pitch per target job, updated in place on the second call.
	job := &career.Job{ID: uuid.New(), UserID: userID, Title: "Senior Go Engineer", Company: "Acme", RawText: "Go, observability"}
	if err := repo.CreateJob(ctx, job); err != nil {
		t.Fatal(err)
	}
	p1, err := svc.PitchForJob(ctx, userID, PitchForJobInput{JobID: job.ID.String()})
	if err != nil || p1.JobID != job.ID.String() || !strings.Contains(p1.Title, "Senior Go Engineer") || p1.Script == "" {
		t.Fatalf("job pitch: %+v %v", p1, err)
	}
	p2, _ := svc.PitchForJob(ctx, userID, PitchForJobInput{JobID: job.ID.String()})
	rt3, _ := svc.ResumeTalk(ctx, userID)
	if p2.ID != p1.ID || len(rt3.Pitches) != 2 || rt3.Pitches[0].JobID != "" {
		t.Fatalf("job pitch updated in place, base first: %+v", rt3.Pitches)
	}

	// A STAR story from Portuguese notes, rewritten by the AI.
	star, _ := svc.CreateResumeItem(ctx, userID, SpeechItemInput{Kind: "star", Title: "Observability", NotesPT: "reduzi o MTTR com tracing"})
	sid, _ := uuid.Parse(star.ID)
	rw, err := svc.RewriteFromNotes(ctx, userID, sid)
	if err != nil || rw.Script != "I built a platform to train interviews." || len(rw.FollowUps) != 1 {
		t.Fatalf("rewrite: %+v %v", rw, err)
	}
	if len(calls) != 6 {
		t.Errorf("AI calls: want 6 (daily, correction, resume once, job pitch ×2, rewrite), got %d", len(calls))
	}
}
