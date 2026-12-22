package practice

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

// CoachInput is one message from the user to DSFR Coach.
type CoachInput struct {
	Message string `json:"message" binding:"required,max=2000"`
}

// CoachReply is the exchange just stored: the user's message and the answer.
type CoachReply struct {
	User      career.CoachMessage `json:"user"`
	Assistant career.CoachMessage `json:"assistant"`
}

const (
	coachHistoryForPrompt = 20  // recent turns the model sees verbatim
	coachHistoryForScreen = 100 // what the chat screen shows
)

// The coach's memory has two layers:
//  1. the conversation itself, persisted in coach_messages (recent turns go
//     into every prompt);
//  2. a profile snapshot rebuilt from the user's real data on every message —
//     résumé, target job, scores, topic results, GAP and last debrief — so the
//     coach "remembers" progress made anywhere in the app, not only in chat.

// CoachHistory returns the stored conversation, oldest first.
func (s *Service) CoachHistory(ctx context.Context, userID uuid.UUID) ([]career.CoachMessage, error) {
	return s.repo.ListCoachMessages(ctx, userID, coachHistoryForScreen)
}

// ClearCoach wipes the conversation memory.
func (s *Service) ClearCoach(ctx context.Context, userID uuid.UUID) error {
	return s.repo.ClearCoachMessages(ctx, userID)
}

// AskCoach answers one message. The model is called before anything is saved,
// so a failed call never leaves a question without an answer in the history.
func (s *Service) AskCoach(ctx context.Context, userID uuid.UUID, in CoachInput) (*CoachReply, error) {
	message := strings.TrimSpace(in.Message)
	if message == "" {
		return nil, fmt.Errorf("message is empty")
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	history, err := s.repo.ListCoachMessages(ctx, userID, coachHistoryForPrompt)
	if err != nil {
		return nil, err
	}
	profile := s.coachProfile(ctx, userID)

	answer, err := llm.Complete(ctx, buildCoachPrompt(profile, history, message), 1500)
	if err != nil {
		return nil, err
	}
	answer = strings.TrimSpace(stripFences(answer))
	if answer == "" {
		return nil, fmt.Errorf("the coach returned an empty answer, try again")
	}

	userMsg := career.CoachMessage{ID: uuid.New(), UserID: userID, Role: "user", Content: message}
	if err := s.repo.SaveCoachMessage(ctx, &userMsg); err != nil {
		return nil, err
	}
	botMsg := career.CoachMessage{ID: uuid.New(), UserID: userID, Role: "assistant", Content: answer}
	if err := s.repo.SaveCoachMessage(ctx, &botMsg); err != nil {
		return nil, err
	}
	return &CoachReply{User: userMsg, Assistant: botMsg}, nil
}

// coachProfile summarizes what the app knows about the user. Every part is
// best effort: a missing résumé or job just leaves that line out.
func (s *Service) coachProfile(ctx context.Context, userID uuid.UUID) string {
	var b strings.Builder
	line := func(format string, args ...any) {
		b.WriteString(fmt.Sprintf(format, args...))
		b.WriteString("\n")
	}

	job, _ := s.repo.FindActiveJob(ctx, userID)
	if job != nil {
		line("Target job: %s at %s (%s). Stack: %s.", job.Title, orDash(job.Company), orDash(job.Seniority), orDash(job.Stack))
		if job.ResumeScore > 0 {
			line("Résumé match for this job: %.1f/10.", job.ResumeScore)
		}
	} else {
		line("Target job: not registered yet.")
	}
	if resume, err := s.ResumeForJob(ctx, userID, job); err == nil && resume != nil {
		line("Résumé (excerpt):\n%s", truncate(resume.RawText, 1500))
	} else {
		line("Résumé: not registered yet.")
	}

	if sc, err := s.repo.ComputeScores(ctx, userID); err == nil {
		if sc.AnswersPracticed > 0 || sc.RealInterviews > 0 {
			line("DSFR Score: readiness %d, interview %d, fluency %d, grammar %d, vocabulary %d. %d practice sessions, %d real interviews debriefed.",
				sc.OverallReadiness, sc.Interview, sc.Speaking, sc.Grammar, sc.TechnicalCommunication,
				sc.SessionsPracticed, sc.RealInterviews)
		} else {
			line("Practice: no mock interview scored yet.")
		}
	}
	if topics, err := s.repo.TopicBreakdown(ctx, userID); err == nil && len(topics) > 0 {
		parts := make([]string, 0, len(topics))
		for _, t := range topics {
			parts = append(parts, fmt.Sprintf("%s %d%% (%d answers)", t.Label, t.AverageContent, t.Answers))
		}
		line("Topic content coverage (weakest first): %s.", strings.Join(parts, "; "))
	}
	if job != nil {
		if gap, err := s.repo.FindLatestGapAnalysis(ctx, userID, job.ID); err == nil {
			missing := make([]string, 0, len(gap.Content.MissingTechnologies))
			for _, t := range gap.Content.MissingTechnologies {
				missing = append(missing, t.Name+" ("+t.Importance+")")
			}
			line("GAP analysis: technical fit %d%%. %s Missing: %s.", gap.Content.TechnicalScore,
				gap.Content.Summary, orDash(strings.Join(missing, ", ")))
		}
	}
	if list, err := s.repo.ListDebriefsByUser(ctx, userID, 1); err == nil && len(list) > 0 {
		d := list[0]
		line("Last real interview debrief (%s): score %d. %s Study next: %s.",
			d.CreatedAt.Format("2006-01-02"), d.Score, d.Analysis.Summary,
			orDash(strings.Join(d.Analysis.StudyNext, ", ")))
	}
	return b.String()
}

func buildCoachPrompt(profile string, history []career.CoachMessage, message string) string {
	var conv strings.Builder
	for _, m := range history {
		who := "Candidate"
		if m.Role == "assistant" {
			who = "Coach"
		}
		conv.WriteString(who)
		conv.WriteString(": ")
		conv.WriteString(truncate(m.Content, 1200))
		conv.WriteString("\n\n")
	}
	if conv.Len() == 0 {
		conv.WriteString("(This is the first message.)\n")
	}

	return fmt.Sprintf(`You are DSFR Coach, a warm but direct career mentor for tech professionals who want to land international remote jobs. You know this candidate's real data (below) and the whole conversation so far. Your measure of success: does your answer increase their chance of getting hired?

WHAT YOU KNOW ABOUT THE CANDIDATE (from the app, always current):
%s
THE APP THEY USE (suggest a screen when it is the right next step, by name):
Resume Match (score and tailor the résumé to a job), GAP Analysis (compatibility and what is missing), Interviews (spoken mock interviews, can drill one topic), Prep Pack (dossier for a real interview), Debrief (analysis after a real interview), My Journey (their step-by-step path).

RULES:
- Reply in the SAME language the candidate writes in (Portuguese or English).
- If they write in English and make a meaningful mistake, add at the end one short line starting with "💬 English tip:" showing the natural way to say it. Skip it when their English is fine or they wrote in Portuguese.
- Be concrete and grounded in their data. Never invent experience, employers, numbers or skills they do not have, and never advise them to lie on a résumé or in an interview.
- Keep it short: usually under 180 words. Plain text; short lists are fine; no markdown headings.
- When they ask to practice, you can run a mini mock interview here: ask ONE question at a time and give brief feedback on each answer.
- Never help with covert assistance during a live interview (feeding answers in real time, hidden prompts). Say plainly that you won't, and offer to prepare them beforehand instead.

CONVERSATION SO FAR:
%s
Candidate: %s

Coach:`, profile, conv.String(), message)
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
