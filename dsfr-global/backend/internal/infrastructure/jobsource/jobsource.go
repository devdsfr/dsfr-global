// Package jobsource reads job openings from public job APIs: JSearch (Google
// for Jobs, which aggregates LinkedIn, Indeed, Glassdoor and company career
// pages; needs the user's own key) and Himalayas (free, no key, remote only).
// LinkedIn itself is never scraped: its user agreement forbids it.
package jobsource

import (
	"context"
	"html"
	"regexp"
	"strings"
	"time"
)

// Job is one opening, normalized across sources.
type Job struct {
	ID             string    `json:"id"`
	Source         string    `json:"source"`    // jsearch | himalayas
	Publisher      string    `json:"publisher"` // LinkedIn, Indeed, Himalayas...
	Title          string    `json:"title"`
	Company        string    `json:"company"`
	Logo           string    `json:"logo"`
	Location       string    `json:"location"`
	Country        string    `json:"country"`
	WorkMode       string    `json:"work_mode"` // remote | hybrid | onsite | unknown
	EmploymentType string    `json:"employment_type"`
	Description    string    `json:"description"`
	ApplyURL       string    `json:"apply_url"`
	PostedAt       time.Time `json:"posted_at"`
	Salary         string    `json:"salary"`
}

// Query is what the user filters by.
type Query struct {
	Keywords   string
	Country    string // ISO alpha-2, upper case; empty = anywhere
	RemoteOnly bool
	DatePosted string // all | today | 3days | week | month
	Page       int
}

// Result is one page of openings.
type Result struct {
	Jobs    []Job
	HasMore bool
}

// Searcher is a job source.
type Searcher interface {
	Search(ctx context.Context, q Query) (*Result, error)
	Name() string
}

var (
	tagRe   = regexp.MustCompile(`(?s)<[^>]*>`)
	blockRe = regexp.MustCompile(`(?i)</?(p|div|br|li|ul|ol|h[1-6])[^>]*>`)
	spaceRe = regexp.MustCompile(`[ \t]+`)
	linesRe = regexp.MustCompile(`\n{3,}`)
)

// plainText turns an HTML job description into readable text.
func plainText(s string) string {
	s = blockRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	s = strings.Join(lines, "\n")
	return strings.TrimSpace(linesRe.ReplaceAllString(s, "\n\n"))
}

// workMode guesses remote/hybrid/on-site. Sources rarely say "hybrid"
// explicitly, so the description is checked too.
func workMode(isRemote bool, text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "hybrid"):
		return "hybrid"
	case isRemote:
		return "remote"
	case strings.Contains(low, "on-site") || strings.Contains(low, "onsite") || strings.Contains(low, "in office"):
		return "onsite"
	}
	return "unknown"
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
