package jobsource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestJSearchParsesAndSendsFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Header.Get("X-RapidAPI-Key") != "k" || q.Get("country") != "us" || q.Get("date_posted") != "week" {
			t.Errorf("bad request: %v %v", r.Header, q)
		}
		if q.Has("work_from_home") {
			t.Errorf("hybrid allowed: work_from_home must not be sent")
		}
		_, _ = w.Write([]byte(`{"status":"OK","data":[{"job_id":"a1","job_title":"Senior Java Engineer","employer_name":"Acme",
		 "job_publisher":"LinkedIn","job_apply_link":"https://x/apply","job_description":"<p>Hybrid: 2 days in Austin office.</p><ul><li>Java &amp; Kafka</li></ul>",
		 "job_is_remote":false,"job_city":"Austin","job_state":"TX","job_country":"us","job_posted_at_datetime_utc":"2026-12-28T10:00:00.000Z",
		 "job_min_salary":150000,"job_max_salary":190000,"job_salary_period":"YEAR"}]}`))
	}))
	defer srv.Close()
	j := NewJSearch("k")
	j.baseURL = srv.URL
	res, err := j.Search(context.Background(), Query{Keywords: "java", Country: "US", DatePosted: "week"})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Jobs[0]
	if got.Publisher != "LinkedIn" || got.Location != "Austin, TX, us" || got.WorkMode != "hybrid" {
		t.Errorf("job: %+v", got)
	}
	if strings.Contains(got.Description, "<") || !strings.Contains(got.Description, "Java & Kafka") {
		t.Errorf("description not cleaned: %q", got.Description)
	}
	if got.PostedAt.IsZero() || got.Salary == "" {
		t.Errorf("posted/salary: %+v", got)
	}
}

func TestJSearchKeyRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"You are not subscribed to this API."}`))
	}))
	defer srv.Close()
	j := NewJSearch("bad")
	j.baseURL = srv.URL
	_, err := j.Search(context.Background(), Query{Keywords: "java"})
	if err == nil || !strings.Contains(err.Error(), "not subscribed") {
		t.Fatalf("expected the provider's message, got %v", err)
	}
}

func TestHimalayasParsesBothLocationShapes(t *testing.T) {
	now := time.Now().Unix()
	old := time.Now().Add(-60 * 24 * time.Hour).Unix()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/jobs/api/search" || r.URL.Query().Get("country") != "US" {
			t.Errorf("bad request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"totalCount":45,"jobs":[
		 {"guid":"g1","title":"Go Engineer","companyName":"Beta","description":"<p>Go and gRPC</p>","applicationLink":"https://h/1","pubDate":` + itoa(now) + `,"locationRestrictions":[{"alpha2":"US","name":"United States"}]},
		 {"guid":"g2","title":"Java Dev","companyName":"Gamma","description":"Java","applicationLink":"https://h/2","pubDate":` + itoa(now) + `,"locationRestrictions":["Canada"]},
		 {"guid":"g3","title":"Old","companyName":"Delta","description":"x","applicationLink":"https://h/3","pubDate":` + itoa(old) + `,"locationRestrictions":[]}]}`))
	}))
	defer srv.Close()
	h := NewHimalayas()
	h.baseURL = srv.URL
	res, err := h.Search(context.Background(), Query{Country: "US", DatePosted: "week"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Jobs) != 2 {
		t.Fatalf("old posting should be filtered by date: %d", len(res.Jobs))
	}
	if res.Jobs[0].Location != "Remote — United States" || res.Jobs[1].Location != "Remote — Canada" {
		t.Errorf("locations: %q / %q", res.Jobs[0].Location, res.Jobs[1].Location)
	}
	if !res.HasMore {
		t.Error("45 results on page 1 of 20 → more pages")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
