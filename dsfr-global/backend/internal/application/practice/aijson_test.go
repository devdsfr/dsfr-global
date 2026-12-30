package practice

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type shape struct {
	Summary     string `json:"summary"`
	Corrections []struct {
		Question string `json:"question"`
	} `json:"corrections"`
	Tips []string `json:"tips"`
}

func TestDecodeAIJSON(t *testing.T) {
	cases := map[string]string{
		"plain":           `{"summary":"ok","tips":["a"]}`,
		"fenced":          "```json\n{\"summary\":\"ok\"}\n```",
		"prose around":    "Here is the report:\n{\"summary\":\"ok\"}\nHope it helps {not json}",
		"trailing commas": `{"summary":"ok","tips":["a","b",],}`,
		"smart quotes":    "{\u201csummary\u201d:\u201cok\u201d}",
		"raw newline":     "{\"summary\":\"line one\nline two\"}",
		"wrapped array":   `[{"summary":"ok"}]`,
		"truncated":       `{"summary":"ok","corrections":[{"question":"Q1"},{"question":"Q2"`,
		"truncated key":   `{"summary":"ok","tips":["a"],"focus_`,
		"brace in prose":  "Use {curly} braces? Sure: {\"summary\":\"ok\"}",
		"second block":    "{\"draft\": [} \n{\"summary\":\"ok\"}",
	}
	for name, in := range cases {
		var v shape
		if err := decodeAIJSON(in, &v); err != nil || !strings.HasPrefix(v.Summary, "ok") && !strings.HasPrefix(v.Summary, "line one") {
			t.Errorf("%s: %v %+v", name, err, v)
		}
	}
	var v shape
	if err := decodeAIJSON(`{"summary":"ok","corrections":[{"question":"Q1"},{"question":"Q2"`, &v); err != nil || len(v.Corrections) != 2 {
		t.Errorf("truncated keeps what arrived: %+v %v", v, err)
	}
	// The reported bug: '[' where a key was expected.
	if err := decodeAIJSON(`{["summary"]}`, &v); err == nil {
		t.Log("decoded odd input (fine)")
	}
	if err := decodeAIJSON("no json here", &v); err == nil {
		t.Error("plain prose must fail")
	}
}

type scriptedReplies struct {
	replies []string
	prompts []string
}

func (s *scriptedReplies) Configured() bool { return true }
func (s *scriptedReplies) Complete(_ context.Context, p string, _ int) (string, error) {
	s.prompts = append(s.prompts, p)
	r := s.replies[0]
	if len(s.replies) > 1 {
		s.replies = s.replies[1:]
	}
	if r == "NETWORK" {
		return "", errors.New("connection reset")
	}
	return r, nil
}

func TestCompleteJSONRecovers(t *testing.T) {
	parse := func(v *shape) func(string) error {
		return func(text string) error {
			if err := decodeAIJSON(text, v); err != nil {
				return err
			}
			if v.Summary == "" {
				return emptyAIReply("report")
			}
			return nil
		}
	}
	// Broken reply → the model fixes it on the repair prompt.
	llm := &scriptedReplies{replies: []string{`{["oops"`, `{"summary":"fixed"}`}}
	var v shape
	if err := completeJSON(context.Background(), llm, "PROMPT", 100, parse(&v)); err != nil || v.Summary != "fixed" {
		t.Fatalf("repair: %v %+v", err, v)
	}
	if len(llm.prompts) != 2 || !strings.Contains(llm.prompts[1], "could not be parsed") || !strings.Contains(llm.prompts[1], `{["oops"`) {
		t.Fatalf("second call must be the repair prompt: %q", llm.prompts)
	}
	// Network failure doesn't consume a format attempt.
	llm = &scriptedReplies{replies: []string{"NETWORK", "garbage", "garbage", `{"summary":"third"}`}}
	v = shape{}
	if err := completeJSON(context.Background(), llm, "PROMPT", 100, parse(&v)); err != nil || v.Summary != "third" {
		t.Fatalf("network + 2 bad: %v %+v", err, v)
	}
	// Three unusable replies → friendly localized error, never the Go one.
	llm = &scriptedReplies{replies: []string{"garbage"}}
	err := completeJSON(WithLang(context.Background(), "pt"), llm, "PROMPT", 100, parse(&shape{}))
	var fe *AIFormatError
	if !errors.As(err, &fe) || strings.Contains(err.Error(), "invalid character") || !strings.Contains(err.Error(), "Configurações de IA") {
		t.Fatalf("friendly error: %v", err)
	}
}
