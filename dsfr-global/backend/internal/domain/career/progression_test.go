package career

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func sample(day int, key string, flow, score, ms, pauses int) FlowSample {
	return FlowSample{ID: uuid.New(), SessionKey: key, Flow: flow, Score: score, DurationMs: ms, LongPauses: pauses,
		CreatedAt: time.Date(2026, 12, 20+day, 10, 0, 0, 0, time.UTC)}
}

func TestCheckLevel(t *testing.T) {
	good := []FlowSample{}
	for i := 0; i < 5; i++ {
		good = append(good, sample(i%2, "", 80, 78, 60000, 1))
	}
	reqs, ready := CheckLevel(LevelFullDraft, good)
	if !ready || len(reqs) != 6 {
		t.Fatalf("5 sessions, 2 days, flow 80, 1 freeze/min, 5 min → ready: %+v", reqs)
	}

	// One interview with 5 answers is ONE session, on one day.
	oneInterview := []FlowSample{}
	for i := 0; i < 5; i++ {
		oneInterview = append(oneInterview, sample(0, "interview-1", 90, 90, 60000, 0))
	}
	reqs, ready = CheckLevel(LevelFullDraft, oneInterview)
	if ready || reqs[0].Current != 1 || reqs[0].Met || reqs[1].Met {
		t.Fatalf("one session must not unlock: %+v", reqs)
	}

	// Typed answers: freeze rate unknown → not met, speaking time 0.
	typed := []FlowSample{}
	for i := 0; i < 5; i++ {
		typed = append(typed, sample(i, "", 90, 90, 0, 0))
	}
	reqs, ready = CheckLevel(LevelFullDraft, typed)
	if ready || reqs[4].Met || reqs[5].Met {
		t.Fatalf("untimed answers can't prove fluency: %+v", reqs)
	}

	// Level 3 is stricter: 6 sessions, 3 days, flow 75, ≤1 freeze/min.
	reqs, ready = CheckLevel(LevelAnchors, good)
	if ready || reqs[0].Target != 6 || reqs[1].Target != 3 || reqs[4].Target != 1.0 {
		t.Fatalf("level 3 rule: %+v", reqs)
	}
	if r, _ := CheckLevel(LevelNoDraft, good); len(r) != 0 {
		t.Fatal("no rule above level 4")
	}

	// Only the latest RuleWindow answers count: old bad ones age out.
	mixed := append([]FlowSample{}, good...)
	mixed = append(mixed, good...)
	for i := 0; i < 5; i++ {
		mixed = append(mixed, sample(0, "", 20, 20, 60000, 9))
	}
	if _, ready = CheckLevel(LevelFullDraft, mixed); !ready {
		t.Fatal("answers beyond the window are ignored")
	}
}

func TestStepDownAdvice(t *testing.T) {
	low := []FlowSample{{Flow: 50}, {Flow: 52}, {Flow: 48}}
	if !StepDownAdvice(LevelPartialDraft, low, nil) {
		t.Error("flow below 55 at a new level → suggest going back")
	}
	if StepDownAdvice(LevelFullDraft, low, nil) {
		t.Error("nothing below level 1")
	}
	if StepDownAdvice(LevelPartialDraft, low[:2], nil) {
		t.Error("needs 3 answers before judging")
	}
	drop := []FlowSample{{Flow: 62}, {Flow: 60}, {Flow: 64}}
	below := []FlowSample{{Flow: 85}, {Flow: 88}, {Flow: 84}}
	if !StepDownAdvice(LevelAnchors, drop, below) {
		t.Error("20+ points below the previous level → suggest going back")
	}
	if StepDownAdvice(LevelAnchors, []FlowSample{{Flow: 75}, {Flow: 74}, {Flow: 76}}, below) {
		t.Error("a 10-point dip is normal when support is removed")
	}
}
