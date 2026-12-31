package practice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

// Progress reports: every 10 completed mock interviews close a cycle. The
// report's numbers are computed from the stored scores (no AI, ready right
// away); the corrections of the weakest answers come from one AI call, made
// when the user opens the report.

// ProgressCounter is what the interview screens show: how far the user is in
// the current cycle.
type ProgressCounter struct {
	Total     int    `json:"total"`      // completed interviews, all time
	CycleSize int    `json:"cycle_size"` // 10
	InCycle   int    `json:"in_cycle"`   // 0-9 done in the current cycle
	NextIn    int    `json:"next_in"`    // interviews left for the next report
	ReportID  string `json:"report_id,omitempty"`
	// JustCompleted is true on the response of the interview that closed a
	// cycle, so the UI can celebrate and link to the new report.
	JustCompleted bool `json:"just_completed"`
}

// ReportSummary is one row of the reports list.
type ReportSummary struct {
	ID             string    `json:"id"`
	Cycle          int       `json:"cycle"`
	FromInterview  int       `json:"from_interview"`
	ToInterview    int       `json:"to_interview"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	Score          int       `json:"score"`
	Delta          *int      `json:"delta"` // vs previous cycle
	HasCorrections bool      `json:"has_corrections"`
}

// ProgressOverview powers the Progress screen.
type ProgressOverview struct {
	Counter ProgressCounter `json:"counter"`
	Reports []ReportSummary `json:"reports"`
}

// ProgressReportOutput is one full report.
type ProgressReportOutput struct {
	ID            string                    `json:"id"`
	Cycle         int                       `json:"cycle"`
	FromInterview int                       `json:"from_interview"`
	ToInterview   int                       `json:"to_interview"`
	PeriodStart   time.Time                 `json:"period_start"`
	PeriodEnd     time.Time                 `json:"period_end"`
	Stats         career.ReportStats        `json:"stats"`
	Corrections   *career.ReportCorrections `json:"corrections"`
}

const (
	maxSessionsScanned = 5000
	weakestForAI       = 5
)

// Progress returns the counter and the list of reports, creating any report
// whose cycle closed but was never built (older history, or a failed write).
func (s *Service) Progress(ctx context.Context, userID uuid.UUID) (*ProgressOverview, error) {
	sessions, reports, err := s.ensureReports(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := &ProgressOverview{Counter: counterFor(len(sessions), reports, false), Reports: []ReportSummary{}}
	for i := len(reports) - 1; i >= 0; i-- { // newest first
		rep := reports[i]
		sum := ReportSummary{
			ID: rep.ID.String(), Cycle: rep.Cycle,
			FromInterview: (rep.Cycle-1)*career.ReportCycleSize + 1, ToInterview: rep.Cycle * career.ReportCycleSize,
			PeriodStart: rep.PeriodStart, PeriodEnd: rep.PeriodEnd,
			Score: rep.Stats.Averages.Score, HasCorrections: rep.Corrections != nil,
		}
		if rep.Stats.Previous != nil {
			d := rep.Stats.Averages.Score - rep.Stats.Previous.Score
			sum.Delta = &d
		}
		out.Reports = append(out.Reports, sum)
	}
	return out, nil
}

// ProgressReport returns one full report.
func (s *Service) ProgressReport(ctx context.Context, userID, id uuid.UUID) (*ProgressReportOutput, error) {
	// Brings older reports up to the current scoring first.
	if _, _, err := s.ensureReports(ctx, userID); err != nil {
		return nil, err
	}
	rep, err := s.repo.FindProgressReport(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return reportOutput(ctx, rep), nil
}

// GenerateReportCorrections asks the AI to correct the cycle's weakest answers
// and stores the result. Calling it again regenerates.
func (s *Service) GenerateReportCorrections(ctx context.Context, userID, id uuid.UUID) (*ProgressReportOutput, error) {
	rep, err := s.repo.FindProgressReport(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if len(rep.Stats.Weakest) == 0 {
		return nil, fmt.Errorf("this cycle has no recorded answers to correct")
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}

	var corr *career.ReportCorrections
	// 8000 tokens: 10 answers with corrections don't get cut off mid-JSON.
	if err := completeJSON(ctx, llm, buildCorrectionsPrompt(&rep.Stats)+languageRule(ctx), 8000, func(text string) (e error) {
		corr, e = parseCorrections(text)
		return e
	}); err != nil {
		return nil, err
	}
	corr.GeneratedAt = time.Now().UTC()
	if err := s.repo.SaveReportCorrections(ctx, userID, id, corr); err != nil {
		return nil, err
	}
	rep.Corrections = corr
	return reportOutput(ctx, rep), nil
}

// progressAfterSession is called right after an interview is scored.
func (s *Service) progressAfterSession(ctx context.Context, userID uuid.UUID) *ProgressCounter {
	sessions, reports, err := s.ensureReports(ctx, userID)
	if err != nil {
		return nil // the counter is a bonus; never fail the scoring for it
	}
	c := counterFor(len(sessions), reports, true)
	return &c
}

func counterFor(total int, reports []career.ProgressReport, afterSession bool) ProgressCounter {
	c := ProgressCounter{Total: total, CycleSize: career.ReportCycleSize,
		InCycle: total % career.ReportCycleSize}
	c.NextIn = career.ReportCycleSize - c.InCycle
	if len(reports) > 0 {
		c.ReportID = reports[len(reports)-1].ID.String()
	}
	c.JustCompleted = afterSession && total > 0 && c.InCycle == 0
	return c
}

// ensureReports builds the report of every closed cycle that has none yet.
func (s *Service) ensureReports(ctx context.Context, userID uuid.UUID) ([]career.PracticeSession, []career.ProgressReport, error) {
	sessions, err := s.repo.ListSessionsAsc(ctx, userID, maxSessionsScanned)
	if err != nil {
		return nil, nil, err
	}
	reports, err := s.repo.ListProgressReports(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	byCycle := map[int]*career.ProgressReport{}
	for i := range reports {
		byCycle[reports[i].Cycle] = &reports[i]
	}

	created := false
	cycles := len(sessions) / career.ReportCycleSize
	for cycle := 1; cycle <= cycles; cycle++ {
		if old := byCycle[cycle]; old != nil {
			if old.Stats.Version < career.ReportStatsVersion {
				// Scoring improved since this report was made: recompute its
				// numbers from the stored answers (AI corrections are kept).
				first := (cycle - 1) * career.ReportCycleSize
				after := time.Time{}
				if first > 0 {
					after = sessions[first-1].CreatedAt
				}
				cycleSessions := sessions[first : first+career.ReportCycleSize]
				evals, err := s.repo.ListEvaluationsInRange(ctx, userID, after, cycleSessions[len(cycleSessions)-1].CreatedAt)
				if err != nil {
					return nil, nil, err
				}
				var prev *career.DimScores
				if p := byCycle[cycle-1]; p != nil {
					avg := p.Stats.Averages
					prev = &avg
				}
				old.Stats = buildReportStats(cycleSessions, rescoreEvaluations(evals), prev)
				if err := s.repo.UpdateProgressReportStats(ctx, userID, old.ID, old.Stats); err != nil {
					return nil, nil, err
				}
				created = true
			}
			continue
		}
		first := (cycle - 1) * career.ReportCycleSize
		cycleSessions := sessions[first : first+career.ReportCycleSize]
		after := time.Time{}
		if first > 0 {
			after = sessions[first-1].CreatedAt
		}
		until := cycleSessions[len(cycleSessions)-1].CreatedAt
		evals, err := s.repo.ListEvaluationsInRange(ctx, userID, after, until)
		if err != nil {
			return nil, nil, err
		}
		var prev *career.DimScores
		if p := byCycle[cycle-1]; p != nil {
			avg := p.Stats.Averages
			prev = &avg
		}
		rep := &career.ProgressReport{ID: uuid.New(), UserID: userID, Cycle: cycle,
			PeriodStart: cycleSessions[0].CreatedAt, PeriodEnd: until,
			Stats: buildReportStats(cycleSessions, rescoreEvaluations(evals), prev)}
		if err := s.repo.SaveProgressReport(ctx, rep); err != nil {
			return nil, nil, err
		}
		byCycle[cycle] = rep
		created = true
	}
	if created {
		if reports, err = s.repo.ListProgressReports(ctx, userID); err != nil {
			return nil, nil, err
		}
	}
	return sessions, reports, nil
}

func reportOutput(ctx context.Context, rep *career.ProgressReport) *ProgressReportOutput {
	stats := rep.Stats
	if langFrom(ctx) == "pt" {
		issues := make([]career.ReportIssue, len(stats.RecurringIssues))
		for i, is := range stats.RecurringIssues {
			is.Tip = issueTipPT(is.Tip)
			issues[i] = is
		}
		stats.RecurringIssues = issues
	}
	return &ProgressReportOutput{
		ID: rep.ID.String(), Cycle: rep.Cycle,
		FromInterview: (rep.Cycle-1)*career.ReportCycleSize + 1, ToInterview: rep.Cycle * career.ReportCycleSize,
		PeriodStart: rep.PeriodStart, PeriodEnd: rep.PeriodEnd,
		Stats: stats, Corrections: rep.Corrections,
	}
}

// issueTipsPT translates the scoring engine's tips for the report. Unknown
// tips are shown as they are.
var issueTipsPT = map[string]string{
	`Say "I am", never "I is".`:                                          `Diga "I am", nunca "I is".`,
	`Say "I have", never "I has".`:                                       `Diga "I have", nunca "I has".`,
	`Say "I am", never "I are".`:                                         `Diga "I am", nunca "I are".`,
	`Third person takes -s: "he has".`:                                   `Terceira pessoa leva -s: "he has" (não "he have").`,
	`Third person takes -s: "she has".`:                                  `Terceira pessoa leva -s: "she has" (não "she have").`,
	`Third person takes -s: "it has".`:                                   `Terceira pessoa leva -s: "it has" (não "it have").`,
	`Plural takes "are": "they are".`:                                    `Plural usa "are": "they are" (não "they is").`,
	`Plural takes "are": "we are".`:                                      `Plural usa "are": "we are" (não "we is").`,
	`"People" is plural: "people are".`:                                  `"People" é plural: "people are" (não "people is").`,
	`Drop "more": just "better".`:                                        `Tire o "more": só "better" (não "more better").`,
	`Drop "more": just "easier".`:                                        `Tire o "more": só "easier" (não "more easier").`,
	`"Information" has no plural.`:                                       `"Information" não tem plural (nada de "informations").`,
	`"Advice" has no plural.`:                                            `"Advice" não tem plural (nada de "advices").`,
	`"Feedback" has no plural.`:                                          `"Feedback" não tem plural (nada de "feedbacks").`,
	`"Software" has no plural.`:                                          `"Software" não tem plural (nada de "softwares").`,
	`"Knowledge" has no plural.`:                                         `"Knowledge" não tem plural (nada de "knowledges").`,
	`Say "explain to me".`:                                               `Diga "explain to me" (não "explain me").`,
	`Say "I agree".`:                                                     `Diga "I agree" (não "I am agree").`,
	`Say "depends on".`:                                                  `Diga "depends on" (não "depend of").`,
	`Use the -ing form: "responsible for making".`:                       `Depois de preposição use -ing: "responsible for making".`,
	`Use the -ing form: "experience in working".`:                        `Depois de preposição use -ing: "experience in working".`,
	"Answers too short — aim for 3-5 sentences with a concrete example.": "Respostas curtas demais — mire em 3 a 5 frases com um exemplo concreto.",
	"Slightly short answers — add one more sentence of detail.":          "Respostas um pouco curtas — acrescente mais uma frase de detalhe.",
	"Too long — tighten the answer, interviewers value directness.":      "Longas demais — enxugue a resposta, entrevistadores valorizam objetividade.",
	"Filler words (um, like, basically) — pause instead.":                "Palavras de preenchimento (um, like, basically) — faça uma pausa no lugar.",
	"You repeated words while thinking — slow down slightly.":            "Você repetiu palavras enquanto pensava — fale um pouco mais devagar.",
}

func issueTipPT(tip string) string {
	if pt, ok := issueTipsPT[tip]; ok {
		return pt
	}
	return tip
}

// ---- Computed part --------------------------------------------------------

var grammarTips = func() map[string]bool {
	m := map[string]bool{}
	for _, r := range grammarRules {
		m[r.tip] = true
	}
	return m
}()

// classifyTip groups the scoring engine's tips into recurring issues. Tips
// with numbers ("you said 40 words") are folded into one generic line so they
// add up across answers. Content tips are skipped: missed points are counted
// separately, point by point.
func classifyTip(tip string) (category, label string, ok bool) {
	switch {
	case grammarTips[tip]:
		return "grammar", tip, true
	case strings.HasPrefix(tip, "Too short"):
		return "length", "Answers too short — aim for 3-5 sentences with a concrete example.", true
	case strings.HasPrefix(tip, "Slightly short"):
		return "length", "Slightly short answers — add one more sentence of detail.", true
	case strings.HasPrefix(tip, "Too long"):
		return "length", tip, true
	case strings.Contains(tip, "filler words"):
		return "fluency", "Filler words (um, like, basically) — pause instead.", true
	case strings.HasPrefix(tip, "You repeated words"):
		return "fluency", tip, true
	}
	return "", "", false
}

// rescoreEvaluations re-grades stored answers with the current scorer, so a
// report never mixes old inflated numbers with new ones.
func rescoreEvaluations(evals []career.EvaluationDetail) []career.EvaluationDetail {
	out := append([]career.EvaluationDetail(nil), evals...)
	for i := range out {
		e := &out[i]
		if strings.TrimSpace(e.Transcript) == "" {
			continue
		}
		rubric := append(append([]string{}, e.Covered...), e.Missed...)
		ls := scoreAnswerLocally(e.ModelAnswer, e.Transcript, rubric)
		e.Score, e.Fluency, e.Grammar, e.Vocabulary, e.Content = ls.Score, ls.Fluency, ls.Grammar, ls.Vocabulary, ls.Content
		if len(rubric) > 0 {
			e.Covered, e.Missed = ls.Covered, ls.Missed
		}
		e.Tips = ls.Tips
	}
	return out
}

func buildReportStats(sessions []career.PracticeSession, evals []career.EvaluationDetail, prev *career.DimScores) career.ReportStats {
	st := career.ReportStats{Version: career.ReportStatsVersion,
		Sessions: len(sessions), Answers: len(evals), Previous: prev,
		Trend: []career.SessionPoint{}, Topics: []career.ReportTopic{},
		RecurringIssues: []career.ReportIssue{}, MissedPoints: []career.ReportMissed{},
		Weakest: []career.ReportAnswer{},
	}
	// Each session's bar is the average of its re-scored answers (answers of
	// a session: same interview, after the previous session, up to this one).
	var prevAt time.Time
	for _, s := range sessions {
		score, n := 0, 0
		for _, e := range evals {
			if e.InterviewID == s.InterviewID && e.CreatedAt.After(prevAt) && !e.CreatedAt.After(s.CreatedAt.Add(time.Minute)) {
				score += e.Score
				n++
			}
		}
		if n > 0 {
			score /= n
		} else {
			score = s.Score
		}
		st.Trend = append(st.Trend, career.SessionPoint{Date: s.CreatedAt, JobTitle: s.JobTitle, Score: score})
		prevAt = s.CreatedAt
	}
	if len(evals) == 0 {
		// Sessions without stored answers (very old data): use session scores.
		sum := 0
		for _, s := range sessions {
			sum += s.Score
		}
		if len(sessions) > 0 {
			st.Averages.Score = sum / len(sessions)
		}
		return st
	}

	var sum career.DimScores
	contentSum, contentN := 0, 0
	type topicAcc struct{ n, content int }
	topics := map[string]*topicAcc{}
	issues := map[string]*career.ReportIssue{}
	missed := map[string]*career.ReportMissed{}

	for _, e := range evals {
		sum.Score += e.Score
		sum.Fluency += e.Fluency
		sum.Grammar += e.Grammar
		sum.Vocabulary += e.Vocabulary
		hasRubric := len(e.Covered)+len(e.Missed) > 0
		if hasRubric {
			contentSum += e.Content
			contentN++
			if e.Topic != "" {
				acc := topics[e.Topic]
				if acc == nil {
					acc = &topicAcc{}
					topics[e.Topic] = acc
				}
				acc.n++
				acc.content += e.Content
			}
		}
		for _, tip := range e.Tips {
			cat, label, ok := classifyTip(tip)
			if !ok {
				continue
			}
			if is := issues[label]; is != nil {
				is.Count++
			} else {
				issues[label] = &career.ReportIssue{Category: cat, Tip: label, Count: 1}
			}
		}
		for _, p := range e.Missed {
			key := strings.ToLower(strings.TrimSpace(p))
			if key == "" {
				continue
			}
			if m := missed[key]; m != nil {
				m.Count++
			} else {
				missed[key] = &career.ReportMissed{Point: strings.TrimSpace(p), Topic: career.TopicLabel(e.Topic), Count: 1}
			}
		}
	}
	n := len(evals)
	st.Averages = career.DimScores{Score: sum.Score / n, Fluency: sum.Fluency / n,
		Grammar: sum.Grammar / n, Vocabulary: sum.Vocabulary / n}
	if contentN > 0 {
		st.Averages.Content = contentSum / contentN
	}

	for id, acc := range topics {
		st.Topics = append(st.Topics, career.ReportTopic{Topic: id, Label: career.TopicLabel(id),
			Answers: acc.n, Content: acc.content / acc.n})
	}
	sort.Slice(st.Topics, func(i, j int) bool {
		if st.Topics[i].Content != st.Topics[j].Content {
			return st.Topics[i].Content < st.Topics[j].Content
		}
		return st.Topics[i].Topic < st.Topics[j].Topic
	})

	for _, is := range issues {
		st.RecurringIssues = append(st.RecurringIssues, *is)
	}
	sort.Slice(st.RecurringIssues, func(i, j int) bool {
		if st.RecurringIssues[i].Count != st.RecurringIssues[j].Count {
			return st.RecurringIssues[i].Count > st.RecurringIssues[j].Count
		}
		return st.RecurringIssues[i].Tip < st.RecurringIssues[j].Tip
	})
	if len(st.RecurringIssues) > 6 {
		st.RecurringIssues = st.RecurringIssues[:6]
	}

	for _, m := range missed {
		st.MissedPoints = append(st.MissedPoints, *m)
	}
	sort.Slice(st.MissedPoints, func(i, j int) bool {
		if st.MissedPoints[i].Count != st.MissedPoints[j].Count {
			return st.MissedPoints[i].Count > st.MissedPoints[j].Count
		}
		return st.MissedPoints[i].Point < st.MissedPoints[j].Point
	})
	if len(st.MissedPoints) > 8 {
		st.MissedPoints = st.MissedPoints[:8]
	}

	// Best, worst and the weakest few — only answers with enough words to
	// judge (a 3-word answer is a recording problem, not English to correct).
	quotable := []career.EvaluationDetail{}
	for _, e := range evals {
		if len(strings.Fields(e.Transcript)) >= 5 {
			quotable = append(quotable, e)
		}
	}
	sort.SliceStable(quotable, func(i, j int) bool { return quotable[i].Score < quotable[j].Score })
	toAnswer := func(e career.EvaluationDetail) career.ReportAnswer {
		missedList := e.Missed
		if missedList == nil {
			missedList = []string{}
		}
		return career.ReportAnswer{Question: e.Question, Transcript: truncate(e.Transcript, 1200),
			ModelAnswer: truncate(e.ModelAnswer, 1200), Score: e.Score, Content: e.Content, Missed: missedList}
	}
	if len(quotable) > 0 {
		w := toAnswer(quotable[0])
		b := toAnswer(quotable[len(quotable)-1])
		st.Worst, st.Best = &w, &b
		for i := 0; i < len(quotable) && i < weakestForAI; i++ {
			st.Weakest = append(st.Weakest, toAnswer(quotable[i]))
		}
	}
	return st
}

// ---- AI part ----------------------------------------------------------------

func buildCorrectionsPrompt(st *career.ReportStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Averages this cycle (0-100): overall %d, fluency %d, grammar %d, vocabulary %d, content %d.\n",
		st.Averages.Score, st.Averages.Fluency, st.Averages.Grammar, st.Averages.Vocabulary, st.Averages.Content)
	if st.Previous != nil {
		fmt.Fprintf(&b, "Previous 10 interviews: overall %d, fluency %d, grammar %d, vocabulary %d, content %d.\n",
			st.Previous.Score, st.Previous.Fluency, st.Previous.Grammar, st.Previous.Vocabulary, st.Previous.Content)
	} else {
		b.WriteString("This is the candidate's first report (no previous cycle).\n")
	}
	if len(st.RecurringIssues) > 0 {
		b.WriteString("Recurring issues flagged by the scoring engine:\n")
		for _, is := range st.RecurringIssues {
			fmt.Fprintf(&b, "- [%s] %s (%dx)\n", is.Category, is.Tip, is.Count)
		}
	}
	if len(st.MissedPoints) > 0 {
		b.WriteString("Expected points most often left out:\n")
		for _, m := range st.MissedPoints {
			fmt.Fprintf(&b, "- %s (%s, %dx)\n", m.Point, orDash(m.Topic), m.Count)
		}
	}
	if len(st.Topics) > 0 {
		parts := []string{}
		for _, t := range st.Topics {
			parts = append(parts, fmt.Sprintf("%s %d%%", t.Label, t.Content))
		}
		fmt.Fprintf(&b, "Content coverage by topic (weakest first): %s.\n", strings.Join(parts, "; "))
	}

	var answers strings.Builder
	for i, a := range st.Weakest {
		fmt.Fprintf(&answers, "\nANSWER %d (score %d)\nQuestion: %s\nWhat the candidate said (speech-to-text, may contain transcription mistakes): %s\nModel answer: %s\nPoints left out: %s\n",
			i+1, a.Score, orDash(a.Question), a.Transcript, orDash(a.ModelAnswer), orDash(strings.Join(a.Missed, "; ")))
	}

	return fmt.Sprintf(`You are an English and interview coach for a tech professional preparing for international job interviews. They just completed 10 spoken mock interviews. Write their progress report corrections.

PROGRESS DATA:
%s
THEIR WEAKEST ANSWERS:
%s

Rules:
- "summary": 2-3 sentences on how they evolved (compare with the previous cycle if given) and the single most important thing to fix. Direct and encouraging, no flattery.
- "corrections": one entry per answer above, in the same order. "question" copied; "you_said" = a short excerpt (max 2 sentences) of what they said, verbatim; "corrected" = how a fluent professional would say THEIR answer — keep their real content and experience, fix the English, add the missing points only if they are clearly implied, never invent achievements, keep it to 3-5 sentences; "errors" = 1-4 real language mistakes from what they said, each with "wrong" (their exact words), "right" and a one-line "why". Ignore obvious speech-to-text artifacts (misrecognized technical words). If an answer has no real language mistakes, return an empty "errors" list and focus "corrected" on structure and missing points.
- "tips": 4-5 concrete, personal tips based on the recurring issues and their answers (not generic advice).
- "focus_next": 3 short goals for the next 10 interviews.
- Write everything in English unless a LANGUAGE rule below says otherwise.

Respond with ONLY this JSON, no markdown:
{"summary":"...","corrections":[{"question":"...","you_said":"...","corrected":"...","errors":[{"wrong":"...","right":"...","why":"..."}]}],"tips":["..."],"focus_next":["..."]}`,
		b.String(), answers.String())
}

func parseCorrections(text string) (*career.ReportCorrections, error) {
	var c career.ReportCorrections
	if err := decodeAIJSON(text, &c); err != nil {
		return nil, err
	}
	if strings.TrimSpace(c.Summary) == "" && len(c.Corrections) == 0 {
		return nil, emptyAIReply("report")
	}
	if c.Corrections == nil {
		c.Corrections = []career.AnswerCorrection{}
	}
	for i := range c.Corrections {
		if c.Corrections[i].Errors == nil {
			c.Corrections[i].Errors = []career.LanguageError{}
		}
	}
	if c.Tips == nil {
		c.Tips = []string{}
	}
	if c.FocusNext == nil {
		c.FocusNext = []string{}
	}
	return &c, nil
}
