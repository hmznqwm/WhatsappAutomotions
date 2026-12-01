package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInteractiveExitsCleanlyOnChoice4(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte("READ_ONLY=true\nAI_PROVIDER=gemini\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := RunInteractive(context.Background(), dir, strings.NewReader("4\n"))
	if err != nil {
		t.Fatalf("expected clean exit on choice 4, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".env")); err != nil {
		t.Fatalf("expected .env to be initialized: %v", err)
	}
}
