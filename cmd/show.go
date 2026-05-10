package cmd

import (
	"fmt"
	"strings"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

var showCmd = &cobra.Command{
	Use:   "show [запрос]",
	Short: "Показать все данные записи (включая пароль) в терминале",
	Long: `Ищет запись по подстроке названия и выводит все поля прямо в терминал.
Пароль скрыт по умолчанию — нажмите Enter или используйте --reveal, чтобы показать.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]

		masterPass, err := readSecureInput("Введите мастер-пароль: ")
		if err != nil {
			return err
		}
		defer zeroBytes(masterPass)

		database, err := db.OpenReadOnly(dbPath, masterPass)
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
				Message: fmt.Sprintf("Найдено %d совпадений. Выберите запись:", len(matches)),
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
		password := entry.GetPassword()

		bold := color.New(color.Bold)
		sep := color.HiBlackString(strings.Repeat("─", 40))

		fmt.Println()
		fmt.Println(sep)
		fmt.Printf("  %s  %s\n", color.CyanString("Сервис: "), bold.Sprint(entry.GetTitle()))
		fmt.Printf("  %s  %s\n", color.CyanString("Логин:  "), bold.Sprint(entry.GetContent("UserName")))

		// ── Show password: masked by default, revealed with --reveal ──────
		reveal, _ := cmd.Flags().GetBool("reveal")
		if reveal {
			fmt.Printf("  %s  %s\n", color.YellowString("Пароль: "), color.New(color.Bold, color.FgYellow).Sprint(password))
		} else {
			masked := strings.Repeat("●", len([]rune(password)))
			fmt.Printf("  %s  %s  %s\n",
				color.CyanString("Пароль: "),
				masked,
				color.HiBlackString("(--reveal чтобы показать)"),
			)
		}
		fmt.Println(sep)
		fmt.Println()

		return nil
	},
}

func init() {
	showCmd.Flags().Bool("reveal", false, "Показать пароль открытым текстом")
	rootCmd.AddCommand(showCmd)
}
