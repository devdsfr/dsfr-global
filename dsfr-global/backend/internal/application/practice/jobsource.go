package practice

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/jobsource"
)

// Source Job: search openings on public job APIs, rank them against the
// résumé, and import the good ones into the user's target jobs.

// Swappable in tests.
var (
	newJSearch   = func(key string) jobsource.Searcher { return jobsource.NewJSearch(key) }
	newHimalayas = func() jobsource.Searcher { return jobsource.NewHimalayas() }
)

// JobSearchInput is the Source Job filter bar.
type JobSearchInput struct {
	Keywords   string `form:"q"`
	Country    string `form:"country"`
	RemoteOnly bool   `form:"remote_only"`
	DatePosted string `form:"date_posted"`
	Page       int    `form:"page"`
	// Exact: don't widen the search when it finds nothing.
	Exact bool `form:"exact"`
}

// AppliedSearch is the search that actually produced the results — it differs
// from the request when an empty search was widened.
type AppliedSearch struct {
	Keywords   string   `json:"keywords"`
	Country    string   `json:"country"`
	DatePosted string   `json:"date_posted"`
	Widened    []string `json:"widened"` // keywords | country | date
}

// SourceJob is one result, with how well it fits the résumé.
type SourceJob struct {
	jobsource.Job
	Match         int      `json:"match"` // 0-100, -1 when the posting names no known technology
	MatchedSkills []string `json:"matched_skills"`
	MissingSkills []string `json:"missing_skills"`
	ImportedJobID string   `json:"imported_job_id,omitempty"`
}

// JobSearchOutput is one page of results.
type JobSearchOutput struct {
	Source       string      `json:"source"` // jsearch | himalayas
	Keywords     string      `json:"keywords"`
	Jobs         []SourceJob `json:"jobs"`
	Page         int         `json:"page"`
	HasMore      bool        `json:"has_more"`
	ResumeSkills []string    `json:"resume_skills"`
	// Note explains a limitation of the source used (e.g. remote only).
	Note string `json:"note,omitempty"`
	// Applied is set when an empty search was widened to show openings.
	Applied *AppliedSearch `json:"applied,omitempty"`
}

// JobSourceSettings is what the settings panel shows. The key is never
// returned in full.
type JobSourceSettings struct {
	HasKey          bool     `json:"has_key"`
	MaskedKey       string   `json:"masked_key"`
	DefaultKeywords string   `json:"default_keywords"`
	ResumeSkills    []string `json:"resume_skills"`
}

// JobSourceKeyInput saves the JSearch key.
type JobSourceKeyInput struct {
	APIKey string `json:"api_key" binding:"required,min=10,max=200"`
}

// ImportJobInput is a result the user chose to add to their target jobs.
type ImportJobInput struct {
	Title       string `json:"title" binding:"required,max=300"`
	Company     string `json:"company" binding:"max=300"`
	Location    string `json:"location" binding:"max=300"`
	WorkMode    string `json:"work_mode" binding:"max=20"`
	Publisher   string `json:"publisher" binding:"max=120"`
	Source      string `json:"source" binding:"max=20"`
	Salary      string `json:"salary" binding:"max=120"`
	Description string `json:"description" binding:"required,min=30"`
	ApplyURL    string `json:"apply_url" binding:"max=2000"`
}

var validDatePosted = map[string]bool{"all": true, "today": true, "3days": true, "week": true, "month": true}

func (s *Service) resumeSkills(ctx context.Context, userID uuid.UUID) ([]string, string) {
	resume, err := s.repo.FindResumeByUser(ctx, userID)
	if err != nil {
		return []string{}, ""
	}
	return extractSkills(resume.Headline + "\n" + resume.RawText), resume.Headline
}

// JobSourceSettings reports whether a JSearch key is saved and the default
// search built from the résumé.
func (s *Service) JobSourceSettings(ctx context.Context, userID uuid.UUID) (*JobSourceSettings, error) {
	skills, headline := s.resumeSkills(ctx, userID)
	out := &JobSourceSettings{ResumeSkills: skills, DefaultKeywords: defaultKeywords(skills, headline)}
	key, err := s.repo.FindJobSourceKey(ctx, userID)
	switch {
	case err == nil:
		out.HasKey, out.MaskedKey = true, maskSecret(key)
	case !errors.Is(err, career.ErrNotFound):
		return nil, err
	}
	return out, nil
}

func (s *Service) SaveJobSourceKey(ctx context.Context, userID uuid.UUID, in JobSourceKeyInput) (*JobSourceSettings, error) {
	if err := s.repo.SaveJobSourceKey(ctx, userID, strings.TrimSpace(in.APIKey)); err != nil {
		return nil, err
	}
	return s.JobSourceSettings(ctx, userID)
}

func (s *Service) DeleteJobSourceKey(ctx context.Context, userID uuid.UUID) error {
	return s.repo.DeleteJobSourceKey(ctx, userID)
}

// SearchJobs runs the search on JSearch when the user has a key, otherwise on
// Himalayas, and ranks the results by how much of their stack the résumé
// covers.
func (s *Service) SearchJobs(ctx context.Context, userID uuid.UUID, in JobSearchInput) (*JobSearchOutput, error) {
	skills, headline := s.resumeSkills(ctx, userID)
	keywords := strings.TrimSpace(in.Keywords)
	if keywords == "" {
		keywords = defaultKeywords(skills, headline)
	}
	date := in.DatePosted
	if !validDatePosted[date] {
		date = "week"
	}
	q := jobsource.Query{Keywords: keywords, Country: strings.ToUpper(strings.TrimSpace(in.Country)),
		RemoteOnly: in.RemoteOnly, DatePosted: date, Page: max(in.Page, 1)}
	if len(q.Country) != 2 {
		q.Country = ""
	}

	var searcher jobsource.Searcher
	out := &JobSearchOutput{Keywords: keywords, Page: q.Page, ResumeSkills: skills, Jobs: []SourceJob{}}
	key, err := s.repo.FindJobSourceKey(ctx, userID)
	switch {
	case err == nil:
		searcher = newJSearch(key)
	case errors.Is(err, career.ErrNotFound):
		searcher = newHimalayas()
		if !q.RemoteOnly {
			out.Note = "free_source_remote_only"
		}
	default:
		return nil, err
	}
	out.Source = searcher.Name()

	callCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	res, err := searcher.Search(callCtx, q)
	if err != nil {
		return nil, err
	}
	// A first page with nothing looks broken: widen step by step (fewer
	// words, any country, a longer period) until something shows up, and say
	// what was widened.
	if len(res.Jobs) == 0 && q.Page == 1 && !in.Exact {
		for _, w := range widenSearch(q) {
			wr, werr := searcher.Search(callCtx, w.query)
			if werr != nil {
				break
			}
			if len(wr.Jobs) > 0 {
				res, q = wr, w.query
				out.Keywords = q.Keywords
				out.Applied = &AppliedSearch{Keywords: q.Keywords, Country: q.Country, DatePosted: q.DatePosted, Widened: w.widened}
				break
			}
		}
	}
	out.HasMore = res.HasMore

	imported, err := s.repo.ListJobSourceURLs(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, j := range res.Jobs {
		jobSkills := extractSkills(j.Title + "\n" + j.Description)
		match, have, missing := skillMatch(jobSkills, skills)
		sj := SourceJob{Job: j, Match: match, MatchedSkills: have, MissingSkills: missing}
		if id, ok := imported[j.ApplyURL]; ok && j.ApplyURL != "" {
			sj.ImportedJobID = id.String()
		}
		out.Jobs = append(out.Jobs, sj)
	}
	// Best fit first; newest first among equals.
	sort.SliceStable(out.Jobs, func(i, k int) bool {
		if out.Jobs[i].Match != out.Jobs[k].Match {
			return out.Jobs[i].Match > out.Jobs[k].Match
		}
		return out.Jobs[i].PostedAt.After(out.Jobs[k].PostedAt)
	})
	return out, nil
}

// ImportSourceJob adds a search result to the user's target jobs. Importing
// the same posting twice returns the job created the first time.
func (s *Service) ImportSourceJob(ctx context.Context, userID uuid.UUID, in ImportJobInput) (*career.Job, error) {
	url := strings.TrimSpace(in.ApplyURL)
	if url != "" {
		imported, err := s.repo.ListJobSourceURLs(ctx, userID)
		if err != nil {
			return nil, err
		}
		if id, ok := imported[url]; ok {
			return s.repo.FindJobByID(ctx, userID, id)
		}
	}

	jobSkills := extractSkills(in.Title + "\n" + in.Description)
	var header strings.Builder
	via := strings.TrimSpace(in.Publisher)
	if in.Source == "jsearch" && via != "" {
		via += " (via Google Jobs)"
	}
	if via != "" {
		fmt.Fprintf(&header, "Source: %s\n", via)
	}
	if loc := strings.TrimSpace(in.Location); loc != "" {
		fmt.Fprintf(&header, "Location: %s\n", loc)
	}
	if in.WorkMode != "" && in.WorkMode != "unknown" {
		fmt.Fprintf(&header, "Work mode: %s\n", in.WorkMode)
	}
	if in.Salary != "" {
		fmt.Fprintf(&header, "Salary: %s\n", in.Salary)
	}
	if url != "" {
		fmt.Fprintf(&header, "Apply: %s\n", url)
	}
	raw := strings.TrimSpace(header.String() + "\n" + strings.TrimSpace(in.Description))

	job, err := s.CreateJob(ctx, userID, JobInput{
		Title:     truncateRunes(strings.TrimSpace(in.Title), 160),
		Company:   truncateRunes(strings.TrimSpace(in.Company), 160),
		Seniority: guessSeniority(in.Title),
		Stack:     truncateRunes(strings.Join(jobSkills, ", "), 255),
		RawText:   raw,
	})
	if err != nil {
		return nil, err
	}
	if url != "" {
		if err := s.repo.SetJobSourceURL(ctx, userID, job.ID, url); err != nil {
			return nil, err
		}
	}
	return job, nil
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func maskSecret(key string) string {
	if len(key) <= 4 {
		return "••••"
	}
	return "••••••••" + key[len(key)-4:]
}

type widenedQuery struct {
	query   jobsource.Query
	widened []string
}

// widenSearch lists broader versions of a search, narrowest first.
func widenSearch(q jobsource.Query) []widenedQuery {
	var out []widenedQuery
	seen := map[string]bool{fmt.Sprint(q): true}
	add := func(n jobsource.Query, widened ...string) {
		if key := fmt.Sprint(n); !seen[key] {
			seen[key] = true
			out = append(out, widenedQuery{query: n, widened: widened})
		}
	}
	simple := simplerKeywords(q.Keywords)
	n := q
	n.Keywords = simple
	add(n, "keywords")
	n.Country = ""
	add(n, "keywords", "country")
	n.DatePosted = "month"
	add(n, "keywords", "country", "date")
	if first := strings.Fields(simple); len(first) > 1 {
		n.Keywords = first[0]
		add(n, "keywords", "country", "date")
	}
	n.Keywords = ""
	add(n, "keywords", "country", "date")
	return out
}

// simplerKeywords drops alternatives and generic job-title words:
// "Java or Go backend engineer" → "Java backend".
func simplerKeywords(kw string) string {
	generic := map[string]bool{"engineer": true, "developer": true, "senior": true, "sr": true, "jr": true,
		"junior": true, "pleno": true, "mid": true, "lead": true, "staff": true, "principal": true}
	words := strings.Fields(kw)
	var keep []string
	for i := 0; i < len(words); i++ {
		w := strings.ToLower(strings.Trim(words[i], ",;/"))
		switch {
		case w == "or" || w == "ou":
			i++ // drop the alternative that follows
		case w == "and" || w == "e" || generic[w]:
		default:
			keep = append(keep, strings.Trim(words[i], ",;/"))
		}
	}
	if len(keep) > 2 {
		keep = keep[:2]
	}
	return strings.Join(keep, " ")
}
