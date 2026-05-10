package cmd

import (
	"fmt"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [запрос]",
	Short: "Удалить запись из базы",
	Long:  "Находит запись по подстроке названия и удаляет её после подтверждения.",
	Args:  cobra.MinimumNArgs(1),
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
				Message: fmt.Sprintf("Найдено %d совпадений. Выберите запись для удаления:", len(matches)),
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

		// ── Confirm unless --force is set ──────────────────────────────────
		force, _ := cmd.Flags().GetBool("force")
		if !force {
			var confirmed bool
			confirmPrompt := &survey.Confirm{
				Message: fmt.Sprintf("Удалить запись %q?", selected.Entry.GetTitle()),
				Default: false,
			}
			if err := survey.AskOne(confirmPrompt, &confirmed); err != nil || !confirmed {
				color.Yellow("Удаление отменено.")
				return nil
			}
		}

		if err := database.DeleteEntry(selected.Index); err != nil {
			return err
		}
		if err := database.Save(); err != nil {
			return fmt.Errorf("ошибка сохранения: %w", err)
		}

		color.Green("✓ Запись %q удалена.", selected.Entry.GetTitle())
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolP("force", "f", false, "Не запрашивать подтверждение")
	rootCmd.AddCommand(deleteCmd)
}
