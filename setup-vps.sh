#!/usr/bin/env bash
set -euo pipefail

echo "=== WhatsappAutomotions (Go Edition) Setup — BY Hamizan Qowiem ==="

if ! command -v go >/dev/null 2>&1; then
  echo "[1/4] Installing Golang via apt..."
  sudo apt-get update -y
  sudo apt-get install -y golang-go
else
  echo "[1/4] Go already installed: $(go version)"
fi

echo "[2/4] Building pure-Go binary (zero CGO)..."
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o wa-auto ./cmd/wa-auto

if [ ! -f .env ]; then
  cp .env.example .env
  echo "[3/4] Created .env from .env.example (please configure your API key and rules)."
else
  echo "[3/4] .env already exists."
fi

echo "[4/4] Done! Launch the interactive menu with:"
echo "  ./wa-auto"
echo "Or start 24/7 headless mode with:"
echo "  ./wa-auto bot"
