package kb

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed data/*.json
var embeddedKB embed.FS

// ErrorSignature describes a known Linux error pattern and grounded remediation steps.
type ErrorSignature struct {
	ID              string   `json:"id"`
	Category        string   `json:"category"`
	Distros         []string `json:"distros"`
	Patterns        []string `json:"patterns"`
	TitleEN         string   `json:"title_en"`
	TitleFA         string   `json:"title_fa"`
	CauseEN         string   `json:"cause_en"`
	CauseFA         string   `json:"cause_fa"`
	StepsEN         []string `json:"steps_en"`
	StepsFA         []string `json:"steps_fa"`
	SuggestedAction string   `json:"suggested_action,omitempty"`
}

// ActionDoc describes a supported typed RS action for UI, CLI, and LLM grounding.
type ActionDoc struct {
	ID            string `json:"id"`
	Category      string `json:"category"`
	Risk          string `json:"risk"`
	TitleEN       string `json:"title_en"`
	TitleFA       string `json:"title_fa"`
	DescriptionEN string `json:"description_en"`
	DescriptionFA string `json:"description_fa"`
	RollbackEN    string `json:"rollback_en"`
	RollbackFA    string `json:"rollback_fa"`
}

// GuideDoc stores a factually verified bilingual Linux reference guide for RAG grounding.
type GuideDoc struct {
	ID       string   `json:"id"`
	Keywords []string `json:"keywords"`
	TitleEN  string   `json:"title_en"`
	TitleFA  string   `json:"title_fa"`
	BodyEN   string   `json:"body_en"`
	BodyFA   string   `json:"body_fa"`
}

// Store holds the embedded offline structured knowledge base.
type Store struct {
	Errors  []ErrorSignature `json:"errors"`
	Actions []ActionDoc      `json:"actions"`
	Guides  []GuideDoc       `json:"guides"`
}

// Load reads and parses the embedded bilingual knowledge base.
func Load() (*Store, error) {
	errRaw, err := embeddedKB.ReadFile("data/errors.json")
	if err != nil {
		return nil, fmt.Errorf("read kb errors: %w", err)
	}
	actRaw, err := embeddedKB.ReadFile("data/actions.json")
	if err != nil {
		return nil, fmt.Errorf("read kb actions: %w", err)
	}
	guideRaw, err := embeddedKB.ReadFile("data/guides.json")
	if err != nil {
		return nil, fmt.Errorf("read kb guides: %w", err)
	}
	var s Store
	if err := json.Unmarshal(errRaw, &s.Errors); err != nil {
		return nil, fmt.Errorf("parse kb errors: %w", err)
	}
	if err := json.Unmarshal(actRaw, &s.Actions); err != nil {
		return nil, fmt.Errorf("parse kb actions: %w", err)
	}
	if err := json.Unmarshal(guideRaw, &s.Guides); err != nil {
		return nil, fmt.Errorf("parse kb guides: %w", err)
	}
	return &s, nil
}

// GetAction returns metadata for a typed action ID.
func (s *Store) GetAction(id string) (ActionDoc, bool) {
	for _, a := range s.Actions {
		if a.ID == id {
			return a, true
		}
	}
	return ActionDoc{}, false
}

// MatchGuide finds the best curated bilingual guide matching a user question (prevents 0.8B hallucinations).
func (s *Store) MatchGuide(text string) (GuideDoc, bool) {
	lower := strings.ToLower(strings.ReplaceAll(text, "\u200c", " "))
	bestScore := 0
	var best GuideDoc
	for _, g := range s.Guides {
		score := 0
		for _, kw := range g.Keywords {
			if strings.Contains(lower, strings.ToLower(kw)) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			best = g
		}
	}
	if bestScore > 0 {
		return best, true
	}
	return GuideDoc{}, false
}

// MatchError finds matching Linux error signatures, prioritizing the detected distro.
func (s *Store) MatchError(text, distroID string) []ErrorSignature {
	lower := strings.ToLower(text)
	var distroMatches, genericMatches []ErrorSignature
	for _, sig := range s.Errors {
		matched := false
		for _, p := range sig.Patterns {
			if strings.Contains(lower, strings.ToLower(p)) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		isDistroSpecific := false
		for _, d := range sig.Distros {
			if d == distroID {
				isDistroSpecific = true
				break
			}
		}
		if isDistroSpecific {
			distroMatches = append(distroMatches, sig)
		} else {
			genericMatches = append(genericMatches, sig)
		}
	}
	return append(distroMatches, genericMatches...)
}

// Search searches actions, error signatures, and guides (EN & FA).
func (s *Store) Search(query string) map[string]any {
	q := strings.ToLower(strings.TrimSpace(query))
	var acts []ActionDoc
	var errs []ErrorSignature
	var guides []GuideDoc
	for _, a := range s.Actions {
		blob := strings.ToLower(a.ID + " " + a.Category + " " + a.TitleEN + " " + a.TitleFA + " " + a.DescriptionEN + " " + a.DescriptionFA)
		if q == "" || strings.Contains(blob, q) {
			acts = append(acts, a)
		}
	}
	for _, e := range s.Errors {
		blob := strings.ToLower(e.ID + " " + e.Category + " " + e.TitleEN + " " + e.TitleFA + " " + e.CauseEN + " " + e.CauseFA + " " + strings.Join(e.Patterns, " "))
		if q == "" || strings.Contains(blob, q) {
			errs = append(errs, e)
		}
	}
	for _, g := range s.Guides {
		blob := strings.ToLower(g.ID + " " + g.TitleEN + " " + g.TitleFA + " " + strings.Join(g.Keywords, " "))
		if q == "" || strings.Contains(blob, q) {
			guides = append(guides, g)
		}
	}
	return map[string]any{
		"actions": acts,
		"errors":  errs,
		"guides":  guides,
	}
}
