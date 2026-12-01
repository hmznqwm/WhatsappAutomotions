package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAndApplyEnvUpdates(t *testing.T) {
	sample := "# Comment\nREAD_ONLY=true\nGEMINI_API_KEY=\n"
	updated := ApplyEnvUpdates(sample, map[string]string{
		"READ_ONLY":      "false",
		"GEMINI_API_KEY": "test-key",
		"NEW_KEY":        "123",
	})

	parsed := ParseEnvText(updated)
	if parsed["READ_ONLY"] != "false" {
		t.Fatalf("READ_ONLY = %q, want false", parsed["READ_ONLY"])
	}
	if parsed["GEMINI_API_KEY"] != "test-key" {
		t.Fatalf("GEMINI_API_KEY = %q, want test-key", parsed["GEMINI_API_KEY"])
	}
	if parsed["NEW_KEY"] != "123" {
		t.Fatalf("NEW_KEY = %q, want 123", parsed["NEW_KEY"])
	}
}

func TestEnsureEnvFileAndLoadRuntimeConfig(t *testing.T) {
	dir := t.TempDir()
	example := "READ_ONLY=false\nALLOWED_SENDERS=628111, 628222\nAI_PROVIDER=gemini\nSHARE_LOC_ENABLED=true\nSHARE_LOC_LAT=-6.2\nSHARE_LOC_LNG=106.8\n"
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte(example), 0o600); err != nil {
		t.Fatal(err)
	}

	envPath, err := EnsureEnvFile(dir)
	if err != nil {
		t.Fatalf("EnsureEnvFile failed: %v", err)
	}
	if _, err := os.Stat(envPath); err != nil {
		t.Fatalf("expected .env to exist: %v", err)
	}

	cfg, err := LoadRuntimeConfig(dir)
	if err != nil {
		t.Fatalf("LoadRuntimeConfig failed: %v", err)
	}
	if cfg.Guardrails.ReadOnly {
		t.Fatalf("expected ReadOnly=false")
	}
	if len(cfg.Guardrails.AllowedSenders) != 2 {
		t.Fatalf("expected 2 allowed senders, got %v", cfg.Guardrails.AllowedSenders)
	}
	if !cfg.Location.Enabled || cfg.Location.Latitude != -6.2 || cfg.Location.Longitude != 106.8 {
		t.Fatalf("unexpected location config: %+v", cfg.Location)
	}
}
