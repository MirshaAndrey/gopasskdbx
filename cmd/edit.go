package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
	"gopasskdbx/internal/gen"
)

var editCmd = &cobra.Command{
	Use:   "edit [запрос]",
	Short: "Редактировать существующую запись",
	Long: `Находит запись по подстроке названия и позволяет изменить
название, логин и/или пароль. Пустой ввод сохраняет старое значение.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]

		masterPass, err := readSecureInput("Введите мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(masterPass)

		database, err := db.Open(dbPath, masterPass)
		if err != nil {
			return err
		}

		matches := db.FuzzyFindEntries(database.AllMatches(), query)
		if len(matches) == 0 {
			return fmt.Errorf("запись %q не найдена", query)
		}

		// ── Choose among multiple matches ──────────────────────────────────
		selected := matches[0]
		if len(matches) > 1 {
			options := make([]string, len(matches))
			for i, m := range matches {
				options[i] = fmt.Sprintf("%s  (%s)", m.Entry.GetTitle(), m.Entry.GetContent("UserName"))
			}
			var choice string
			prompt := &survey.Select{
				Message: fmt.Sprintf("Найдено %d совпадений. Выберите запись для редактирования:", len(matches)),
				Options: options,
			}
			if err := survey.AskOne(prompt, &choice); err != nil {
				return fmt.Errorf("выбор отменён")
			}
			for _, m := range matches {
				key := fmt.Sprintf("%s  (%s)", m.Entry.GetTitle(), m.Entry.GetContent("UserName"))
				if key == choice {
					selected = m
					break
				}
			}
		}

		entry := selected.Entry
		reader := bufio.NewReader(os.Stdin)

		color.Cyan("\nРедактирование: %s", color.New(color.Bold).Sprint(entry.GetTitle()))
		color.HiBlack("(Оставьте поле пустым, чтобы сохранить текущее значение)\n")

		fmt.Printf("Название [%s]: ", entry.GetTitle())
		newTitle, _ := reader.ReadString('\n')
		newTitle = strings.TrimSpace(newTitle)

		fmt.Printf("Логин    [%s]: ", entry.GetContent("UserName"))
		newUsername, _ := reader.ReadString('\n')
		newUsername = strings.TrimSpace(newUsername)

		// ── New password: generate or prompt ──────────────────────────────
		var newPassword string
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
			newPassword, err = gen.Generate(opts)
			if err != nil {
				return fmt.Errorf("ошибка генерации пароля: %w", err)
			}
			color.Cyan("Сгенерирован новый пароль: %s", color.New(color.Bold).Sprint(newPassword))
		} else {
			passBytes, err := readSecureInput("Новый пароль (Enter — оставить старый): ")
			if err != nil {
				return err
			}
			defer zeroBytes(passBytes)
			newPassword = string(passBytes)
		}

		if err := database.UpdateEntry(selected.Index, newTitle, newUsername, newPassword); err != nil {
			return err
		}
		if err := database.Save(); err != nil {
			return fmt.Errorf("ошибка сохранения: %w", err)
		}

		color.Green("✓ Запись успешно обновлена!")
		return nil
	},
}

func init() {
	editCmd.Flags().BoolP("generate", "g", false, "Сгенерировать новый случайный пароль")
	editCmd.Flags().IntP("length", "l", 20, "Длина генерируемого пароля")
	editCmd.Flags().Bool("no-upper", false, "Без заглавных букв")
	editCmd.Flags().Bool("no-digits", false, "Без цифр")
	editCmd.Flags().Bool("no-special", false, "Без спецсимволов")
	rootCmd.AddCommand(editCmd)
}
