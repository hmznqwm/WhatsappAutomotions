<p align="center">
  <img src="./assets/logo.svg" alt="WhatsappAutomotions Go Logo — BY Hamizan Qowiem" width="540" />
</p>

<p align="center">
  <a href="https://github.com/hmznqwm/WhatsappAutomotions/actions/workflows/ci.yml">
    <img src="https://github.com/hmznqwm/WhatsappAutomotions/actions/workflows/ci.yml/badge.svg" alt="CI Status" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/CGO-Disabled%20(Pure%20Go)-0EA5E9?style=flat-square" alt="Pure Go" />
  <img src="https://img.shields.io/badge/License-MIT-10B981?style=flat-square" alt="MIT License" />
  <img src="https://img.shields.io/badge/Author-Hamizan%20Qowiem-34D399?style=flat-square" alt="BY Hamizan Qowiem" />
</p>

**WhatsappAutomotions** is an **open-source, self-hosted** WhatsApp AI assistant and auto-responder built with **Go (Golang)** and [`whatsmeow`](https://github.com/tulir/whatsmeow). It compiles into a **single pure-Go binary with zero CGO** (using `modernc.org/sqlite`), keeping memory usage ultra-low (~20–40 MB RAM) and making it effortless to run 24/7 on **Windows, Linux, macOS, Docker, or Android via Termux**.

---

## Key Features & Safety Guardrails

- **Single Binary & Zero CGO**: No `node_modules` and no C compiler (`gcc`) required. Compile once and run anywhere.
- **100% Local & Self-Hosted Privacy**: Your WhatsApp session (`auth_info/session.db`), API keys (`.env`), knowledge base (`knowledge/`), and audit logs (`logs/messages.jsonl`) stay strictly on your own device—no third-party relay servers.
- **Two Device-Linking Methods**: Supports both terminal **QR Code scanning** and **8-digit Pairing Code** via phone number (ideal for single-device Termux setups).
- **Interactive CLI Menu (`wa-auto`) & Headless Server Mode (`wa-auto bot`)**:
  1. **Scan QR / Pairing Code & Start WhatsApp Bot**
  2. **Connect AI Provider** (Google Gemini with automatic model fallback, OpenAI/ChatGPT, Groq, local Ollama, or local FAQ only)
  3. **Configure Replies, Safety & Share Location**
  4. **Exit**
- **Built-in Safety Guardrails**:
  - `READ_ONLY=true` enabled by default for safe testing.
  - Sender **Whitelist** (`ALLOWED_SENDERS`) and **Blacklist** (`BLOCKED_SENDERS`).
  - Group chats blocked by default (`ALLOW_GROUPS=false`).
  - Per-user cooldown, hourly rate limiter, natural typing indicator (`composing`), and automatic circuit breaker.
- **Teachable Knowledge Base**: Customize AI tone and rules in [`knowledge/instructions.md`](./knowledge/instructions.md) and local FAQ entries in [`knowledge/faq.json`](./knowledge/faq.json).
- **Automatic Location Pin (Shareloc)**: Sends a native WhatsApp location pin when requested (when enabled in `.env`).

---

## Deployment Options (Local vs. Always-On 24/7)

| Platform / Environment | Best For | Estimated RAM | Always-On (24/7) Method |
| :--- | :--- | :--- | :--- |
| **Windows / macOS (Localhost)** | Testing, setup, running while your PC is on | ~20–35 MB | Run `wa-auto bot` in terminal |
| **Android + Termux** | Low-power 24/7 hosting on a spare phone | ~25–40 MB | `termux-wake-lock` + `tmux` / `nohup` |
| **Linux VPS (Ubuntu / Debian)** | Most reliable 24/7 production hosting | ~20–30 MB | `systemd` service (`wa-auto.service`) |
| **Docker / Container** | Isolated servers, NAS, or Homelabs | ~25–40 MB | `docker run -d --restart unless-stopped` |

---

## Quick Start (PC / Laptop)

> Prerequisite: **Go 1.25+** (Go 1.27 recommended) or **Docker**.

### 1. Windows (PowerShell)
```powershell
git clone https://github.com/hmznqwm/WhatsappAutomotions.git; cd WhatsappAutomotions; go run ./cmd/wa-auto
```

### 2. Linux / macOS
```bash
git clone https://github.com/hmznqwm/WhatsappAutomotions.git && cd WhatsappAutomotions && go run ./cmd/wa-auto
```

### 3. Build Standalone Binary (Optional)
```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o wa-auto ./cmd/wa-auto
./wa-auto       # Launch interactive CLI menu
./wa-auto bot   # Run directly in headless 24/7 server mode
```

---

## Complete Guide: Running 24/7 on Android (Termux) & Local Storage

You can run **WhatsappAutomotions** directly on an Android phone as a dedicated, low-power local server using **Termux**.

### Step 1: Install Official Termux
1. Download and install **Termux** from **F-Droid** or **GitHub Releases** (`termux/termux-app`). *(Avoid the Google Play Store version, which is outdated.)*
2. Open **Android Settings → Apps → Termux → Battery** and select **Unrestricted** (or **Don't optimize**) so Android does not kill the background process when the screen turns off.

### Step 2: Enable Local Storage Access & Wake-Lock
Open **Termux** and run:
```bash
termux-wake-lock
termux-setup-storage
```
- `termux-wake-lock` prevents the Android CPU from sleeping.
- `termux-setup-storage` grants access to local shared storage (`~/storage/downloads`, etc.) so you can easily back up or copy `.env` and `knowledge/` files. Tap **Allow** when prompted.

### Step 3: Update Packages & Install Go
```bash
pkg update && pkg upgrade -y
pkg install golang git tmux -y
```
*(Press `y` then `Enter` if prompted to confirm package upgrades.)*

### Step 4: Clone, Build & Initial Setup
> **Important Android Storage Note:** Always clone and build inside Termux's home directory (`~/WhatsappAutomotions`), **not** inside `/sdcard/Download`, because Android mounts `/sdcard/` with `noexec` and blocks running compiled binaries there.

```bash
cd ~
git clone https://github.com/hmznqwm/WhatsappAutomotions.git
cd WhatsappAutomotions
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o wa-auto ./cmd/wa-auto
./wa-auto
```
Inside the interactive menu:
1. Select **Menu 2** to configure your AI provider API key (Gemini, OpenAI, Groq, local Ollama, or local FAQ only).
2. Select **Menu 3** to configure reply mode (`Read-Only`, `Whitelist`, or `All Private Chats`), FAQ, and Location Pin settings.
3. Select **Menu 1** to link WhatsApp:
   - **Option A (QR Code)**: Scan the QR code using another phone.
   - **Option B (8-Digit Pairing Code — Easiest on a Single Phone)**: Choose method **2**, enter your `628xxx` / country-code number, and enter the 8-digit code in **WhatsApp → Linked Devices → Link with phone number**.

Once you see **`[OK]` Connected**, press `Ctrl+C` (tap `CTRL` + `c` on the Termux toolbar) to proceed to 24/7 background execution.

### Step 5: Keep Running 24/7 in Background
Choose either option:

**Option A — Using `tmux` (Recommended, easy to re-attach and monitor):**
```bash
tmux new -s wa-bot
cd ~/WhatsappAutomotions && ./wa-auto bot
```
- Detach without stopping the bot: press `CTRL` + `b`, release, then press `d`.
- Re-attach anytime to view live logs: `tmux attach -t wa-bot`.

**Option B — Using `nohup`:**
```bash
cd ~/WhatsappAutomotions
nohup ./wa-auto bot > bot.log 2>&1 &
```
- Monitor logs: `tail -f ~/WhatsappAutomotions/bot.log`
- Stop the bot: `pkill wa-auto`

---

## Always-On 24/7 Deployment (VPS & Docker)

For step-by-step **Linux VPS (`systemd`)** and **Docker** instructions, see [**DEPLOY.md**](./DEPLOY.md).

---

## Repository Structure

```text
WhatsappAutomotions/
├── .github/
│   ├── ISSUE_TEMPLATE/          # Bug report & feature request templates
│   └── workflows/ci.yml         # Automated CI (vet, race test, multi-OS build)
├── assets/
│   └── logo.svg                 # Official project logo
├── cmd/
│   └── wa-auto/main.go          # CLI & headless bot entrypoint
├── internal/
│   ├── ai/                      # Gemini (auto-fallback), OpenAI/Groq/Ollama & FAQ
│   ├── audit/                   # Thread-safe JSONL audit logger
│   ├── cli/                     # Interactive terminal menu
│   ├── config/                  # .env manager & runtime config loader
│   ├── guardrails/              # Whitelist, blacklist, rate limiter & circuit breaker
│   └── whatsapp/                # whatsmeow engine + pure-Go SQLite + location pin
├── knowledge/
│   ├── instructions.md          # AI persona & reply guidelines
│   └── faq.json                 # Local FAQ knowledge base
├── .env.example                 # Safe configuration template (no secrets)
├── CONTRIBUTING.md              # Contribution guidelines
├── DEPLOY.md                    # 24/7 deployment guide (Termux, VPS, Docker)
├── Dockerfile                   # Multi-stage container image
├── Makefile                     # Build, test, vet & cross-compile shortcuts
├── SECURITY.md                  # Security & privacy policy
├── setup-vps.sh                 # Quick Ubuntu/Debian VPS installer
├── go.mod & go.sum              # Go module dependencies
└── LICENSE                      # MIT License
```

---

## Verification & Testing

```bash
go vet ./...
go test -v ./...
```

## Security Notice
- **Never** commit `.env`, `auth_info/`, or `logs/` to a public repository (already excluded via [`.gitignore`](./.gitignore)).
- Use rate limits and whitelists responsibly to minimize the risk of WhatsApp account restrictions.
- See [SECURITY.md](./SECURITY.md) for privacy details and vulnerability reporting.

## License & Author
Created and maintained by **Hamizan Qowiem** — released under the [MIT License](./LICENSE).
