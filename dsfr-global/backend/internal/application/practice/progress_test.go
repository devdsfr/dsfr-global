package practice

import (
	"strings"
	"testing"
	"time"

	"github.com/dsfr-global/backend/internal/domain/career"
)

func TestCounter(t *testing.T) {
	c := counterFor(7, nil, true)
	if c.InCycle != 7 || c.NextIn != 3 || c.JustCompleted {
		t.Fatalf("7 done: %+v", c)
	}
	c = counterFor(20, []career.ProgressReport{{}, {}}, true)
	if c.InCycle != 0 || c.NextIn != 10 || !c.JustCompleted {
		t.Fatalf("20th interview closes a cycle: %+v", c)
	}
	if counterFor(20, nil, false).JustCompleted {
		t.Fatal("only the scoring response celebrates")
	}
	if counterFor(0, nil, true).JustCompleted {
		t.Fatal("zero interviews is not a completed cycle")
	}
}

func TestClassifyTip(t *testing.T) {
	cases := map[string]string{
		`Say "I am", never "I is".`:                               "grammar",
		"Too short — you said 12 words, aim for around 60.":       "length",
		"Cut filler words (um, like, basically) — pause instead.": "fluency",
	}
	for tip, want := range cases {
		if cat, _, ok := classifyTip(tip); !ok || cat != want {
			t.Errorf("%q → %q, %v", tip, cat, ok)
		}
	}
	for _, skip := range []string{"Missing from your answer: caching.", "Solid answer — you covered the key points clearly."} {
		if _, _, ok := classifyTip(skip); ok {
			t.Errorf("%q should not be a recurring issue", skip)
		}
	}
	// Numbers differ per answer but must count as one issue.
	_, a, _ := classifyTip("Too short — you said 12 words, aim for around 60.")
	_, b, _ := classifyTip("Too short — you said 30 words, aim for around 80.")
	if a != b {
		t.Errorf("length tips not folded: %q vs %q", a, b)
	}
}

func TestBuildReportStats(t *testing.T) {
	sessions := make([]career.PracticeSession, 10)
	for i := range sessions {
		sessions[i] = career.PracticeSession{Score: 60 + i, CreatedAt: time.Date(2026, 12, i+1, 10, 0, 0, 0, time.UTC)}
	}
	ev := func(score, content int, topic, transcript string, tips, missed []string) career.EvaluationDetail {
		return career.EvaluationDetail{AnswerEvaluation: career.AnswerEvaluation{
			Score: score, Fluency: score, Grammar: score, Vocabulary: score, Content: content, Topic: topic,
			Transcript: transcript, Tips: tips, Missed: missed, Covered: []string{"x"}}, Question: "Q"}
	}
	evals := []career.EvaluationDetail{
		ev(40, 30, "testing", "I is working with unit tests every day in my team", []string{`Say "I am", never "I is".`}, []string{"Mocking"}),
		ev(90, 95, "apis", "We designed versioned REST endpoints with idempotent retries", nil, nil),
		ev(55, 50, "testing", "I is responsible for the integration tests of payments", []string{`Say "I am", never "I is".`, "Too short — you said 9 words, aim for around 60."}, []string{"mocking", "Coverage goals"}),
		ev(70, 0, "", "ok", nil, nil),
	}
	evals[3].Covered = nil // no rubric: must not drag content down

	prev := &career.DimScores{Score: 50}
	st := buildReportStats(sessions, evals, prev)

	if st.Sessions != 10 || st.Answers != 4 || len(st.Trend) != 10 {
		t.Fatalf("counts: %+v", st)
	}
	if st.Averages.Score != 63 || st.Averages.Content != 58 {
		t.Errorf("averages: %+v (content ignores no-rubric answers)", st.Averages)
	}
	if st.RecurringIssues[0].Count != 2 || st.RecurringIssues[0].Category != "grammar" {
		t.Errorf("recurring: %+v", st.RecurringIssues)
	}
	if st.MissedPoints[0].Count != 2 || !strings.EqualFold(st.MissedPoints[0].Point, "mocking") {
		t.Errorf("missed points not merged case-insensitively: %+v", st.MissedPoints)
	}
	if st.Topics[0].Topic != "testing" {
		t.Errorf("weakest topic first: %+v", st.Topics)
	}
	if st.Worst.Score != 40 || st.Best.Score != 90 {
		t.Errorf("best/worst: %+v / %+v", st.Best, st.Worst)
	}
	if len(st.Weakest) != 3 { // "ok" is too short to quote
		t.Errorf("weakest = %d", len(st.Weakest))
	}
	if st.Previous.Score != 50 {
		t.Errorf("previous lost")
	}
	if !strings.Contains(buildCorrectionsPrompt(&st), "I is working with unit tests") {
		t.Errorf("prompt must quote the weak answers")
	}
}

func TestParseCorrections(t *testing.T) {
	c, err := parseCorrections("```json\n{\"summary\":\"Better.\",\"corrections\":[{\"question\":\"Q\",\"you_said\":\"I is\",\"corrected\":\"I am\"}]}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if c.Corrections[0].Errors == nil || c.Tips == nil || c.FocusNext == nil {
		t.Error("nil slices would reach the frontend as null")
	}
	if _, err := parseCorrections(`{"tips":[]}`); err == nil {
		t.Error("empty report must be rejected")
	}
}

func TestIssueTipsAllTranslated(t *testing.T) {
	for _, r := range grammarRules {
		if issueTipPT(r.tip) == r.tip {
			t.Errorf("grammar tip without Portuguese: %q", r.tip)
		}
	}
	for _, tip := range []string{"Too short — you said 9 words, aim for around 60.", "Slightly short — add one more sentence of detail.",
		"Too long — tighten the answer, interviewers value directness.", "Cut filler words (um, like, basically) — pause instead.",
		"You repeated words while thinking — slow down slightly."} {
		_, label, _ := classifyTip(tip)
		if issueTipPT(label) == label {
			t.Errorf("issue label without Portuguese: %q", label)
		}
	}
}
