package cmd

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Показать список всех сохранённых записей",
	Long:  "Выводит таблицу всех сервисов и логинов. Пароли не отображаются.",
	RunE: func(cmd *cobra.Command, args []string) error {
		masterPass, err := readSecureInput("Введите мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(masterPass)

		database, err := db.OpenReadOnly(dbPath, masterPass)
		if err != nil {
			return err
		}

		entries := database.Entries()
		if len(entries) == 0 {
			color.Yellow("База пуста. Используйте 'add' для добавления записей.")
			return nil
		}

		header := color.New(color.Bold, color.FgCyan)
		header.Printf("\n  %-4s %-25s %-25s\n", "№", "СЕРВИС", "ЛОГИН")
		fmt.Println("  " + strings.Repeat("─", 56))

		for i, entry := range entries {
			fmt.Printf("  %-4d %-25s %-25s\n",
				i+1,
				entry.GetTitle(),
				entry.GetContent("UserName"),
			)
		}
		fmt.Println("  " + strings.Repeat("─", 56))
		color.Cyan("  Всего записей: %d", len(entries))
		fmt.Println()
		color.HiBlack("  Используйте 'gopasskdbx get <название>', чтобы скопировать пароль.")
		fmt.Println()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
