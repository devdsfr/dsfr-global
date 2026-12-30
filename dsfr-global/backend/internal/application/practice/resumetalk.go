package practice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// Resume Talk: the spoken résumé. The opening of almost every international
// interview is "tell me about yourself" / "walk me through your resume"; this
// module trains it piece by piece until it comes out without reading.

// ResumeTalkOutput is the whole Resume Talk screen.
type ResumeTalkOutput struct {
	Pitches     []SpeechItemView `json:"pitches"` // base pitch first, then one per target job
	Experiences []SpeechItemView `json:"experiences"`
	Stars       []SpeechItemView `json:"stars"`
	Questions   []SpeechItemView `json:"questions"`
	HasResume   bool             `json:"has_resume"`
}

// SpeechItemInput creates or edits a Resume Talk item.
type SpeechItemInput struct {
	Kind    string   `json:"kind" binding:"omitempty,oneof=pitch experience star question"`
	Title   string   `json:"title" binding:"max=200"`
	Prompt  string   `json:"prompt" binding:"max=600"`
	NotesPT string   `json:"notes_pt" binding:"max=4000"`
	Script  *string  `json:"script" binding:"omitempty,max=6000"`
	Points  []string `json:"points" binding:"max=12"`
}

// PitchForJobInput asks for a pitch tailored to one target job.
type PitchForJobInput struct {
	JobID string `json:"job_id" binding:"required"`
}

// classicQuestions are asked in nearly every international interview.
var classicQuestions = []string{
	"Why do you want to work for an international company?",
	"Why are you looking to leave your current job?",
	"What was the biggest technical challenge you have faced?",
	"Tell me about a conflict in your team and how you handled it.",
}

const (
	pitchPrompt = "Tell me about yourself."
	starPrompt  = "Tell me about a challenging project you worked on."
	minStars    = 3
)

// ResumeTalk returns the items, grouped.
func (s *Service) ResumeTalk(ctx context.Context, userID uuid.UUID) (*ResumeTalkOutput, error) {
	items, err := s.repo.ListSpeechItems(ctx, userID, "resume", nil)
	if err != nil {
		return nil, err
	}
	out := &ResumeTalkOutput{Pitches: []SpeechItemView{}, Experiences: []SpeechItemView{},
		Stars: []SpeechItemView{}, Questions: []SpeechItemView{}}
	if _, err := s.repo.FindResumeByUser(ctx, userID); err == nil {
		out.HasResume = true
	}
	for i := range items {
		v := itemView(&items[i])
		switch items[i].Kind {
		case career.SpeechPitch:
			if items[i].JobID == nil {
				out.Pitches = append([]SpeechItemView{v}, out.Pitches...)
			} else {
				out.Pitches = append(out.Pitches, v)
			}
		case career.SpeechExperience:
			out.Experiences = append(out.Experiences, v)
		case career.SpeechStar:
			out.Stars = append(out.Stars, v)
		default:
			out.Questions = append(out.Questions, v)
		}
	}
	return out, nil
}

type resumeTalkPiece struct {
	Title     string   `json:"title"`
	Prompt    string   `json:"prompt"`
	Script    string   `json:"script"`
	Points    []string `json:"points"`
	FollowUps []string `json:"follow_ups"`
}

type resumeTalkDraft struct {
	Pitch       resumeTalkPiece   `json:"pitch"`
	Experiences []resumeTalkPiece `json:"experiences"`
	Stars       []resumeTalkPiece `json:"stars"`
	Questions   []resumeTalkPiece `json:"questions"`
}

// GenerateResumeTalk builds, in one AI call, whatever is missing: the base
// pitch, one piece per experience, at least three STAR stories and the
// classic questions. Existing items (and their progress) are never touched.
func (s *Service) GenerateResumeTalk(ctx context.Context, userID uuid.UUID) (*ResumeTalkOutput, error) {
	resume, err := s.repo.FindResumeByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("resume: %w", err)
	}
	items, err := s.repo.ListSpeechItems(ctx, userID, "resume", nil)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	stars, basePitch := 0, false
	for _, it := range items {
		have[it.Kind+"|"+strings.ToLower(strings.TrimSpace(it.Title))] = true
		have[it.Kind+"|"+strings.ToLower(strings.TrimSpace(it.Prompt))] = true
		if it.Kind == career.SpeechStar {
			stars++
		}
		if it.Kind == career.SpeechPitch && it.JobID == nil {
			basePitch = true
		}
	}

	complete := basePitch && stars >= minStars
	hasExperience := false
	for _, it := range items {
		hasExperience = hasExperience || it.Kind == career.SpeechExperience
	}
	for _, q := range classicQuestions {
		complete = complete && have[career.SpeechQuestion+"|"+strings.ToLower(q)]
	}
	if complete && hasExperience {
		return s.ResumeTalk(ctx, userID) // nothing to write: don't spend an AI call
	}

	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	var draft resumeTalkDraft
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildResumeTalkPrompt(resume.RawText, max(minStars-stars, 0)), 7000)
		if callErr == nil {
			callErr = jsonUnmarshalObject(text, &draft)
			if callErr == nil && strings.TrimSpace(draft.Pitch.Script) == "" && len(draft.Experiences) == 0 {
				callErr = fmt.Errorf("AI returned an empty draft, try again")
			}
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}

	sort := len(items)
	create := func(kind string, p resumeTalkPiece, defaultPrompt string) error {
		if strings.TrimSpace(p.Script) == "" {
			return nil
		}
		prompt := strings.TrimSpace(p.Prompt)
		if prompt == "" {
			prompt = defaultPrompt
		}
		title := strings.TrimSpace(p.Title)
		if title == "" {
			title = prompt
		}
		if have[kind+"|"+strings.ToLower(title)] || (kind == career.SpeechQuestion && have[kind+"|"+strings.ToLower(prompt)]) {
			return nil
		}
		sort++
		it := &career.SpeechItem{ID: uuid.New(), UserID: userID, Module: "resume", Kind: kind,
			Title: truncateRunes(title, 200), Prompt: prompt, Script: strings.TrimSpace(p.Script),
			Points: nonNil(p.Points), FollowUps: nonNil(p.FollowUps), Level: career.SupportScript, Sort: sort}
		have[kind+"|"+strings.ToLower(title)] = true
		have[kind+"|"+strings.ToLower(prompt)] = true
		return s.repo.CreateSpeechItem(ctx, it)
	}

	if !basePitch {
		draft.Pitch.Title = "My pitch"
		if err := create(career.SpeechPitch, draft.Pitch, pitchPrompt); err != nil {
			return nil, err
		}
	}
	for _, p := range draft.Experiences {
		if err := create(career.SpeechExperience, p, "Walk me through this experience."); err != nil {
			return nil, err
		}
	}
	for i, p := range draft.Stars {
		if stars+i >= minStars+2 { // a few spare stories at most
			break
		}
		if err := create(career.SpeechStar, p, starPrompt); err != nil {
			return nil, err
		}
	}
	for _, p := range draft.Questions {
		if err := create(career.SpeechQuestion, p, ""); err != nil {
			return nil, err
		}
	}
	// Every classic question must be trainable even when the AI skipped one:
	// it is created without a script, for "Rewrite from my notes" or by hand.
	for _, q := range classicQuestions {
		if have[career.SpeechQuestion+"|"+strings.ToLower(q)] {
			continue
		}
		sort++
		it := &career.SpeechItem{ID: uuid.New(), UserID: userID, Module: "resume", Kind: career.SpeechQuestion,
			Title: q, Prompt: q, Points: []string{}, FollowUps: []string{}, Level: career.SupportScript, Sort: sort}
		if err := s.repo.CreateSpeechItem(ctx, it); err != nil {
			return nil, err
		}
		have[career.SpeechQuestion+"|"+strings.ToLower(q)] = true
	}
	return s.ResumeTalk(ctx, userID)
}

func buildResumeTalkPrompt(resume string, starsNeeded int) string {
	questions := "\n- " + strings.Join(classicQuestions, "\n- ")
	return fmt.Sprintf(`You coach a Brazilian software engineer to talk about their own résumé in English in international job interviews ("Tell me about yourself", "Walk me through your resume"). Write the spoken pieces they will practice out loud until they can say them without reading.

RÉSUMÉ:
%s

Write:
1. "pitch": the answer to "Tell me about yourself" — 60 to 90 seconds spoken (150-210 words): who they are, main stack, current experiences, education, and what they are looking for (an international remote role). "points": 5 short phrases with its key facts.
2. "experiences": one piece per job or relevant project in the résumé, newest first. "title": "Role — Company". "script": 3-5 sentences (what they did, the stack, the impact). "points": 3-4 key facts. "follow_ups": 2 questions an interviewer would ask about it.
3. "stars": %d STAR stories ("Tell me about a challenging project") built from REAL projects in the résumé, including the candidate's own projects if listed. "title": a short name for the story. "script": spoken, 5-8 sentences following Situation, Task, Action, Result. "points": the 4 STAR facts, one short phrase each. "follow_ups": 2 questions.
4. "questions": an answer to each of these, grounded in the résumé (4-6 sentences each), with "prompt" set to the question exactly:%s

Rules:
- Natural spoken English (B2/C1): short sentences, first person, contractions are fine. No buzzword lists.
- NEVER invent employers, titles, dates, numbers, metrics or achievements that are not in the résumé. When a story needs a detail the résumé does not give (a result, a number, the conflict itself), keep a clear placeholder in square brackets for the candidate to fill, e.g. "[result — e.g. how much faster it got]".
- Do not mention salary.

Respond with ONLY this JSON, no markdown:
{"pitch":{"script":"...","points":["..."]},"experiences":[{"title":"...","script":"...","points":["..."],"follow_ups":["..."]}],"stars":[{"title":"...","script":"...","points":["..."],"follow_ups":["..."]}],"questions":[{"prompt":"...","script":"...","points":["..."],"follow_ups":["..."]}]}`,
		truncate(resume, 6000), max(starsNeeded, 1), questions)
}

// PitchForJob creates (or rewrites) the pitch tailored to a target job.
func (s *Service) PitchForJob(ctx context.Context, userID uuid.UUID, in PitchForJobInput) (*SpeechItemView, error) {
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
	var p resumeTalkPiece
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildJobPitchPrompt(resume.RawText, job), 2500)
		if callErr == nil {
			callErr = jsonUnmarshalObject(text, &p)
			if callErr == nil && strings.TrimSpace(p.Script) == "" {
				callErr = fmt.Errorf("AI returned an empty pitch, try again")
			}
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}

	items, err := s.repo.ListSpeechItems(ctx, userID, "resume", nil)
	if err != nil {
		return nil, err
	}
	title := truncateRunes("Pitch — "+job.Title, 200)
	for i := range items {
		if items[i].Kind == career.SpeechPitch && items[i].JobID != nil && *items[i].JobID == jobID {
			it := &items[i]
			it.Title, it.Script, it.Points, it.FollowUps = title, strings.TrimSpace(p.Script), nonNil(p.Points), nonNil(p.FollowUps)
			if err := s.repo.UpdateSpeechItem(ctx, it); err != nil {
				return nil, err
			}
			v := itemView(it)
			return &v, nil
		}
	}
	it := &career.SpeechItem{ID: uuid.New(), UserID: userID, Module: "resume", Kind: career.SpeechPitch,
		Title: title, Prompt: pitchPrompt, Script: strings.TrimSpace(p.Script), Points: nonNil(p.Points),
		FollowUps: nonNil(p.FollowUps), JobID: &jobID, Level: career.SupportScript, Sort: len(items) + 1}
	if err := s.repo.CreateSpeechItem(ctx, it); err != nil {
		return nil, err
	}
	v := itemView(it)
	return &v, nil
}

func buildJobPitchPrompt(resume string, job *career.Job) string {
	return fmt.Sprintf(`Write the spoken answer to "Tell me about yourself" for this candidate, tailored to the job below: lead with what the job values most (e.g. APIs, testing, observability, the stack) using ONLY real experience from the résumé. 60-90 seconds spoken (150-210 words), natural first-person English a B2/C1 speaker can say out loud. Never invent employers, numbers or achievements; use a [bracketed placeholder] where a detail is missing.

JOB: %s at %s (%s). Stack: %s.
%s

RÉSUMÉ:
%s

Respond with ONLY this JSON, no markdown:
{"script":"...","points":["5 short phrases with the key facts"],"follow_ups":["2 questions this interviewer would ask next"]}`,
		job.Title, orDash(job.Company), orDash(job.Seniority), orDash(job.Stack),
		truncate(job.RawText, 2500), truncate(resume, 5000))
}

// CreateResumeItem adds a piece (typically a STAR story or a question).
func (s *Service) CreateResumeItem(ctx context.Context, userID uuid.UUID, in SpeechItemInput) (*SpeechItemView, error) {
	kind := in.Kind
	if kind == "" {
		kind = career.SpeechStar
	}
	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		switch kind {
		case career.SpeechStar:
			prompt = starPrompt
		case career.SpeechPitch:
			prompt = pitchPrompt
		}
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = prompt
	}
	if title == "" {
		return nil, fmt.Errorf("give it a title or a question")
	}
	items, err := s.repo.ListSpeechItems(ctx, userID, "resume", nil)
	if err != nil {
		return nil, err
	}
	it := &career.SpeechItem{ID: uuid.New(), UserID: userID, Module: "resume", Kind: kind, Title: title,
		Prompt: prompt, NotesPT: strings.TrimSpace(in.NotesPT), Points: nonNil(in.Points),
		Level: career.SupportScript, Sort: len(items) + 1}
	if in.Script != nil {
		it.Script = strings.TrimSpace(*in.Script)
	}
	if err := s.repo.CreateSpeechItem(ctx, it); err != nil {
		return nil, err
	}
	v := itemView(it)
	return &v, nil
}

// UpdateSpeechItem edits the texts of an item (any module).
func (s *Service) UpdateSpeechItem(ctx context.Context, userID, id uuid.UUID, in SpeechItemInput) (*SpeechItemView, error) {
	it, err := s.repo.FindSpeechItem(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if t := strings.TrimSpace(in.Title); t != "" {
		it.Title = t
	}
	if p := strings.TrimSpace(in.Prompt); p != "" {
		it.Prompt = p
	}
	it.NotesPT = strings.TrimSpace(in.NotesPT)
	if in.Script != nil {
		it.Script = strings.TrimSpace(*in.Script)
	}
	if in.Points != nil {
		it.Points = in.Points
	}
	if err := s.repo.UpdateSpeechItem(ctx, it); err != nil {
		return nil, err
	}
	v := itemView(it)
	return &v, nil
}

func (s *Service) DeleteSpeechItem(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.DeleteSpeechItem(ctx, userID, id)
}

// RewriteFromNotes turns the user's Portuguese notes into the English script
// (STAR structure for stories), keeping only facts from the notes and résumé.
func (s *Service) RewriteFromNotes(ctx context.Context, userID, id uuid.UUID) (*SpeechItemView, error) {
	it, err := s.repo.FindSpeechItem(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if it.Module != "resume" {
		return nil, fmt.Errorf("only Resume Talk pieces can be rewritten here")
	}
	if strings.TrimSpace(it.NotesPT) == "" && strings.TrimSpace(it.Script) == "" {
		return nil, fmt.Errorf("%s", tr(ctx, "write your notes first (in Portuguese is fine)", "escreva suas notas primeiro (em português mesmo)"))
	}
	resumeText := ""
	if r, err := s.repo.FindResumeByUser(ctx, userID); err == nil {
		resumeText = r.RawText
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	var p resumeTalkPiece
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildRewritePrompt(it, resumeText), 2500)
		if callErr == nil {
			callErr = jsonUnmarshalObject(text, &p)
			if callErr == nil && strings.TrimSpace(p.Script) == "" {
				callErr = fmt.Errorf("AI returned an empty text, try again")
			}
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}
	it.Script = strings.TrimSpace(p.Script)
	it.Points, it.FollowUps = nonNil(p.Points), nonNil(p.FollowUps)
	if t := strings.TrimSpace(p.Title); t != "" && it.Kind == career.SpeechStar && (it.Title == "" || it.Title == starPrompt) {
		it.Title = truncateRunes(t, 200)
	}
	if err := s.repo.UpdateSpeechItem(ctx, it); err != nil {
		return nil, err
	}
	v := itemView(it)
	return &v, nil
}

func buildRewritePrompt(it *career.SpeechItem, resume string) string {
	shape := "4-6 natural spoken sentences answering the question."
	switch it.Kind {
	case career.SpeechStar:
		shape = "a STAR story in 5-8 spoken sentences: Situation, Task, Action, Result (in that order, without labeling them). \"points\" = the 4 STAR facts."
	case career.SpeechPitch:
		shape = "a 60-90 second answer (150-210 words): who they are, stack, experience, education, what they look for."
	case career.SpeechExperience:
		shape = "3-5 sentences: what they did, the stack, the impact."
	}
	return fmt.Sprintf(`Write what a Brazilian software engineer will say out loud, in English, in an international job interview.

Question: %s
Title: %s
Their notes (Portuguese or English): %s
Current text (may be empty): %s
Their résumé, for context: %s

Write %s Natural first-person English a B2/C1 speaker can say without reading. Use ONLY facts from the notes and the résumé — never invent numbers, names or achievements; keep a [bracketed placeholder] where a detail is missing.

Respond with ONLY this JSON, no markdown:
{"title":"short name for it","script":"...","points":["3-5 short key phrases"],"follow_ups":["2 questions an interviewer would ask next"]}`,
		orDash(it.Prompt), orDash(it.Title), orDash(truncate(it.NotesPT, 3000)), orDash(truncate(it.Script, 3000)),
		orDash(truncate(resume, 4000)), shape)
}
