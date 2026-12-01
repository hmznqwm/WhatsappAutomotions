// Package audit appends structured JSONL audit logs for inbound, outbound,
// and blocked WhatsApp messages in logs/messages.jsonl.
package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Event represents a single audit record written to messages.jsonl.
type Event struct {
	Timestamp    string `json:"timestamp"`
	Direction    string `json:"direction"`
	Sender       string `json:"sender"`
	SenderPN     string `json:"senderPn,omitempty"`
	SenderName   string `json:"senderName,omitempty"`
	IsGroup      bool   `json:"isGroup,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Source       string `json:"source,omitempty"`
	SentLocation bool   `json:"sentLocation,omitempty"`
	DelayMS      int64  `json:"delayMs,omitempty"`
	Text         string `json:"text,omitempty"`
	Reply        string `json:"reply,omitempty"`
}

var writeMu sync.Mutex

// LogEvent appends event as a single JSON line inside logsDir/messages.jsonl.
func LogEvent(logsDir string, ev Event) error {
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return err
	}

	writeMu.Lock()
	defer writeMu.Unlock()

	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(logsDir, "messages.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(append(line, '\n'))
	return err
}
