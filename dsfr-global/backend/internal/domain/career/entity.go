// Package career holds the aggregates for the user's career assets:
// their résumé, their target job, and generated interview scripts.
package career

import (
	"time"

	"github.com/google/uuid"
)

// Resume is the user's résumé (pasted text for now; parsed uploads later).
type Resume struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Headline  string // e.g. "Senior Backend Developer — Java / Spring"
	RawText   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Job is one of the user's target job openings. A user tracks several at once
// and marks one active, which is the default target for practice sessions.
type Job struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Title     string // e.g. "Java Developer"
	Company   string
	Seniority string // e.g. "Mid-level"
	Stack     string // e.g. "Java, Spring Boot, AWS"
	RawText   string // full posting text
	IsActive  bool
	// ResumeText is the résumé tailored for this job; empty means the base
	// résumé is used. ResumeScore is the latest 0-10 match of whichever
	// résumé applies.
	ResumeText      string
	ResumeScore     float64
	ResumeUpdatedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// InterviewTurn is one exchange: the interviewer's question and the model
// answer shown on the teleprompter for the candidate to read aloud.
//
// Topic and ExpectedPoints drive technical scoring: the topic lets the
// candidate drill one subject and groups the results afterwards, while the
// expected points are the rubric the answer is graded against. Both are empty
// on turns generated before topic-aware practice existed, and the evaluator
// falls back to language-only scoring in that case.
type InterviewTurn struct {
	Interviewer    string   `json:"interviewer"`
	Answer         string   `json:"answer"`
	Topic          string   `json:"topic,omitempty"`
	ExpectedPoints []string `json:"expected_points,omitempty"`
}

// Interview is a generated interview script for practice sessions.
type Interview struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	JobID     uuid.UUID
	Level     string // beginner | intermediate | advanced
	Turns     []InterviewTurn
	CreatedAt time.Time
}

// AISettings holds the user's own LLM provider configuration (BYOK —
// bring your own key). The key is encrypted at rest.
type AISettings struct {
	UserID    uuid.UUID
	Provider  string // openai | anthropic | gemini
	APIKey    string // plaintext in memory only; encrypted in storage
	Model     string // optional override; empty = provider default
	UpdatedAt time.Time
}

// AnswerEvaluation is the AI's assessment of one spoken answer.
//
// Fluency/Grammar/Vocabulary grade HOW the answer was said; Content grades
// WHAT it said, against the turn's expected points. Both matter and they move
// independently — a candidate can speak flawless English and still miss every
// point the question was after.
type AnswerEvaluation struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	InterviewID uuid.UUID
	TurnIndex   int
	Transcript  string
	Score       int      // 0-100 overall for this answer
	Fluency     int      // 0-100
	Grammar     int      // 0-100
	Vocabulary  int      // 0-100
	Content     int      // 0-100 — how well the expected points were covered
	Topic       string   // topic id copied from the turn, for aggregation
	Covered     []string // expected points the answer actually hit
	Missed      []string // expected points the answer left out
	Tips        []string // actionable improvements
	Improved    string   // a better way to say it
	CreatedAt   time.Time
}

// Scores is the aggregated DSFR Score shown on the dashboard.
type Scores struct {
	OverallReadiness int `json:"overall_readiness"`
	Interview        int `json:"interview"`
	Speaking         int `json:"speaking"`
	// Speaking split by draft level (progression engine): read along a full or
	// partial draft vs spontaneous (anchors or no draft).
	SpeakingRead               int  `json:"speaking_read"`
	SpeakingSpontaneous        int  `json:"speaking_spontaneous"`
	SpeakingReadSamples        int  `json:"speaking_read_samples"`
	SpeakingSpontaneousSamples int  `json:"speaking_spontaneous_samples"`
	SpeakingMeasured           bool `json:"speaking_measured"`
	TechnicalCommunication     int  `json:"technical_communication"`
	Grammar                    int  `json:"grammar"`
	AnswersPracticed           int  `json:"answers_practiced"`
	RealInterviews             int  `json:"real_interviews"`
	SessionsPracticed          int  `json:"sessions_practiced"`
}

// MatchRequirement is one requirement of a job posting and how the résumé
// covers it.
type MatchRequirement struct {
	Requirement string `json:"requirement"`
	Status      string `json:"status"` // met | partial | missing
	Evidence    string `json:"evidence"`
}

// MatchBreakdown scores the résumé against the job on four axes, 0-10 each.
type MatchBreakdown struct {
	HardSkills float64 `json:"hard_skills"`
	Experience float64 `json:"experience"`
	Keywords   float64 `json:"keywords"`
	Impact     float64 `json:"impact"`
}

// MatchAnalysis is how well a résumé, as written, matches a job (0-10).
type MatchAnalysis struct {
	Score           float64            `json:"score"`
	Breakdown       MatchBreakdown     `json:"breakdown"`
	Summary         string             `json:"summary"`
	Requirements    []MatchRequirement `json:"requirements"`
	MissingKeywords []string           `json:"missing_keywords"`
}

// Tailoring is one résumé adapted to one job, kept as history.
type Tailoring struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	JobID          uuid.UUID // the target job this version belongs to
	JobTitle       string
	JobText        string
	OriginalResume string
	Before         MatchAnalysis
	TailoredResume string
	After          MatchAnalysis
	Changes        []string
	CreatedAt      time.Time
}

// PracticeSession is one finished mock interview, kept so the activity
// calendar can show what was trained on a given day.
type PracticeSession struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	InterviewID uuid.UUID
	JobID       uuid.UUID
	JobTitle    string
	Answers     int
	Score       int
	CreatedAt   time.Time
}

// PrepQuestion is a likely interview question with a model answer grounded in
// the candidate's own résumé.
type PrepQuestion struct {
	Question    string `json:"question"`
	Why         string `json:"why"`          // why this is likely to be asked
	ModelAnswer string `json:"model_answer"` // a strong answer using the user's real background
}

// WeakPoint is a gap between the résumé and the job, with a way to handle it.
type WeakPoint struct {
	Gap          string `json:"gap"`
	HowToAddress string `json:"how_to_address"`
}

// PrepContent is the full study dossier for one job.
type PrepContent struct {
	OpeningPitch    string         `json:"opening_pitch"` // a 30-second "tell me about yourself"
	LikelyQuestions []PrepQuestion `json:"likely_questions"`
	QuestionsToAsk  []string       `json:"questions_to_ask"` // smart questions for the candidate to ask
	WeakPoints      []WeakPoint    `json:"weak_points"`
}

// PrepPack is a generated dossier tied to a user + job.
type PrepPack struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	JobID     uuid.UUID
	Content   PrepContent
	CreatedAt time.Time
}

// DebriefQuestion is one question the user recalls being asked in a real
// interview, with how they answered and how they could have answered better.
type DebriefQuestion struct {
	Question     string `json:"question"`
	YourAnswer   string `json:"your_answer"`
	Assessment   string `json:"assessment"`
	BetterAnswer string `json:"better_answer"`
}

// DebriefContent is the AI's analysis of a real interview.
type DebriefContent struct {
	Score         int               `json:"score"`
	Summary       string            `json:"summary"`
	WentWell      []string          `json:"went_well"`
	ToImprove     []string          `json:"to_improve"`
	Questions     []DebriefQuestion `json:"questions"`
	StudyNext     []string          `json:"study_next"`
	FollowUpEmail string            `json:"follow_up_email"`
}

// Debrief is a reviewed real interview.
type Debrief struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	JobID     uuid.UUID
	Notes     string
	Score     int
	Analysis  DebriefContent
	CreatedAt time.Time
}
