// Package cli provides the interactive terminal menu for WhatsappAutomotions.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hmznqwm/WhatsappAutomotions/internal/ai"
	"github.com/hmznqwm/WhatsappAutomotions/internal/config"
	"github.com/hmznqwm/WhatsappAutomotions/internal/whatsapp"
)

const Version = "2.0.0-go"

type promptReader struct {
	r *bufio.Reader
}

func newPromptReader(in io.Reader) *promptReader {
	return &promptReader{r: bufio.NewReader(in)}
}

func (p *promptReader) ask(label string) (string, error) {
	fmt.Print(label)
	line, err := p.r.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func printBanner() {
	fmt.Println("============================================================")
	fmt.Println("  __        ___    _      _         _                        ")
	fmt.Println("  \\ \\      / / \\  | |    / \\  _   _| |_ ___                  ")
	fmt.Println("   \\ \\ /\\ / / _ \\ | |   / _ \\| | | | __/ _ \\                 ")
	fmt.Println("    \\ V  V / ___ \\| |  / ___ \\ |_| | || (_) |                ")
	fmt.Println("     \\_/\\_/_/   \\_\\_| /_/   \\_\\__,_|\\__\\___/                 ")
	fmt.Println("                                                            ")
	fmt.Printf("  WhatsappAutomotions v%s — BY Hamizan Qowiem            \n", Version)
	fmt.Println("  Self-Hosted Go WhatsApp AI & Guardrail Automation         ")
	fmt.Println("============================================================")
}

func printStatus(rootDir string) {
	envMap, err := config.ReadEnvMap(rootDir)
	if err != nil {
		envMap = map[string]string{}
	}

	sessionStatus := "Belum login (perlu scan QR / pairing code)"
	if whatsapp.HasSession(rootDir) {
		sessionStatus = "Tersimpan (siap sambung otomatis)"
	}

	mode := "Read-Only (Aman/Pantau)"
	if strings.EqualFold(envMap["READ_ONLY"], "false") {
		if strings.EqualFold(envMap["ALLOW_UNKNOWN_SENDERS"], "true") {
			mode = "Aktif (Semua Chat Pribadi)"
		} else {
			allowed := envMap["ALLOWED_SENDERS"]
			if allowed == "" {
				allowed = "kosong"
			}
			mode = fmt.Sprintf("Aktif (Whitelist: %s)", allowed)
		}
	}

	provider := envMap["AI_PROVIDER"]
	if provider == "" {
		provider = "gemini"
	}

	sharelok := "Nonaktif"
	if strings.EqualFold(envMap["SHARE_LOC_ENABLED"], "true") {
		sharelok = "Aktif"
	}

	fmt.Printf("  Status Sesi WA : %s\n", sessionStatus)
	fmt.Printf("  Provider AI    : %s\n", provider)
	fmt.Printf("  Mode Balasan   : %s\n", mode)
	fmt.Printf("  Sharelok       : %s\n", sharelok)
	fmt.Println("------------------------------------------------------------")
}

func configureAI(rootDir string, p *promptReader) error {
	fmt.Println("\n--- Sambungkan AI (Pilih Provider) ---")
	fmt.Println("1. Google Gemini (Gratis di Google AI Studio)")
	fmt.Println("2. OpenAI / ChatGPT (platform.openai.com)")
	fmt.Println("3. Groq (Gratis & Cepat)")
	fmt.Println("4. Ollama Lokal (100% Offline di Komputer/Server)")
	fmt.Println("5. FAQ Lokal Saja (Tanpa AI Cloud)")
	fmt.Println("0. Kembali")

	choice, err := p.ask("\nPilih provider [0-5]: ")
	if err != nil || choice == "0" {
		return err
	}

	switch choice {
	case "1":
		apiKey, err := p.ask("Masukkan GEMINI_API_KEY (kosongkan jika tidak diubah): ")
		if err != nil {
			return err
		}
		model, err := p.ask("Model Gemini [default: gemini-flash-lite-latest]: ")
		if err != nil {
			return err
		}
		if model == "" {
			model = "gemini-flash-lite-latest"
		}
		updates := map[string]string{
			"AI_PROVIDER":  "gemini",
			"GEMINI_MODEL": model,
		}
		if apiKey != "" {
			updates["GEMINI_API_KEY"] = apiKey
		}
		if err := config.UpdateEnvValues(rootDir, updates); err != nil {
			return err
		}
		fmt.Println("\n[OK] Provider Gemini tersimpan ke .env")

	case "2":
		apiKey, err := p.ask("Masukkan OPENAI_API_KEY: ")
		if err != nil {
			return err
		}
		model, err := p.ask("Model OpenAI [default: gpt-4o-mini]: ")
		if err != nil {
			return err
		}
		if model == "" {
			model = "gpt-4o-mini"
		}
		updates := map[string]string{
			"AI_PROVIDER":     "openai_compatible",
			"OPENAI_BASE_URL": "https://api.openai.com/v1",
			"OPENAI_MODEL":    model,
		}
		if apiKey != "" {
			updates["OPENAI_API_KEY"] = apiKey
		}
		if err := config.UpdateEnvValues(rootDir, updates); err != nil {
			return err
		}
		fmt.Println("\n[OK] Provider OpenAI tersimpan ke .env")

	case "3":
		apiKey, err := p.ask("Masukkan Groq API Key: ")
		if err != nil {
			return err
		}
		model, err := p.ask("Model Groq [default: llama-3.3-70b-versatile]: ")
		if err != nil {
			return err
		}
		if model == "" {
			model = "llama-3.3-70b-versatile"
		}
		updates := map[string]string{
			"AI_PROVIDER":     "openai_compatible",
			"OPENAI_BASE_URL": "https://api.groq.com/openai/v1",
			"OPENAI_MODEL":    model,
		}
		if apiKey != "" {
			updates["OPENAI_API_KEY"] = apiKey
		}
		if err := config.UpdateEnvValues(rootDir, updates); err != nil {
			return err
		}
		fmt.Println("\n[OK] Provider Groq tersimpan ke .env")

	case "4":
		baseURL, err := p.ask("URL Ollama [default: http://localhost:11434/v1]: ")
		if err != nil {
			return err
		}
		if baseURL == "" {
			baseURL = "http://localhost:11434/v1"
		}
		model, err := p.ask("Nama model Ollama [default: llama3.2]: ")
		if err != nil {
			return err
		}
		if model == "" {
			model = "llama3.2"
		}
		if err := config.UpdateEnvValues(rootDir, map[string]string{
			"AI_PROVIDER":     "openai_compatible",
			"OPENAI_BASE_URL": baseURL,
			"OPENAI_API_KEY":  "ollama",
			"OPENAI_MODEL":    model,
		}); err != nil {
			return err
		}
		fmt.Println("\n[OK] Provider Ollama lokal tersimpan ke .env")

	case "5":
		if err := config.UpdateEnvValues(rootDir, map[string]string{"AI_PROVIDER": "faq_only"}); err != nil {
			return err
		}
		fmt.Println("\n[OK] Mode diubah ke FAQ Lokal Saja (tanpa AI eksternal).")

	default:
		fmt.Println("\n[!] Pilihan tidak valid.")
	}

	_, err = p.ask("\nTekan Enter untuk kembali...")
	return err
}

func configureRepliesAndSafety(rootDir string, p *promptReader) error {
	knowledgeDir := filepath.Join(rootDir, "knowledge")
	for {
		fmt.Println("\n--- Konfigurasi Balasan, Keamanan & Sharelok ---")
		fmt.Println("1. Atur Mode Balasan (Read-Only / Whitelist / Semua Chat)")
		fmt.Println("2. Tambah FAQ Baru (knowledge/faq.json)")
		fmt.Println("3. Atur Instruksi / Gaya Bahasa AI (knowledge/instructions.md)")
		fmt.Println("4. Atur Sharelok (Pin Lokasi WhatsApp)")
		fmt.Println("5. Reset Sesi WhatsApp (Hapus auth_info untuk scan QR baru)")
		fmt.Println("0. Kembali")

		choice, err := p.ask("\nPilih menu [0-5]: ")
		if err != nil || choice == "0" {
			return err
		}

		switch choice {
		case "1":
			fmt.Println("\nPilih Mode:")
			fmt.Println("  a. Read-Only (Hanya baca & log, tidak membalas)")
			fmt.Println("  b. Whitelist (Hanya balas nomor tertentu)")
			fmt.Println("  c. Semua Chat Pribadi (Grup tetap diblokir)")
			mode, err := p.ask("Pilihan [a/b/c]: ")
			if err != nil {
				return err
			}
			switch strings.ToLower(mode) {
			case "a":
				if err := config.UpdateEnvValues(rootDir, map[string]string{"READ_ONLY": "true"}); err != nil {
					return err
				}
				fmt.Println("[OK] Mode Read-Only aktif.")
			case "b":
				nums, err := p.ask("Masukkan nomor whitelist (pisahkan koma, cth: 628123456789): ")
				if err != nil {
					return err
				}
				if err := config.UpdateEnvValues(rootDir, map[string]string{
					"READ_ONLY":             "false",
					"ALLOW_UNKNOWN_SENDERS": "false",
					"ALLOWED_SENDERS":       nums,
				}); err != nil {
					return err
				}
				fmt.Println("[OK] Mode Whitelist aktif.")
			case "c":
				blocked, err := p.ask("Nomor pengecualian/blacklist (opsional, pisahkan koma): ")
				if err != nil {
					return err
				}
				if err := config.UpdateEnvValues(rootDir, map[string]string{
					"READ_ONLY":             "false",
					"ALLOW_UNKNOWN_SENDERS": "true",
					"BLOCKED_SENDERS":       blocked,
				}); err != nil {
					return err
				}
				fmt.Println("[OK] Mode Semua Chat Pribadi aktif (grup tetap diblokir).")
			}

		case "2":
			if err := os.MkdirAll(knowledgeDir, 0o750); err != nil {
				return err
			}
			faqPath := filepath.Join(knowledgeDir, "faq.json")
			var list []ai.FAQItem
			if raw, err := os.ReadFile(faqPath); err == nil {
				_ = json.Unmarshal(raw, &list)
			}
			kwRaw, err := p.ask("Kata kunci pemicu (pisahkan koma, cth: harga, biaya): ")
			if err != nil {
				return err
			}
			question, err := p.ask("Judul/topik singkat: ")
			if err != nil {
				return err
			}
			answer, err := p.ask("Jawaban yang diajarkan: ")
			if err != nil {
				return err
			}
			var keywords []string
			for _, part := range strings.Split(kwRaw, ",") {
				if k := strings.TrimSpace(part); k != "" {
					keywords = append(keywords, k)
				}
			}
			if len(keywords) > 0 && answer != "" {
				if question == "" {
					question = keywords[0]
				}
				list = append(list, ai.FAQItem{Keywords: keywords, Question: question, Answer: answer})
				encoded, err := json.MarshalIndent(list, "", "  ")
				if err != nil {
					return err
				}
				if err := os.WriteFile(faqPath, append(encoded, '\n'), 0o600); err != nil {
					return err
				}
				fmt.Println("[OK] FAQ baru berhasil ditambahkan.")
			} else {
				fmt.Println("[!] Kata kunci dan jawaban tidak boleh kosong.")
			}

		case "3":
			if err := os.MkdirAll(knowledgeDir, 0o750); err != nil {
				return err
			}
			instPath := filepath.Join(knowledgeDir, "instructions.md")
			current, _ := os.ReadFile(instPath)
			fmt.Printf("\nInstruksi saat ini:\n%s\n", string(current))
			next, err := p.ask("\nTulis instruksi baru (kosongkan jika tidak diubah): ")
			if err != nil {
				return err
			}
			if next != "" {
				body := fmt.Sprintf("# Instruksi & Gaya Bahasa AI\n\n%s\n", next)
				if err := os.WriteFile(instPath, []byte(body), 0o600); err != nil {
					return err
				}
				fmt.Println("[OK] Instruksi AI diperbarui.")
			}

		case "4":
			enable, err := p.ask("Aktifkan fitur Sharelok? (y/n): ")
			if err != nil {
				return err
			}
			if strings.EqualFold(enable, "y") {
				lat, err := p.ask("Latitude (cth: -6.2088): ")
				if err != nil {
					return err
				}
				lng, err := p.ask("Longitude (cth: 106.8456): ")
				if err != nil {
					return err
				}
				name, err := p.ask("Nama lokasi [default: Lokasi Saya]: ")
				if err != nil {
					return err
				}
				if name == "" {
					name = "Lokasi Saya"
				}
				addr, err := p.ask("Alamat (opsional): ")
				if err != nil {
					return err
				}
				if err := config.UpdateEnvValues(rootDir, map[string]string{
					"SHARE_LOC_ENABLED": "true",
					"SHARE_LOC_LAT":     lat,
					"SHARE_LOC_LNG":     lng,
					"SHARE_LOC_NAME":    name,
					"SHARE_LOC_ADDRESS": addr,
				}); err != nil {
					return err
				}
				fmt.Println("[OK] Sharelok diaktifkan.")
			} else {
				if err := config.UpdateEnvValues(rootDir, map[string]string{"SHARE_LOC_ENABLED": "false"}); err != nil {
					return err
				}
				fmt.Println("[OK] Sharelok dinonaktifkan.")
			}

		case "5":
			if err := whatsapp.ResetSession(rootDir); err != nil {
				return err
			}
			fmt.Println("[OK] Sesi WhatsApp dihapus. Anda dapat menautkan perangkat baru dari Menu 1.")
		}
	}
}

// RunInteractive starts the interactive CLI menu loop.
func RunInteractive(ctx context.Context, rootDir string, in io.Reader) error {
	if _, err := config.EnsureEnvFile(rootDir); err != nil {
		return err
	}
	p := newPromptReader(in)

	for {
		printBanner()
		printStatus(rootDir)
		fmt.Println("\nMenu Utama:")
		fmt.Println("  1. Scan QR & Jalankan Bot WhatsApp")
		fmt.Println("  2. Sambungkan AI (API Key / Provider)")
		fmt.Println("  3. Konfigurasi Balasan, Keamanan & Sharelok")
		fmt.Println("  4. Exit")

		choice, err := p.ask("\nPilih menu [1-4]: ")
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		switch choice {
		case "1":
			var pairPhone string
			if !whatsapp.HasSession(rootDir) {
				fmt.Println("\nMetode tautan perangkat:")
				fmt.Println("  1. Scan QR Code (Default)")
				fmt.Println("  2. Pairing Code 8 Digit (via Nomor HP)")
				m, err := p.ask("Pilih metode [1-2, Enter=1]: ")
				if err != nil {
					if err == io.EOF {
						return nil
					}
					return err
				}
				if m == "2" {
					pairPhone, err = p.ask("Masukkan nomor WhatsApp (format 628xxx): ")
					if err != nil {
						return err
					}
				}
			}
			fmt.Println("\nMemulai WhatsappAutomotions (Go) — BY Hamizan Qowiem...")
			return whatsapp.Run(ctx, whatsapp.RunOptions{
				RootDir:   rootDir,
				PairPhone: pairPhone,
			})
		case "2":
			if err := configureAI(rootDir, p); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		case "3":
			if err := configureRepliesAndSafety(rootDir, p); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		case "4":
			fmt.Println("\nTerima kasih telah menggunakan WhatsappAutomotions — BY Hamizan Qowiem!")
			return nil
		}
	}
}
