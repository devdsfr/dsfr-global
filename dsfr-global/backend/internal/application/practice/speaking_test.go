package practice

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/persistence/postgres"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

var dailyItem = &career.SpeechItem{Kind: career.SpeechDaily, Module: "daily",
	Script: "Yesterday I finished the payment endpoint and opened the pull request. Today I'm going to fix the review comments and write integration tests. I'm blocked by access to the staging database.",
	Points: []string{"finished the payment endpoint", "fix the review comments", "integration tests", "blocked by staging database access"}}

const fluentUpdate = "Yesterday I finished the payment endpoint and opened a pull request. Today I'm going to fix the review comments and write the integration tests. I'm blocked by access to the staging database."

func TestScoreSpeechFluent(t *testing.T) {
	sc := scoreSpeech("en", dailyItem, AttemptInput{Support: 3, Transcript: fluentUpdate, DurationMs: 15000})
	if sc.Words < 30 || sc.WPM < 110 || sc.WPM > 160 {
		t.Fatalf("words %d wpm %d", sc.Words, sc.WPM)
	}
	if sc.Flow < 95 || sc.Coverage != 100 || sc.Score < 90 {
		t.Fatalf("fluent update should score high: %+v", sc)
	}
	if sc.XP != sc.Score/10*2 && sc.XP != (sc.Score*2+5)/10 {
		t.Logf("xp %d for score %d at free support", sc.XP, sc.Score)
	}
}

func TestScoreSpeechFreezesAndMisses(t *testing.T) {
	sc := scoreSpeech("pt", dailyItem, AttemptInput{Support: 1,
		Transcript: "Yesterday um I is finish the payment endpoint um like and today um the tests", DurationMs: 30000,
		LongPauses: 4, LongestPauseMs: 7000})
	if sc.Flow >= 60 {
		t.Errorf("4 freezes in 30s and fillers must hurt flow: %d", sc.Flow)
	}
	if sc.Coverage >= 75 || len(sc.Missed) == 0 {
		t.Errorf("coverage %d missed %v", sc.Coverage, sc.Missed)
	}
	joined := strings.Join(sc.Tips, " | ")
	for _, want := range []string{"Você travou 4 vez(es)", "Ficou faltando", `Diga "I am"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing tip %q in %s", want, joined)
		}
	}
}

func TestScoreSpeechFollowUpAndPitch(t *testing.T) {
	fu := scoreSpeech("en", dailyItem, AttemptInput{Support: 3, Kind: "follow_up", Transcript: fluentUpdate, DurationMs: 15000})
	if fu.Coverage != -1 || fu.XP >= scoreSpeech("en", dailyItem, AttemptInput{Support: 3, Transcript: fluentUpdate, DurationMs: 15000}).XP {
		t.Errorf("follow-up: no coverage, smaller XP: %+v", fu)
	}
	pitch := &career.SpeechItem{Kind: career.SpeechPitch, Script: fluentUpdate}
	short := scoreSpeech("en", pitch, AttemptInput{Support: 1, Transcript: fluentUpdate, DurationMs: 20000})
	if !strings.Contains(strings.Join(short.Tips, " "), "aim for 60-90s") {
		t.Errorf("a 20s pitch needs the duration tip: %v", short.Tips)
	}
	empty := scoreSpeech("en", dailyItem, AttemptInput{Support: 1, Transcript: "hello", DurationMs: 3000})
	if empty.Score != 0 || empty.Flow != 0 {
		t.Errorf("nearly empty recording must score 0: %+v", empty)
	}
}

func TestProgressAndSuggestion(t *testing.T) {
	it := &career.SpeechItem{Level: 1}
	if u, _ := progress(it, 1, 70); u || it.Level != 1 {
		t.Fatal("70 does not unlock")
	}
	if u, _ := progress(it, 1, 80); !u || it.Level != 2 {
		t.Fatal("80 at script unlocks keywords")
	}
	if u, _ := progress(it, 1, 90); u || it.Level != 2 {
		t.Fatal("passing an already-passed level changes nothing")
	}
	if _, m := progress(it, 3, 85); !m || it.Level != career.LevelMastered {
		t.Fatal("85 with no support masters the item")
	}
	att := func(s, score int) career.SpeechAttempt { return career.SpeechAttempt{Support: s, Score: score} }
	if suggestSupport(nil) != 1 {
		t.Error("start with the script")
	}
	if suggestSupport([]career.SpeechAttempt{att(1, 80), att(1, 78), att(1, 90)}) != 2 {
		t.Error("3 good script attempts → keywords")
	}
	if suggestSupport([]career.SpeechAttempt{att(1, 80), att(1, 60), att(1, 70)}) != 1 {
		t.Error("average below 75 stays")
	}
}

func TestBuildSpeechStats(t *testing.T) {
	loc := time.UTC
	today := time.Date(2026, 12, 29, 0, 0, 0, 0, loc)
	day := func(offset, attempts, score, ms, pauses int) career.SpeechDayStat {
		return career.SpeechDayStat{Day: today.AddDate(0, 0, -offset), Attempts: attempts, AvgScore: score, AvgFlow: score,
			SpeakingMs: ms, LongPauses: pauses, XP: attempts * 10}
	}
	st := buildSpeechStats([]career.SpeechDayStat{day(10, 2, 50, 120000, 8), day(2, 3, 70, 180000, 3), day(1, 3, 80, 180000, 2), day(0, 2, 90, 120000, 0)}, today, 28)
	if st.Streak != 3 || st.XPTotal != 100 || len(st.Days) != 4 {
		t.Fatalf("streak/xp/days: %+v", st)
	}
	if st.ThisWeek.Attempts != 8 || st.LastWeek.Attempts != 2 || st.ThisWeek.PausesPerMin != 0.6 || st.LastWeek.PausesPerMin != 4.0 {
		t.Fatalf("weeks: %+v / %+v", st.ThisWeek, st.LastWeek)
	}
	gap := buildSpeechStats([]career.SpeechDayStat{day(1, 1, 80, 60000, 0), day(3, 1, 80, 60000, 0)}, today, 28)
	if gap.Streak != 1 {
		t.Errorf("yesterday only → streak 1, got %d", gap.Streak)
	}
}

func TestPromptsKeepTheRules(t *testing.T) {
	d := buildDailyPrompt([]*career.SpeechItem{{Team: "Sefaz", NotesPT: "terminei o endpoint de pagamento"}})
	for _, want := range []string{`DAILY "Sefaz"`, "never invent", "Yesterday I", "follow_ups"} {
		if !strings.Contains(d, want) {
			t.Errorf("daily prompt missing %q", want)
		}
	}
	r := buildResumeTalkPrompt("Java developer at Acme", 3)
	for _, want := range []string{"60 to 90 seconds", "STAR", "NEVER invent", "international company", "conflict"} {
		if !strings.Contains(r, want) {
			t.Errorf("resume prompt missing %q", want)
		}
	}
	if c := matchCoach([]dailyCoach{{Team: "zup"}, {Team: "Sefaz"}}, "Zup", 1); c == nil || c.Team != "zup" {
		t.Error("coach matched by name, case-insensitive")
	}
}

// TEST_DATABASE_URL=postgres://... go test -run Integration ./internal/application/practice/
func TestSpeakingIntegration(t *testing.T) {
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
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`,
		userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}

	// Teams default, then renamed.
	teams, _ := svc.DailyTeams(ctx, userID)
	if len(teams) != 3 || teams[0] != "Daily 1" {
		t.Fatalf("default teams: %v", teams)
	}
	teams, err = svc.SaveDailyTeams(ctx, userID, DailyTeamsInput{Teams: []string{"Sefaz", " Rchl ", "Zup", "zup"}})
	if err != nil || len(teams) != 3 || teams[1] != "Rchl" {
		t.Fatalf("rename: %v %v", teams, err)
	}

	// Notes for two dailies; the third stays empty and is not stored.
	in := DailyNotesInput{}
	in.Notes = append(in.Notes, struct {
		Team    string `json:"team" binding:"required,max=40"`
		NotesPT string `json:"notes_pt" binding:"max=3000"`
	}{"Sefaz", "terminei o endpoint de pagamento; hoje testes; bloqueio: acesso ao banco de staging"},
		struct {
			Team    string `json:"team" binding:"required,max=40"`
			NotesPT string `json:"notes_pt" binding:"max=3000"`
		}{"Rchl", "revisei PRs"},
		struct {
			Team    string `json:"team" binding:"required,max=40"`
			NotesPT string `json:"notes_pt" binding:"max=3000"`
		}{"Zup", ""})
	day, err := svc.SaveDailyNotes(ctx, userID, "2026-12-29", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Items) != 2 || day.Prepared || day.SuggestedSupport != 1 {
		t.Fatalf("day: %+v", day)
	}

	// Simulate "prepare" by writing the English version, then train.
	itID, _ := uuid.Parse(day.Items[0].ID)
	it, _ := repo.FindSpeechItem(ctx, userID, itID)
	it.Script, it.Points = dailyItem.Script, dailyItem.Points
	if err := repo.UpdateSpeechItem(ctx, it); err != nil {
		t.Fatal(err)
	}
	out, err := svc.RecordAttempt(ctx, userID, itID, AttemptInput{Support: 1, Transcript: fluentUpdate, DurationMs: 15000})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Unlocked || out.Item.Level != 2 || out.Item.Attempts != 1 || out.Attempt.XP == 0 {
		t.Fatalf("first good attempt should unlock keywords: %+v", out)
	}
	if _, err := svc.RecordAttempt(ctx, userID, itID, AttemptInput{Support: 3, Kind: "follow_up", Prompt: "When will it be done?",
		Transcript: "I think it will be done by Friday if I get access to staging tomorrow.", DurationMs: 6000}); err != nil {
		t.Fatal(err)
	}
	list, _ := svc.ListAttempts(ctx, userID, itID)
	if len(list) != 2 || list[0].Kind != "follow_up" || list[0].Coverage != -1 {
		t.Fatalf("attempts: %+v", list)
	}
	if again, _ := repo.FindSpeechItem(ctx, userID, itID); again.Attempts != 1 {
		t.Fatal("follow-ups do not count as attempts of the item")
	}

	// Changing the notes drops the stale English version.
	in.Notes[0].NotesPT = "outra coisa"
	day, _ = svc.SaveDailyNotes(ctx, userID, "2026-12-29", in)
	if day.Items[0].Script != "" || day.Items[0].Attempts != 1 {
		t.Fatalf("edited notes must clear the script but keep progress: %+v", day.Items[0])
	}

	hist, _ := svc.DailyHistory(ctx, userID)
	if len(hist) != 1 || hist[0].Entries != 2 || hist[0].Practiced != 1 {
		t.Fatalf("history: %+v", hist)
	}
	st, err := svc.SpeechStats(ctx, userID, "daily", "America/Sao_Paulo", 28)
	if err != nil || st.Streak != 1 || st.ThisWeek.Attempts != 2 || st.XPTotal == 0 {
		t.Fatalf("stats: %+v %v", st, err)
	}

	// Resume Talk: a STAR story from notes, edited, then deleted.
	star, err := svc.CreateResumeItem(ctx, userID, SpeechItemInput{Kind: "star", Title: "DSFR Global", NotesPT: "criei uma plataforma"})
	if err != nil || star.Prompt != starPrompt || star.Level != 1 {
		t.Fatalf("star: %+v %v", star, err)
	}
	script := "I built a platform to practice interviews."
	starID, _ := uuid.Parse(star.ID)
	upd, err := svc.UpdateSpeechItem(ctx, userID, starID, SpeechItemInput{NotesPT: "criei uma plataforma", Script: &script})
	if err != nil || upd.Script != script {
		t.Fatalf("update: %+v %v", upd, err)
	}
	rt, _ := svc.ResumeTalk(ctx, userID)
	if len(rt.Stars) != 1 || rt.HasResume {
		t.Fatalf("resume talk: %+v", rt)
	}
	if err := svc.DeleteSpeechItem(ctx, userID, starID); err != nil {
		t.Fatal(err)
	}
}
