package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogEventAppendsJSONL(t *testing.T) {
	logsDir := filepath.Join(t.TempDir(), "logs")
	if err := LogEvent(logsDir, Event{
		Direction: "in",
		Sender:    "628111@s.whatsapp.net",
		Text:      "halo",
	}); err != nil {
		t.Fatalf("LogEvent failed: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(logsDir, "messages.jsonl"))
	if err != nil {
		t.Fatalf("failed to read messages.jsonl: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	var decoded Event
	if err := json.Unmarshal([]byte(lines[0]), &decoded); err != nil {
		t.Fatalf("invalid JSON line: %v", err)
	}
	if decoded.Timestamp == "" || decoded.Direction != "in" || decoded.Text != "halo" {
		t.Fatalf("unexpected decoded event: %+v", decoded)
	}
}
