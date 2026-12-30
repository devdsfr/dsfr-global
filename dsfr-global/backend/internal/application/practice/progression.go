package practice

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
)

// ModuleProgressView is where the user stands in one module and what is
// missing to move up. Event is set when this very call changed the level.
type ModuleProgressView struct {
	Module         string               `json:"module"`
	Level          int                  `json:"level"`
	Unlocked       int                  `json:"unlocked"`
	NextLevel      int                  `json:"next_level"` // 0 at the top level
	Requirements   []career.Requirement `json:"requirements"`
	SamplesAtLevel int                  `json:"samples_at_level"`
	// StepDown: flow collapsed at this level — suggest going back one step,
	// without losing what was unlocked.
	StepDown bool           `json:"step_down"`
	Event    *ProgressEvent `json:"event,omitempty"`
}

// ProgressEvent is a level change to celebrate.
type ProgressEvent struct {
	LevelUp   bool `json:"level_up"`
	From      int  `json:"from"`
	To        int  `json:"to"`
	NewUnlock bool `json:"new_unlock"` // reached this level for the first time
}

// FlowHistoryOutput is one module's flow, day by day.
type FlowHistoryOutput struct {
	Module string           `json:"module"`
	Days   []career.FlowDay `json:"days"`
}

// SetLevelInput chooses the level to train (any level already unlocked).
type SetLevelInput struct {
	Level int `json:"level" binding:"required,min=1,max=4"`
}

// LevelLockedError: the chosen level was not unlocked yet.
type LevelLockedError struct{ Msg string }

func (e *LevelLockedError) Error() string { return e.Msg }

// InvalidInputError: a value the user typed was rejected; shown as is.
type InvalidInputError struct{ Msg string }

func (e *InvalidInputError) Error() string { return e.Msg }

// Progression returns every module, evaluated now.
func (s *Service) Progression(ctx context.Context, userID uuid.UUID) ([]ModuleProgressView, error) {
	out := make([]ModuleProgressView, 0, len(career.ProgressModules))
	for _, m := range career.ProgressModules {
		v, err := s.evaluateModule(ctx, userID, m)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}

// ModuleProgression evaluates a single module.
func (s *Service) ModuleProgression(ctx context.Context, userID uuid.UUID, module string) (*ModuleProgressView, error) {
	if !career.ValidProgressModule(module) {
		return nil, fmt.Errorf("invalid module")
	}
	return s.evaluateModule(ctx, userID, module)
}

// SetModuleLevel moves to any unlocked level — going back never costs what
// was earned, and the user can climb back up whenever they want.
func (s *Service) SetModuleLevel(ctx context.Context, userID uuid.UUID, module string, in SetLevelInput) (*ModuleProgressView, error) {
	if !career.ValidProgressModule(module) {
		return nil, fmt.Errorf("invalid module")
	}
	p, err := s.repo.GetModuleProgress(ctx, userID, module)
	if err != nil {
		return nil, err
	}
	if in.Level > p.Unlocked {
		return nil, &LevelLockedError{Msg: fmt.Sprintf(tr(ctx, "Level %d is still locked.", "O nível %d ainda está bloqueado."), in.Level)}
	}
	if in.Level != p.Level {
		p.Level = in.Level
		p.LevelSince = time.Now().UTC()
		if err := s.repo.SaveModuleProgress(ctx, p); err != nil {
			return nil, err
		}
	}
	return s.evaluateModule(ctx, userID, module)
}

// FlowHistory returns a module's daily flow for the last N days.
func (s *Service) FlowHistory(ctx context.Context, userID uuid.UUID, module, tz string, days int) (*FlowHistoryOutput, error) {
	if !career.ValidProgressModule(module) {
		return nil, fmt.Errorf("invalid module")
	}
	if days <= 0 || days > 365 {
		days = 90
	}
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc, tz = time.UTC, "UTC"
	}
	now := time.Now().In(loc)
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -(days - 1))
	list, err := s.repo.FlowHistory(ctx, userID, module, since, tz)
	if err != nil {
		return nil, err
	}
	return &FlowHistoryOutput{Module: module, Days: list}, nil
}

// recordFlow stores answers given in a module and re-evaluates its level.
func (s *Service) recordFlow(ctx context.Context, userID uuid.UUID, module string, samples []career.FlowSample) (*ModuleProgressView, error) {
	for i := range samples {
		samples[i].UserID, samples[i].Module = userID, module
		samples[i].Level = min(max(samples[i].Level, career.LevelFullDraft), career.MaxLevel)
	}
	if err := s.repo.SaveFlowSamples(ctx, samples); err != nil {
		return nil, err
	}
	return s.evaluateModule(ctx, userID, module)
}

// evaluateModule applies the engine's rules: when the answers given at the
// current level meet its rule, the level goes up by itself.
func (s *Service) evaluateModule(ctx context.Context, userID uuid.UUID, module string) (*ModuleProgressView, error) {
	p, err := s.repo.GetModuleProgress(ctx, userID, module)
	if err != nil {
		return nil, err
	}
	at, err := s.repo.RecentFlowSamples(ctx, userID, module, p.Level, p.LevelSince, career.RuleWindow)
	if err != nil {
		return nil, err
	}
	v := &ModuleProgressView{Module: module}
	reqs, ready := career.CheckLevel(p.Level, at)
	if ready && p.Level < career.MaxLevel {
		ev := &ProgressEvent{LevelUp: true, From: p.Level, To: p.Level + 1}
		p.Level++
		if p.Level > p.Unlocked {
			p.Unlocked = p.Level
			ev.NewUnlock = true
		}
		p.LevelSince = time.Now().UTC()
		if err := s.repo.SaveModuleProgress(ctx, p); err != nil {
			return nil, err
		}
		v.Event = ev
		at = nil
		reqs, _ = career.CheckLevel(p.Level, nil)
	} else if p.Level > career.LevelFullDraft {
		below, err := s.repo.RecentFlowSamples(ctx, userID, module, p.Level-1, time.Time{}, 5)
		if err != nil {
			return nil, err
		}
		v.StepDown = career.StepDownAdvice(p.Level, at, below)
	}
	v.Level, v.Unlocked, v.Requirements, v.SamplesAtLevel = p.Level, max(p.Unlocked, p.Level), reqs, len(at)
	if p.Level < career.MaxLevel {
		v.NextLevel = p.Level + 1
	}
	return v, nil
}
