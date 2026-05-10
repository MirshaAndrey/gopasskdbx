package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"gopasskdbx/internal/db"
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	uiTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	uiCountStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	uiSepStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("237"))
	uiSelectedStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("14")).
			PaddingLeft(1).PaddingRight(1)
	uiNormalStyle   = lipgloss.NewStyle().PaddingLeft(2)
	uiDimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	uiLabelStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	uiValueStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	uiPasswordStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))
	uiMaskedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	uiHintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	uiSuccessStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	uiErrorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

// ── TUI states ────────────────────────────────────────────────────────────────

type uiState int

const (
	stateList   uiState = iota // browsing / searching
	stateDetail                // viewing a single entry
)

// ── Async messages ────────────────────────────────────────────────────────────

type clearMsgCmd struct{}

func schedClear(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(_ time.Time) tea.Msg { return clearMsgCmd{} })
}

// ── Model ─────────────────────────────────────────────────────────────────────

type detailView struct {
	match    db.Match
	revealed bool
}

type uiModel struct {
	database   *db.DB
	allMatches []db.Match // full list, never mutated
	filtered   []db.Match // current filtered view
	cursor     int
	search     textinput.Model

	state  uiState
	detail detailView

	message   string
	msgIsOK   bool
	width     int
	height    int
}

func newUIModel(database *db.DB) uiModel {
	ti := textinput.New()
	ti.Placeholder = "Поиск…"
	ti.Focus()
	ti.CharLimit = 64
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))

	all := database.AllMatches()
	return uiModel{
		database:   database,
		allMatches: all,
		filtered:   all,
		search:     ti,
	}
}

// ── tea.Model interface ───────────────────────────────────────────────────────

func (m uiModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case clearMsgCmd:
		m.message = ""
		return m, nil

	case tea.KeyMsg:
		if m.state == stateDetail {
			return m.updateDetail(msg)
		}
		return m.updateList(msg)
	}

	// Forward non-key messages to textinput (e.g. blink ticks)
	if m.state == stateList {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
	}
	return m, nil
}

// ── List state ────────────────────────────────────────────────────────────────

func (m uiModel) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {

	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		if m.search.Value() == "" {
			return m, tea.Quit
		}
		m.search.Reset()
		m.filtered = m.allMatches
		m.cursor = 0
		return m, nil

	case "up", "ctrl+p":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "down", "ctrl+n":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
		return m, nil

	case "enter":
		if len(m.filtered) == 0 {
			return m, nil
		}
		m.detail = detailView{match: m.filtered[m.cursor]}
		m.state = stateDetail
		m.message = ""
		return m, nil
	}

	// All other keys go to the search input
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)

	q := m.search.Value()
	m.filtered = db.FuzzyFindEntries(m.allMatches, q)
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
	return m, cmd
}

// ── Detail state ──────────────────────────────────────────────────────────────

func (m uiModel) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {

	case "ctrl+c", "q":
		return m, tea.Quit

	case "esc", "backspace":
		m.state = stateList
		m.detail = detailView{}
		m.message = ""
		return m, nil

	case "r":
		m.detail.revealed = !m.detail.revealed
		return m, nil

	case "c":
		pass := m.detail.match.Entry.GetPassword()
		if err := clipboard.WriteAll(pass); err != nil {
			m.message = "Ошибка буфера обмена"
			m.msgIsOK = false
		} else {
			m.message = "✓ Пароль скопирован!"
			m.msgIsOK = true
		}
		return m, schedClear(3 * time.Second)
	}
	return m, nil
}

// ── Views ─────────────────────────────────────────────────────────────────────

func (m uiModel) View() string {
	if m.state == stateDetail {
		return m.viewDetail()
	}
	return m.viewList()
}

func uiSep(width int) string {
	if width < 4 {
		width = 60
	}
	return uiSepStyle.Render(strings.Repeat("─", width))
}

func (m uiModel) viewList() string {
	var b strings.Builder

	// ── Header ───────────────────────────────────────────────────────────
	b.WriteString("\n ")
	b.WriteString(uiTitleStyle.Render("🔐 GoPassKDBX"))
	b.WriteString("  ")
	b.WriteString(uiCountStyle.Render(fmt.Sprintf("%d записей", len(m.allMatches))))
	b.WriteString("\n")
	b.WriteString(uiSep(m.width))
	b.WriteString("\n")

	// ── Search box ───────────────────────────────────────────────────────
	b.WriteString(" " + m.search.View() + "\n")
	b.WriteString(uiSep(m.width))
	b.WriteString("\n")

	// ── Entry list with scrolling ─────────────────────────────────────
	headerLines := 5 // title, sep, search, sep, footer+message
	maxVisible := m.height - headerLines
	if maxVisible < 3 {
		maxVisible = 3
	}

	if len(m.filtered) == 0 {
		b.WriteString(uiDimStyle.Render("  Ничего не найдено"))
		b.WriteString("\n")
	} else {
		start := 0
		if m.cursor >= maxVisible {
			start = m.cursor - maxVisible + 1
		}
		end := start + maxVisible
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		// Scroll indicator at top
		if start > 0 {
			b.WriteString(uiDimStyle.Render(fmt.Sprintf("  ↑ ещё %d", start)))
			b.WriteString("\n")
		}

		w := m.width
		if w < 20 {
			w = 80
		}
		colTitle := (w - 4) * 4 / 10
		colUser := (w - 4) * 5 / 10

		for i := start; i < end; i++ {
			match := m.filtered[i]
			title := truncate(match.Entry.GetTitle(), colTitle)
			user := truncate(match.Entry.GetContent("UserName"), colUser)

			if i == m.cursor {
				line := fmt.Sprintf("▶ %-*s  %-*s", colTitle, title, colUser, user)
				b.WriteString(uiSelectedStyle.Render(line))
			} else {
				line := fmt.Sprintf("  %-*s  %s", colTitle, title, uiDimStyle.Render(user))
				b.WriteString(uiNormalStyle.Render(line))
			}
			b.WriteString("\n")
		}

		// Scroll indicator at bottom
		if end < len(m.filtered) {
			b.WriteString(uiDimStyle.Render(fmt.Sprintf("  ↓ ещё %d", len(m.filtered)-end)))
			b.WriteString("\n")
		}
	}

	// ── Footer ───────────────────────────────────────────────────────────
	b.WriteString(uiSep(m.width))
	b.WriteString("\n")
	if m.message != "" {
		if m.msgIsOK {
			b.WriteString(uiSuccessStyle.Render(" "+m.message))
		} else {
			b.WriteString(uiErrorStyle.Render(" "+m.message))
		}
	} else {
		hints := "↑↓ навигация  •  Enter детали  •  Esc выход / сброс поиска"
		b.WriteString(uiHintStyle.Render(" " + hints))
	}
	b.WriteString("\n")

	return b.String()
}

func (m uiModel) viewDetail() string {
	var b strings.Builder
	entry := m.detail.match.Entry

	b.WriteString("\n ")
	b.WriteString(uiTitleStyle.Render("🔐 GoPassKDBX"))
	b.WriteString("\n")
	b.WriteString(uiSep(m.width))
	b.WriteString("\n\n")

	// ── Fields ───────────────────────────────────────────────────────────
	b.WriteString(uiLabelStyle.Render("  Сервис:  "))
	b.WriteString(uiValueStyle.Render(entry.GetTitle()))
	b.WriteString("\n\n")

	b.WriteString(uiLabelStyle.Render("  Логин:   "))
	b.WriteString(uiValueStyle.Render(entry.GetContent("UserName")))
	b.WriteString("\n\n")

	b.WriteString(uiLabelStyle.Render("  Пароль:  "))
	if m.detail.revealed {
		b.WriteString(uiPasswordStyle.Render(entry.GetPassword()))
		b.WriteString("  ")
		b.WriteString(uiDimStyle.Render("r — скрыть"))
	} else {
		masked := strings.Repeat("●", len([]rune(entry.GetPassword())))
		b.WriteString(uiMaskedStyle.Render(masked))
		b.WriteString("  ")
		b.WriteString(uiDimStyle.Render("r — показать"))
	}
	b.WriteString("\n\n")

	// ── Footer ───────────────────────────────────────────────────────────
	b.WriteString(uiSep(m.width))
	b.WriteString("\n")
	if m.message != "" {
		if m.msgIsOK {
			b.WriteString(uiSuccessStyle.Render(" " + m.message))
		} else {
			b.WriteString(uiErrorStyle.Render(" " + m.message))
		}
	} else {
		hints := "r показать/скрыть  •  c копировать  •  Esc назад  •  q выход"
		b.WriteString(uiHintStyle.Render(" " + hints))
	}
	b.WriteString("\n")

	return b.String()
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen < 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-1]) + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ── Command ───────────────────────────────────────────────────────────────────

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Интерактивный TUI с fuzzy-поиском",
	Long: `Открывает полноэкранный интерактивный интерфейс.

Управление в списке:
  Печать     — fuzzy-поиск по мере набора
  ↑ / ↓      — навигация (или Ctrl+P / Ctrl+N)
  Enter      — открыть детали записи
  Esc        — сбросить поиск / выйти

Управление в деталях:
  r          — показать / скрыть пароль
  c          — скопировать пароль в буфер
  Esc        — вернуться в список
  q / Ctrl+C — выйти`,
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

		p := tea.NewProgram(
			newUIModel(database),
			tea.WithAltScreen(),       // full-screen, restores terminal on exit
			tea.WithMouseCellMotion(), // optional mouse support
		)
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка TUI: %v\n", err)
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(uiCmd)
}
