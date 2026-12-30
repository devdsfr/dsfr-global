package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// Speaking practice engine shared by Daily Practice and Resume Talk.
//
// Every attempt is scored offline, instantly and for free:
//   - flow: long pauses ("freezes") per minute, pace (words per minute) and
//     filler density — measured from the recording, not from the AI;
//   - coverage: which points of the model text were said (same matcher as
//     the interview scorer, tolerant to speech-to-text mistakes);
//   - grammar: the curated list of common mistakes.
// Progression removes the support gradually: script → key points → nothing.

// AttemptInput is one recording sent by the browser.
type AttemptInput struct {
	Support        int    `json:"support" binding:"min=1,max=3"`
	Kind           string `json:"kind" binding:"omitempty,oneof=main follow_up"`
	Prompt         string `json:"prompt" binding:"max=600"`
	Transcript     string `json:"transcript" binding:"max=8000"`
	DurationMs     int    `json:"duration_ms" binding:"min=0,max=900000"`
	LongPauses     int    `json:"long_pauses" binding:"min=0,max=500"`
	LongestPauseMs int    `json:"longest_pause_ms" binding:"min=0,max=900000"`
}

// AttemptOutput is the scored attempt plus what changed on the item.
type AttemptOutput struct {
	Attempt  SpeechAttemptView `json:"attempt"`
	Item     SpeechItemView    `json:"item"`
	Unlocked bool              `json:"unlocked"` // a new support level opened
	Mastered bool              `json:"mastered"` // passed with no support
}

// SpeechItemView is the API shape of an item.
type SpeechItemView struct {
	ID        string                `json:"id"`
	Module    string                `json:"module"`
	Kind      string                `json:"kind"`
	Title     string                `json:"title"`
	Prompt    string                `json:"prompt"`
	NotesPT   string                `json:"notes_pt"`
	Script    string                `json:"script"`
	Points    []string              `json:"points"`
	Phrases   []career.SpeechPhrase `json:"phrases"`
	FollowUps []string              `json:"follow_ups"`
	Day       string                `json:"day,omitempty"`
	Team      string                `json:"team,omitempty"`
	JobID     string                `json:"job_id,omitempty"`
	Level     int                   `json:"level"`
	BestScore int                   `json:"best_score"`
	Attempts  int                   `json:"attempts"`
	// Target is the ideal speaking time in seconds (pitch: 60-90s).
	TargetMinSec int `json:"target_min_sec,omitempty"`
	TargetMaxSec int `json:"target_max_sec,omitempty"`
}

// SpeechAttemptView is the API shape of an attempt.
type SpeechAttemptView struct {
	ID             string                   `json:"id"`
	ItemID         string                   `json:"item_id"`
	Support        int                      `json:"support"`
	Kind           string                   `json:"kind"`
	Prompt         string                   `json:"prompt"`
	Transcript     string                   `json:"transcript"`
	DurationMs     int                      `json:"duration_ms"`
	LongPauses     int                      `json:"long_pauses"`
	LongestPauseMs int                      `json:"longest_pause_ms"`
	Words          int                      `json:"words"`
	WPM            int                      `json:"wpm"`
	Fillers        int                      `json:"fillers"`
	Flow           int                      `json:"flow"`
	Coverage       int                      `json:"coverage"`
	Grammar        int                      `json:"grammar"`
	Score          int                      `json:"score"`
	XP             int                      `json:"xp"`
	Covered        []string                 `json:"covered"`
	Missed         []string                 `json:"missed"`
	Tips           []string                 `json:"tips"`
	Correction     *career.SpeechCorrection `json:"correction"`
	CreatedAt      time.Time                `json:"created_at"`
}

// SpeechStatsOutput feeds the evolution panel of both modules.
type SpeechStatsOutput struct {
	Days     []career.SpeechDayStat `json:"days"`
	Streak   int                    `json:"streak"` // consecutive days with practice, ending today or yesterday
	XPTotal  int                    `json:"xp_total"`
	Rank     string                 `json:"rank"`
	ThisWeek WeekStat               `json:"this_week"`
	LastWeek WeekStat               `json:"last_week"`
}

// WeekStat sums seven days of practice.
type WeekStat struct {
	Attempts   int `json:"attempts"`
	SpeakingMs int `json:"speaking_ms"`
	AvgScore   int `json:"avg_score"`
	AvgFlow    int `json:"avg_flow"`
	LongPauses int `json:"long_pauses"`
	// PausesPerMin is the freeze rate: the clearest sign of flow improving.
	PausesPerMin float64 `json:"pauses_per_min"`
}

const (
	pitchMinSec = 60
	pitchMaxSec = 90
)

func itemView(it *career.SpeechItem) SpeechItemView {
	v := SpeechItemView{
		ID: it.ID.String(), Module: it.Module, Kind: it.Kind, Title: it.Title, Prompt: it.Prompt,
		NotesPT: it.NotesPT, Script: it.Script, Points: nonNil(it.Points), Phrases: it.Phrases,
		FollowUps: nonNil(it.FollowUps), Team: it.Team, Level: it.Level, BestScore: it.BestScore, Attempts: it.Attempts,
	}
	if v.Phrases == nil {
		v.Phrases = []career.SpeechPhrase{}
	}
	if it.Day != nil {
		v.Day = it.Day.Format("2006-01-02")
	}
	if it.JobID != nil {
		v.JobID = it.JobID.String()
	}
	if it.Kind == career.SpeechPitch {
		v.TargetMinSec, v.TargetMaxSec = pitchMinSec, pitchMaxSec
	}
	return v
}

func attemptView(a *career.SpeechAttempt) SpeechAttemptView {
	return SpeechAttemptView{
		ID: a.ID.String(), ItemID: a.ItemID.String(), Support: a.Support, Kind: a.Kind, Prompt: a.Prompt,
		Transcript: a.Transcript, DurationMs: a.DurationMs, LongPauses: a.LongPauses, LongestPauseMs: a.LongestPauseMs,
		Words: a.Words, WPM: a.WPM, Fillers: a.Fillers, Flow: a.Flow, Coverage: a.Coverage, Grammar: a.Grammar,
		Score: a.Score, XP: a.XP, Covered: nonNil(a.Covered), Missed: nonNil(a.Missed), Tips: nonNil(a.Tips),
		Correction: a.Correction, CreatedAt: a.CreatedAt,
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// ---- Scoring ----------------------------------------------------------------

// speechScore is the offline evaluation of one recording.
type speechScore struct {
	Words, WPM, Fillers, Flow, Coverage, Grammar, Score, XP int
	Covered, Missed, Tips                                   []string
}

// scoreSpeech grades a recording against an item. It is a pure function so
// the rules can be tested without a browser.
func scoreSpeech(lang string, it *career.SpeechItem, in AttemptInput) speechScore {
	t := func(en, pt string) string { return jt(lang, en, pt) }
	var sc speechScore
	tokens := tokenize(in.Transcript)
	sc.Words = len(tokens)
	minutes := float64(in.DurationMs) / 60000
	if minutes > 0 {
		sc.WPM = int(math.Round(float64(sc.Words) / minutes))
	}
	for _, tok := range tokens {
		if fillerWords[tok] {
			sc.Fillers++
		}
	}

	// Flow ----------------------------------------------------------------
	if sc.Words >= 5 {
		perMin := float64(in.LongPauses) / math.Max(minutes, 0.25)
		pauseScore := 100 - perMin*20
		if in.LongestPauseMs > 6000 {
			pauseScore -= 10
		}
		pace := 100.0
		switch {
		case sc.WPM < 100:
			pace = 100 - float64(100-sc.WPM)*1.2
		case sc.WPM > 165:
			pace = 100 - float64(sc.WPM-165)
		}
		fillerScore := 100 - float64(sc.Fillers)*100/float64(sc.Words)*8
		sc.Flow = clamp(int(math.Round(0.45*clampF(pauseScore) + 0.35*clampF(pace) + 0.20*clampF(fillerScore))))
	}

	// Content and grammar ---------------------------------------------------
	main := in.Kind != "follow_up"
	reference := ""
	if main {
		reference = it.Script
	}
	ls := scoreAnswerLocally(reference, in.Transcript, pointsFor(main, it))
	sc.Grammar = ls.Grammar
	sc.Coverage = -1
	if main && (strings.TrimSpace(it.Script) != "" || len(it.Points) > 0) {
		sc.Coverage = ls.Content
		sc.Covered, sc.Missed = ls.Covered, ls.Missed
	}
	if sc.Words < 5 {
		sc.Grammar = 0
	}

	switch {
	case sc.Words < 5:
		sc.Score = 0
	case sc.Coverage >= 0:
		sc.Score = clamp(int(math.Round(0.45*float64(sc.Flow) + 0.35*float64(sc.Coverage) + 0.20*float64(sc.Grammar))))
	default:
		sc.Score = clamp(int(math.Round(0.75*float64(sc.Flow) + 0.25*float64(sc.Grammar))))
	}

	// XP: harder support pays more, follow-ups are a bonus round.
	mult := map[int]float64{1: 1, 2: 1.5, 3: 2}[in.Support]
	if !main {
		mult = 0.5
	}
	sc.XP = int(math.Round(float64(sc.Score) / 10 * mult))

	// Tips, most useful first -----------------------------------------------
	tips := []string{}
	if sc.Words < 5 {
		tips = append(tips, t("Almost nothing was recorded — check the microphone and speak for at least 20 seconds.",
			"Quase nada foi gravado — confira o microfone e fale por pelo menos 20 segundos."))
	}
	if in.LongPauses > 0 && sc.Words >= 5 {
		tips = append(tips, fmt.Sprintf(t("You froze %d time(s) (longest %.0fs). When you blank, keep going with an anchor phrase like \"What I mean is…\" instead of stopping.",
			"Você travou %d vez(es) (a maior pausa foi de %.0fs). Quando der branco, continue com uma frase-âncora como \"What I mean is…\" em vez de parar."),
			in.LongPauses, float64(in.LongestPauseMs)/1000))
	}
	if it.Kind == career.SpeechPitch && main && sc.Words >= 5 {
		secs := in.DurationMs / 1000
		switch {
		case secs < pitchMinSec:
			tips = append(tips, fmt.Sprintf(t("Your pitch took %ds — aim for 60-90s: add what you are looking for or one result.",
				"Seu pitch durou %ds — mire em 60-90s: acrescente o que você busca ou um resultado."), secs))
		case secs > pitchMaxSec:
			tips = append(tips, fmt.Sprintf(t("Your pitch took %ds — keep it under 90s: cut details, keep stack, experience and goal.",
				"Seu pitch durou %ds — fique abaixo de 90s: corte detalhes, mantenha stack, experiência e objetivo."), secs))
		}
	}
	if sc.Words >= 5 && sc.WPM > 0 && sc.WPM < 90 {
		tips = append(tips, fmt.Sprintf(t("Pace %d words/min — a bit slow. Use shorter sentences and link them with \"and then\", \"so\", \"because\".",
			"Ritmo de %d palavras/min — um pouco devagar. Use frases mais curtas e ligue com \"and then\", \"so\", \"because\"."), sc.WPM))
	}
	if sc.Words >= 5 && sc.Fillers*100/sc.Words >= 4 {
		tips = append(tips, t("Many filler words (um, like, basically) — a short silent pause sounds more confident.",
			"Muitas palavras de preenchimento (um, like, basically) — uma pausa curta em silêncio passa mais segurança."))
	}
	if sc.Coverage >= 0 && len(sc.Missed) > 0 && sc.Words >= 5 {
		missed := sc.Missed
		if len(missed) > 3 {
			missed = missed[:3]
		}
		tips = append(tips, t("You left out: ", "Ficou faltando: ")+strings.Join(missed, "; ")+".")
	}
	for _, tip := range ls.Tips {
		if cat, label, ok := classifyTip(tip); ok && cat == "grammar" {
			if lang == "pt" {
				label = issueTipPT(label)
			}
			tips = append(tips, label)
		}
	}
	sc.Tips = tips
	return sc
}

func pointsFor(main bool, it *career.SpeechItem) []string {
	if !main {
		return nil
	}
	return it.Points
}

func clampF(v float64) float64 {
	return math.Max(0, math.Min(100, v))
}

// progress applies a main attempt to the item's level. Any support can be
// chosen; passing one unlocks the next, passing "free" masters the item.
func progress(it *career.SpeechItem, support, score int) (unlocked, mastered bool) {
	if it.Level < career.SupportScript {
		it.Level = career.SupportScript
	}
	if score >= career.MasteryScore && support == career.SupportFree && it.Level < career.LevelMastered {
		it.Level = career.LevelMastered
		return false, true
	}
	if score >= career.UnlockScore && support < career.SupportFree && it.Level <= support {
		it.Level = support + 1
		return true, false
	}
	return false, false
}

// ---- Service ----------------------------------------------------------------

// RecordAttempt scores a recording, stores it and moves the item's level.
func (s *Service) RecordAttempt(ctx context.Context, userID, itemID uuid.UUID, in AttemptInput) (*AttemptOutput, error) {
	it, err := s.repo.FindSpeechItem(ctx, userID, itemID)
	if err != nil {
		return nil, err
	}
	if in.Kind == "" {
		in.Kind = "main"
	}
	if in.Support == 0 {
		in.Support = career.SupportScript
	}
	sc := scoreSpeech(langFrom(ctx), it, in)
	a := &career.SpeechAttempt{
		ID: uuid.New(), UserID: userID, ItemID: itemID, Support: in.Support, Kind: in.Kind,
		Prompt: strings.TrimSpace(in.Prompt), Transcript: strings.TrimSpace(in.Transcript),
		DurationMs: in.DurationMs, LongPauses: in.LongPauses, LongestPauseMs: in.LongestPauseMs,
		Words: sc.Words, WPM: sc.WPM, Fillers: sc.Fillers, Flow: sc.Flow, Coverage: sc.Coverage,
		Grammar: sc.Grammar, Score: sc.Score, XP: sc.XP, Covered: sc.Covered, Missed: sc.Missed, Tips: sc.Tips,
	}
	if err := s.repo.SaveSpeechAttempt(ctx, a); err != nil {
		return nil, err
	}
	out := &AttemptOutput{Attempt: attemptView(a)}
	if in.Kind == "main" {
		it.Attempts++
		if sc.Score > it.BestScore {
			it.BestScore = sc.Score
		}
		out.Unlocked, out.Mastered = progress(it, in.Support, sc.Score)
		if err := s.repo.UpdateSpeechItem(ctx, it); err != nil {
			return nil, err
		}
	}
	out.Item = itemView(it)
	return out, nil
}

// ListAttempts returns an item's recent attempts, newest first.
func (s *Service) ListAttempts(ctx context.Context, userID, itemID uuid.UUID) ([]SpeechAttemptView, error) {
	list, err := s.repo.ListSpeechAttempts(ctx, userID, itemID, 30)
	if err != nil {
		return nil, err
	}
	out := make([]SpeechAttemptView, 0, len(list))
	for i := range list {
		out = append(out, attemptView(&list[i]))
	}
	return out, nil
}

// CorrectAttempt asks the AI to fix the English of one attempt.
func (s *Service) CorrectAttempt(ctx context.Context, userID, attemptID uuid.UUID) (*SpeechAttemptView, error) {
	a, err := s.repo.FindSpeechAttempt(ctx, userID, attemptID)
	if err != nil {
		return nil, err
	}
	if len(strings.Fields(a.Transcript)) < 5 {
		return nil, fmt.Errorf("%s", tr(ctx, "this attempt is too short to correct", "esta tentativa é curta demais para corrigir"))
	}
	it, err := s.repo.FindSpeechItem(ctx, userID, a.ItemID)
	if err != nil {
		return nil, err
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	question := it.Prompt
	if a.Kind == "follow_up" {
		question = a.Prompt
	}
	var corr *career.SpeechCorrection
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildSpeechCorrectionPrompt(it, question, a)+languageRule(ctx), 2500)
		if callErr == nil {
			corr, callErr = parseSpeechCorrection(text)
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}
	if err := s.repo.SaveSpeechCorrection(ctx, userID, attemptID, corr); err != nil {
		return nil, err
	}
	a.Correction = corr
	v := attemptView(a)
	return &v, nil
}

func buildSpeechCorrectionPrompt(it *career.SpeechItem, question string, a *career.SpeechAttempt) string {
	situation := "This was part of a job interview in English (the candidate talking about their own résumé)."
	if it.Module == "daily" {
		situation = "This was a daily stand-up update (yesterday / today / blockers) in an American tech team."
	}
	return fmt.Sprintf(`You are an English coach for a Brazilian software engineer practicing spoken English. %s

Question or situation: %s
What they said (speech-to-text, may contain transcription mistakes): %s
Their own reference text (what they meant to say): %s

Rules:
- "corrected": how a fluent engineer would say THEIR content naturally, out loud. Keep their facts; do not add achievements. Same length or shorter.
- "errors": 1-5 real language mistakes from what they said, each with "wrong" (their exact words), "right" and a one-line "why". Ignore obvious speech-to-text artifacts and misrecognized technical words. Empty list if there are none.
- "tip": one practical tip to sound more natural next time.

Respond with ONLY this JSON, no markdown:
{"corrected":"...","errors":[{"wrong":"...","right":"...","why":"..."}],"tip":"..."}`,
		situation, orDash(question), truncate(a.Transcript, 3000), orDash(truncate(it.Script, 2000)))
}

func parseSpeechCorrection(text string) (*career.SpeechCorrection, error) {
	var c career.SpeechCorrection
	if err := jsonUnmarshalObject(text, &c); err != nil {
		return nil, err
	}
	if strings.TrimSpace(c.Corrected) == "" {
		return nil, fmt.Errorf("AI returned an empty correction, try again")
	}
	if c.Errors == nil {
		c.Errors = []career.LanguageError{}
	}
	return &c, nil
}

// SpeechStats returns the evolution panel data for a module ("" = all).
func (s *Service) SpeechStats(ctx context.Context, userID uuid.UUID, module, tz string, days int) (*SpeechStatsOutput, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		tz, loc = "UTC", time.UTC
	}
	if days <= 0 || days > 120 {
		days = 28
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	// Fetch extra history so the streak is not cut at the chart's window.
	since := today.AddDate(0, 0, -max(days, 120))
	all, err := s.repo.SpeechStats(ctx, userID, module, since, tz)
	if err != nil {
		return nil, err
	}
	return buildSpeechStats(all, today, days), nil
}

func buildSpeechStats(all []career.SpeechDayStat, today time.Time, days int) *SpeechStatsOutput {
	out := &SpeechStatsOutput{Days: []career.SpeechDayStat{}}
	byDay := map[string]career.SpeechDayStat{}
	for _, d := range all {
		byDay[d.Day.Format("2006-01-02")] = d
		out.XPTotal += d.XP
	}
	chartStart := today.AddDate(0, 0, -(days - 1))
	for _, d := range all {
		day := time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, today.Location())
		if !day.Before(chartStart) {
			out.Days = append(out.Days, d)
		}
	}
	// Streak: consecutive days ending today, or yesterday if today is empty.
	cursor := today
	if _, ok := byDay[cursor.Format("2006-01-02")]; !ok {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for {
		if _, ok := byDay[cursor.Format("2006-01-02")]; !ok {
			break
		}
		out.Streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	week := func(from time.Time) WeekStat {
		var w WeekStat
		scoreSum, flowSum := 0, 0
		for i := 0; i < 7; i++ {
			d, ok := byDay[from.AddDate(0, 0, i).Format("2006-01-02")]
			if !ok {
				continue
			}
			w.Attempts += d.Attempts
			w.SpeakingMs += d.SpeakingMs
			w.LongPauses += d.LongPauses
			scoreSum += d.AvgScore * d.Attempts
			flowSum += d.AvgFlow * d.Attempts
		}
		if w.Attempts > 0 {
			w.AvgScore = scoreSum / w.Attempts
			w.AvgFlow = flowSum / w.Attempts
		}
		if w.SpeakingMs > 0 {
			w.PausesPerMin = math.Round(float64(w.LongPauses)/(float64(w.SpeakingMs)/60000)*10) / 10
		}
		return w
	}
	out.ThisWeek = week(today.AddDate(0, 0, -6))
	out.LastWeek = week(today.AddDate(0, 0, -13))
	out.Rank = rankFor(out.XPTotal)
	return out
}

// rankFor turns XP into a title — the gamification layer.
func rankFor(xp int) string {
	switch {
	case xp >= 3000:
		return "Fluent Engineer"
	case xp >= 1500:
		return "Confident Speaker"
	case xp >= 600:
		return "Stand-up Regular"
	case xp >= 150:
		return "Warming Up"
	}
	return "Beginner"
}

// jsonUnmarshalObject parses the JSON object inside an AI answer.
func jsonUnmarshalObject(text string, v any) error {
	if err := json.Unmarshal([]byte(extractJSONObject(text)), v); err != nil {
		return fmt.Errorf("AI returned an unexpected format, try again: %w", err)
	}
	return nil
}
