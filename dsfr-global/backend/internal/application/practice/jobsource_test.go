package practice

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/jobsource"
	"github.com/dsfr-global/backend/internal/infrastructure/persistence/postgres"
	"github.com/dsfr-global/backend/internal/infrastructure/security"
)

const danielResume = `Senior Software Engineer. 8 years with Java, Spring Boot and Golang building
microservices on AWS and Kubernetes. Observability with Prometheus, Grafana and OpenTelemetry.
Kafka event-driven pipelines, PostgreSQL, Docker, CI/CD with GitHub Actions.`

func TestExtractSkills(t *testing.T) {
	got := strings.Join(extractSkills(danielResume), ",")
	for _, want := range []string{"Java", "Go", "Spring", "Microservices", "Kubernetes", "AWS", "Observability", "Prometheus", "OpenTelemetry", "Kafka", "Event-driven", "PostgreSQL", "CI/CD"} {
		if !strings.Contains(","+got+",", ","+want+",") {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	for _, text := range []string{"JavaScript and TypeScript only", "the rest of the team", "highly scalable", "let's go!"} {
		for _, s := range extractSkills(text) {
			if s == "Java" || s == "REST APIs" || s == "Scala" || s == "Go" {
				t.Errorf("false positive %s in %q", s, text)
			}
		}
	}
}

func TestSkillMatchAndDefaults(t *testing.T) {
	match, have, missing := skillMatch([]string{"Java", "Kafka", "Terraform", "Go"}, extractSkills(danielResume))
	if match != 75 || len(have) != 3 || missing[0] != "Terraform" {
		t.Errorf("match %d have %v missing %v", match, have, missing)
	}
	if m, _, _ := skillMatch(nil, []string{"Java"}); m != -1 {
		t.Errorf("unknown stack should be -1, got %d", m)
	}
	if kw := defaultKeywords(extractSkills(danielResume), "Senior Software Engineer"); kw != "Java or Go backend engineer" {
		t.Errorf("default keywords: %q", kw)
	}
	if guessSeniority("Sr. Golang Engineer") != "Senior" || guessSeniority("Staff Engineer") != "Staff" {
		t.Error("seniority")
	}
}

type fakeSearcher struct{ jobs []jobsource.Job }

func (f fakeSearcher) Name() string { return "fake" }
func (f fakeSearcher) Search(context.Context, jobsource.Query) (*jobsource.Result, error) {
	return &jobsource.Result{Jobs: f.jobs}, nil
}

// TEST_DATABASE_URL=postgres://... go test -run Integration ./internal/application/practice/
func TestJobSourceIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	box, _ := security.NewSecretBox("test")
	repo := postgres.NewCareerRepository(pool, box)
	svc := &Service{repo: repo, llm: fakeLLM{}}

	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES ($1,'T',$2,'x')`,
		userID, userID.String()+"@t.dev"); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertResume(ctx, &career.Resume{ID: uuid.New(), UserID: userID, Headline: "Senior Software Engineer", RawText: danielResume}); err != nil {
		t.Fatal(err)
	}

	// No key yet → free source, with the remote-only note.
	var usedJSearch bool
	newJSearch = func(string) jobsource.Searcher { usedJSearch = true; return fakeSearcher{} }
	newHimalayas = func() jobsource.Searcher {
		return fakeSearcher{jobs: []jobsource.Job{
			{Title: "Frontend Dev", Description: "React and CSS", ApplyURL: "https://a"},
			{Title: "Senior Golang Engineer", Company: "Beta", Description: "Go, Kafka, Kubernetes and Terraform on AWS. Hybrid in Austin.", ApplyURL: "https://b", Publisher: "Himalayas", Source: "himalayas", Location: "Remote — US"},
		}}
	}
	out, err := svc.SearchJobs(ctx, userID, JobSearchInput{Country: "us"})
	if err != nil {
		t.Fatal(err)
	}
	if usedJSearch || out.Note != "free_source_remote_only" || out.Keywords != "Java or Go backend engineer" {
		t.Fatalf("free source expected: %+v", out)
	}
	if out.Jobs[0].Title != "Senior Golang Engineer" || out.Jobs[0].Match != 80 {
		t.Fatalf("best match first (4 of 5 skills): %+v", out.Jobs[0])
	}

	// Import twice → one job, marked as added in the next search.
	in := ImportJobInput{Title: out.Jobs[0].Title, Company: "Beta", Description: out.Jobs[0].Description,
		ApplyURL: "https://b", Publisher: "Himalayas", Source: "himalayas", Location: "Remote — US", WorkMode: "remote"}
	a, err := svc.ImportSourceJob(ctx, userID, in)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := svc.ImportSourceJob(ctx, userID, in)
	if a.ID != b.ID || a.Seniority != "Senior" || !strings.Contains(a.Stack, "Kafka") || !strings.Contains(a.RawText, "Apply: https://b") {
		t.Fatalf("import: %+v / %+v", a, b)
	}
	out, _ = svc.SearchJobs(ctx, userID, JobSearchInput{})
	if out.Jobs[0].ImportedJobID != a.ID.String() {
		t.Fatalf("result should be marked as added: %+v", out.Jobs[0])
	}

	// With a key → JSearch, key masked in settings.
	if _, err := svc.SaveJobSourceKey(ctx, userID, JobSourceKeyInput{APIKey: "rapid-key-123456"}); err != nil {
		t.Fatal(err)
	}
	set, _ := svc.JobSourceSettings(ctx, userID)
	if !set.HasKey || set.MaskedKey != "••••••••3456" {
		t.Fatalf("settings: %+v", set)
	}
	if _, err := svc.SearchJobs(ctx, userID, JobSearchInput{}); err != nil || !usedJSearch {
		t.Fatalf("JSearch should be used once a key is saved (err %v)", err)
	}
	_ = svc.DeleteJobSourceKey(ctx, userID)
	if set, _ := svc.JobSourceSettings(ctx, userID); set.HasKey {
		t.Fatal("key not deleted")
	}
}

func TestWidenSearch(t *testing.T) {
	if got := simplerKeywords("Java or Go backend engineer"); got != "Java backend" {
		t.Errorf("simpler: %q", got)
	}
	if got := simplerKeywords("Senior Golang Developer"); got != "Golang" {
		t.Errorf("simpler: %q", got)
	}
	steps := widenSearch(jobsource.Query{Keywords: "Java or Go backend engineer", Country: "US", DatePosted: "week", Page: 1})
	if len(steps) != 5 {
		t.Fatalf("steps: %+v", steps)
	}
	last := steps[len(steps)-1].query
	if steps[0].query.Keywords != "Java backend" || steps[0].query.Country != "US" ||
		steps[1].query.Country != "" || steps[2].query.DatePosted != "month" ||
		steps[3].query.Keywords != "Java" || last.Keywords != "" || last.Page != 1 {
		t.Fatalf("order: %+v", steps)
	}
}
