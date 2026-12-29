package practice

import (
	"regexp"
	"strings"
)

// techSkill is one technology the matcher recognizes, with the spellings that
// count as it. Patterns are matched on word boundaries, case-insensitively.
type techSkill struct {
	Name     string
	Patterns []string
	// Language marks primary languages: they lead the default search query.
	Language bool
}

var techSkills = []techSkill{
	{Name: "Java", Patterns: []string{`java`}, Language: true},
	{Name: "Go", Patterns: []string{`golang`, `go\s+(?:developer|engineer|language)`, `\bgo\b(?:,|\s+and|\s*/)`}, Language: true},
	{Name: "Kotlin", Patterns: []string{`kotlin`}, Language: true},
	{Name: "Python", Patterns: []string{`python`}, Language: true},
	{Name: "C#", Patterns: []string{`c#`, `\.net`, `dotnet`}, Language: true},
	{Name: "TypeScript", Patterns: []string{`typescript`}, Language: true},
	{Name: "JavaScript", Patterns: []string{`javascript`}, Language: true},
	{Name: "Node.js", Patterns: []string{`node\.?js`}},
	{Name: "Rust", Patterns: []string{`rust`}, Language: true},
	{Name: "Scala", Patterns: []string{`scala`}, Language: true},
	{Name: "Spring", Patterns: []string{`spring(?:\s*boot)?`}},
	{Name: "Quarkus", Patterns: []string{`quarkus`}},
	{Name: "Microservices", Patterns: []string{`micro-?services?`}},
	{Name: "Distributed systems", Patterns: []string{`distributed systems?`}},
	{Name: "Event-driven", Patterns: []string{`event[- ]driven`}},
	{Name: "REST APIs", Patterns: []string{`rest(?:ful)?\s*apis?`, `restful`}},
	{Name: "gRPC", Patterns: []string{`grpc`}},
	{Name: "GraphQL", Patterns: []string{`graphql`}},
	{Name: "Kafka", Patterns: []string{`kafka`}},
	{Name: "RabbitMQ", Patterns: []string{`rabbitmq`}},
	{Name: "SQS/SNS", Patterns: []string{`\bsqs\b`, `\bsns\b`}},
	{Name: "Docker", Patterns: []string{`docker`}},
	{Name: "Kubernetes", Patterns: []string{`kubernetes`, `\bk8s\b`, `\beks\b`, `\bgke\b`}},
	{Name: "Helm", Patterns: []string{`\bhelm\b`}},
	{Name: "Terraform", Patterns: []string{`terraform`}},
	{Name: "AWS", Patterns: []string{`\baws\b`, `amazon web services`}},
	{Name: "GCP", Patterns: []string{`\bgcp\b`, `google cloud`}},
	{Name: "Azure", Patterns: []string{`azure`}},
	{Name: "CI/CD", Patterns: []string{`ci/cd`, `continuous (?:integration|delivery|deployment)`, `github actions`, `jenkins`, `gitlab ci`}},
	{Name: "Observability", Patterns: []string{`observability`, `monitoring`}},
	{Name: "Prometheus", Patterns: []string{`prometheus`}},
	{Name: "Grafana", Patterns: []string{`grafana`}},
	{Name: "OpenTelemetry", Patterns: []string{`opentelemetry`, `\botel\b`}},
	{Name: "Datadog", Patterns: []string{`datadog`}},
	{Name: "New Relic", Patterns: []string{`new relic`}},
	{Name: "ELK", Patterns: []string{`elasticsearch`, `\belk\b`, `kibana`, `logstash`}},
	{Name: "Jaeger/Tracing", Patterns: []string{`jaeger`, `distributed tracing`}},
	{Name: "PostgreSQL", Patterns: []string{`postgres(?:ql)?`}},
	{Name: "MySQL", Patterns: []string{`mysql`}},
	{Name: "Oracle", Patterns: []string{`oracle`}},
	{Name: "MongoDB", Patterns: []string{`mongo(?:db)?`}},
	{Name: "Redis", Patterns: []string{`redis`}},
	{Name: "DynamoDB", Patterns: []string{`dynamodb`}},
	{Name: "Cassandra", Patterns: []string{`cassandra`}},
	{Name: "SQL", Patterns: []string{`\bsql\b`}},
	{Name: "Angular", Patterns: []string{`angular`}},
	{Name: "React", Patterns: []string{`react(?:\.js|js)?\b`}},
	{Name: "Linux", Patterns: []string{`linux`}},
	{Name: "Testing (JUnit/TDD)", Patterns: []string{`junit`, `\btdd\b`, `unit test`, `integration test`}},
	{Name: "System design", Patterns: []string{`system design`, `scalab(?:le|ility)`, `high[- ]availability`}},
}

var compiledSkills = func() [][]*regexp.Regexp {
	out := make([][]*regexp.Regexp, len(techSkills))
	for i, s := range techSkills {
		for _, p := range s.Patterns {
			expr := p
			if !strings.HasPrefix(p, `\b`) {
				expr = `(?:^|[^a-z0-9#])` + p + `(?:$|[^a-z0-9#+])`
			}
			out[i] = append(out[i], regexp.MustCompile(`(?i)`+expr))
		}
	}
	return out
}()

// extractSkills returns the known technologies mentioned in a text, in
// catalogue order (languages first).
func extractSkills(text string) []string {
	found := []string{}
	for i, s := range techSkills {
		for _, re := range compiledSkills[i] {
			if re.MatchString(text) {
				found = append(found, s.Name)
				break
			}
		}
	}
	return found
}

// skillMatch compares a job's technologies with the résumé's. Match is the
// share of the job's stack the résumé already shows (0-100); -1 when the job
// names no technology the matcher knows.
func skillMatch(jobSkills, resumeSkills []string) (match int, have, missing []string) {
	mine := map[string]bool{}
	for _, s := range resumeSkills {
		mine[s] = true
	}
	have, missing = []string{}, []string{}
	for _, s := range jobSkills {
		if mine[s] {
			have = append(have, s)
		} else {
			missing = append(missing, s)
		}
	}
	if len(jobSkills) == 0 {
		return -1, have, missing
	}
	return len(have) * 100 / len(jobSkills), have, missing
}

// defaultKeywords builds a starting search from the résumé: the main
// languages plus the strongest backend themes. The user can edit it.
func defaultKeywords(resumeSkills []string, headline string) string {
	langs := []string{}
	for _, s := range techSkills {
		if !s.Language {
			continue
		}
		for _, r := range resumeSkills {
			if r == s.Name && len(langs) < 2 {
				langs = append(langs, s.Name)
			}
		}
	}
	role := "backend engineer"
	h := strings.ToLower(headline)
	switch {
	case strings.Contains(h, "full stack") || strings.Contains(h, "fullstack"):
		role = "full stack engineer"
	case strings.Contains(h, "front"):
		role = "frontend engineer"
	}
	if len(langs) == 0 {
		return role
	}
	// "Java Go backend engineer" reads oddly to search engines; "Java or Go"
	// keeps both languages without requiring both in the same posting.
	return strings.Join(langs, " or ") + " " + role
}

// guessSeniority reads the level from a job title.
func guessSeniority(title string) string {
	t := strings.ToLower(title)
	switch {
	case strings.Contains(t, "principal"):
		return "Principal"
	case strings.Contains(t, "staff"):
		return "Staff"
	case strings.Contains(t, "lead"):
		return "Lead"
	case strings.Contains(t, "senior") || strings.Contains(t, "sr.") || strings.Contains(t, "sr "):
		return "Senior"
	case strings.Contains(t, "junior") || strings.Contains(t, "jr"):
		return "Junior"
	case strings.Contains(t, "mid"):
		return "Mid-level"
	}
	return ""
}
