package career

import (
	"math"
	"time"

	"github.com/google/uuid"
)

// One progression engine for every spoken module: the same four scaffolding
// levels, the same flow metrics and the same rules to move up or step back.
// Each module keeps its own level.

const (
	ProgDaily     = "daily"     // Daily Practice
	ProgInterview = "interview" // mock interview per target job
	ProgPitch     = "resume"    // Resume Talk: pitch, experiences, STAR, classic questions
)

// ProgressModules in display order.
var ProgressModules = []string{ProgDaily, ProgInterview, ProgPitch}

func ValidProgressModule(m string) bool {
	for _, x := range ProgressModules {
		if x == m {
			return true
		}
	}
	return false
}

// Scaffolding levels: the support is withdrawn one step at a time.
const (
	LevelFullDraft    = 1 // the whole model answer, to read along
	LevelPartialDraft = 2 // only the start of each sentence and the key words
	LevelAnchors      = 3 // 3-5 word anchors
	LevelNoDraft      = 4 // nothing on screen, like the real situation
	MaxLevel          = LevelNoDraft
)

// FlowSample is one spoken answer in any module, as the engine sees it.
type FlowSample struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Module     string
	Level      int
	Kind       string // main | follow_up (follow-ups never count toward a level)
	SessionKey string // answers of the same interview share one key
	Score      int
	Flow       int
	DurationMs int
	LongPauses int
	CreatedAt  time.Time
}

// ModuleProgress is where the user stands in one module.
type ModuleProgress struct {
	UserID     uuid.UUID
	Module     string
	Level      int       // level being trained now
	Unlocked   int       // highest level reached; any level up to it can be chosen
	LevelSince time.Time // only samples after this count for the current level
	UpdatedAt  time.Time
}

// FlowDay is one day of a module's flow history.
type FlowDay struct {
	Day        time.Time `json:"day"`
	Samples    int       `json:"samples"`
	AvgFlow    int       `json:"avg_flow"`
	AvgScore   int       `json:"avg_score"`
	SpeakingMs int       `json:"speaking_ms"`
	LongPauses int       `json:"long_pauses"`
	MaxLevel   int       `json:"max_level"`
}

// LevelRule is what it takes to leave a level for the next one, measured on
// the most recent RuleWindow main answers given at that level.
type LevelRule struct {
	Sessions        int     // distinct sessions (an interview counts once)
	Days            int     // distinct days — consistency, not one lucky evening
	MinFlow         int     // average flow
	MinScore        int     // average score (content + language)
	MaxPausesPerMin float64 // freezes per minute of speech
	MinSpeakingSec  int     // total speaking time
}

const RuleWindow = 10

var levelRules = map[int]LevelRule{
	LevelFullDraft:    {Sessions: 5, Days: 2, MinFlow: 70, MinScore: 70, MaxPausesPerMin: 2.0, MinSpeakingSec: 180},
	LevelPartialDraft: {Sessions: 5, Days: 2, MinFlow: 72, MinScore: 70, MaxPausesPerMin: 1.5, MinSpeakingSec: 180},
	LevelAnchors:      {Sessions: 6, Days: 3, MinFlow: 75, MinScore: 72, MaxPausesPerMin: 1.0, MinSpeakingSec: 240},
}

// RuleFor returns the rule to leave a level; ok is false at the top level.
func RuleFor(level int) (LevelRule, bool) {
	r, ok := levelRules[level]
	return r, ok
}

// Requirement is one line of "what is missing to move up".
type Requirement struct {
	Key           string  `json:"key"` // sessions | days | flow | score | pauses | speaking
	Current       float64 `json:"current"`
	Target        float64 `json:"target"`
	LowerIsBetter bool    `json:"lower_is_better"`
	Met           bool    `json:"met"`
}

// CheckLevel measures samples (main answers at the level, newest first)
// against the level's rule.
func CheckLevel(level int, samples []FlowSample) (reqs []Requirement, ready bool) {
	rule, ok := RuleFor(level)
	if !ok {
		return []Requirement{}, false
	}
	if len(samples) > RuleWindow {
		samples = samples[:RuleWindow]
	}
	sessions, days := map[string]bool{}, map[string]bool{}
	var flow, score, pauses, ms int
	for _, s := range samples {
		key := s.SessionKey
		if key == "" {
			key = s.ID.String()
		}
		sessions[key] = true
		days[s.CreatedAt.Format("2006-01-02")] = true
		flow += s.Flow
		score += s.Score
		pauses += s.LongPauses
		ms += s.DurationMs
	}
	avg := func(sum int) float64 {
		if len(samples) == 0 {
			return 0
		}
		return math.Round(float64(sum) / float64(len(samples)))
	}
	perMin := 0.0
	if ms > 0 {
		perMin = math.Round(float64(pauses)/(float64(ms)/60000)*10) / 10
	}
	reqs = []Requirement{
		{Key: "sessions", Current: float64(len(sessions)), Target: float64(rule.Sessions)},
		{Key: "days", Current: float64(len(days)), Target: float64(rule.Days)},
		{Key: "flow", Current: avg(flow), Target: float64(rule.MinFlow)},
		{Key: "score", Current: avg(score), Target: float64(rule.MinScore)},
		{Key: "pauses", Current: perMin, Target: rule.MaxPausesPerMin, LowerIsBetter: true},
		{Key: "speaking", Current: math.Round(float64(ms) / 1000), Target: float64(rule.MinSpeakingSec)},
	}
	ready = true
	for i := range reqs {
		r := &reqs[i]
		if r.LowerIsBetter {
			// No timed speech yet means the freeze rate is unknown, not perfect.
			r.Met = ms > 0 && r.Current <= r.Target
		} else {
			r.Met = r.Current >= r.Target
		}
		ready = ready && r.Met
	}
	return reqs, ready
}

// StepDownAdvice suggests going back one level, without penalty, when flow
// collapsed at the current level: the last 3 answers average below 55, or 20+
// points below the user's recent flow one level down.
func StepDownAdvice(level int, atLevel, below []FlowSample) bool {
	if level <= LevelFullDraft || len(atLevel) < 3 {
		return false
	}
	now := avgFlow(atLevel[:3])
	if now < 55 {
		return true
	}
	if len(below) >= 3 {
		n := min(len(below), 5)
		return now <= avgFlow(below[:n])-20
	}
	return false
}

func avgFlow(s []FlowSample) int {
	if len(s) == 0 {
		return 0
	}
	sum := 0
	for _, x := range s {
		sum += x.Flow
	}
	return sum / len(s)
}
