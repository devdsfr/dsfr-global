package practice

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

type noSettingsRepo struct{ career.Repository }

func (noSettingsRepo) FindAISettingsByUser(context.Context, uuid.UUID) (*career.AISettings, error) {
	return nil, career.ErrNotFound
}

type fakeLLM struct {
	configured bool
	reply      string
	err        error
}

func (f fakeLLM) Complete(context.Context, string, int) (string, error) { return f.reply, f.err }
func (f fakeLLM) Configured() bool                                      { return f.configured }

func TestTestAI(t *testing.T) {
	ctx := context.Background()

	res, err := (&Service{repo: noSettingsRepo{}, llm: fakeLLM{}}).TestAI(ctx, uuid.New())
	if err != nil || res.OK || res.Source != "none" || res.Error == "" {
		t.Fatalf("no key anywhere should say so: %+v %v", res, err)
	}

	res, _ = (&Service{repo: noSettingsRepo{}, llm: fakeLLM{configured: true, reply: " OK \n"}}).TestAI(ctx, uuid.New())
	if !res.OK || res.Source != "server" || res.Reply != "OK" {
		t.Fatalf("server default should pass: %+v", res)
	}

	res, _ = (&Service{repo: noSettingsRepo{}, llm: fakeLLM{configured: true, err: errors.New("quota")}}).TestAI(ctx, uuid.New())
	if res.OK || res.Error != "quota" {
		t.Fatalf("provider error must be reported, not raised: %+v", res)
	}
}
