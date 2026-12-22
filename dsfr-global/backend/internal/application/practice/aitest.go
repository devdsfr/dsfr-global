package practice

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// AITestResult reports whether the AI the user will actually get answers.
type AITestResult struct {
	OK       bool   `json:"ok"`
	Source   string `json:"source"`   // user | server | none
	Provider string `json:"provider"` // empty when the server default is used
	Model    string `json:"model"`    // the model really called, after validation
	// ModelIgnored is true when the saved model name was not a valid model
	// (e.g. a project number pasted by mistake) and the default was used.
	ModelIgnored bool   `json:"model_ignored"`
	LatencyMs    int64  `json:"latency_ms"`
	Reply        string `json:"reply,omitempty"`
	Error        string `json:"error,omitempty"`
}

// TestAI sends a tiny prompt through the same path every feature uses, so a
// green result means interviews, GAP, Prep Pack and Coach will work too.
func (s *Service) TestAI(ctx context.Context, userID uuid.UUID) (*AITestResult, error) {
	res := &AITestResult{}
	set, err := s.repo.FindAISettingsByUser(ctx, userID)
	switch {
	case err == nil && set.APIKey != "":
		res.Source = "user"
		res.Provider = set.Provider
		res.Model = ai.SanitizeModel(set.Provider, set.Model)
		res.ModelIgnored = set.Model != "" && res.Model != set.Model
	case err == nil || errors.Is(err, career.ErrNotFound):
		if !s.llm.Configured() {
			res.Source = "none"
			res.Error = "No AI key saved yet — choose a provider and save your key first."
			return res, nil
		}
		res.Source = "server"
	default:
		return nil, err
	}

	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		res.Error = err.Error()
		return res, nil
	}

	callCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	start := time.Now()
	reply, err := llm.Complete(callCtx, `Connection test. Reply with exactly: OK`, 50)
	res.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res, nil
	}
	res.OK = true
	res.Reply = truncate(strings.TrimSpace(reply), 80)
	return res, nil
}
