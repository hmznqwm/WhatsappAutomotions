// Command wa-auto runs WhatsappAutomotions — BY Hamizan Qowiem.
//
// Usage:
//
//	wa-auto               Launch interactive CLI menu
//	wa-auto bot           Run WhatsApp listener headlessly (24/7 server/Docker mode)
//	wa-auto pair <628xxx> Link device via 8-digit pairing code and run listener
//	wa-auto version       Print version and author attribution
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/hmznqwm/WhatsappAutomotions/internal/cli"
	"github.com/hmznqwm/WhatsappAutomotions/internal/whatsapp"
)

func main() {
	rootDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] gagal membaca direktori kerja: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "bot", "--bot":
			if err := whatsapp.Run(ctx, whatsapp.RunOptions{RootDir: rootDir}); err != nil {
				fmt.Fprintf(os.Stderr, "[FATAL] %v\n", err)
				os.Exit(1)
			}
			return
		case "pair":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "Penggunaan: wa-auto pair <628xxxxxxxxxx>")
				os.Exit(2)
			}
			if err := whatsapp.Run(ctx, whatsapp.RunOptions{RootDir: rootDir, PairPhone: args[1]}); err != nil {
				fmt.Fprintf(os.Stderr, "[FATAL] %v\n", err)
				os.Exit(1)
			}
			return
		case "version", "--version", "-v":
			fmt.Printf("WhatsappAutomotions v%s — BY Hamizan Qowiem\n", cli.Version)
			return
		case "help", "--help", "-h":
			printHelp()
			return
		default:
			fmt.Fprintf(os.Stderr, "Perintah tidak dikenal: %s\n\n", args[0])
			printHelp()
			os.Exit(2)
		}
	}

	if err := cli.RunInteractive(ctx, rootDir, os.Stdin); err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf("WhatsappAutomotions v%s — BY Hamizan Qowiem\n\n", cli.Version)
	fmt.Println("Penggunaan:")
	fmt.Println("  wa-auto               Buka menu CLI interaktif")
	fmt.Println("  wa-auto bot           Jalankan bot langsung (mode server/24 jam)")
	fmt.Println("  wa-auto pair <628xxx> Tautkan perangkat memakai Pairing Code 8 digit")
	fmt.Println("  wa-auto version       Tampilkan versi aplikasi")
}
