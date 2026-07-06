package ui

import (
	"fmt"
	"strings"
	"time"

	"tui-pomodoro/config"
	"tui-pomodoro/notify"
	"tui-pomodoro/timer"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TickMsg time.Time

type ViewMode int

const (
	ViewModeMain ViewMode = iota
	ViewModeConfig
)

type MainModel struct {
	Timer       timer.Model
	Styles      Styles
	Progress    progress.Model
	ViewMode    ViewMode
	ConfigView  ConfigViewModel
	Width       int
	Height      int
	StatusMsg   string
	StatusTimer int
}

func NewMainModel(cfg config.Config) MainModel {
	styles := MakeStyles(cfg.Theme)
	prog := progress.New(
		progress.WithDefaultGradient(),
		progress.WithoutPercentage(),
	)

	return MainModel{
		Timer:      timer.NewModel(cfg),
		Styles:     styles,
		Progress:   prog,
		ViewMode:   ViewModeMain,
		ConfigView: NewConfigViewModel(cfg, styles),
	}
}

func (m MainModel) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case TickMsg:
		if m.Timer.State == timer.StateRunning {
			completedSession, ended := m.Timer.Tick()
			if ended {
				m.onSessionEnded(completedSession)
			}
		}
		if m.StatusTimer > 0 {
			m.StatusTimer--
			if m.StatusTimer == 0 {
				m.StatusMsg = ""
			}
		}
		cmds = append(cmds, tickCmd())

	case tea.KeyMsg:
		if m.ViewMode == ViewModeConfig {
			switch msg.String() {
			case "esc", "c", "q":
				m.ViewMode = ViewModeMain
				m.Timer.Config = m.ConfigView.Config
				_ = config.SaveConfig(m.ConfigView.Config)
				m.Styles = MakeStyles(m.ConfigView.Config.Theme)
				m.setStatus("Settings saved!")
			case "up", "k":
				m.ConfigView.PrevField()
			case "down", "j":
				m.ConfigView.NextField()
			case "left", "h":
				m.ConfigView.AdjustValue(-1)
			case "right", "l", "enter", " ":
				m.ConfigView.AdjustValue(1)
			}
			return m, tea.Batch(cmds...)
		}

		// Main View Keybindings
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case " ":
			m.Timer.TogglePause()
			if m.Timer.State == timer.StateRunning {
				m.setStatus("Timer running")
			} else {
				m.setStatus("Timer paused")
			}

		case "s": // Manual Short Break
			m.Timer.StartShortBreak()
			m.setStatus("Short Break started manually!")

		case "l": // Manual Long Break
			m.Timer.StartLongBreak()
			m.setStatus("Long Break started manually!")

		case "w": // Manual Focus / Work
			m.Timer.StartWork()
			m.setStatus("Focus session started manually!")

		case "n": // Skip
			completed, _ := m.Timer.Skip()
			m.setStatus(fmt.Sprintf("%s stage skipped", completed.String()))

		case "r": // Reset
			m.Timer.Reset()
			m.setStatus("Timer reset")

		case "+", "=":
			m.Timer.AdjustTime(60)
			m.setStatus("+1 minute added")

		case "-":
			m.Timer.AdjustTime(-60)
			m.setStatus("-1 minute removed")

		case "c":
			m.ConfigView = NewConfigViewModel(m.Timer.Config, m.Styles)
			m.ViewMode = ViewModeConfig
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *MainModel) setStatus(msg string) {
	m.StatusMsg = msg
	m.StatusTimer = 3
}

func (m *MainModel) onSessionEnded(session timer.SessionType) {
	var nextName string
	switch m.Timer.SessionType {
	case timer.SessionWork:
		nextName = "Focus Session"
	case timer.SessionShortBreak:
		nextName = "Short Break"
	case timer.SessionLongBreak:
		nextName = "Long Break"
	}

	title := "🍅 Pomodoro - Time Up!"
	message := fmt.Sprintf("%s completed! Next: %s", session.String(), nextName)

	if m.Timer.Config.NotificationEnable {
		notify.SendNotification(title, message, m.Timer.Config.SoundEnabled)
	} else if m.Timer.Config.SoundEnabled {
		notify.PlaySound()
	}
}

func (m MainModel) View() string {
	if m.ViewMode == ViewModeConfig {
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, m.ConfigView.View(m.Width))
	}

	// Dynamic responsiveness based on window width
	boxInnerWidth := m.Width - 12
	if boxInnerWidth < 58 {
		boxInnerWidth = 58
	}
	if boxInnerWidth > 76 {
		boxInnerWidth = 76
	}

	var sb strings.Builder

	// Header & Badge
	header := lipgloss.NewStyle().Bold(true).Foreground(m.Styles.Theme.Primary).Render("🍅 TUI POMODORO")
	var badge string

	if m.Timer.State == timer.StatePaused {
		badge = m.Styles.BadgePaused.Render("[ PAUSED ]")
	} else {
		switch m.Timer.SessionType {
		case timer.SessionWork:
			badge = m.Styles.BadgeWork.Render("[ FOCUS ]")
		case timer.SessionShortBreak:
			badge = m.Styles.BadgeShort.Render("[ SHORT BREAK ]")
		case timer.SessionLongBreak:
			badge = m.Styles.BadgeLong.Render("[ LONG BREAK ]")
		}
	}

	topBar := lipgloss.JoinHorizontal(lipgloss.Center, header, "  ", badge)
	sb.WriteString(lipgloss.NewStyle().Width(boxInnerWidth).Align(lipgloss.Center).Render(topBar) + "\n\n")

	// Cycle Counter
	dots := ""
	currentCycle := m.Timer.CurrentCycle()
	for i := 1; i <= m.Timer.Config.LongBreakInterval; i++ {
		if i < currentCycle {
			dots += "● "
		} else if i == currentCycle && m.Timer.SessionType == timer.SessionWork {
			dots += "◉ "
		} else {
			dots += "○ "
		}
	}
	cycleText := fmt.Sprintf("Cycle %d/%d   %s  (Completed: %d)",
		currentCycle,
		m.Timer.Config.LongBreakInterval,
		dots,
		m.Timer.CompletedWorkSessions,
	)
	renderedCycle := m.Styles.CycleCounter.Render(cycleText)
	sb.WriteString(lipgloss.NewStyle().Width(boxInnerWidth).Align(lipgloss.Center).Render(renderedCycle) + "\n\n")

	// Big ASCII Timer
	timeStr := m.Timer.FormatRemaining()
	bigTime := RenderBigTime(timeStr)
	sb.WriteString(lipgloss.NewStyle().Width(boxInnerWidth).Align(lipgloss.Center).Render(bigTime) + "\n\n")

	// Progress Bar (responsive length)
	percent := m.Timer.PercentComplete()
	barWidth := boxInnerWidth - 10
	if barWidth < 20 {
		barWidth = 20
	}
	progressBar := renderProgressBar(percent, barWidth, m.Styles.Theme)
	progressLine := fmt.Sprintf("%s  %.0f%%", progressBar, percent*100)
	sb.WriteString(lipgloss.NewStyle().Width(boxInnerWidth).Align(lipgloss.Center).Render(progressLine) + "\n\n")

	// Status Message Toast
	if m.StatusMsg != "" {
		statusStyle := lipgloss.NewStyle().Foreground(m.Styles.Theme.Accent).Italic(true)
		sb.WriteString(lipgloss.NewStyle().Width(boxInnerWidth).Align(lipgloss.Center).Render("⚡ "+statusStyle.Render(m.StatusMsg)) + "\n\n")
	} else {
		sb.WriteString("\n")
	}

	// Divider
	divider := lipgloss.NewStyle().Foreground(m.Styles.Theme.Muted).Render(strings.Repeat("─", boxInnerWidth))
	sb.WriteString(divider + "\n\n")

	// Equal Spacing (Space Between) Footer Legend - Standardized 2-Column Grid
	type ShortcutPair struct {
		label string
		key   string
	}

	shortcuts := []ShortcutPair{
		{"Start / Pause", "[Space]"},
		{"Short Break (Man.)", "[s]"},
		{"Long Break (Man.)", "[l]"},
		{"Focus Session (Man.)", "[w]"},
		{"Skip Stage", "[n]"},
		{"Reset Timer", "[r]"},
		{"Adjust Time", "[+/-]"},
		{"Settings Menu", "[c]"},
		{"Quit Application", "[q]"},
	}

	halfWidth := (boxInnerWidth - 4) / 2

	for i := 0; i < len(shortcuts); i += 2 {
		leftItem := shortcuts[i]
		leftStr := FormatSpaceBetween([]string{
			m.Styles.HelpDesc.Render(leftItem.label),
			m.Styles.HelpKey.Render(leftItem.key),
		}, halfWidth)

		var rightStr string
		if i+1 < len(shortcuts) {
			rightItem := shortcuts[i+1]
			rightStr = FormatSpaceBetween([]string{
				m.Styles.HelpDesc.Render(rightItem.label),
				m.Styles.HelpKey.Render(rightItem.key),
			}, halfWidth)
		}

		fullLine := FormatSpaceBetween([]string{leftStr, rightStr}, boxInnerWidth)
		sb.WriteString(fullLine + "\n")
	}

	boxStyle := m.Styles.Box.Width(boxInnerWidth + 4)
	content := boxStyle.Render(sb.String())

	if m.Width > 0 && m.Height > 0 {
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

func renderProgressBar(percent float64, width int, theme Theme) string {
	filledLen := int(percent * float64(width))
	if filledLen > width {
		filledLen = width
	}
	if filledLen < 0 {
		filledLen = 0
	}
	emptyLen := width - filledLen

	filledStyle := lipgloss.NewStyle().Foreground(theme.Primary).Bold(true)
	emptyStyle := lipgloss.NewStyle().Foreground(theme.Muted)

	filled := filledStyle.Render(strings.Repeat("█", filledLen))
	empty := emptyStyle.Render(strings.Repeat("░", emptyLen))

	return fmt.Sprintf("[%s%s]", filled, empty)
}
