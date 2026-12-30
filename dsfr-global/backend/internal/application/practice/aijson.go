package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// Models sometimes wrap JSON in prose or markdown, leave a trailing comma, use
// typographic quotes, break a line inside a string or get cut off at the token
// limit. None of that may reach the user as an error: the answer is decoded
// tolerantly, and if it still fails the model is asked to fix its own JSON,
// then asked again from scratch.

// AIFormatError: the model never produced usable JSON. Its message is the
// friendly, localized one shown to the user.
type AIFormatError struct {
	Msg   string
	Cause error
}

func (e *AIFormatError) Error() string { return e.Msg }
func (e *AIFormatError) Unwrap() error { return e.Cause }

// errAIContent marks a reply that decoded but had no usable content (empty
// report, no turns…): worth asking again, like a format error.
type errAIContent struct{ msg string }

func (e errAIContent) Error() string { return e.msg }

// emptyAIReply builds a content error for a parse function to return.
func emptyAIReply(what string) error { return errAIContent{msg: "AI returned an empty " + what} }

var (
	trailingComma = regexp.MustCompile(`,(\s*[}\]])`)
	smartQuotes   = strings.NewReplacer("\u201c", `"`, "\u201d", `"`, "\u201e", `"`)
)

// decodeAIJSON finds and decodes the JSON value in a model reply into v.
func decodeAIJSON(text string, v any) error {
	text = strings.TrimPrefix(strings.TrimSpace(text), "\ufeff")
	var firstErr error
	try := func(candidate string) bool {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			return false
		}
		err := json.Unmarshal([]byte(candidate), v)
		if err == nil {
			return true
		}
		// The object came wrapped in an array: [{...}].
		var arr []json.RawMessage
		if json.Unmarshal([]byte(candidate), &arr) == nil && len(arr) > 0 && json.Unmarshal(arr[0], v) == nil {
			return true
		}
		if firstErr == nil {
			firstErr = err
		}
		return false
	}

	// 1. As is, then each balanced top-level {...} or [...] found in the text
	//    (prose, markdown fences and several blocks are all skipped over).
	if try(text) {
		return nil
	}
	blocks := jsonBlocks(text)
	for _, b := range blocks {
		if try(b) {
			return nil
		}
	}
	// 2. Repaired: fences, smart quotes, raw newlines in strings, trailing
	//    commas, and a reply cut off before its closing brackets.
	start := strings.IndexAny(text, "{[")
	if start < 0 {
		return fmt.Errorf("no JSON in the reply")
	}
	repaired := repairJSON(text[start:])
	if try(repaired) {
		return nil
	}
	for _, b := range blocks {
		if try(repairJSON(b)) {
			return nil
		}
	}
	return firstErr
}

// jsonBlocks returns every balanced top-level {...}/[...] span, string-aware,
// largest first.
func jsonBlocks(text string) []string {
	var out []string
	var stack []rune
	start := -1
	inStr, esc := false, false
	for i, r := range text {
		if inStr {
			switch {
			case esc:
				esc = false
			case r == '\\':
				esc = true
			case r == '"':
				inStr = false
			}
			continue
		}
		switch r {
		case '"':
			if len(stack) > 0 {
				inStr = true
			}
		case '{', '[':
			if len(stack) == 0 {
				start = i
			}
			if r == '{' {
				stack = append(stack, '}')
			} else {
				stack = append(stack, ']')
			}
		case '}', ']':
			if len(stack) == 0 {
				continue
			}
			if stack[len(stack)-1] != r {
				// Mismatched bracket: this block is broken, look for the next.
				stack, start = nil, -1
				continue
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 && start >= 0 {
				out = append(out, text[start:i+1])
				start = -1
			}
		}
	}
	// largest first: the full answer beats a nested fragment
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && len(out[j]) > len(out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// repairJSON fixes the usual defects of model-written JSON.
func repairJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "```")
	s = smartQuotes.Replace(s)

	var b strings.Builder
	var stack []rune
	inStr, esc := false, false
	for _, r := range s {
		if inStr {
			switch {
			case esc:
				esc = false
			case r == '\\':
				esc = true
			case r == '"':
				inStr = false
			case r == '\n':
				b.WriteString(`\n`)
				continue
			case r == '\r':
				continue
			case r == '\t':
				b.WriteString(`\t`)
				continue
			}
			b.WriteRune(r)
			continue
		}
		switch r {
		case '"':
			inStr = true
		case '{':
			stack = append(stack, '}')
		case '[':
			stack = append(stack, ']')
		case '}', ']':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
		b.WriteRune(r)
		if len(stack) == 0 && (r == '}' || r == ']') {
			break // ignore anything after the value closes
		}
	}
	out := b.String()
	// Cut off at the token limit: close the open string, drop a dangling
	// key or comma, then close every open bracket.
	if inStr {
		out += `"`
	}
	if len(stack) > 0 {
		out = strings.TrimRight(out, " \n\r\t")
		out = regexp.MustCompile(`(,\s*"[^"]*"\s*:?\s*)$`).ReplaceAllString(out, "")
		out = strings.TrimRight(out, ", \n\r\t:")
		for i := len(stack) - 1; i >= 0; i-- {
			out += string(stack[i])
		}
	}
	return trailingComma.ReplaceAllString(out, "$1")
}

// completeJSON asks the model for JSON and hands the reply to parse (which
// decodes with decodeAIJSON and validates). A reply that can't be used is
// sent back to the model to be fixed, then the prompt is asked once more from
// scratch. Transport errors are retried once.
func completeJSON(ctx context.Context, llm Completer, prompt string, maxTokens int, parse func(text string) error) error {
	var lastText string
	var lastErr error
	transportRetries := 1
	for attempt := 0; attempt < 3; attempt++ {
		p := prompt
		if attempt == 1 && lastText != "" {
			p = repairPrompt(prompt, lastText)
		}
		text, err := llm.Complete(ctx, p, maxTokens)
		if err != nil {
			if errors.Is(err, ai.ErrNotConfigured) || ctx.Err() != nil || transportRetries == 0 {
				return err
			}
			transportRetries--
			attempt-- // a network failure doesn't use up a format attempt
			continue
		}
		if err := parse(text); err == nil {
			return nil
		} else {
			lastText, lastErr = text, err
		}
	}
	return &AIFormatError{Cause: lastErr, Msg: tr(ctx,
		"The AI answered in an unexpected way three times. Try again in a moment — if it keeps happening, pick another model in AI Settings.",
		"A IA respondeu fora do formato três vezes seguidas. Tente de novo em instantes — se continuar, escolha outro modelo em Configurações de IA.")}
}

// repairPrompt asks the model to return its previous answer as valid JSON.
func repairPrompt(original, bad string) string {
	if len(bad) > 12000 {
		bad = bad[:12000]
	}
	return original + "\n\nYOUR PREVIOUS REPLY could not be parsed as JSON (it was invalid, cut off or empty):\n<<<\n" + bad +
		"\n>>>\nReply again with ONLY the complete, valid JSON in exactly the format requested above — same content, no markdown, no text before or after."
}
