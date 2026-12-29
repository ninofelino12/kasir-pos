package felino

import (
	"strings"
)

type ProductCandidate struct {
	ID      int
	Name    string
	SKU     string
	Barcode string
	Aliases []string
}

type MatchSuggestion struct {
	ProductID   *int    `json:"product_id"`
	ProductName string  `json:"product_name,omitempty"`
	Confidence  float64 `json:"confidence"`
	Explanation string  `json:"explanation"`
}

type AIModule struct {
	apiKey string
	model  string
}

func (m *AIModule) ID() string      { return "FELINO-AI" }
func (m *AIModule) Name() string    { return "felino-ai" }
func (m *AIModule) Version() string { return "1.0.0" }
func (m *AIModule) Required() bool  { return false }
func (m *AIModule) Start() error    { return nil }
func (m *AIModule) Stop() error     { return nil }

func (m *AIModule) Initialize(cfg Config) error {
	m.apiKey = strings.TrimSpace(cfg["OPENROUTER_API_KEY"])
	m.model = strings.TrimSpace(cfg["OPENROUTER_MODEL"])
	if m.model == "" {
		m.model = "google/gemini-2.0-flash-001"
	}
	return nil
}

func (m *AIModule) Status() ModuleStatus {
	detail := "local token-similarity matcher"
	if m.apiKey != "" {
		detail = "openrouter + local matcher (" + m.model + ")"
	}
	return ModuleStatus{
		ID:       m.ID(),
		Name:     m.Name(),
		Version:  m.Version(),
		Enabled:  true,
		Required: m.Required(),
		Status:   "ok",
		Detail:   detail,
	}
}

func (m *AIModule) SuggestProductMatch(description string, candidates []ProductCandidate) MatchSuggestion {
	desc := strings.ToLower(strings.TrimSpace(description))
	if desc == "" || len(candidates) == 0 {
		return MatchSuggestion{Confidence: 0, Explanation: "no description or candidates"}
	}

	var best *ProductCandidate
	bestScore := 0.0
	bestReason := ""

	descTokens := tokenize(desc)

	for i := range candidates {
		c := &candidates[i]
		if c.SKU != "" && strings.Contains(desc, strings.ToLower(c.SKU)) {
			return MatchSuggestion{
				ProductID:   &c.ID,
				ProductName: c.Name,
				Confidence:  0.98,
				Explanation: "matched SKU " + c.SKU,
			}
		}
		if c.Barcode != "" && strings.Contains(desc, strings.ToLower(c.Barcode)) {
			return MatchSuggestion{
				ProductID:   &c.ID,
				ProductName: c.Name,
				Confidence:  0.99,
				Explanation: "matched barcode " + c.Barcode,
			}
		}
		for _, alias := range c.Aliases {
			if strings.EqualFold(strings.TrimSpace(alias), desc) {
				return MatchSuggestion{
					ProductID:   &c.ID,
					ProductName: c.Name,
					Confidence:  0.95,
					Explanation: "matched supplier alias",
				}
			}
		}

		score := jaccard(descTokens, tokenize(strings.ToLower(c.Name)))
		if score > bestScore {
			bestScore = score
			best = c
			bestReason = "token similarity with product name"
		}
	}

	if best != nil && bestScore >= 0.25 {
		return MatchSuggestion{
			ProductID:   &best.ID,
			ProductName: best.Name,
			Confidence:  bestScore,
			Explanation: bestReason,
		}
	}

	return MatchSuggestion{
		Confidence:  0,
		Explanation: "no confident match found; please map manually",
	}
}

func tokenize(s string) map[string]struct{} {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	set := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		if len(f) > 1 {
			set[f] = struct{}{}
		}
	}
	return set
}

func jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}
