// Package cmd contains all CLI commands for GoPassKDBX.
package cmd

import (
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// dbPath is the path to the KDBX database file, shared across all commands.
var dbPath string

var rootCmd = &cobra.Command{
	Use:   "gopasskdbx",
	Short: "Безопасный CLI-менеджер паролей в формате KeePass (.kdbx)",
	Long: color.CyanString(`
  ██████╗  ██████╗ ██████╗  █████╗ ███████╗███████╗
 ██╔════╝ ██╔═══██╗██╔══██╗██╔══██╗██╔════╝██╔════╝
 ██║  ███╗██║   ██║██████╔╝███████║███████╗███████╗
 ██║   ██║██║   ██║██╔═══╝ ██╔══██║╚════██║╚════██║
 ╚██████╔╝╚██████╔╝██║     ██║  ██║███████║███████║
  ╚═════╝  ╚═════╝ ╚═╝     ╚═╝  ╚═╝╚══════╝╚══════╝`) +
		"\n\nМенеджер паролей совместимый с KeePassXC, KeePassDX и Strongbox.",
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		color.Red("Ошибка: %v", err)
		os.Exit(1)
	}
}

func init() {
	// Default DB path: env variable overrides the hardcoded default
	defaultDB := os.Getenv("GOPASSKDBX_DB")
	if defaultDB == "" {
		defaultDB = "mypasswordsdatabase.kdbx"
	}
	rootCmd.PersistentFlags().StringVar(
		&dbPath, "db", defaultDB,
		"Путь к файлу базы паролей (или переменная окружения GOPASSKDBX_DB)",
	)
}
