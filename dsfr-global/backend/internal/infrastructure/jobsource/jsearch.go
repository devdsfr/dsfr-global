package jobsource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// JSearch queries Google for Jobs through the JSearch API (RapidAPI). The key
// is the user's own; the free plan allows about 200 searches a month.
type JSearch struct {
	apiKey  string
	baseURL string // overridable in tests
	http    *http.Client
}

func NewJSearch(apiKey string) *JSearch {
	return &JSearch{apiKey: apiKey, baseURL: "https://jsearch.p.rapidapi.com",
		http: &http.Client{Timeout: 30 * time.Second}}
}

func (j *JSearch) Name() string { return "jsearch" }

type jsearchResponse struct {
	Status string       `json:"status"`
	Data   []jsearchJob `json:"data"`
	Error  any          `json:"error"`
	// RapidAPI errors come back as {"message": "..."}.
	Message string `json:"message"`
}

type jsearchJob struct {
	JobID          string   `json:"job_id"`
	Title          string   `json:"job_title"`
	Employer       string   `json:"employer_name"`
	Logo           *string  `json:"employer_logo"`
	Publisher      string   `json:"job_publisher"`
	EmploymentType string   `json:"job_employment_type"`
	ApplyLink      string   `json:"job_apply_link"`
	Description    string   `json:"job_description"`
	IsRemote       bool     `json:"job_is_remote"`
	City           *string  `json:"job_city"`
	State          *string  `json:"job_state"`
	Country        *string  `json:"job_country"`
	Location       *string  `json:"job_location"`
	PostedAt       *string  `json:"job_posted_at_datetime_utc"`
	MinSalary      *float64 `json:"job_min_salary"`
	MaxSalary      *float64 `json:"job_max_salary"`
	SalaryPeriod   *string  `json:"job_salary_period"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (j *JSearch) Search(ctx context.Context, q Query) (*Result, error) {
	params := url.Values{}
	params.Set("query", strings.TrimSpace(q.Keywords))
	params.Set("page", strconv.Itoa(max(q.Page, 1)))
	params.Set("num_pages", "1") // each extra page costs one more request
	if q.Country != "" {
		params.Set("country", strings.ToLower(q.Country))
	}
	if q.DatePosted != "" {
		params.Set("date_posted", q.DatePosted)
	}
	if q.RemoteOnly {
		params.Set("work_from_home", "true")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.baseURL+"/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-RapidAPI-Key", j.apiKey)
	req.Header.Set("X-RapidAPI-Host", "jsearch.p.rapidapi.com")

	resp, err := j.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jsearch request: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}

	var parsed jsearchResponse
	_ = json.Unmarshal(raw, &parsed)
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("jsearch: the API key was rejected (%s) — check it in Source Job settings", orStatus(parsed.Message, resp.Status))
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, fmt.Errorf("jsearch: monthly search quota used up (%s)", orStatus(parsed.Message, resp.Status))
	case resp.StatusCode >= 300:
		return nil, fmt.Errorf("jsearch: %s", orStatus(parsed.Message, resp.Status))
	}

	out := &Result{Jobs: []Job{}, HasMore: len(parsed.Data) >= 10}
	for _, d := range parsed.Data {
		loc := str(d.Location)
		if loc == "" {
			parts := []string{}
			for _, p := range []string{str(d.City), str(d.State), str(d.Country)} {
				if p != "" {
					parts = append(parts, p)
				}
			}
			loc = strings.Join(parts, ", ")
		}
		job := Job{
			ID: "jsearch:" + d.JobID, Source: "jsearch", Publisher: d.Publisher,
			Title: d.Title, Company: d.Employer, Logo: str(d.Logo),
			Location: loc, Country: strings.ToUpper(str(d.Country)),
			WorkMode:       workMode(d.IsRemote, d.Title+" "+d.Description),
			EmploymentType: d.EmploymentType, Description: truncate(plainText(d.Description), 8000),
			ApplyURL: d.ApplyLink,
		}
		if d.PostedAt != nil {
			if t, err := time.Parse(time.RFC3339, *d.PostedAt); err == nil {
				job.PostedAt = t
			}
		}
		if d.MinSalary != nil && d.MaxSalary != nil && *d.MaxSalary > 0 {
			job.Salary = fmt.Sprintf("%.0f – %.0f %s", *d.MinSalary, *d.MaxSalary, strings.ToLower(str(d.SalaryPeriod)))
		}
		out.Jobs = append(out.Jobs, job)
	}
	return out, nil
}

func orStatus(msg, status string) string {
	if strings.TrimSpace(msg) != "" {
		return msg
	}
	return status
}
