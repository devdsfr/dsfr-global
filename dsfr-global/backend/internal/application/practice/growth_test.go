package practice

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func TestOverallFitIgnoresUnmeasuredLanguage(t *testing.T) {
	if got := overallFit(80, LinguisticFit{}); got != 80 {
		t.Fatalf("unmeasured language must not drag the score: got %d", got)
	}
	if got := overallFit(80, LinguisticFit{Measured: true, Score: 50}); got != 68 {
		t.Fatalf("60/40 blend of 80 and 50 = 68, got %d", got)
	}
}

func TestParseGapNormalizes(t *testing.T) {
	raw := "```json\n{\"technical_score\":140,\"summary\":\"ok\",\"skills\":[{\"skill\":\"Go\",\"status\":\"MET\"},{\"skill\":\"K8s\",\"status\":\"??\"}],\"missing_technologies\":[{\"name\":\"Kafka\",\"importance\":\"high\"}]}\n```"
	c, err := parseGapContent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if c.TechnicalScore != 100 {
		t.Errorf("score not clamped: %d", c.TechnicalScore)
	}
	if c.Skills[0].Status != "strong" || c.Skills[1].Status != "missing" {
		t.Errorf("statuses not normalized: %+v", c.Skills)
	}
	if c.MissingTechnologies[0].Importance != "nice" {
		t.Errorf("unknown importance should become nice")
	}
	if c.Vocabulary == nil || c.SoftSkills == nil || c.ActionPlan == nil {
		t.Errorf("nil slices would reach the frontend as null")
	}
	if _, err := parseGapContent(`{"technical_score":50,"skills":[]}`); err == nil {
		t.Errorf("an analysis without skills must be rejected")
	}
}

func TestJourneySetupFirst(t *testing.T) {
	j := buildJourney(journeyInput{})
	if j.Stages[0].Status != "current" || j.Progress != 0 {
		t.Fatalf("setup should be the current stage: %+v", j.Stages[0])
	}
	if len(j.Missions) != 3 {
		t.Fatalf("expected the three setup missions, got %+v", j.Missions)
	}
	for _, m := range j.Missions {
		if m.Kind != "setup" {
			t.Errorf("only setup missions before setup is done, got %s", m.ID)
		}
	}
}

func TestJourneyNeverSuggestsMasteredTopics(t *testing.T) {
	job := &career.Job{ID: uuid.New(), Title: "Go Dev", IsActive: true, ResumeScore: 8.5}
	in := journeyInput{
		HasResume: true, HasJobs: true, AIReady: true, ActiveJob: job,
		Scores: career.Scores{AnswersPracticed: 10, SessionsPracticed: 4, Interview: 75,
			Speaking: 80, Grammar: 55, TechnicalCommunication: 78},
		Topics: []career.TopicScore{
			{Topic: "testing", Label: "Testing", Answers: 3, AverageContent: 40},
			{Topic: "apis", Label: "APIs & REST", Answers: 4, AverageContent: 90},
		},
		Gap: &career.GapAnalysis{Content: career.GapContent{TechnicalScore: 70,
			MissingTechnologies: []career.GapTechnology{{Name: "Kafka", Importance: "must", HowToClose: "Build a small consumer"}}}},
	}
	j := buildJourney(in)

	ids := []string{}
	for _, m := range j.Missions {
		ids = append(ids, m.ID)
		if m.ID == "drill-apis" {
			t.Errorf("mastered topic suggested again")
		}
	}
	joined := strings.Join(ids, ",")
	for _, want := range []string{"drill-testing", "english-grammar", "study-kafka", "prep"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing mission %s in %s", want, joined)
		}
	}
	if ids[0] != "drill-testing" {
		t.Errorf("weakest topic should come first, got %s", ids[0])
	}
	if len(j.Mastered) != 1 || j.Mastered[0].Topic != "apis" {
		t.Errorf("mastered = %+v", j.Mastered)
	}
	if j.Missions[0].Query["topics"] != "testing" || j.Missions[0].Query["job"] != job.ID.String() {
		t.Errorf("drill link should preselect topic and job: %+v", j.Missions[0].Query)
	}
	// setup, resume, gap and practice are done → current is "topics".
	for _, st := range j.Stages {
		if st.ID == "topics" && st.Status != "current" {
			t.Errorf("topics should be current, got %s", st.Status)
		}
	}
	if j.Progress != 57 {
		t.Errorf("4 of 7 stages = 57%%, got %d", j.Progress)
	}
	if len(j.Missions) > maxMissions {
		t.Errorf("too many missions: %d", len(j.Missions))
	}
}

func TestCoachPromptCarriesProfileAndHistory(t *testing.T) {
	p := buildCoachPrompt("Target job: Go Dev at ACME", []career.CoachMessage{
		{Role: "user", Content: "oi"}, {Role: "assistant", Content: "Olá!"},
	}, "como me preparo?")
	for _, want := range []string{"Target job: Go Dev at ACME", "Candidate: oi", "Coach: Olá!", "Candidate: como me preparo?", "SAME language", "covert assistance"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

func TestSlug(t *testing.T) {
	if got := slug("Spring Boot 3.x"); got != "spring-boot-3-x" {
		t.Errorf("got %q", got)
	}
}

func TestJourneyLanguage(t *testing.T) {
	pt := buildJourney(journeyInput{Lang: "pt"})
	en := buildJourney(journeyInput{Lang: "en"})
	if pt.Stages[0].Title != "Configure seu perfil" || en.Stages[0].Title != "Set up your profile" {
		t.Errorf("stage titles: %q / %q", pt.Stages[0].Title, en.Stages[0].Title)
	}
	if !strings.Contains(pt.Stages[0].Detail, "currículo") {
		t.Errorf("setup detail should be Portuguese: %q", pt.Stages[0].Detail)
	}
}

func TestLanguageRule(t *testing.T) {
	ctx := context.Background()
	if languageRule(WithLang(ctx, "en")) != "" {
		t.Error("English needs no extra rule")
	}
	if r := languageRule(WithLang(ctx, "pt-BR")); !strings.Contains(r, "Brazilian Portuguese") || !strings.Contains(r, "Keep in ENGLISH") {
		t.Errorf("pt rule: %q", r)
	}
	if langFrom(ctx) != "pt" {
		t.Error("default language is Portuguese")
	}
}
