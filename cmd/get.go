package cmd

import (
	"fmt"
	"time"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/atotto/clipboard"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

var getCmd = &cobra.Command{
	Use:   "get [запрос]",
	Short: "Найти пароль и скопировать в буфер обмена",
	Long: `Ищет запись по названию (поиск по подстроке, без учёта регистра).
Если найдено несколько совпадений — предлагает выбор.
Пароль копируется в буфер и автоматически очищается через 15 секунд.`,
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

		// ── If multiple matches, let the user choose ───────────────────────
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
		username := entry.GetContent("UserName")

		bold := color.New(color.Bold)
		fmt.Println()
		color.Cyan("  Сервис: %s", bold.Sprint(entry.GetTitle()))
		color.Cyan("  Логин:  %s", bold.Sprint(username))

		noCopy, _ := cmd.Flags().GetBool("no-copy")
		if noCopy {
			color.Yellow("  Пароль: %s", bold.Sprint(password))
			return nil
		}

		if err := clipboard.WriteAll(password); err != nil {
			return fmt.Errorf("ошибка буфера обмена: %w", err)
		}

		// ── Countdown timer ────────────────────────────────────────────────
		const timeout = 15
		for i := timeout; i > 0; i-- {
			fmt.Printf("\r  %s", color.GreenString("✓ Пароль скопирован! Буфер очистится через %2d сек...", i))
			time.Sleep(time.Second)
		}
		_ = clipboard.WriteAll("")
		fmt.Printf("\r  %s\n", color.YellowString("✓ Буфер обмена очищен.                              "))
		color.HiBlack("  Совет: 'gopasskdbx show %s --reveal' — показать пароль в терминале.", entry.GetTitle())

		return nil
	},
}

func init() {
	getCmd.Flags().Bool("no-copy", false, "Показать пароль в терминале вместо копирования в буфер")
	rootCmd.AddCommand(getCmd)
}
