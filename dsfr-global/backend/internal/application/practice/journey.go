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
	Lang      string // pt | en: language of the generated texts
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
	in := journeyInput{Lang: langFrom(ctx)}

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

// jt picks the English or Portuguese text.
func jt(lang, en, pt string) string {
	if lang == "en" {
		return en
	}
	return pt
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
		{JourneyStage{ID: "setup", Title: jt(in.Lang, "Set up your profile", "Configure seu perfil"),
			Description: jt(in.Lang, "Resume, a target job and an AI key — the raw material for everything else.", "Currículo, uma vaga-alvo e uma chave de IA — a base de todo o resto."),
			Detail:      setupDetail(in), Link: setupLink(in), LinkLabel: jt(in.Lang, "Complete setup", "Concluir configuração")}, setupDone},
		{JourneyStage{ID: "resume", Title: jt(in.Lang, "Fit your resume to the job", "Ajuste seu currículo à vaga"),
			Description: jt(in.Lang, "Reach 8/10 on Resume Match using only experience you really have.", "Chegue a 8/10 no Resume Match usando só experiência que você realmente tem."),
			Detail:      resumeDetail(in, resumeScore), Link: "/tailor", Query: jobQuery, LinkLabel: jt(in.Lang, "Open Resume Match", "Abrir Resume Match")},
			resumeScore >= resumeTarget},
		{JourneyStage{ID: "gap", Title: jt(in.Lang, "Map your gaps", "Mapeie suas lacunas"),
			Description: jt(in.Lang, "Know your real compatibility and exactly what is missing.", "Saiba sua compatibilidade real e exatamente o que falta."),
			Detail:      gapDetail(in, in.Gap), Link: "/gap", LinkLabel: jt(in.Lang, "Open GAP Analysis", "Abrir GAP Analysis")}, in.Gap != nil},
		{JourneyStage{ID: "practice", Title: jt(in.Lang, "Practice mock interviews", "Pratique entrevistas simuladas"),
			Description: fmt.Sprintf(jt(in.Lang, "At least %d sessions and an interview score of %d+.", "Pelo menos %d sessões e nota de entrevista %d+."), practiceSessions, practiceScore),
			Detail:      fmt.Sprintf(jt(in.Lang, "%d sessions · interview score %d", "%d sessões · nota de entrevista %d"), in.Scores.SessionsPracticed, in.Scores.Interview),
			Link:        "/interviews", Query: jobQuery, LinkLabel: jt(in.Lang, "Start an interview", "Começar uma entrevista")},
			in.Scores.SessionsPracticed >= practiceSessions && in.Scores.Interview >= practiceScore},
		{JourneyStage{ID: "topics", Title: jt(in.Lang, "Master the core topics", "Domine os tópicos principais"),
			Description: fmt.Sprintf(jt(in.Lang, "Cover %d%%+ of what interviewers expect in at least 3 topics, with none lagging behind.", "Cubra %d%%+ do que os entrevistadores esperam em pelo menos 3 tópicos, sem nenhum ficando para trás."), masteryContent),
			Detail:      fmt.Sprintf(jt(in.Lang, "%d mastered · %d to improve", "%d dominados · %d para melhorar"), len(j.Mastered), len(j.Improving)),
			Link:        "/interviews", Query: jobQuery, LinkLabel: jt(in.Lang, "Drill a topic", "Treinar um tópico")},
			len(j.Mastered) >= 3 && len(j.Improving) == 0},
		{JourneyStage{ID: "prep", Title: jt(in.Lang, "Prepare the real interview", "Prepare a entrevista real"),
			Description: jt(in.Lang, "Study your Prep Pack: pitch, likely questions and how to handle weak spots.", "Estude seu Prep Pack: pitch, perguntas prováveis e como lidar com os pontos fracos."),
			Detail:      doneDetail(in.HasPrep, jt(in.Lang, "Prep pack ready", "Prep Pack pronto"), jt(in.Lang, "No prep pack for this job yet", "Ainda não há Prep Pack para esta vaga")),
			Link:        "/prep", LinkLabel: jt(in.Lang, "Open Prep Pack", "Abrir Prep Pack")}, in.HasPrep},
		{JourneyStage{ID: "debrief", Title: jt(in.Lang, "Debrief a real interview", "Faça o debrief de uma entrevista real"),
			Description: jt(in.Lang, "After the real one, turn it into coaching for the next.", "Depois da entrevista real, transforme-a em aprendizado para a próxima."),
			Detail:      doneDetail(in.Debrief != nil, jt(in.Lang, "Debrief done", "Debrief feito"), jt(in.Lang, "No real interview debriefed yet", "Nenhuma entrevista real analisada ainda")),
			Link:        "/debrief", LinkLabel: jt(in.Lang, "Open Debrief", "Abrir Debrief")}, in.Debrief != nil},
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
			add(JourneyMission{ID: "setup-resume", Kind: "setup", Title: jt(in.Lang, "Add your resume", "Adicione seu currículo"),
				Why: jt(in.Lang, "Every question and analysis is built from your real experience.", "Cada pergunta e análise é feita a partir da sua experiência real."), Link: "/resume", LinkLabel: jt(in.Lang, "Add resume", "Adicionar currículo")})
		}
		if !in.HasJobs {
			add(JourneyMission{ID: "setup-job", Kind: "setup", Title: jt(in.Lang, "Add a target job", "Adicione uma vaga-alvo"),
				Why: jt(in.Lang, "The path is aimed at one real opening, not English in general.", "A trilha mira uma vaga real, não inglês em geral."), Link: "/job", LinkLabel: jt(in.Lang, "Add job", "Adicionar vaga")})
		}
		if !in.AIReady {
			add(JourneyMission{ID: "setup-ai", Kind: "setup", Title: jt(in.Lang, "Connect an AI key", "Conecte uma chave de IA"),
				Why: jt(in.Lang, "Needed to generate interviews, the GAP analysis and the Prep Pack.", "Necessária para gerar entrevistas, a GAP Analysis e o Prep Pack."), Link: "/ai-settings", LinkLabel: jt(in.Lang, "Connect AI", "Conectar IA")})
		}
		return j
	}

	// Weakest practiced topics — mastered ones are never suggested again.
	for i, t := range j.Improving {
		if i == 2 {
			break
		}
		add(JourneyMission{ID: "drill-" + t.Topic, Kind: "drill", Title: jt(in.Lang, "Drill ", "Treinar ") + t.Label,
			Why:  fmt.Sprintf(jt(in.Lang, "Your answers cover %d%% of what interviewers expect here (goal: %d%%).", "Suas respostas cobrem %d%% do que os entrevistadores esperam aqui (meta: %d%%)."), t.AverageContent, masteryContent),
			Link: "/interviews", Query: withQuery(jobQuery, "topics", t.Topic, "focus", "technical"), LinkLabel: jt(in.Lang, "Practice this topic", "Praticar este tópico")})
	}

	if dim, val, ok := weakestEnglish(in.Scores); ok {
		label := jt(in.Lang, dim, map[string]string{"fluency": "fluência", "grammar": "gramática", "vocabulary": "vocabulário"}[dim])
		add(JourneyMission{ID: "english-" + dim, Kind: "english", Title: jt(in.Lang, "English focus: ", "Foco no inglês: ") + label,
			Why:  fmt.Sprintf(jt(in.Lang, "Your %s is at %d — the weakest part of how you speak.", "Sua nota de %s está em %d — o ponto mais fraco da sua fala."), label, val),
			Link: "/interviews", Query: withQuery(jobQuery, "focus", "language"), LinkLabel: jt(in.Lang, "Language-focused interview", "Entrevista com foco no idioma")})
	}

	if in.Gap != nil {
		count := 0
		for _, tech := range in.Gap.Content.MissingTechnologies {
			if tech.Importance != "must" || count == 2 {
				continue
			}
			count++
			add(JourneyMission{ID: "study-" + slug(tech.Name), Kind: "study", Title: jt(in.Lang, "Close the gap: ", "Feche a lacuna: ") + tech.Name,
				Why: tech.HowToClose, Link: "/gap", LinkLabel: jt(in.Lang, "See GAP details", "Ver detalhes na GAP")})
		}
	}

	if in.ActiveJob != nil && resumeScore < resumeTarget {
		why := jt(in.Lang, "Not scored yet — see how your resume reads for this job.", "Ainda sem nota — veja como seu currículo se sai nesta vaga.")
		if resumeScore > 0 {
			why = fmt.Sprintf(jt(in.Lang, "Currently %.1f/10 for this job. 8+ gets past recruiters and ATS filters.", "Hoje está em %.1f/10 para esta vaga. 8+ passa por recrutadores e filtros de ATS."), resumeScore)
		}
		add(JourneyMission{ID: "resume-match", Kind: "resume", Title: jt(in.Lang, "Match your resume to ", "Ajuste seu currículo para ") + in.ActiveJob.Title,
			Why: why, Link: "/tailor", Query: jobQuery, LinkLabel: jt(in.Lang, "Open Resume Match", "Abrir Resume Match")})
	}

	if in.Gap == nil {
		add(JourneyMission{ID: "run-gap", Kind: "gap", Title: jt(in.Lang, "Run your GAP Analysis", "Rode sua GAP Analysis"),
			Why: jt(in.Lang, "Find out your real compatibility and what is missing before you study blind.", "Descubra sua compatibilidade real e o que falta antes de estudar no escuro."), Link: "/gap", LinkLabel: jt(in.Lang, "Run analysis", "Rodar análise")})
	}

	if len(practiced) < 3 {
		for _, t := range career.Topics {
			if !practiced[t.ID] {
				add(JourneyMission{ID: "try-" + t.ID, Kind: "drill", Title: jt(in.Lang, "Try a new topic: ", "Experimente um tópico novo: ") + t.Label,
					Why: t.Description, Link: "/interviews", Query: withQuery(jobQuery, "topics", t.ID), LinkLabel: jt(in.Lang, "Practice this topic", "Praticar este tópico")})
				break
			}
		}
	}

	if in.Debrief != nil && len(in.Debrief.Analysis.StudyNext) > 0 {
		add(JourneyMission{ID: "debrief-study", Kind: "debrief", Title: jt(in.Lang, "Study: ", "Estudar: ") + in.Debrief.Analysis.StudyNext[0],
			Why: jt(in.Lang, "Flagged in your last real-interview debrief.", "Apontado no debrief da sua última entrevista real."), Link: "/debrief", LinkLabel: jt(in.Lang, "Open Debrief", "Abrir Debrief")})
	}

	if !in.HasPrep && in.ActiveJob != nil {
		add(JourneyMission{ID: "prep", Kind: "prep", Title: jt(in.Lang, "Build your Prep Pack", "Monte seu Prep Pack"),
			Why: jt(in.Lang, "Your pitch, the 10 most likely questions and answers grounded in your resume.", "Seu pitch, as 10 perguntas mais prováveis e respostas baseadas no seu currículo."), Link: "/prep", LinkLabel: jt(in.Lang, "Build Prep Pack", "Montar Prep Pack")})
	}

	return j
}

func setupDetail(in journeyInput) string {
	missing := []string{}
	if !in.HasResume {
		missing = append(missing, jt(in.Lang, "resume", "currículo"))
	}
	if !in.HasJobs {
		missing = append(missing, jt(in.Lang, "target job", "vaga-alvo"))
	}
	if !in.AIReady {
		missing = append(missing, jt(in.Lang, "AI key", "chave de IA"))
	}
	if len(missing) == 0 {
		return jt(in.Lang, "All set", "Tudo pronto")
	}
	out := jt(in.Lang, "Missing: ", "Falta: ")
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

func resumeDetail(in journeyInput, score float64) string {
	if score <= 0 {
		return jt(in.Lang, "Not scored yet", "Ainda sem nota")
	}
	return fmt.Sprintf("%.1f/10", score)
}

func gapDetail(in journeyInput, g *career.GapAnalysis) string {
	if g == nil {
		return jt(in.Lang, "Not analyzed yet", "Ainda não analisado")
	}
	return fmt.Sprintf(jt(in.Lang, "Technical fit %d%%", "Compatibilidade técnica %d%%"), g.Content.TechnicalScore)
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
