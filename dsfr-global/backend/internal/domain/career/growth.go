package career

import (
	"time"

	"github.com/google/uuid"
)

// GapSkill is one requirement of the job and how the résumé covers it.
type GapSkill struct {
	Skill    string `json:"skill"`
	Status   string `json:"status"` // strong | partial | missing
	Evidence string `json:"evidence"`
}

// GapTechnology is a technology the job asks for that the résumé lacks.
type GapTechnology struct {
	Name       string `json:"name"`
	Importance string `json:"importance"` // must | nice
	HowToClose string `json:"how_to_close"`
}

// GapVocabulary is an English term or phrase the candidate must be able to use
// comfortably in this interview.
type GapVocabulary struct {
	Term    string `json:"term"`
	Meaning string `json:"meaning"`
	Example string `json:"example"`
}

// GapSoftSkill is a behavioral expectation of the role.
type GapSoftSkill struct {
	Skill  string `json:"skill"`
	Status string `json:"status"` // strong | partial | missing
	Tip    string `json:"tip"`
}

// GapContent is the AI part of a GAP analysis: the technical fit of the résumé
// against one job. The linguistic fit is NOT here on purpose — it comes from
// the user's real practice scores, computed when the analysis is read, so it
// keeps moving as they practice instead of freezing at generation time.
type GapContent struct {
	TechnicalScore      int             `json:"technical_score"` // 0-100
	Summary             string          `json:"summary"`
	Skills              []GapSkill      `json:"skills"`
	MissingTechnologies []GapTechnology `json:"missing_technologies"`
	Vocabulary          []GapVocabulary `json:"vocabulary"`
	SoftSkills          []GapSoftSkill  `json:"soft_skills"`
	ActionPlan          []string        `json:"action_plan"`
}

// GapAnalysis is a stored analysis for one user + job.
type GapAnalysis struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	JobID     uuid.UUID
	Content   GapContent
	CreatedAt time.Time
}

// CoachMessage is one line of the conversation with DSFR Coach. The history is
// persisted so the coach remembers past conversations.
type CoachMessage struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Role      string // user | assistant
	Content   string
	CreatedAt time.Time
}
