// Package ai generates WhatsApp replies from taught knowledge (instructions.md & faq.json)
// using Google Gemini (with automatic model fallback), OpenAI-compatible APIs
// (OpenAI, Groq, OpenRouter, Ollama), or local keyword FAQ matching.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const defaultInstructions = "Jawab pesan WhatsApp dengan sopan, singkat, dan jelas dalam bahasa Indonesia."

// FAQItem represents one taught keyword-answer entry from knowledge/faq.json.
type FAQItem struct {
	Keywords []string `json:"keywords"`
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
}

// GeminiConfig configures Google Gemini API requests.
type GeminiConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

// OpenAIConfig configures OpenAI-compatible API requests (OpenAI, Groq, Ollama, etc.).
type OpenAIConfig struct {
	BaseURL string
	APIKey  string
	Model   string
}

// Request specifies the incoming message context and AI provider settings.
type Request struct {
	Text            string
	SenderName      string
	Provider        string
	Gemini          GeminiConfig
	OpenAI          OpenAIConfig
	KnowledgeDir    string
	LocationEnabled bool
	HTTPClient      *http.Client
}

// Response represents the generated reply text and optional location trigger.
type Response struct {
	Reply        string
	Source       string
	SendLocation bool
}

var (
	locationKeywords = []string{
		"sharelok",
		"shareloc",
		"share loc",
		"kirim lokasi",
		"pin lokasi",
		"share lokasi",
	}
	sendLocationTagRe = regexp.MustCompile(`(?i)\[SEND_LOCATION\]`)
)

// LoadKnowledge reads instructions.md and faq.json from knowledgeDir.
func LoadKnowledge(knowledgeDir string) (string, []FAQItem) {
	instructions := defaultInstructions
	if raw, err := os.ReadFile(filepath.Join(knowledgeDir, "instructions.md")); err == nil {
		if trimmed := strings.TrimSpace(string(raw)); trimmed != "" {
			instructions = trimmed
		}
	}

	var faq []FAQItem
	if rawFAQ, err := os.ReadFile(filepath.Join(knowledgeDir, "faq.json")); err == nil {
		_ = json.Unmarshal(rawFAQ, &faq)
	}
	return instructions, faq
}

// MatchFAQ finds the first taught FAQ entry matching any keyword in text.
func MatchFAQ(text string, faqList []FAQItem) string {
	normalized := strings.ToLower(strings.TrimSpace(text))
	if normalized == "" || len(faqList) == 0 {
		return ""
	}
	for _, item := range faqList {
		for _, kw := range item.Keywords {
			k := strings.ToLower(strings.TrimSpace(kw))
			if k != "" && strings.Contains(normalized, k) && strings.TrimSpace(item.Answer) != "" {
				return strings.TrimSpace(item.Answer)
			}
		}
	}
	return ""
}

// IsLocationRequest checks whether the incoming message asks for a location pin.
func IsLocationRequest(text string) bool {
	normalized := strings.ToLower(text)
	if normalized == "" {
		return false
	}
	for _, kw := range locationKeywords {
		if strings.Contains(normalized, kw) {
			return true
		}
	}
	return false
}

func buildSystemPrompt(instructions string, faq []FAQItem, locationEnabled bool) string {
	var faqSection string
	if len(faq) == 0 {
		faqSection = "(Belum ada FAQ)"
	} else {
		var b strings.Builder
		for i, item := range faq {
			q := strings.TrimSpace(item.Question)
			if q == "" {
				q = "-"
			}
			fmt.Fprintf(&b, "%d. Topik: %s\n   Jawaban acuan: %s", i+1, q, strings.TrimSpace(item.Answer))
			if i < len(faq)-1 {
				b.WriteByte('\n')
			}
		}
		faqSection = b.String()
	}

	locationNote := ""
	if locationEnabled {
		locationNote = "\n\n## Fitur Sharelok\nJika pengirim meminta lokasi / sharelok, jawab dengan sopan dan tambahkan tag [SEND_LOCATION] di akhir balasan agar sistem otomatis mengirimkan pin lokasi WhatsApp."
	}

	return fmt.Sprintf("%s\n\n## Basis Pengetahuan (FAQ yang Diajarkan)\n%s%s", strings.TrimSpace(instructions), faqSection, locationNote)
}

func callGemini(ctx context.Context, client *http.Client, cfg GeminiConfig, systemPrompt, senderName, userMessage string) (string, error) {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://generativelanguage.googleapis.com"
	}
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", base, url.PathEscape(cfg.Model))

	if strings.TrimSpace(senderName) == "" {
		senderName = "Kontak"
	}

	payload := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": fmt.Sprintf("Pengirim: %s\nPesan: %s", senderName, userMessage)},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature":     0.4,
			"maxOutputTokens": 300,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", cfg.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := string(respBytes)
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return "", fmt.Errorf("Gemini API error (%d): %s", resp.StatusCode, snippet)
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", nil
	}
	return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text), nil
}

func callOpenAICompatible(ctx context.Context, client *http.Client, cfg OpenAIConfig, systemPrompt, senderName, userMessage string) (string, error) {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	endpoint := base + "/chat/completions"

	if strings.TrimSpace(senderName) == "" {
		senderName = "Kontak"
	}

	payload := map[string]any{
		"model":       cfg.Model,
		"temperature": 0.4,
		"max_tokens":  300,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": fmt.Sprintf("Pengirim: %s\nPesan: %s", senderName, userMessage)},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := string(respBytes)
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return "", fmt.Errorf("OpenAI-compatible API error (%d): %s", resp.StatusCode, snippet)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", nil
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func uniqueModels(models ...string) []string {
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, m := range models {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if _, ok := seen[m]; !ok {
			seen[m] = struct{}{}
			out = append(out, m)
		}
	}
	return out
}

// GenerateReply builds an automated reply from the configured AI provider or local FAQ.
func GenerateReply(ctx context.Context, req Request) (*Response, error) {
	client := req.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	instructions, faq := LoadKnowledge(req.KnowledgeDir)
	systemPrompt := buildSystemPrompt(instructions, faq, req.LocationEnabled)
	keywordWantsLoc := IsLocationRequest(req.Text)

	formatOutput := func(rawReply, source string) *Response {
		hasTag := sendLocationTagRe.MatchString(rawReply)
		cleanReply := strings.TrimSpace(sendLocationTagRe.ReplaceAllString(rawReply, ""))
		return &Response{
			Reply:        cleanReply,
			Source:       source,
			SendLocation: req.LocationEnabled && (hasTag || keywordWantsLoc),
		}
	}

	provider := req.Provider
	if provider == "" {
		provider = "gemini"
	}

	if provider == "gemini" && req.Gemini.APIKey != "" {
		primary := req.Gemini.Model
		if primary == "" {
			primary = "gemini-flash-lite-latest"
		}
		candidates := uniqueModels(primary, "gemini-3.1-flash-lite", "gemini-flash-latest")
		for _, modelName := range candidates {
			cfg := req.Gemini
			cfg.Model = modelName
			reply, err := callGemini(ctx, client, cfg, systemPrompt, req.SenderName, req.Text)
			if err == nil && reply != "" {
				return formatOutput(reply, "gemini:"+modelName), nil
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "[AI] Gemini (%s) gagal: %v\n", modelName, err)
			}
		}
	}

	if provider == "openai_compatible" && req.OpenAI.APIKey != "" {
		cfg := req.OpenAI
		if cfg.Model == "" {
			cfg.Model = "gpt-4o-mini"
		}
		reply, err := callOpenAICompatible(ctx, client, cfg, systemPrompt, req.SenderName, req.Text)
		if err == nil && reply != "" {
			return formatOutput(reply, "openai_compatible"), nil
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "[AI] OpenAI-compatible gagal, fallback ke FAQ lokal: %v\n", err)
		}
	}

	if faqReply := MatchFAQ(req.Text, faq); faqReply != "" {
		return formatOutput(faqReply, "faq_local"), nil
	}

	if req.LocationEnabled && keywordWantsLoc {
		return &Response{
			Reply:        "Baik, berikut saya kirimkan pin lokasinya ya.",
			Source:       "location_auto",
			SendLocation: true,
		}, nil
	}

	return nil, nil
}
