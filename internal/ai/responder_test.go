package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupKnowledgeDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "instructions.md"), []byte("Jadilah asisten ramah."), 0o600); err != nil {
		t.Fatal(err)
	}
	faq := `[
  {"keywords": ["jam kerja", "buka"], "question": "Jam kerja", "answer": "Buka 09.00-17.00 WIB."}
]`
	if err := os.WriteFile(filepath.Join(dir, "faq.json"), []byte(faq), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestIsLocationRequest(t *testing.T) {
	if !IsLocationRequest("bisa sharelok mas?") {
		t.Fatalf("expected sharelok to be detected")
	}
	if !IsLocationRequest("tolong kirim lokasi sekarang") {
		t.Fatalf("expected kirim lokasi to be detected")
	}
	if IsLocationRequest("halo apa kabar") {
		t.Fatalf("did not expect greeting to be detected as location request")
	}
}

func TestGenerateReplyFAQOnlyAndLocation(t *testing.T) {
	kDir := setupKnowledgeDir(t)
	res, err := GenerateReply(context.Background(), Request{
		Text:            "Kapan jam kerja?",
		SenderName:      "Budi",
		Provider:        "faq_only",
		KnowledgeDir:    kDir,
		LocationEnabled: false,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res == nil || res.Source != "faq_local" || !strings.Contains(res.Reply, "09.00") {
		t.Fatalf("unexpected faq result: %+v", res)
	}

	locRes, err := GenerateReply(context.Background(), Request{
		Text:            "sharelok dong",
		SenderName:      "Budi",
		Provider:        "faq_only",
		KnowledgeDir:    kDir,
		LocationEnabled: true,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if locRes == nil || !locRes.SendLocation || locRes.Source != "location_auto" {
		t.Fatalf("expected location_auto result, got %+v", locRes)
	}
}

func TestGenerateReplyGeminiFallbackAndLocationTag(t *testing.T) {
	kDir := setupKnowledgeDir(t)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if strings.Contains(r.URL.Path, "primary-busy") {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"message":"busy"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []any{
				map[string]any{
					"content": map[string]any{
						"parts": []any{
							map[string]any{"text": "Ini lokasinya ya. [SEND_LOCATION]"},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	res, err := GenerateReply(context.Background(), Request{
		Text:         "dimana tempatnya?",
		SenderName:   "Ani",
		Provider:     "gemini",
		KnowledgeDir: kDir,
		Gemini: GeminiConfig{
			APIKey:  "dummy-key",
			Model:   "primary-busy",
			BaseURL: srv.URL,
		},
		LocationEnabled: true,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if calls < 2 {
		t.Fatalf("expected fallback model call, got %d", calls)
	}
	if res == nil || res.Reply != "Ini lokasinya ya." || !res.SendLocation {
		t.Fatalf("unexpected gemini reply: %+v", res)
	}
}

func TestGenerateReplyOpenAICompatible(t *testing.T) {
	kDir := setupKnowledgeDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{
				map[string]any{
					"message": map[string]any{"content": "Halo dari OpenAI mock!"},
				},
			},
		})
	}))
	defer srv.Close()

	res, err := GenerateReply(context.Background(), Request{
		Text:         "halo",
		SenderName:   "Siti",
		Provider:     "openai_compatible",
		KnowledgeDir: kDir,
		OpenAI: OpenAIConfig{
			BaseURL: srv.URL,
			APIKey:  "sk-test",
			Model:   "gpt-4o-mini",
		},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res == nil || res.Source != "openai_compatible" || res.Reply != "Halo dari OpenAI mock!" {
		t.Fatalf("unexpected openai result: %+v", res)
	}
}
