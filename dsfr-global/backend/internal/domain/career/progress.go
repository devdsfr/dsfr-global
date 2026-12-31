package career

import (
	"time"

	"github.com/google/uuid"
)

// ReportCycleSize is how many completed mock interviews make one progress
// report.
const ReportCycleSize = 10

// DimScores are the average scores of a set of answers.
type DimScores struct {
	Score      int `json:"score"`
	Fluency    int `json:"fluency"`
	Grammar    int `json:"grammar"`
	Vocabulary int `json:"vocabulary"`
	Content    int `json:"content"`
}

// SessionPoint is one interview of the cycle, for the evolution chart.
type SessionPoint struct {
	Date     time.Time `json:"date"`
	JobTitle string    `json:"job_title"`
	Score    int       `json:"score"`
}

// ReportTopic is how one topic went during the cycle.
type ReportTopic struct {
	Topic   string `json:"topic"`
	Label   string `json:"label"`
	Answers int    `json:"answers"`
	Content int    `json:"content"`
}

// ReportIssue is a mistake the scoring engine flagged, with how often it
// happened during the cycle.
type ReportIssue struct {
	Category string `json:"category"` // grammar | fluency | length
	Tip      string `json:"tip"`
	Count    int    `json:"count"`
}

// ReportMissed is an expected point the user left out, with how often.
type ReportMissed struct {
	Point string `json:"point"`
	Topic string `json:"topic"`
	Count int    `json:"count"`
}

// ReportAnswer is one answer quoted in the report.
type ReportAnswer struct {
	Question    string   `json:"question"`
	Transcript  string   `json:"transcript"`
	ModelAnswer string   `json:"model_answer"`
	Score       int      `json:"score"`
	Content     int      `json:"content"`
	Missed      []string `json:"missed"`
}

// ReportStats is the computed part of a report: built from stored scores,
// with no AI, so it is ready the moment the 10th interview is scored.
// ReportStatsVersion: bump when the scoring changes; older reports are
// recomputed from their stored answers when read.
const ReportStatsVersion = 2

type ReportStats struct {
	Version         int            `json:"version"`
	Sessions        int            `json:"sessions"`
	Answers         int            `json:"answers"`
	Averages        DimScores      `json:"averages"`
	Previous        *DimScores     `json:"previous"` // previous cycle; nil on the first report
	Trend           []SessionPoint `json:"trend"`
	Topics          []ReportTopic  `json:"topics"`
	RecurringIssues []ReportIssue  `json:"recurring_issues"`
	MissedPoints    []ReportMissed `json:"missed_points"`
	Best            *ReportAnswer  `json:"best"`
	Worst           *ReportAnswer  `json:"worst"`
	// Weakest holds the lowest-scoring answers; the AI corrects these.
	Weakest []ReportAnswer `json:"weakest"`
}

// LanguageError is one correction in an answer.
type LanguageError struct {
	Wrong string `json:"wrong"`
	Right string `json:"right"`
	Why   string `json:"why"`
}

// AnswerCorrection rewrites one weak answer and explains its mistakes.
type AnswerCorrection struct {
	Question  string          `json:"question"`
	YouSaid   string          `json:"you_said"`
	Corrected string          `json:"corrected"`
	Errors    []LanguageError `json:"errors"`
}

// ReportCorrections is the AI part of a report.
type ReportCorrections struct {
	Summary     string             `json:"summary"`
	Corrections []AnswerCorrection `json:"corrections"`
	Tips        []string           `json:"tips"`
	FocusNext   []string           `json:"focus_next"`
	GeneratedAt time.Time          `json:"generated_at"`
}

// ProgressReport covers one cycle of ReportCycleSize interviews.
type ProgressReport struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Cycle       int // 1 = interviews 1-10, 2 = 11-20, ...
	PeriodStart time.Time
	PeriodEnd   time.Time
	Stats       ReportStats
	Corrections *ReportCorrections
	CreatedAt   time.Time
}

// EvaluationDetail is a stored answer evaluation with the question and model
// answer it was given for (from the interview script, when it still exists).
type EvaluationDetail struct {
	AnswerEvaluation
	Question    string
	ModelAnswer string
}
