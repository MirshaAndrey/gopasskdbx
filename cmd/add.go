package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
	"gopasskdbx/internal/gen"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Добавить новую запись в базу",
	Long:  "Интерактивно вводит название сервиса, логин и пароль, затем сохраняет запись.",
	RunE: func(cmd *cobra.Command, args []string) error {
		masterPass, err := readSecureInput("Введите мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(masterPass)

		database, err := db.Open(dbPath, masterPass)
		if err != nil {
			return err
		}

		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Название сервиса: ")
		title, _ := reader.ReadString('\n')
		title = strings.TrimSpace(title)
		if title == "" {
			return fmt.Errorf("название сервиса не может быть пустым")
		}

		fmt.Print("Логин / Username: ")
		username, _ := reader.ReadString('\n')
		username = strings.TrimSpace(username)

		// ── Password: generate or prompt ───────────────────────────────────
		var password string
		generateFlag, _ := cmd.Flags().GetBool("generate")

		if generateFlag {
			length, _ := cmd.Flags().GetInt("length")
			noUpper, _ := cmd.Flags().GetBool("no-upper")
			noDigits, _ := cmd.Flags().GetBool("no-digits")
			noSpecial, _ := cmd.Flags().GetBool("no-special")

			opts := gen.Options{
				Length:     length,
				UseUpper:   !noUpper,
				UseDigits:  !noDigits,
				UseSpecial: !noSpecial,
			}
			password, err = gen.Generate(opts)
			if err != nil {
				return fmt.Errorf("ошибка генерации пароля: %w", err)
			}
			color.Cyan("Сгенерирован пароль: %s", color.New(color.Bold).Sprint(password))
		} else {
			passBytes, err := readSecureInput("Пароль: ")
			if err != nil {
				return err
			}
			defer zeroBytes(passBytes)
			password = string(passBytes)
		}

		database.AddEntry(title, username, password)

		if err := database.Save(); err != nil {
			return fmt.Errorf("ошибка сохранения: %w", err)
		}

		color.Green("✓ Запись %q успешно добавлена!", title)
		return nil
	},
}

func init() {
	addCmd.Flags().BoolP("generate", "g", false, "Сгенерировать случайный пароль")
	addCmd.Flags().IntP("length", "l", 20, "Длина генерируемого пароля")
	addCmd.Flags().Bool("no-upper", false, "Без заглавных букв")
	addCmd.Flags().Bool("no-digits", false, "Без цифр")
	addCmd.Flags().Bool("no-special", false, "Без спецсимволов")
	rootCmd.AddCommand(addCmd)
}
