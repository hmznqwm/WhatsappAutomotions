// Package config manages .env template initialization, comment-preserving updates,
// and runtime configuration loading for WhatsappAutomotions.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hmznqwm/WhatsappAutomotions/internal/ai"
	"github.com/hmznqwm/WhatsappAutomotions/internal/guardrails"
)

// LocationConfig holds Sharelok (WhatsApp location pin) configuration.
type LocationConfig struct {
	Enabled   bool
	Latitude  float64
	Longitude float64
	Name      string
	Address   string
}

// RuntimeConfig groups all active bot settings loaded from .env and process env.
type RuntimeConfig struct {
	Guardrails guardrails.Options
	Provider   string
	Gemini     ai.GeminiConfig
	OpenAI     ai.OpenAIConfig
	Location   LocationConfig
}

// EnsureEnvFile ensures .env exists in rootDir by copying .env.example when missing.
func EnsureEnvFile(rootDir string) (string, error) {
	envPath := filepath.Join(rootDir, ".env")
	if _, err := os.Stat(envPath); err == nil {
		return envPath, nil
	}
	examplePath := filepath.Join(rootDir, ".env.example")
	raw, err := os.ReadFile(examplePath)
	if err != nil {
		return "", fmt.Errorf("read .env.example: %w", err)
	}
	if err := os.WriteFile(envPath, raw, 0o600); err != nil {
		return "", fmt.Errorf("write .env: %w", err)
	}
	return envPath, nil
}

// ParseEnvText parses key=value pairs from raw .env content.
func ParseEnvText(raw string) map[string]string {
	result := make(map[string]string)
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	for _, line := range strings.Split(normalized, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.IndexByte(trimmed, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:eq])
		val := strings.TrimSpace(trimmed[eq+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		result[key] = val
	}
	return result
}

// ApplyEnvUpdates updates or appends keys in raw .env text while preserving comments and order.
func ApplyEnvUpdates(raw string, updates map[string]string) string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	remaining := make(map[string]string, len(updates))
	for k, v := range updates {
		remaining[k] = v
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.IndexByte(trimmed, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:eq])
		if nextVal, ok := remaining[key]; ok {
			lines[i] = fmt.Sprintf("%s=%s", key, nextVal)
			delete(remaining, key)
		}
	}

	if len(remaining) > 0 {
		keys := make([]string, 0, len(remaining))
		for k := range remaining {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%s=%s", k, remaining[k]))
		}
	}

	out := strings.TrimRight(strings.Join(lines, "\n"), "\n")
	return out + "\n"
}

// ReadEnvMap ensures .env exists and returns its parsed key-value map.
func ReadEnvMap(rootDir string) (map[string]string, error) {
	envPath, err := EnsureEnvFile(rootDir)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return nil, err
	}
	return ParseEnvText(string(raw)), nil
}

// UpdateEnvValues applies updates to .env in rootDir and writes the result safely.
func UpdateEnvValues(rootDir string, updates map[string]string) error {
	envPath, err := EnsureEnvFile(rootDir)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return err
	}
	updated := ApplyEnvUpdates(string(raw), updates)
	return os.WriteFile(envPath, []byte(updated), 0o600)
}

func getSetting(envMap map[string]string, key, fallback string) string {
	if v, ok := envMap[key]; ok && v != "" {
		return v
	}
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBool(val string, fallback bool) bool {
	if val == "" {
		return fallback
	}
	return strings.EqualFold(strings.TrimSpace(val), "true")
}

func parseInt(val string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return fallback
	}
	return n
}

func parseCSV(val string) []string {
	if strings.TrimSpace(val) == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// LoadRuntimeConfig loads .env from rootDir (falling back to OS env and safe defaults).
func LoadRuntimeConfig(rootDir string) (RuntimeConfig, error) {
	envMap := make(map[string]string)
	envPath := filepath.Join(rootDir, ".env")
	if raw, err := os.ReadFile(envPath); err == nil {
		envMap = ParseEnvText(string(raw))
	} else if !os.IsNotExist(err) {
		return RuntimeConfig{}, err
	}

	lat, latErr := strconv.ParseFloat(strings.TrimSpace(getSetting(envMap, "SHARE_LOC_LAT", "")), 64)
	lng, lngErr := strconv.ParseFloat(strings.TrimSpace(getSetting(envMap, "SHARE_LOC_LNG", "")), 64)
	locEnabled := parseBool(getSetting(envMap, "SHARE_LOC_ENABLED", "false"), false) && latErr == nil && lngErr == nil

	return RuntimeConfig{
		Guardrails: guardrails.Options{
			ReadOnly:            parseBool(getSetting(envMap, "READ_ONLY", "true"), true),
			AllowGroups:         parseBool(getSetting(envMap, "ALLOW_GROUPS", "false"), false),
			AllowUnknownSenders: parseBool(getSetting(envMap, "ALLOW_UNKNOWN_SENDERS", "false"), false),
			AllowedSenders:      parseCSV(getSetting(envMap, "ALLOWED_SENDERS", "")),
			BlockedSenders:      parseCSV(getSetting(envMap, "BLOCKED_SENDERS", "")),
			PerUserCooldown:     time.Duration(parseInt(getSetting(envMap, "PER_USER_COOLDOWN_MS", "15000"), 15000)) * time.Millisecond,
			MaxRepliesPerHour:   parseInt(getSetting(envMap, "MAX_REPLIES_PER_HOUR", "30"), 30),
			MinReplyDelay:       time.Duration(parseInt(getSetting(envMap, "MIN_REPLY_DELAY_MS", "2000"), 2000)) * time.Millisecond,
			MaxReplyDelay:       time.Duration(parseInt(getSetting(envMap, "MAX_REPLY_DELAY_MS", "4500"), 4500)) * time.Millisecond,
		},
		Provider: getSetting(envMap, "AI_PROVIDER", "gemini"),
		Gemini: ai.GeminiConfig{
			APIKey: getSetting(envMap, "GEMINI_API_KEY", ""),
			Model:  getSetting(envMap, "GEMINI_MODEL", "gemini-flash-lite-latest"),
		},
		OpenAI: ai.OpenAIConfig{
			BaseURL: getSetting(envMap, "OPENAI_BASE_URL", "https://api.openai.com/v1"),
			APIKey:  getSetting(envMap, "OPENAI_API_KEY", ""),
			Model:   getSetting(envMap, "OPENAI_MODEL", "gpt-4o-mini"),
		},
		Location: LocationConfig{
			Enabled:   locEnabled,
			Latitude:  lat,
			Longitude: lng,
			Name:      getSetting(envMap, "SHARE_LOC_NAME", "Lokasi Saya"),
			Address:   getSetting(envMap, "SHARE_LOC_ADDRESS", ""),
		},
	}, nil
}
