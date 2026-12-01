# Always-On 24/7 Deployment Guide (Go Single Binary)

Because **WhatsappAutomotions** is written in **Go (Golang)** with pure-Go SQLite (`modernc.org/sqlite`), it requires no Node.js runtime, no `node_modules`, and no C compiler (`gcc`/CGO). Everything compiles into a **single static binary** using only **20–40 MB of RAM**.

## Deployment Comparison

| Method | Best For | Key Advantage | Always-On Mechanism |
| :--- | :--- | :--- | :--- |
| **Android + Termux** | Zero server cost on a spare phone | Free, low power, 8-digit Pairing Code | `termux-wake-lock` + `tmux` / `nohup` |
| **Linux VPS (Ubuntu/Debian)** | Most reliable 24/7 production uptime | Auto-restarts on crash or reboot | `systemd` service (`wa-auto.service`) |
| **Docker** | Homelabs, NAS, or cloud containers | Clean isolation & portable volumes | `docker run -d --restart unless-stopped` |

---

## Option 1: Android + Termux (Local Storage & 24/7 on Phone)

### 1. App & Battery Setup
1. Install **Termux** from **F-Droid** or **GitHub Releases** (`termux/termux-app`), not Google Play Store.
2. Go to **Android Settings → Apps → Termux → Battery** and select **Unrestricted** (or **Don't optimize**) so Android does not kill the bot in the background.

### 2. Enable Local Storage & Wake-Lock
Run inside Termux:
```bash
termux-wake-lock
termux-setup-storage
```
- Tap **Allow** when prompted for storage permission.
- Use `~/storage/downloads` whenever you want to copy or back up `.env` or `knowledge/` files to your phone's **Downloads** folder.

### 3. Install Go, Git & Tmux
```bash
pkg update && pkg upgrade -y
pkg install golang git tmux -y
```

### 4. Build Binary in Termux Home (`~/WhatsappAutomotions`)
> **Important:** Always build and run the binary inside `~/` (Termux home), not `/sdcard/`, because Android disables binary execution (`noexec`) on shared storage.

```bash
cd ~
git clone https://github.com/hmznqwm/WhatsappAutomotions.git
cd WhatsappAutomotions
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o wa-auto ./cmd/wa-auto
./wa-auto
```
1. Configure your AI API key in **Menu 2** and safety/whitelist rules in **Menu 3**.
2. Open **Menu 1** to link WhatsApp via **QR Code** or **8-Digit Pairing Code**.
3. Once **`[OK]` Connected** appears, press `Ctrl+C` and start it in the background below.

### 5. Run 24/7 in Background
**Using `tmux` (recommended):**
```bash
tmux new -s wa-bot
cd ~/WhatsappAutomotions && ./wa-auto bot
```
- Detach without stopping the bot: press `CTRL` + `b`, release, then press `d`.
- Re-attach to inspect logs: `tmux attach -t wa-bot`.

**Or using `nohup`:**
```bash
cd ~/WhatsappAutomotions
nohup ./wa-auto bot > bot.log 2>&1 &
tail -f bot.log
```
To stop `nohup`: `pkill wa-auto`.

---

## Option 2: Linux VPS (Ubuntu / Debian — Oracle Cloud Free Tier or Any VPS)

### 1. Clone & Build Automatically
```bash
git clone https://github.com/hmznqwm/WhatsappAutomotions.git
cd WhatsappAutomotions
chmod +x setup-vps.sh
./setup-vps.sh
```

### 2. Initial Setup & Device Linking
```bash
./wa-auto
```
Configure your AI provider and whitelist, then run **Menu 1** once to scan the QR code or enter the Pairing Code. After connecting, press `Ctrl+C`.

### 3. Register as a `systemd` Service (Auto-Start & Auto-Restart 24/7)
Create `/etc/systemd/system/wa-auto.service` (adjust `User` and paths as needed):
```ini
[Unit]
Description=WhatsappAutomotions (Go) — BY Hamizan Qowiem
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/home/ubuntu/WhatsappAutomotions
ExecStart=/home/ubuntu/WhatsappAutomotions/wa-auto bot
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```
Enable and monitor the service:
```bash
sudo systemctl daemon-reload
sudo systemctl enable --now wa-auto
sudo journalctl -u wa-auto -f
```

---

## Option 3: Docker (24/7 Container)

### 1. Build Image
```bash
docker build -t whatsapp-automotions .
```

### 2. First-Time Interactive Login (QR / Pairing Code)
```bash
cp .env.example .env
# Edit .env first if you want to set your API key now
docker run -it --rm \
  --env-file .env \
  -v $(pwd)/auth_info:/app/auth_info \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/knowledge:/app/knowledge \
  whatsapp-automotions
```
Once linked and connected, press `Ctrl+C`.

### 3. Run Always-On in Background (`-d --restart unless-stopped`)
```bash
docker run -d \
  --name wa-auto \
  --restart unless-stopped \
  --env-file .env \
  -v $(pwd)/auth_info:/app/auth_info \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/knowledge:/app/knowledge \
  whatsapp-automotions bot
```
Follow container logs: `docker logs -f wa-auto`.
