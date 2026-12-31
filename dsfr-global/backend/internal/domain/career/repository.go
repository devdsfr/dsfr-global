package career

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when the user has no stored resume/job/interview yet.
var ErrNotFound = errors.New("not found")

// Repository is the persistence contract for career assets.
type Repository interface {
	UpsertResume(ctx context.Context, r *Resume) error
	FindResumeByUser(ctx context.Context, userID uuid.UUID) (*Resume, error)

	CreateJob(ctx context.Context, j *Job) error
	UpdateJob(ctx context.Context, j *Job) error
	DeleteJob(ctx context.Context, userID, jobID uuid.UUID) error
	ListJobsByUser(ctx context.Context, userID uuid.UUID) ([]Job, error)
	FindJobByID(ctx context.Context, userID, jobID uuid.UUID) (*Job, error)
	FindActiveJob(ctx context.Context, userID uuid.UUID) (*Job, error)
	SetActiveJob(ctx context.Context, userID, jobID uuid.UUID) error

	SaveInterview(ctx context.Context, i *Interview) error
	FindLatestInterviewByUser(ctx context.Context, userID uuid.UUID) (*Interview, error)

	UpsertAISettings(ctx context.Context, s *AISettings) error
	FindAISettingsByUser(ctx context.Context, userID uuid.UUID) (*AISettings, error)

	SaveEvaluation(ctx context.Context, e *AnswerEvaluation) error
	ComputeScores(ctx context.Context, userID uuid.UUID) (*Scores, error)
	TopicBreakdown(ctx context.Context, userID uuid.UUID) ([]TopicScore, error)

	SavePrepPack(ctx context.Context, p *PrepPack) error
	FindLatestPrepPack(ctx context.Context, userID, jobID uuid.UUID) (*PrepPack, error)

	// RecentQuestions returns the interviewer questions of the user's latest
	// scripts, so a new script can be told not to repeat them.
	RecentQuestions(ctx context.Context, userID uuid.UUID, scripts int) ([]string, error)

	SetJobResume(ctx context.Context, userID, jobID uuid.UUID, text string, score float64) error
	SetJobScore(ctx context.Context, userID, jobID uuid.UUID, score float64) error

	SaveTailoring(ctx context.Context, t *Tailoring) error
	ListTailorings(ctx context.Context, userID uuid.UUID, limit int) ([]Tailoring, error)

	SaveSession(ctx context.Context, s *PracticeSession) error
	ListSessionsByUser(ctx context.Context, userID uuid.UUID, limit int) ([]PracticeSession, error)

	SaveDebrief(ctx context.Context, d *Debrief) error
	ListDebriefsByUser(ctx context.Context, userID uuid.UUID, limit int) ([]Debrief, error)

	SaveGapAnalysis(ctx context.Context, g *GapAnalysis) error
	FindLatestGapAnalysis(ctx context.Context, userID, jobID uuid.UUID) (*GapAnalysis, error)

	SaveCoachMessage(ctx context.Context, m *CoachMessage) error
	// ListCoachMessages returns the latest messages in chronological order.
	ListCoachMessages(ctx context.Context, userID uuid.UUID, limit int) ([]CoachMessage, error)
	ClearCoachMessages(ctx context.Context, userID uuid.UUID) error

	// ListSessionsAsc returns every completed session, oldest first.
	ListSessionsAsc(ctx context.Context, userID uuid.UUID, limit int) ([]PracticeSession, error)
	// ListEvaluationsInRange returns answers scored in (after, until].
	ListEvaluationsInRange(ctx context.Context, userID uuid.UUID, after, until time.Time) ([]EvaluationDetail, error)
	// SaveProgressReport is a no-op when the cycle already has a report.
	UpdateProgressReportStats(ctx context.Context, userID, id uuid.UUID, stats ReportStats) error
	SaveProgressReport(ctx context.Context, r *ProgressReport) error
	ListProgressReports(ctx context.Context, userID uuid.UUID) ([]ProgressReport, error)
	FindProgressReport(ctx context.Context, userID, id uuid.UUID) (*ProgressReport, error)
	SaveReportCorrections(ctx context.Context, userID, id uuid.UUID, c *ReportCorrections) error

	// Source Job: the user's JSearch key (encrypted at rest) and the posting
	// URLs already imported into their target jobs.
	FindJobSourceKey(ctx context.Context, userID uuid.UUID) (string, error)
	SaveJobSourceKey(ctx context.Context, userID uuid.UUID, key string) error
	DeleteJobSourceKey(ctx context.Context, userID uuid.UUID) error
	SetJobSourceURL(ctx context.Context, userID, jobID uuid.UUID, url string) error
	ListJobSourceURLs(ctx context.Context, userID uuid.UUID) (map[string]uuid.UUID, error)

	// Speaking practice (Daily Practice and Resume Talk).
	GetDailyTeams(ctx context.Context, userID uuid.UUID) ([]string, error)
	SaveDailyTeams(ctx context.Context, userID uuid.UUID, teams []string) error
	// UpsertDailyItem creates or updates the notes of one daily (user+day+team).
	UpsertDailyItem(ctx context.Context, item *SpeechItem) error
	ListSpeechItems(ctx context.Context, userID uuid.UUID, module string, day *time.Time) ([]SpeechItem, error)
	FindSpeechItem(ctx context.Context, userID, id uuid.UUID) (*SpeechItem, error)
	CreateSpeechItem(ctx context.Context, item *SpeechItem) error
	UpdateSpeechItem(ctx context.Context, item *SpeechItem) error
	DeleteSpeechItem(ctx context.Context, userID, id uuid.UUID) error
	SaveSpeechAttempt(ctx context.Context, a *SpeechAttempt) error
	ListSpeechAttempts(ctx context.Context, userID, itemID uuid.UUID, limit int) ([]SpeechAttempt, error)
	FindSpeechAttempt(ctx context.Context, userID, id uuid.UUID) (*SpeechAttempt, error)
	SaveSpeechCorrection(ctx context.Context, userID, id uuid.UUID, c *SpeechCorrection) error
	ListDailyDays(ctx context.Context, userID uuid.UUID, limit int) ([]DailyDay, error)
	// SpeechStats groups attempts by local day (tz is an IANA zone name).
	SpeechStats(ctx context.Context, userID uuid.UUID, module string, since time.Time, tz string) ([]SpeechDayStat, error)

	// Progression engine (shared by every spoken module).
	SaveFlowSamples(ctx context.Context, samples []FlowSample) error
	GetModuleProgress(ctx context.Context, userID uuid.UUID, module string) (*ModuleProgress, error)
	SaveModuleProgress(ctx context.Context, p *ModuleProgress) error
	// RecentFlowSamples: main answers at one level since a time, newest first.
	RecentFlowSamples(ctx context.Context, userID uuid.UUID, module string, level int, since time.Time, limit int) ([]FlowSample, error)
	FlowHistory(ctx context.Context, userID uuid.UUID, module string, since time.Time, tz string) ([]FlowDay, error)
}
