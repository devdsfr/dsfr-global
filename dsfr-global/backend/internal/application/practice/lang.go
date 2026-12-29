package practice

import (
	"context"
	"strings"
)

// The site language (pt or en) travels with each request in the X-App-Lang
// header. It decides the language of the AI's explanations — never of what
// the candidate will say or submit, which stays in English: the whole point
// is to practise and apply in English.

type langKey struct{}

// WithLang stores the request's language in the context.
func WithLang(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, langKey{}, normalizeLang(lang))
}

func normalizeLang(lang string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "en") {
		return "en"
	}
	return "pt" // the site's default
}

func langFrom(ctx context.Context) string {
	if l, ok := ctx.Value(langKey{}).(string); ok {
		return l
	}
	return "pt"
}

// languageRule is appended to every prompt whose output the user reads as
// feedback (GAP, reports, Prep Pack, Debrief, Resume Match).
func languageRule(ctx context.Context) string {
	if langFrom(ctx) == "en" {
		return ""
	}
	return `

LANGUAGE (this rule overrides any earlier instruction about language): the candidate is a Brazilian Portuguese speaker learning to work in English. Write every explanation, assessment, summary, tip, reason ("why"), meaning, evidence note, goal and action-plan item in Brazilian Portuguese, in plain and didactic language. Keep in ENGLISH everything the candidate will SAY, WRITE or SUBMIT: model and better answers, corrected answers, pitches, questions to ask, example sentences, vocabulary terms, résumé text, e-mail drafts, quotes of what they said, and requirement or keyword names taken from the job posting. JSON keys stay exactly as specified.`
}

// tr picks the string for the request's language.
func tr(ctx context.Context, en, pt string) string {
	if langFrom(ctx) == "en" {
		return en
	}
	return pt
}
