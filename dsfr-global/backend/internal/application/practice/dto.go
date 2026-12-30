// Package practice contains the interview-practice use cases.
package practice

import "github.com/dsfr-global/backend/internal/domain/career"

// ResumeInput creates/updates the user's résumé.
type ResumeInput struct {
	Headline string `json:"headline" binding:"max=160"`
	RawText  string `json:"raw_text" binding:"required,min=50"`
}

// JobInput creates/updates one of the user's target jobs.
type JobInput struct {
	Title     string `json:"title" binding:"required,max=160"`
	Company   string `json:"company" binding:"max=160"`
	Seniority string `json:"seniority" binding:"max=80"`
	Stack     string `json:"stack" binding:"max=255"`
	RawText   string `json:"raw_text" binding:"required,min=30"`
}

// GenerateInput requests a new interview script, optionally for a specific job.
//
// Topics narrows the technical questions to chosen subjects (empty = let the
// job posting decide). Focus shifts what the script optimises for: spoken
// English, technical depth, or a balance of both.
type GenerateInput struct {
	Level  string   `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`
	JobID  string   `json:"job_id" binding:"omitempty,uuid"`
	Topics []string `json:"topics" binding:"omitempty,max=10,dive,max=40"`
	Focus  string   `json:"focus" binding:"omitempty,oneof=language technical mixed"`
}

// EvaluateInput submits what the user actually said for one answer.
type EvaluateInput struct {
	InterviewID string `json:"interview_id" binding:"required,uuid"`
	TurnIndex   int    `json:"turn_index"`
	Transcript  string `json:"transcript" binding:"required,min=1"`
}

// EvaluationOutput is the AI feedback for one spoken answer.
//
// Content, Covered and Missed are zero/empty for turns with no expected points
// (older scripts), which the frontend reads as "language-only feedback".
type EvaluationOutput struct {
	Score      int      `json:"score"`
	Fluency    int      `json:"fluency"`
	Grammar    int      `json:"grammar"`
	Vocabulary int      `json:"vocabulary"`
	Content    int      `json:"content"`
	Topic      string   `json:"topic"`
	Covered    []string `json:"covered"`
	Missed     []string `json:"missed"`
	Tips       []string `json:"tips"`
	Improved   string   `json:"improved"`
}

// TopicScoreOutput is one row of the per-topic performance breakdown.
type TopicScoreOutput struct {
	Topic          string `json:"topic"`
	Label          string `json:"label"`
	Answers        int    `json:"answers"`
	AverageScore   int    `json:"average_score"`
	AverageContent int    `json:"average_content"`
}

// InterviewOutput is the script returned to the frontend.
type InterviewOutput struct {
	ID        string                 `json:"id"`
	Level     string                 `json:"level"`
	Turns     []career.InterviewTurn `json:"turns"`
	CreatedAt string                 `json:"created_at"`
}

// AISettingsInput registers the user's own AI provider key.
type AISettingsInput struct {
	Provider string `json:"provider" binding:"required,oneof=openai anthropic gemini groq deepseek"`
	APIKey   string `json:"api_key" binding:"required,min=20"`
	Model    string `json:"model" binding:"max=80"`
}

// AISettingsOutput never exposes the full key.
type AISettingsOutput struct {
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	HasKey        bool   `json:"has_key"`
	MaskedKey     string `json:"masked_key"`
	ServerDefault bool   `json:"server_default"` // true if the server has its own fallback key
}

// SessionAnswerInput is one recorded answer submitted at the end of a session.
type SessionAnswerInput struct {
	TurnIndex  int    `json:"turn_index"`
	Transcript string `json:"transcript"`
	// Timing measured by the browser while the answer was spoken (0 = typed).
	DurationMs     int `json:"duration_ms" binding:"min=0,max=900000"`
	LongPauses     int `json:"long_pauses" binding:"min=0,max=500"`
	LongestPauseMs int `json:"longest_pause_ms" binding:"min=0,max=900000"`
}

// FollowUpAnswerInput is the answer to an unpredictable follow-up question
// asked after a turn at the higher levels.
type FollowUpAnswerInput struct {
	TurnIndex      int    `json:"turn_index"`
	Question       string `json:"question" binding:"required,max=400"`
	Transcript     string `json:"transcript" binding:"max=8000"`
	DurationMs     int    `json:"duration_ms" binding:"min=0,max=900000"`
	LongPauses     int    `json:"long_pauses" binding:"min=0,max=500"`
	LongestPauseMs int    `json:"longest_pause_ms" binding:"min=0,max=900000"`
}

// FollowUpScore grades a follow-up answer: no model answer, so flow and grammar.
type FollowUpScore struct {
	TurnIndex  int      `json:"turn_index"`
	Question   string   `json:"question"`
	Transcript string   `json:"transcript"`
	Score      int      `json:"score"`
	Flow       int      `json:"flow"`
	Grammar    int      `json:"grammar"`
	Tips       []string `json:"tips"`
}

// ScoreSessionInput scores a whole practice session in one request, so the
// candidate answers question after question without waiting for a grade.
type ScoreSessionInput struct {
	InterviewID string               `json:"interview_id" binding:"required,uuid"`
	Answers     []SessionAnswerInput `json:"answers" binding:"required,min=1,dive"`
	// Level is the scaffolding level the session was spoken at (1-4).
	Level     int                   `json:"level" binding:"omitempty,min=1,max=4"`
	FollowUps []FollowUpAnswerInput `json:"follow_ups" binding:"max=30,dive"`
}

// SessionAnswerScore is the grade for one answer inside the session report.
type SessionAnswerScore struct {
	TurnIndex  int      `json:"turn_index"`
	Question   string   `json:"question"`
	Transcript string   `json:"transcript"`
	Score      int      `json:"score"`
	Fluency    int      `json:"fluency"`
	Grammar    int      `json:"grammar"`
	Vocabulary int      `json:"vocabulary"`
	Content    int      `json:"content"`
	Flow       int      `json:"flow"` // pauses, pace and fillers (0 when not timed)
	LongPauses int      `json:"long_pauses"`
	Topic      string   `json:"topic"`
	Covered    []string `json:"covered"`
	Missed     []string `json:"missed"`
	Tips       []string `json:"tips"`
}

// SessionScoreOutput is the end-of-interview report.
type SessionScoreOutput struct {
	Score      int                  `json:"score"`
	Fluency    int                  `json:"fluency"`
	Grammar    int                  `json:"grammar"`
	Vocabulary int                  `json:"vocabulary"`
	Content    int                  `json:"content"`
	Answered   int                  `json:"answered"`
	Answers    []SessionAnswerScore `json:"answers"`
	Flow       int                  `json:"flow"`
	FollowUps  []FollowUpScore      `json:"follow_ups"`
	// Progress is the 10-interview report counter after this session.
	Progress *ProgressCounter `json:"progress,omitempty"`
	// Progression is the Interview module's level after this session.
	Progression *ModuleProgressView `json:"progression,omitempty"`
}

// SessionOutput is one row of the practice activity calendar.
type SessionOutput struct {
	ID        string `json:"id"`
	JobTitle  string `json:"job_title"`
	Answers   int    `json:"answers"`
	Score     int    `json:"score"`
	CreatedAt string `json:"created_at"`
}

// PrepInput requests a prep pack for a specific job.
type PrepInput struct {
	JobID string `json:"job_id" binding:"required,uuid"`
}

// DebriefInput is the user's own account of a real interview they just had.
type DebriefInput struct {
	JobID string `json:"job_id" binding:"omitempty,uuid"`
	Notes string `json:"notes" binding:"required,min=40"`
}
