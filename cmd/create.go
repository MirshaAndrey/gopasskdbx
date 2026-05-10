package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Создать новую базу паролей",
	Long:  "Инициализирует новый зашифрованный файл KDBX. Выполняется один раз.",
	RunE: func(cmd *cobra.Command, args []string) error {
		pass, err := readSecureInput("Придумайте мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(pass)

		pass2, err := readSecureInput("Повторите мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(pass2)

		if string(pass) != string(pass2) {
			return fmt.Errorf("пароли не совпадают")
		}
		if len(pass) == 0 {
			return fmt.Errorf("мастер-пароль не может быть пустым")
		}

		if err := db.Create(dbPath, pass); err != nil {
			return err
		}

		color.Green("✓ База %q успешно создана!", dbPath)
		color.Yellow("⚠  Запомните мастер-пароль — восстановить его невозможно.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
