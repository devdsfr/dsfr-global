package career

import (
	"time"

	"github.com/google/uuid"
)

// Speaking practice: short spoken English pieces trained until they come out
// without reading. Two modules share it:
//   - daily:  replaying in English the stand-ups given at work that day;
//   - resume: the spoken résumé — pitch, each experience, STAR stories and the
//     classic questions derived from the résumé.

// Speech item kinds.
const (
	SpeechDaily      = "daily"
	SpeechPitch      = "pitch"
	SpeechExperience = "experience"
	SpeechStar       = "star"
	SpeechQuestion   = "question"
)

// Support levels: how much help is on screen while speaking.
const (
	SupportScript   = 1 // the full model text is visible
	SupportKeywords = 2 // only the key points
	SupportFree     = 3 // nothing but the question (daily: your own notes)
	// LevelMastered is stored when the item was passed with no support.
	LevelMastered = 4

	UnlockScore  = 75 // passing a level unlocks the next one
	MasteryScore = 80 // passing level 3 with this masters the item
)

// DefaultDailyTeams is used until the user names their own dailies.
var DefaultDailyTeams = []string{"Daily 1", "Daily 2", "Daily 3"}

// SpeechPhrase is a Portuguese expression and how to say it in English.
type SpeechPhrase struct {
	PT string `json:"pt"`
	EN string `json:"en"`
}

// SpeechItem is one piece to say out loud.
type SpeechItem struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Module    string // daily | resume
	Kind      string
	Title     string
	Prompt    string // the question the piece answers (English)
	NotesPT   string // the user's own notes, in Portuguese
	Script    string // model answer (English)
	Points    []string
	Phrases   []SpeechPhrase
	FollowUps []string
	Day       *time.Time // daily items: the stand-up's date
	Team      string     // daily items: which daily
	JobID     *uuid.UUID // pitch tailored to a target job
	Level     int        // highest support level unlocked (1-3), 4 = mastered
	BestScore int
	Attempts  int
	Sort      int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SpeechCorrection is the optional AI review of one attempt.
type SpeechCorrection struct {
	Corrected string          `json:"corrected"`
	Errors    []LanguageError `json:"errors"`
	Tip       string          `json:"tip"`
}

// SpeechAttempt is one spoken try at an item, or the answer to one of its
// follow-up questions.
type SpeechAttempt struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	ItemID         uuid.UUID
	Support        int
	Kind           string // main | follow_up
	Prompt         string // the follow-up question
	Transcript     string
	DurationMs     int
	LongPauses     int
	LongestPauseMs int
	Words          int
	WPM            int
	Fillers        int
	Flow           int
	Coverage       int // -1 when there was nothing to compare with
	Grammar        int
	Score          int
	XP             int
	Covered        []string
	Missed         []string
	Tips           []string
	Correction     *SpeechCorrection
	CreatedAt      time.Time
}

// SpeechDayStat aggregates one day of attempts, for history and charts.
type SpeechDayStat struct {
	Day        time.Time `json:"day"`
	Attempts   int       `json:"attempts"`
	AvgScore   int       `json:"avg_score"`
	AvgFlow    int       `json:"avg_flow"`
	SpeakingMs int       `json:"speaking_ms"`
	LongPauses int       `json:"long_pauses"`
	XP         int       `json:"xp"`
}

// DailyDay is one day in the daily-practice history.
type DailyDay struct {
	Day       time.Time `json:"day"`
	Entries   int       `json:"entries"`   // dailies with notes
	Practiced int       `json:"practiced"` // dailies spoken at least once
	Attempts  int       `json:"attempts"`
	BestAvg   int       `json:"best_avg"` // average of each daily's best score
}
