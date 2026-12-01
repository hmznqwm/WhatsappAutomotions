// Package whatsapp wraps go.mau.fi/whatsmeow with a pure-Go SQLite session store,
// QR terminal / 8-digit pairing code login, custom guardrails, taught AI replies,
// Sharelok location pins, and JSONL audit logging.
package whatsapp

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"

	"github.com/hmznqwm/WhatsappAutomotions/internal/ai"
	"github.com/hmznqwm/WhatsappAutomotions/internal/audit"
	"github.com/hmznqwm/WhatsappAutomotions/internal/config"
	"github.com/hmznqwm/WhatsappAutomotions/internal/guardrails"
)

// RunOptions controls how the WhatsApp runner starts and links devices.
type RunOptions struct {
	RootDir   string
	PairPhone string // Optional E.164/628xxx number to link via 8-digit pairing code instead of QR
}

// HasSession returns true when a saved WhatsApp session database exists.
func HasSession(rootDir string) bool {
	dbPath := filepath.Join(rootDir, "auth_info", "session.db")
	info, err := os.Stat(dbPath)
	return err == nil && info.Size() > 0
}

// ResetSession deletes the saved SQLite session files inside auth_info/.
func ResetSession(rootDir string) error {
	return os.RemoveAll(filepath.Join(rootDir, "auth_info"))
}

func extractMessageText(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if t := strings.TrimSpace(msg.GetConversation()); t != "" {
		return t
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil {
		if t := strings.TrimSpace(ext.GetText()); t != "" {
			return t
		}
	}
	if img := msg.GetImageMessage(); img != nil {
		if t := strings.TrimSpace(img.GetCaption()); t != "" {
			return t
		}
	}
	if vid := msg.GetVideoMessage(); vid != nil {
		if t := strings.TrimSpace(vid.GetCaption()); t != "" {
			return t
		}
	}
	if doc := msg.GetDocumentWithCaptionMessage(); doc != nil && doc.GetMessage() != nil {
		return extractMessageText(doc.GetMessage())
	}
	return ""
}

func resolveSenderIdentity(evt *events.Message) string {
	if evt == nil {
		return ""
	}
	if !evt.Info.SenderAlt.IsEmpty() && evt.Info.SenderAlt.Server == types.DefaultUserServer {
		return evt.Info.SenderAlt.String()
	}
	if !evt.Info.Sender.IsEmpty() {
		return evt.Info.Sender.String()
	}
	return evt.Info.Chat.String()
}

func printConnectedBanner(g *guardrails.Guardrails, cfg config.RuntimeConfig) {
	locStatus := "nonaktif"
	if cfg.Location.Enabled {
		locStatus = "aktif"
	}
	fmt.Println("\n====================================================")
	fmt.Println("  WhatsappAutomotions (Go) — BY Hamizan Qowiem [OK] ")
	fmt.Println("====================================================")
	fmt.Printf("  - READ_ONLY          : %v\n", g.ReadOnly())
	fmt.Printf("  - ALLOW_GROUPS       : %v\n", g.AllowGroups())
	fmt.Printf("  - ALLOW_UNKNOWN      : %v\n", g.AllowUnknownSenders())
	fmt.Printf("  - ALLOWED_SENDERS    : %d nomor\n", g.AllowedSendersCount())
	fmt.Printf("  - MAX_REPLIES/HOUR   : %d\n", g.MaxRepliesPerHour())
	fmt.Printf("  - AI_PROVIDER        : %s\n", cfg.Provider)
	fmt.Printf("  - SHARELOK           : %s\n", locStatus)
	fmt.Println("====================================================")
	fmt.Println("Tekan Ctrl+C untuk berhenti dengan aman.")
}

// Run starts the WhatsApp listener and blocks until SIGINT/SIGTERM or fatal logout.
func Run(ctx context.Context, opts RunOptions) error {
	cfg, err := config.LoadRuntimeConfig(opts.RootDir)
	if err != nil {
		return fmt.Errorf("load runtime config: %w", err)
	}
	guard := guardrails.New(cfg.Guardrails)

	authDir := filepath.Join(opts.RootDir, "auth_info")
	knowledgeDir := filepath.Join(opts.RootDir, "knowledge")
	logsDir := filepath.Join(opts.RootDir, "logs")

	if err := os.MkdirAll(authDir, 0o700); err != nil {
		return fmt.Errorf("create auth_info dir: %w", err)
	}

	store.DeviceProps.Os = proto.String("WhatsappAutomotions")
	store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_DESKTOP.Enum()

	dbPath := filepath.ToSlash(filepath.Join(authDir, "session.db"))
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", dbPath)
	container, err := sqlstore.New(ctx, "sqlite", dsn, waLog.Noop)
	if err != nil {
		return fmt.Errorf("open session store: %w", err)
	}
	defer container.Close()

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return fmt.Errorf("get device store: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, waLog.Noop)
	defer client.Disconnect()

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	loggedOutCh := make(chan struct{}, 1)

	client.AddEventHandler(func(rawEvt any) {
		switch evt := rawEvt.(type) {
		case *events.Connected:
			printConnectedBanner(guard, cfg)
		case *events.LoggedOut:
			fmt.Println("\n[WA] Sesi logout dari perangkat. Reset sesi dari menu (atau hapus folder auth_info/) untuk login ulang.")
			select {
			case loggedOutCh <- struct{}{}:
			default:
			}
		case *events.Message:
			handleIncomingMessage(runCtx, client, guard, cfg, knowledgeDir, logsDir, evt)
		}
	})

	if client.Store.ID == nil {
		qrChan, err := client.GetQRChannel(runCtx)
		if err != nil {
			return fmt.Errorf("init QR channel: %w", err)
		}
		if err := client.Connect(); err != nil {
			return fmt.Errorf("connect whatsapp: %w", err)
		}

		pairPhone := guardrails.NormalizePhone(opts.PairPhone)
		pairRequested := false

		for item := range qrChan {
			if item.Event == "code" {
				if pairPhone != "" && !pairRequested {
					pairRequested = true
					code, pairErr := client.PairPhone(runCtx, pairPhone, true, whatsmeow.PairClientChrome, "Chrome (Windows)")
					if pairErr != nil {
						fmt.Printf("\n[WA] Gagal membuat Pairing Code (%v). Gunakan QR Code di bawah:\n", pairErr)
						qrterminal.GenerateHalfBlock(item.Code, qrterminal.L, os.Stdout)
					} else {
						fmt.Println("\n[WhatsappAutomotions — BY Hamizan Qowiem]")
						fmt.Printf("Masukkan Pairing Code 8 digit berikut di WhatsApp Anda (Perangkat Tertaut -> Tautkan dengan nomor telepon):\n\n  >>>  %s  <<<\n\n", code)
					}
					continue
				}
				if pairPhone == "" {
					fmt.Println("\n[WhatsappAutomotions — BY Hamizan Qowiem]")
					fmt.Println("Scan QR Code berikut dari aplikasi WhatsApp Anda (Perangkat Tertaut):")
					qrterminal.GenerateHalfBlock(item.Code, qrterminal.L, os.Stdout)
				}
			} else if item.Event == "success" {
				fmt.Println("\n[WA] Tautan perangkat berhasil!")
			} else {
				fmt.Printf("\n[WA] Status QR pairing: %s\n", item.Event)
			}
		}
	} else {
		if err := client.Connect(); err != nil {
			return fmt.Errorf("connect whatsapp: %w", err)
		}
	}

	select {
	case <-runCtx.Done():
		fmt.Println("\n[WA] Menghentikan bot dengan aman...")
	case <-loggedOutCh:
	}
	return nil
}

func handleIncomingMessage(
	ctx context.Context,
	client *whatsmeow.Client,
	guard *guardrails.Guardrails,
	cfg config.RuntimeConfig,
	knowledgeDir string,
	logsDir string,
	evt *events.Message,
) {
	if evt == nil || evt.Message == nil {
		return
	}

	chatJID := evt.Info.Chat
	if chatJID.IsEmpty() || chatJID.String() == "status@broadcast" {
		return
	}

	text := extractMessageText(evt.Message)
	if text == "" {
		return
	}

	senderIdentity := resolveSenderIdentity(evt)
	isGroup := evt.Info.IsGroup
	isFromMe := evt.Info.IsFromMe

	senderName := strings.TrimSpace(evt.Info.PushName)
	if senderName == "" {
		senderName = strings.SplitN(senderIdentity, "@", 2)[0]
	}

	_ = audit.LogEvent(logsDir, audit.Event{
		Direction:  "in",
		Sender:     chatJID.String(),
		SenderPN:   senderIdentity,
		SenderName: senderName,
		IsGroup:    isGroup,
		Text:       text,
	})

	dec := guard.CanReply(guardrails.CheckInput{
		SenderJID: senderIdentity,
		IsGroup:   isGroup,
		IsFromMe:  isFromMe,
	})
	if !dec.Allowed {
		if !isFromMe {
			fmt.Printf("[BLOCKED:%s] %s (%s): %s\n", dec.Reason, senderName, senderIdentity, text)
			_ = audit.LogEvent(logsDir, audit.Event{
				Direction: "blocked",
				Sender:    chatJID.String(),
				SenderPN:  senderIdentity,
				Reason:    dec.Reason,
				Text:      text,
			})
		}
		return
	}

	resp, err := ai.GenerateReply(ctx, ai.Request{
		Text:            text,
		SenderName:      senderName,
		Provider:        cfg.Provider,
		Gemini:          cfg.Gemini,
		OpenAI:          cfg.OpenAI,
		KnowledgeDir:    knowledgeDir,
		LocationEnabled: cfg.Location.Enabled,
	})
	if err != nil || resp == nil || resp.Reply == "" {
		fmt.Printf("[SKIP:no_reply] %s: %s\n", senderName, text)
		return
	}

	delay := guard.NextDelay()
	_ = client.SendChatPresence(ctx, chatJID, types.ChatPresenceComposing, types.ChatPresenceMediaText)
	select {
	case <-ctx.Done():
		return
	case <-time.After(delay):
	}
	_ = client.SendChatPresence(ctx, chatJID, types.ChatPresencePaused, types.ChatPresenceMediaText)

	participant := evt.Info.Sender.String()
	replyMsg := &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String(resp.Reply),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(evt.Info.ID),
				Participant:   proto.String(participant),
				QuotedMessage: evt.Message,
			},
		},
	}

	if _, err := client.SendMessage(ctx, chatJID, replyMsg); err != nil {
		outcome := guard.RecordError(time.Now())
		fmt.Printf("[ERROR] Gagal membalas pesan: %v\n", err)
		if outcome.CircuitTripped {
			fmt.Println("[CIRCUIT BREAKER] Terlalu banyak error. Pengiriman dijeda sementara.")
		}
		return
	}

	if resp.SendLocation && cfg.Location.Enabled {
		locMsg := &waE2E.Message{
			LocationMessage: &waE2E.LocationMessage{
				DegreesLatitude:  proto.Float64(cfg.Location.Latitude),
				DegreesLongitude: proto.Float64(cfg.Location.Longitude),
				Name:             proto.String(cfg.Location.Name),
				Address:          proto.String(cfg.Location.Address),
			},
		}
		if _, err := client.SendMessage(ctx, chatJID, locMsg); err != nil {
			fmt.Printf("[WARN] Balasan terkirim, tetapi pin lokasi gagal dikirim: %v\n", err)
		}
	}

	guard.RecordReply(senderIdentity, time.Now())
	locSuffix := ""
	if resp.SendLocation {
		locSuffix = "+loc"
	}
	fmt.Printf("[REPLIED:%s%s] -> %s: %s\n", resp.Source, locSuffix, senderName, resp.Reply)

	_ = audit.LogEvent(logsDir, audit.Event{
		Direction:    "out",
		Sender:       chatJID.String(),
		SenderPN:     senderIdentity,
		Source:       resp.Source,
		SentLocation: resp.SendLocation,
		DelayMS:      delay.Milliseconds(),
		Reply:        resp.Reply,
	})
}
