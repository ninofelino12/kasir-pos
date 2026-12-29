package felino

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type OCRBlock struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
}

type OCROutput struct {
	Status     string     `json:"status"`
	Engine     string     `json:"engine"`
	Text       string     `json:"text"`
	Blocks     []OCRBlock `json:"blocks"`
	Confidence float64    `json:"confidence"`
	Error      string     `json:"error,omitempty"`
}

type OCRModule struct {
	apiKey string
	model  string
}

func (m *OCRModule) ID() string      { return "FELINO-OCR" }
func (m *OCRModule) Name() string    { return "felino-ocr" }
func (m *OCRModule) Version() string { return "1.0.0" }
func (m *OCRModule) Required() bool  { return false }
func (m *OCRModule) Start() error    { return nil }
func (m *OCRModule) Stop() error     { return nil }

func (m *OCRModule) Initialize(cfg Config) error {
	m.apiKey = strings.TrimSpace(cfg["OPENROUTER_API_KEY"])
	m.model = strings.TrimSpace(cfg["OPENROUTER_MODEL"])
	if m.model == "" {
		m.model = "google/gemini-2.0-flash-001"
	}
	return nil
}

func (m *OCRModule) Status() ModuleStatus {
	detail := "fallback/manual mode (OPENROUTER_API_KEY not set)"
	if m.apiKey != "" {
		detail = "openrouter vision OCR configured"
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

func (m *OCRModule) Extract(filePath string, mimeType string, overrideText string) OCROutput {
	if strings.TrimSpace(overrideText) != "" {
		lines := strings.Split(strings.TrimSpace(overrideText), "\n")
		blocks := make([]OCRBlock, 0, len(lines))
		for _, l := range lines {
			if t := strings.TrimSpace(l); t != "" {
				blocks = append(blocks, OCRBlock{Text: t, Confidence: 0.99})
			}
		}
		return OCROutput{
			Status:     "completed",
			Engine:     "manual-text",
			Text:       strings.TrimSpace(overrideText),
			Blocks:     blocks,
			Confidence: 0.99,
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return OCROutput{
			Status: "failed",
			Engine: "felino-ocr",
			Error:  fmt.Sprintf("cannot read document file: %v", err),
		}
	}

	if strings.HasPrefix(mimeType, "text/") {
		txt := strings.TrimSpace(string(data))
		return OCROutput{
			Status:     "completed",
			Engine:     "plain-text",
			Text:       txt,
			Blocks:     []OCRBlock{{Text: txt, Confidence: 1.0}},
			Confidence: 1.0,
		}
	}

	if m.apiKey == "" {
		return OCROutput{
			Status:     "failed",
			Engine:     "felino-ocr",
			Confidence: 0,
			Error:      "OCR provider not configured; please enter or paste delivery-note text manually",
		}
	}

	// Call OpenRouter Vision API for image OCR
	b64 := base64.StdEncoding.EncodeToString(data)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
	reqBody := map[string]interface{}{
		"model": m.model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{"type": "text", "text": "Extract all text from this delivery note image verbatim, preserving lines. Output only the extracted text."},
					{"type": "image_url", "image_url": map[string]string{"url": dataURL}},
				},
			},
		},
	}
	rawJSON, _ := json.Marshal(reqBody)
	req, err := http.NewRequest(http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(rawJSON))
	if err != nil {
		return OCROutput{Status: "failed", Engine: "openrouter-vision", Error: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return OCROutput{Status: "failed", Engine: "openrouter-vision", Error: err.Error()}
	}
	defer resp.Body.Close()

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || len(parsed.Choices) == 0 {
		return OCROutput{Status: "failed", Engine: "openrouter-vision", Error: "invalid OCR response"}
	}

	txt := strings.TrimSpace(parsed.Choices[0].Message.Content)
	lines := strings.Split(txt, "\n")
	blocks := make([]OCRBlock, 0, len(lines))
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			blocks = append(blocks, OCRBlock{Text: t, Confidence: 0.85})
		}
	}
	return OCROutput{
		Status:     "completed",
		Engine:     "openrouter-vision",
		Text:       txt,
		Blocks:     blocks,
		Confidence: 0.85,
	}
}
