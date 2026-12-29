package felino

import (
	"regexp"
	"strconv"
	"strings"
)

type ParsedSupplier struct {
	Name string `json:"name"`
}

type ParsedItem struct {
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	Unit        string  `json:"unit"`
	UnitPrice   float64 `json:"unit_price,omitempty"`
	SourceLine  string  `json:"source_line"`
}

type ParsedDeliveryNote struct {
	DocumentType   string         `json:"document_type"`
	DocumentNumber string         `json:"document_number"`
	DocumentDate   string         `json:"document_date"`
	Supplier       ParsedSupplier `json:"supplier"`
	Items          []ParsedItem   `json:"items"`
}

type ParserModule struct{}

func (m *ParserModule) ID() string              { return "FELINO-PARSER" }
func (m *ParserModule) Name() string            { return "felino-parser" }
func (m *ParserModule) Version() string         { return "1.0.0" }
func (m *ParserModule) Required() bool          { return false }
func (m *ParserModule) Initialize(Config) error { return nil }
func (m *ParserModule) Start() error            { return nil }
func (m *ParserModule) Stop() error             { return nil }
func (m *ParserModule) Status() ModuleStatus {
	return ModuleStatus{
		ID:       m.ID(),
		Name:     m.Name(),
		Version:  m.Version(),
		Enabled:  true,
		Required: m.Required(),
		Status:   "ok",
		Detail:   "heuristic delivery-note parser",
	}
}

var (
	docNumRe   = regexp.MustCompile(`(?i)(sj[-\s#:]?[A-Z0-9][A-Z0-9\-/]*|no\.?\s*(?:sj|surat\s*jalan|do|doc|invoice)[-\s#:]*[A-Z0-9][A-Z0-9\-/]*)`)
	dateRe     = regexp.MustCompile(`\b(\d{4}[-/]\d{2}[-/]\d{2}|\d{2}[-/]\d{2}[-/]\d{4})\b`)
	supplierRe = regexp.MustCompile(`(?i)(?:supplier|pengirim|dari|vendor|pt\.?)\s*[:\-]?\s*(.+)`)
	itemLineRe = regexp.MustCompile(`^(?:\d+[\.\)]\s*)?(.+?)\s+(\d+)\s*([A-Za-z]+)?\s*$`)
)

func (m *ParserModule) ParseDeliveryNote(rawText string) ParsedDeliveryNote {
	out := ParsedDeliveryNote{
		DocumentType: "delivery_note",
		Items:        []ParsedItem{},
	}

	lines := strings.Split(rawText, "\n")
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if out.DocumentNumber == "" {
			if m := docNumRe.FindStringSubmatch(line); len(m) > 1 {
				out.DocumentNumber = strings.TrimSpace(m[1])
				continue
			}
		}
		if out.DocumentDate == "" {
			if m := dateRe.FindStringSubmatch(line); len(m) > 1 {
				out.DocumentDate = strings.ReplaceAll(m[1], "/", "-")
			}
		}
		if out.Supplier.Name == "" {
			if m := supplierRe.FindStringSubmatch(line); len(m) > 1 {
				cand := strings.TrimSpace(m[1])
				if cand != "" && len(cand) > 2 {
					out.Supplier.Name = cand
					continue
				}
			}
		}

		lower := strings.ToLower(line)
		if strings.Contains(lower, "tanggal") || strings.Contains(lower, "surat jalan") || strings.Contains(lower, "supplier") || strings.Contains(lower, "total") {
			continue
		}

		if m := itemLineRe.FindStringSubmatch(line); len(m) >= 3 {
			desc := strings.TrimSpace(m[1])
			qty, err := strconv.Atoi(m[2])
			if err == nil && qty > 0 && len(desc) >= 2 {
				unit := strings.ToUpper(strings.TrimSpace(m[3]))
				if unit == "" {
					unit = "PCS"
				}
				out.Items = append(out.Items, ParsedItem{
					Description: desc,
					Quantity:    qty,
					Unit:        unit,
					SourceLine:  line,
				})
			}
		}
	}
	return out
}
