package practice

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

// My Journey is computed, not generated: every step and mission comes from the
// user's real data (résumé, jobs, scores, topic results, GAP, prep, debriefs).
// No AI call, so it is instant, free and always reflects the latest practice.

// JourneyStage is one milestone on the path to the offer.
type JourneyStage struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      string            `json:"status"` // done | current | todo
	Detail      string            `json:"detail"`
	Link        string            `json:"link"`
	Query       map[string]string `json:"query,omitempty"`
	LinkLabel   string            `json:"link_label"`
}

// JourneyMission is one concrete next action, highest impact first.
type JourneyMission struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"` // setup | drill | english | study | resume | gap | prep | debrief
	Title     string            `json:"title"`
	Why       string            `json:"why"`
	Link      string            `json:"link"`
	Query     map[string]string `json:"query,omitempty"`
	LinkLabel string            `json:"link_label"`
}

// Journey is the whole My Journey screen.
type Journey struct {
	JobID     string              `json:"job_id"`
	JobTitle  string              `json:"job_title"`
	Progress  int                 `json:"progress"` // % of stages done
	Readiness int                 `json:"readiness"`
	Sessions  int                 `json:"sessions"`
	Stages    []JourneyStage      `json:"stages"`
	Missions  []JourneyMission    `json:"missions"`
	Mastered  []career.TopicScore `json:"mastered"`
	Improving []career.TopicScore `json:"improving"`
}

// journeyInput is everything the path depends on, gathered once so the rules
// below are a pure function that can be tested without a database.
type journeyInput struct {
	HasResume bool
	HasJobs   bool
	ActiveJob *career.Job
	AIReady   bool
	Scores    career.Scores
	Topics    []career.TopicScore
	Gap       *career.GapAnalysis
	HasPrep   bool
	Debrief   *career.Debrief // most recent, may be nil
}

const (
	masteryContent   = 75 // average content % that counts a topic as mastered
	masteryAnswers   = 2  // one lucky answer is not mastery
	practiceSessions = 3
	practiceScore    = 70
	englishFloor     = 70
	resumeTarget     = 8.0
	maxMissions      = 5
)

// Journey gathers the user's data and builds the path.
func (s *Service) Journey(ctx context.Context, userID uuid.UUID) (*Journey, error) {
	in := journeyInput{}

	if _, err := s.repo.FindResumeByUser(ctx, userID); err == nil {
		in.HasResume = true
	} else if !errors.Is(err, career.ErrNotFound) {
		return nil, err
	}
	jobs, err := s.repo.ListJobsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	in.HasJobs = len(jobs) > 0
	for i := range jobs {
		if jobs[i].IsActive {
			in.ActiveJob = &jobs[i]
		}
	}
	if in.ActiveJob == nil && len(jobs) > 0 {
		in.ActiveJob = &jobs[0]
	}

	if set, err := s.repo.FindAISettingsByUser(ctx, userID); err == nil && set.APIKey != "" {
		in.AIReady = true
	} else {
		in.AIReady = s.llm.Configured()
	}

	scores, err := s.repo.ComputeScores(ctx, userID)
	if err != nil {
		return nil, err
	}
	in.Scores = *scores
	if in.Topics, err = s.repo.TopicBreakdown(ctx, userID); err != nil {
		return nil, err
	}

	if in.ActiveJob != nil {
		if gap, err := s.repo.FindLatestGapAnalysis(ctx, userID, in.ActiveJob.ID); err == nil {
			in.Gap = gap
		}
		if _, err := s.repo.FindLatestPrepPack(ctx, userID, in.ActiveJob.ID); err == nil {
			in.HasPrep = true
		}
	}
	if list, err := s.repo.ListDebriefsByUser(ctx, userID, 1); err == nil && len(list) > 0 {
		in.Debrief = &list[0]
	}

	return buildJourney(in), nil
}

func buildJourney(in journeyInput) *Journey {
	j := &Journey{
		Readiness: in.Scores.OverallReadiness,
		Sessions:  in.Scores.SessionsPracticed,
		Mastered:  []career.TopicScore{},
		Improving: []career.TopicScore{},
		Missions:  []JourneyMission{},
	}
	jobQuery := map[string]string(nil)
	if in.ActiveJob != nil {
		j.JobID = in.ActiveJob.ID.String()
		j.JobTitle = in.ActiveJob.Title
		jobQuery = map[string]string{"job": j.JobID}
	}

	practiced := map[string]bool{}
	for _, t := range in.Topics {
		practiced[t.Topic] = true
		switch {
		case t.Answers >= masteryAnswers && t.AverageContent >= masteryContent:
			j.Mastered = append(j.Mastered, t)
		case t.AverageContent < masteryContent:
			j.Improving = append(j.Improving, t) // already sorted weakest first
		}
	}

	setupDone := in.HasResume && in.HasJobs && in.AIReady
	resumeScore := 0.0
	if in.ActiveJob != nil {
		resumeScore = in.ActiveJob.ResumeScore
	}

	// ---- Stages -------------------------------------------------------------
	stages := []struct {
		JourneyStage
		done bool
	}{
		{JourneyStage{ID: "setup", Title: "Set up your profile",
			Description: "Resume, a target job and an AI key — the raw material for everything else.",
			Detail:      setupDetail(in), Link: setupLink(in), LinkLabel: "Complete setup"}, setupDone},
		{JourneyStage{ID: "resume", Title: "Fit your resume to the job",
			Description: "Reach 8/10 on Resume Match using only experience you really have.",
			Detail:      resumeDetail(resumeScore), Link: "/tailor", Query: jobQuery, LinkLabel: "Open Resume Match"},
			resumeScore >= resumeTarget},
		{JourneyStage{ID: "gap", Title: "Map your gaps",
			Description: "Know your real compatibility and exactly what is missing.",
			Detail:      gapDetail(in.Gap), Link: "/gap", LinkLabel: "Open GAP Analysis"}, in.Gap != nil},
		{JourneyStage{ID: "practice", Title: "Practice mock interviews",
			Description: fmt.Sprintf("At least %d sessions and an interview score of %d+.", practiceSessions, practiceScore),
			Detail:      fmt.Sprintf("%d sessions · interview score %d", in.Scores.SessionsPracticed, in.Scores.Interview),
			Link:        "/interviews", Query: jobQuery, LinkLabel: "Start an interview"},
			in.Scores.SessionsPracticed >= practiceSessions && in.Scores.Interview >= practiceScore},
		{JourneyStage{ID: "topics", Title: "Master the core topics",
			Description: fmt.Sprintf("Cover %d%%+ of what interviewers expect in at least 3 topics, with none lagging behind.", masteryContent),
			Detail:      fmt.Sprintf("%d mastered · %d to improve", len(j.Mastered), len(j.Improving)),
			Link:        "/interviews", Query: jobQuery, LinkLabel: "Drill a topic"},
			len(j.Mastered) >= 3 && len(j.Improving) == 0},
		{JourneyStage{ID: "prep", Title: "Prepare the real interview",
			Description: "Study your Prep Pack: pitch, likely questions and how to handle weak spots.",
			Detail:      doneDetail(in.HasPrep, "Prep pack ready", "No prep pack for this job yet"),
			Link:        "/prep", LinkLabel: "Open Prep Pack"}, in.HasPrep},
		{JourneyStage{ID: "debrief", Title: "Debrief a real interview",
			Description: "After the real one, turn it into coaching for the next.",
			Detail:      doneDetail(in.Debrief != nil, "Debrief done", "No real interview debriefed yet"),
			Link:        "/debrief", LinkLabel: "Open Debrief"}, in.Debrief != nil},
	}
	done, currentSet := 0, false
	for _, st := range stages {
		stage := st.JourneyStage
		switch {
		case st.done:
			stage.Status = "done"
			done++
		case !currentSet:
			stage.Status = "current"
			currentSet = true
		default:
			stage.Status = "todo"
		}
		j.Stages = append(j.Stages, stage)
	}
	j.Progress = int(math.Round(float64(done) * 100 / float64(len(stages))))

	// ---- Missions (highest impact first) ------------------------------------
	add := func(m JourneyMission) {
		if len(j.Missions) < maxMissions {
			j.Missions = append(j.Missions, m)
		}
	}

	if !setupDone {
		if !in.HasResume {
			add(JourneyMission{ID: "setup-resume", Kind: "setup", Title: "Add your resume",
				Why: "Every question and analysis is built from your real experience.", Link: "/resume", LinkLabel: "Add resume"})
		}
		if !in.HasJobs {
			add(JourneyMission{ID: "setup-job", Kind: "setup", Title: "Add a target job",
				Why: "The path is aimed at one real opening, not English in general.", Link: "/job", LinkLabel: "Add job"})
		}
		if !in.AIReady {
			add(JourneyMission{ID: "setup-ai", Kind: "setup", Title: "Connect an AI key",
				Why: "Needed to generate interviews, the GAP analysis and the Prep Pack.", Link: "/ai-settings", LinkLabel: "Connect AI"})
		}
		return j
	}

	// Weakest practiced topics — mastered ones are never suggested again.
	for i, t := range j.Improving {
		if i == 2 {
			break
		}
		add(JourneyMission{ID: "drill-" + t.Topic, Kind: "drill", Title: "Drill " + t.Label,
			Why:  fmt.Sprintf("Your answers cover %d%% of what interviewers expect here (goal: %d%%).", t.AverageContent, masteryContent),
			Link: "/interviews", Query: withQuery(jobQuery, "topics", t.Topic, "focus", "technical"), LinkLabel: "Practice this topic"})
	}

	if dim, val, ok := weakestEnglish(in.Scores); ok {
		add(JourneyMission{ID: "english-" + dim, Kind: "english", Title: "English focus: " + dim,
			Why:  fmt.Sprintf("Your %s is at %d — the weakest part of how you speak.", dim, val),
			Link: "/interviews", Query: withQuery(jobQuery, "focus", "language"), LinkLabel: "Language-focused interview"})
	}

	if in.Gap != nil {
		count := 0
		for _, tech := range in.Gap.Content.MissingTechnologies {
			if tech.Importance != "must" || count == 2 {
				continue
			}
			count++
			add(JourneyMission{ID: "study-" + slug(tech.Name), Kind: "study", Title: "Close the gap: " + tech.Name,
				Why: tech.HowToClose, Link: "/gap", LinkLabel: "See GAP details"})
		}
	}

	if in.ActiveJob != nil && resumeScore < resumeTarget {
		why := "Not scored yet — see how your resume reads for this job."
		if resumeScore > 0 {
			why = fmt.Sprintf("Currently %.1f/10 for this job. 8+ gets past recruiters and ATS filters.", resumeScore)
		}
		add(JourneyMission{ID: "resume-match", Kind: "resume", Title: "Match your resume to " + in.ActiveJob.Title,
			Why: why, Link: "/tailor", Query: jobQuery, LinkLabel: "Open Resume Match"})
	}

	if in.Gap == nil {
		add(JourneyMission{ID: "run-gap", Kind: "gap", Title: "Run your GAP Analysis",
			Why: "Find out your real compatibility and what is missing before you study blind.", Link: "/gap", LinkLabel: "Run analysis"})
	}

	if len(practiced) < 3 {
		for _, t := range career.Topics {
			if !practiced[t.ID] {
				add(JourneyMission{ID: "try-" + t.ID, Kind: "drill", Title: "Try a new topic: " + t.Label,
					Why: t.Description, Link: "/interviews", Query: withQuery(jobQuery, "topics", t.ID), LinkLabel: "Practice this topic"})
				break
			}
		}
	}

	if in.Debrief != nil && len(in.Debrief.Analysis.StudyNext) > 0 {
		add(JourneyMission{ID: "debrief-study", Kind: "debrief", Title: "Study: " + in.Debrief.Analysis.StudyNext[0],
			Why: "Flagged in your last real-interview debrief.", Link: "/debrief", LinkLabel: "Open Debrief"})
	}

	if !in.HasPrep && in.ActiveJob != nil {
		add(JourneyMission{ID: "prep", Kind: "prep", Title: "Build your Prep Pack",
			Why: "Your pitch, the 10 most likely questions and answers grounded in your resume.", Link: "/prep", LinkLabel: "Build Prep Pack"})
	}

	return j
}

func setupDetail(in journeyInput) string {
	missing := []string{}
	if !in.HasResume {
		missing = append(missing, "resume")
	}
	if !in.HasJobs {
		missing = append(missing, "target job")
	}
	if !in.AIReady {
		missing = append(missing, "AI key")
	}
	if len(missing) == 0 {
		return "All set"
	}
	out := "Missing: "
	for i, m := range missing {
		if i > 0 {
			out += ", "
		}
		out += m
	}
	return out
}

func setupLink(in journeyInput) string {
	switch {
	case !in.HasResume:
		return "/resume"
	case !in.HasJobs:
		return "/job"
	case !in.AIReady:
		return "/ai-settings"
	}
	return "/resume"
}

func resumeDetail(score float64) string {
	if score <= 0 {
		return "Not scored yet"
	}
	return fmt.Sprintf("%.1f/10", score)
}

func gapDetail(g *career.GapAnalysis) string {
	if g == nil {
		return "Not analyzed yet"
	}
	return fmt.Sprintf("Technical fit %d%%", g.Content.TechnicalScore)
}

func doneDetail(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

// weakestEnglish returns the lowest language dimension when it is below the
// floor. Needs scored answers: without them there is nothing to judge.
func weakestEnglish(sc career.Scores) (string, int, bool) {
	if sc.AnswersPracticed == 0 {
		return "", 0, false
	}
	dims := []struct {
		name string
		val  int
	}{{"fluency", sc.Speaking}, {"grammar", sc.Grammar}, {"vocabulary", sc.TechnicalCommunication}}
	low := dims[0]
	for _, d := range dims[1:] {
		if d.val < low.val {
			low = d
		}
	}
	if low.val >= englishFloor {
		return "", 0, false
	}
	return low.name, low.val, true
}

// withQuery copies base and adds key/value pairs.
func withQuery(base map[string]string, kv ...string) map[string]string {
	out := make(map[string]string, len(base)+len(kv)/2)
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

func slug(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r+32)
		default:
			if len(out) > 0 && out[len(out)-1] != '-' {
				out = append(out, '-')
			}
		}
	}
	return string(out)
}
