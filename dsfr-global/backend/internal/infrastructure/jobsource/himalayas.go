package jobsource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Himalayas is a free remote-jobs API (no key). Its terms ask for a visible
// credit and for the application link it returns to be used; the UI shows
// "via Himalayas" and links to applicationLink.
type Himalayas struct {
	baseURL string
	http    *http.Client
}

func NewHimalayas() *Himalayas {
	base := "https://himalayas.app"
	// Local development without internet access can point this at a stub.
	if override := os.Getenv("HIMALAYAS_BASE_URL"); override != "" {
		base = override
	}
	return &Himalayas{baseURL: base, http: &http.Client{Timeout: 20 * time.Second}}
}

func (h *Himalayas) Name() string { return "himalayas" }

type himalayasResponse struct {
	Jobs       []himalayasJob `json:"jobs"`
	TotalCount int            `json:"totalCount"`
}

type himalayasJob struct {
	GUID                 string          `json:"guid"`
	Title                string          `json:"title"`
	CompanyName          string          `json:"companyName"`
	CompanyLogo          string          `json:"companyLogo"`
	Description          string          `json:"description"`
	Excerpt              string          `json:"excerpt"`
	ApplicationLink      string          `json:"applicationLink"`
	PubDate              int64           `json:"pubDate"`
	EmploymentType       string          `json:"employmentType"`
	MinSalary            *float64        `json:"minSalary"`
	MaxSalary            *float64        `json:"maxSalary"`
	Currency             string          `json:"currency"`
	SalaryPeriod         string          `json:"salaryPeriod"`
	LocationRestrictions json.RawMessage `json:"locationRestrictions"`
}

// locations reads locationRestrictions, documented as objects but seen as
// plain strings too.
func locations(raw json.RawMessage) []string {
	var objs []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &objs) == nil {
		out := []string{}
		for _, o := range objs {
			if o.Name != "" {
				out = append(out, o.Name)
			}
		}
		return out
	}
	var names []string
	if json.Unmarshal(raw, &names) == nil {
		return names
	}
	return nil
}

const himalayasPageSize = 20

func (h *Himalayas) Search(ctx context.Context, q Query) (*Result, error) {
	params := url.Values{}
	if kw := strings.TrimSpace(q.Keywords); kw != "" {
		params.Set("q", kw)
	}
	if q.Country != "" {
		params.Set("country", q.Country)
	}
	params.Set("sort", "recent")
	params.Set("page", strconv.Itoa(max(q.Page, 1)))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.baseURL+"/jobs/api/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := h.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("himalayas request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("himalayas: too many searches right now, try again in a minute")
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("himalayas: %s", resp.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var parsed himalayasResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("himalayas response: %w", err)
	}

	out := &Result{Jobs: []Job{}}
	page := max(q.Page, 1)
	out.HasMore = parsed.TotalCount > page*himalayasPageSize
	cutoff := dateCutoff(q.DatePosted)
	for _, d := range parsed.Jobs {
		posted := time.Unix(d.PubDate, 0).UTC()
		if !cutoff.IsZero() && posted.Before(cutoff) {
			continue
		}
		locs := locations(d.LocationRestrictions)
		loc := "Remote — anywhere"
		if len(locs) > 0 {
			loc = "Remote — " + strings.Join(locs, ", ")
		}
		desc := plainText(d.Description)
		if desc == "" {
			desc = plainText(d.Excerpt)
		}
		job := Job{
			ID: "himalayas:" + d.GUID, Source: "himalayas", Publisher: "Himalayas",
			Title: d.Title, Company: d.CompanyName, Logo: d.CompanyLogo, Location: loc,
			WorkMode: workMode(true, d.Title+" "+desc), EmploymentType: d.EmploymentType,
			Description: truncate(desc, 8000), ApplyURL: d.ApplicationLink, PostedAt: posted,
		}
		if d.MinSalary != nil && d.MaxSalary != nil && *d.MaxSalary > 0 {
			job.Salary = fmt.Sprintf("%.0f – %.0f %s / %s", *d.MinSalary, *d.MaxSalary, d.Currency, d.SalaryPeriod)
		}
		// Listed as remote but the text asks for office days: with "100%
		// remote" on, it doesn't belong in the results.
		if q.RemoteOnly && job.WorkMode != "remote" {
			continue
		}
		out.Jobs = append(out.Jobs, job)
	}
	return out, nil
}

func dateCutoff(datePosted string) time.Time {
	now := time.Now().UTC()
	switch datePosted {
	case "today":
		return now.Add(-24 * time.Hour)
	case "3days":
		return now.Add(-72 * time.Hour)
	case "week":
		return now.Add(-7 * 24 * time.Hour)
	case "month":
		return now.Add(-30 * 24 * time.Hour)
	}
	return time.Time{}
}
