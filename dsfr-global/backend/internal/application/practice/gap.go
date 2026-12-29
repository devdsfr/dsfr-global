package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// GapInput selects the job to analyze.
type GapInput struct {
	JobID string `json:"job_id" binding:"required"`
}

// LinguisticFit is the language side of the GAP, measured from what the user
// actually said in practice — never estimated by the AI from the résumé.
type LinguisticFit struct {
	Measured   bool `json:"measured"` // false until at least one answer was scored
	Score      int  `json:"score"`    // 0-100
	Fluency    int  `json:"fluency"`
	Grammar    int  `json:"grammar"`
	Vocabulary int  `json:"vocabulary"`
	Answers    int  `json:"answers"`
}

// GapReport is what the GAP screen shows: the stored AI analysis plus the live
// linguistic fit and the overall compatibility that combines them.
type GapReport struct {
	ID         string              `json:"id"`
	JobID      string              `json:"job_id"`
	CreatedAt  time.Time           `json:"created_at"`
	Overall    int                 `json:"overall"`
	Technical  int                 `json:"technical"`
	Linguistic LinguisticFit       `json:"linguistic"`
	WeakTopics []career.TopicScore `json:"weak_topics"`
	Content    career.GapContent   `json:"content"`
}

// Technical fit weighs more than language: a strong English speaker without
// the stack does not get the job, while a solid engineer with working English
// often does. 60/40 reflects how interviews are actually decided.
const (
	gapTechnicalWeight  = 60
	gapLinguisticWeight = 40
	weakTopicThreshold  = 75
)

// GenerateGap runs the AI analysis of the résumé against one job and stores it.
func (s *Service) GenerateGap(ctx context.Context, userID uuid.UUID, in GapInput) (*GapReport, error) {
	jobID, err := uuid.Parse(in.JobID)
	if err != nil {
		return nil, fmt.Errorf("invalid job id")
	}
	job, err := s.repo.FindJobByID(ctx, userID, jobID)
	if err != nil {
		return nil, fmt.Errorf("job: %w", err)
	}
	resume, err := s.ResumeForJob(ctx, userID, job)
	if err != nil {
		return nil, fmt.Errorf("resume: %w", err)
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}

	var content *career.GapContent
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildGapPrompt(resume, job)+languageRule(ctx), 5000)
		if callErr == nil {
			content, callErr = parseGapContent(text)
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}

	gap := &career.GapAnalysis{ID: uuid.New(), UserID: userID, JobID: jobID,
		Content: *content, CreatedAt: time.Now().UTC()}
	if err := s.repo.SaveGapAnalysis(ctx, gap); err != nil {
		return nil, err
	}
	return s.gapReport(ctx, userID, gap)
}

// LatestGap returns the newest analysis for a job, with the linguistic fit as
// of now.
func (s *Service) LatestGap(ctx context.Context, userID, jobID uuid.UUID) (*GapReport, error) {
	gap, err := s.repo.FindLatestGapAnalysis(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}
	return s.gapReport(ctx, userID, gap)
}

func (s *Service) gapReport(ctx context.Context, userID uuid.UUID, gap *career.GapAnalysis) (*GapReport, error) {
	scores, err := s.repo.ComputeScores(ctx, userID)
	if err != nil {
		return nil, err
	}
	topics, err := s.repo.TopicBreakdown(ctx, userID)
	if err != nil {
		return nil, err
	}
	ling := linguisticFit(scores)
	return &GapReport{
		ID:         gap.ID.String(),
		JobID:      gap.JobID.String(),
		CreatedAt:  gap.CreatedAt,
		Technical:  gap.Content.TechnicalScore,
		Linguistic: ling,
		Overall:    overallFit(gap.Content.TechnicalScore, ling),
		WeakTopics: weakTopics(topics),
		Content:    gap.Content,
	}, nil
}

func linguisticFit(sc *career.Scores) LinguisticFit {
	if sc == nil || sc.AnswersPracticed == 0 {
		return LinguisticFit{}
	}
	return LinguisticFit{
		Measured:   true,
		Score:      (sc.Speaking + sc.Grammar + sc.TechnicalCommunication) / 3,
		Fluency:    sc.Speaking,
		Grammar:    sc.Grammar,
		Vocabulary: sc.TechnicalCommunication,
		Answers:    sc.AnswersPracticed,
	}
}

// overallFit blends both sides. Until the user has practiced, there is no
// honest linguistic number, so the overall is the technical fit alone and the
// UI says the language side is still unmeasured.
func overallFit(technical int, ling LinguisticFit) int {
	if !ling.Measured {
		return technical
	}
	return (technical*gapTechnicalWeight + ling.Score*gapLinguisticWeight) / 100
}

func weakTopics(all []career.TopicScore) []career.TopicScore {
	out := []career.TopicScore{}
	for _, t := range all {
		if t.AverageContent < weakTopicThreshold {
			out = append(out, t)
		}
	}
	return out
}

func buildGapPrompt(resume *career.Resume, job *career.Job) string {
	return fmt.Sprintf(`You are a senior tech recruiter for international companies doing a GAP analysis: how far is this candidate from being hired for THIS job, and what exactly closes the distance? Be honest and specific — inflated scores hurt the candidate.

TARGET JOB:
Title: %s
Company: %s
Seniority: %s
Stack: %s
Posting:
%s

CANDIDATE RESUME:
%s

Rules:
- Judge ONLY what the résumé shows. Never assume a skill that is not written there.
- "technical_score": 0-100, the technical fit of this résumé for this job (stack, experience level, domain). 85+ means a strong match.
- "summary": 2-3 sentences, plain and direct, in English.
- "skills": the 6-10 most important requirements of the job, each with "status" strong|partial|missing and "evidence" (a short quote or fact from the résumé, or "Not in the résumé").
- "missing_technologies": technologies/tools the job asks for that the résumé lacks (max 6), each with "importance" must|nice and "how_to_close" (one concrete study or project step).
- "vocabulary": 10 English terms or short phrases the candidate must use naturally in THIS interview (domain + stack + seniority), each with "meaning" (short, plain English) and "example" (one sentence the candidate could say about their own work).
- "soft_skills": 3-5 behavioral expectations of the role, each with "status" strong|partial|missing based on the résumé and a one-line "tip".
- "action_plan": 3-5 concrete steps, most impactful first.

Respond with ONLY this JSON, no markdown, no commentary:
{"technical_score":0,"summary":"...","skills":[{"skill":"...","status":"strong","evidence":"..."}],"missing_technologies":[{"name":"...","importance":"must","how_to_close":"..."}],"vocabulary":[{"term":"...","meaning":"...","example":"..."}],"soft_skills":[{"skill":"...","status":"partial","tip":"..."}],"action_plan":["..."]}`,
		job.Title, job.Company, job.Seniority, job.Stack, truncate(job.RawText, 3000),
		truncate(resume.RawText, 4000))
}

func parseGapContent(text string) (*career.GapContent, error) {
	var c career.GapContent
	if err := json.Unmarshal([]byte(extractJSONObject(text)), &c); err != nil {
		return nil, fmt.Errorf("AI returned an unexpected format, try again: %w", err)
	}
	if len(c.Skills) == 0 {
		return nil, fmt.Errorf("AI returned an empty analysis, try again")
	}
	normalizeGap(&c)
	return &c, nil
}

// normalizeGap clamps the score, fixes unknown statuses and guarantees non-nil
// slices so the frontend never receives JSON null.
func normalizeGap(c *career.GapContent) {
	c.TechnicalScore = clampInt(c.TechnicalScore, 0, 100)
	status := func(v string) string {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "strong", "met":
			return "strong"
		case "partial":
			return "partial"
		default:
			return "missing"
		}
	}
	for i := range c.Skills {
		c.Skills[i].Status = status(c.Skills[i].Status)
	}
	for i := range c.SoftSkills {
		c.SoftSkills[i].Status = status(c.SoftSkills[i].Status)
	}
	for i := range c.MissingTechnologies {
		if c.MissingTechnologies[i].Importance != "must" {
			c.MissingTechnologies[i].Importance = "nice"
		}
	}
	if c.MissingTechnologies == nil {
		c.MissingTechnologies = []career.GapTechnology{}
	}
	if c.Vocabulary == nil {
		c.Vocabulary = []career.GapVocabulary{}
	}
	if c.SoftSkills == nil {
		c.SoftSkills = []career.GapSoftSkill{}
	}
	if c.ActionPlan == nil {
		c.ActionPlan = []string{}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
