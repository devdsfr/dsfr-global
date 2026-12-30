package practice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/domain/career"
	"github.com/dsfr-global/backend/internal/infrastructure/ai"
)

// Daily Practice: the user notes in Portuguese what they said in each of the
// day's stand-ups, then replays each one in English out loud.

// DailyTeamsInput renames the user's dailies.
type DailyTeamsInput struct {
	Teams []string `json:"teams" binding:"required,min=1,max=6,dive,required,max=40"`
}

// DailyNotesInput saves the Portuguese draft of the day's dailies.
type DailyNotesInput struct {
	Notes []struct {
		Team    string `json:"team" binding:"required,max=40"`
		NotesPT string `json:"notes_pt" binding:"max=3000"`
	} `json:"notes" binding:"required,max=6,dive"`
}

// DailyDayOutput is one day of the Daily Practice screen.
type DailyDayOutput struct {
	Day   string           `json:"day"`
	Teams []string         `json:"teams"`
	Items []SpeechItemView `json:"items"` // one per daily with notes, in team order
	// SuggestedSupport is where today's practice should start, from recent
	// results: the support is removed gradually as scores rise.
	SuggestedSupport int  `json:"suggested_support"`
	Prepared         bool `json:"prepared"` // every item with notes has its English version
}

// parseDay validates a YYYY-MM-DD date.
func parseDay(day string) (time.Time, error) {
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date")
	}
	return d, nil
}

func (s *Service) DailyTeams(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return s.repo.GetDailyTeams(ctx, userID)
}

func (s *Service) SaveDailyTeams(ctx context.Context, userID uuid.UUID, in DailyTeamsInput) ([]string, error) {
	teams := []string{}
	seen := map[string]bool{}
	for _, t := range in.Teams {
		t = strings.TrimSpace(t)
		if t == "" || seen[strings.ToLower(t)] {
			continue
		}
		seen[strings.ToLower(t)] = true
		teams = append(teams, t)
	}
	if len(teams) == 0 {
		return nil, fmt.Errorf("give at least one daily a name")
	}
	if err := s.repo.SaveDailyTeams(ctx, userID, teams); err != nil {
		return nil, err
	}
	return teams, nil
}

// DailyDay returns the day's dailies.
func (s *Service) DailyDay(ctx context.Context, userID uuid.UUID, day string) (*DailyDayOutput, error) {
	d, err := parseDay(day)
	if err != nil {
		return nil, err
	}
	teams, err := s.repo.GetDailyTeams(ctx, userID)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListSpeechItems(ctx, userID, "daily", &d)
	if err != nil {
		return nil, err
	}
	out := &DailyDayOutput{Day: day, Teams: teams, Items: []SpeechItemView{}, Prepared: true}
	withNotes := 0
	for i := range items {
		out.Items = append(out.Items, itemView(&items[i]))
		if strings.TrimSpace(items[i].NotesPT) != "" {
			withNotes++
			if strings.TrimSpace(items[i].Script) == "" {
				out.Prepared = false
			}
		}
	}
	if withNotes == 0 {
		out.Prepared = false
	}
	out.SuggestedSupport = s.suggestedDailySupport(ctx, userID)
	return out, nil
}

// suggestedDailySupport looks at the last daily attempts: once a support
// level is passed consistently (3+ attempts averaging 75+), the next one is
// suggested — the "remove the support gradually" rule.
func (s *Service) suggestedDailySupport(ctx context.Context, userID uuid.UUID) int {
	recent, err := s.repo.RecentSpeechAttempts(ctx, userID, "daily", 12)
	if err != nil {
		return career.SupportScript
	}
	return suggestSupport(recent)
}

func suggestSupport(recent []career.SpeechAttempt) int {
	sum := map[int]int{}
	n := map[int]int{}
	for _, a := range recent {
		sum[a.Support] += a.Score
		n[a.Support]++
	}
	suggested := career.SupportScript
	for level := career.SupportScript; level <= career.SupportFree; level++ {
		if n[level] >= 3 && sum[level]/n[level] >= career.UnlockScore {
			suggested = min(level+1, career.SupportFree)
		}
	}
	return suggested
}

// SaveDailyNotes upserts the Portuguese notes. Notes that changed lose their
// English version, so "prepare" rewrites it from the new text.
func (s *Service) SaveDailyNotes(ctx context.Context, userID uuid.UUID, day string, in DailyNotesInput) (*DailyDayOutput, error) {
	d, err := parseDay(day)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.ListSpeechItems(ctx, userID, "daily", &d)
	if err != nil {
		return nil, err
	}
	byTeam := map[string]*career.SpeechItem{}
	for i := range existing {
		byTeam[existing[i].Team] = &existing[i]
	}
	level := s.suggestedDailySupport(ctx, userID)
	for i, n := range in.Notes {
		team := strings.TrimSpace(n.Team)
		notes := strings.TrimSpace(n.NotesPT)
		prev := byTeam[team]
		if prev == nil && notes == "" {
			continue // nothing to keep for an untouched daily
		}
		it := &career.SpeechItem{ID: uuid.New(), UserID: userID, Team: team, NotesPT: notes, Day: &d, Level: level, Sort: i}
		if err := s.repo.UpsertDailyItem(ctx, it); err != nil {
			return nil, err
		}
		if prev != nil && prev.NotesPT != notes && prev.Script != "" {
			prev.NotesPT, prev.Sort = notes, i
			prev.Script, prev.Points, prev.Phrases, prev.FollowUps = "", nil, nil, nil
			if err := s.repo.UpdateSpeechItem(ctx, prev); err != nil {
				return nil, err
			}
		}
	}
	return s.DailyDay(ctx, userID, day)
}

// DailyHistory lists the days practiced, newest first.
func (s *Service) DailyHistory(ctx context.Context, userID uuid.UUID) ([]career.DailyDay, error) {
	return s.repo.ListDailyDays(ctx, userID, 60)
}

// dailyCoach is the AI's answer for one daily.
type dailyCoach struct {
	Team      string                `json:"team"`
	Yesterday string                `json:"yesterday"`
	Today     string                `json:"today"`
	Blockers  string                `json:"blockers"`
	Points    []string              `json:"points"`
	Phrases   []career.SpeechPhrase `json:"phrases"`
	FollowUps []string              `json:"follow_ups"`
}

// PrepareDaily writes, in one AI call for the whole day, the English version
// of each daily that has notes and no version yet (force: all of them).
func (s *Service) PrepareDaily(ctx context.Context, userID uuid.UUID, day string, force bool) (*DailyDayOutput, error) {
	d, err := parseDay(day)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListSpeechItems(ctx, userID, "daily", &d)
	if err != nil {
		return nil, err
	}
	todo := []*career.SpeechItem{}
	for i := range items {
		if strings.TrimSpace(items[i].NotesPT) != "" && (force || strings.TrimSpace(items[i].Script) == "") {
			todo = append(todo, &items[i])
		}
	}
	if len(todo) == 0 {
		return s.DailyDay(ctx, userID, day)
	}
	llm, err := s.completerFor(ctx, userID)
	if err != nil {
		return nil, err
	}

	var coaches []dailyCoach
	for attempt := 1; attempt <= 2; attempt++ {
		text, callErr := llm.Complete(ctx, buildDailyPrompt(todo), 4000)
		if callErr == nil {
			var parsed struct {
				Dailies []dailyCoach `json:"dailies"`
			}
			callErr = jsonUnmarshalObject(text, &parsed)
			coaches = parsed.Dailies
			if callErr == nil && len(coaches) == 0 {
				callErr = fmt.Errorf("AI returned no dailies, try again")
			}
		}
		if callErr == nil {
			break
		}
		if attempt == 2 || errors.Is(callErr, ai.ErrNotConfigured) {
			return nil, callErr
		}
	}

	for i, it := range todo {
		c := matchCoach(coaches, it.Team, i)
		if c == nil {
			continue
		}
		it.Title = it.Team
		it.Prompt = "What did you do yesterday, what are you doing today, and is anything blocking you?"
		it.Script = strings.TrimSpace(strings.Join([]string{c.Yesterday, c.Today, c.Blockers}, " "))
		it.Points, it.Phrases, it.FollowUps = nonNil(c.Points), c.Phrases, nonNil(c.FollowUps)
		if err := s.repo.UpdateSpeechItem(ctx, it); err != nil {
			return nil, err
		}
	}
	return s.DailyDay(ctx, userID, day)
}

// matchCoach pairs the AI's answer with a daily by name, falling back to order.
func matchCoach(coaches []dailyCoach, team string, index int) *dailyCoach {
	for i := range coaches {
		if strings.EqualFold(strings.TrimSpace(coaches[i].Team), team) {
			return &coaches[i]
		}
	}
	if index < len(coaches) {
		return &coaches[index]
	}
	return nil
}

func buildDailyPrompt(items []*career.SpeechItem) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "\nDAILY \"%s\" — notes in Portuguese:\n%s\n", it.Team, truncate(it.NotesPT, 2000))
	}
	return fmt.Sprintf(`You coach a Brazilian software engineer who attends daily stand-ups at work in Portuguese and wants to say the same updates in English, out loud, as in an American team's daily. Below are their notes of what they said today in each daily.
%s
For EACH daily, write:
- "yesterday", "today", "blockers": the update in natural spoken English, first person, short sentences a B2 speaker can say without reading (2-3 sentences for yesterday and today, 1 for blockers). Start them with the classic openers: "Yesterday I…", "Today I'm going to…", "I'm blocked by…" / "No blockers on my side." Use ONLY facts from the notes — never invent tasks, tickets, people or numbers. If the notes do not mention blockers, say there are none.
- "points": 3-5 very short English phrases with the facts the update must mention (used to check what was said).
- "phrases": 2-5 tricky expressions from the notes, as {"pt": "<Portuguese from the notes>", "en": "<how to say it>"}.
- "follow_ups": 2 short, realistic questions a tech lead or PM would ask after this update.
- "team": the daily's name exactly as given.

Respond with ONLY this JSON, no markdown:
{"dailies":[{"team":"...","yesterday":"...","today":"...","blockers":"...","points":["..."],"phrases":[{"pt":"...","en":"..."}],"follow_ups":["..."]}]}`, b.String())
}
