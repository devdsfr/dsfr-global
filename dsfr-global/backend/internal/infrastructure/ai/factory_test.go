package ai

import "testing"

func TestValidModelName(t *testing.T) {
	for _, ok := range []string{"", "gemini-flash-latest", "gpt-4o-mini", "openai/gpt-oss-120b", "claude-haiku-4.5"} {
		if !ValidModelName(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"12345", "48213907", "1gpt", " ", "a"} {
		if ValidModelName(bad) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
