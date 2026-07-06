package ui

import (
	"fmt"
	"strings"

	"tui-pomodoro/config"

	"github.com/charmbracelet/lipgloss"
)

type ConfigField int

const (
	FieldWorkDuration ConfigField = iota
	FieldShortBreakDuration
	FieldLongBreakDuration
	FieldLongBreakInterval
	FieldAutoStartBreak
	FieldAutoStartWork
	FieldSoundEnabled
	FieldNotificationEnable
	FieldTheme
	FieldCount
)

var themeList = []string{
	"dracula",
	"nord",
	"tokyo_night",
	"gruvbox",
	"rose_pine",
	"rose_pine_moon",
	"rose_pine_dawn",
	"default",
}

type ConfigViewModel struct {
	Config   config.Config
	Selected ConfigField
	Styles   Styles
	Saved    bool
}

func NewConfigViewModel(cfg config.Config, styles Styles) ConfigViewModel {
	return ConfigViewModel{
		Config:   cfg,
		Selected: FieldWorkDuration,
		Styles:   styles,
	}
}

func (m *ConfigViewModel) NextField() {
	m.Selected = (m.Selected + 1) % FieldCount
}

func (m *ConfigViewModel) PrevField() {
	m.Selected = (m.Selected - 1 + FieldCount) % FieldCount
}

func (m *ConfigViewModel) AdjustValue(delta int) {
	switch m.Selected {
	case FieldWorkDuration:
		m.Config.WorkDuration += delta
		if m.Config.WorkDuration < 1 {
			m.Config.WorkDuration = 1
		}
	case FieldShortBreakDuration:
		m.Config.ShortBreakDuration += delta
		if m.Config.ShortBreakDuration < 1 {
			m.Config.ShortBreakDuration = 1
		}
	case FieldLongBreakDuration:
		m.Config.LongBreakDuration += delta
		if m.Config.LongBreakDuration < 1 {
			m.Config.LongBreakDuration = 1
		}
	case FieldLongBreakInterval:
		m.Config.LongBreakInterval += delta
		if m.Config.LongBreakInterval < 1 {
			m.Config.LongBreakInterval = 1
		}
	case FieldAutoStartBreak:
		m.Config.AutoStartBreak = !m.Config.AutoStartBreak
	case FieldAutoStartWork:
		m.Config.AutoStartWork = !m.Config.AutoStartWork
	case FieldSoundEnabled:
		m.Config.SoundEnabled = !m.Config.SoundEnabled
	case FieldNotificationEnable:
		m.Config.NotificationEnable = !m.Config.NotificationEnable
	case FieldTheme:
		idx := 0
		for i, t := range themeList {
			if t == m.Config.Theme {
				idx = i
				break
			}
		}
		if delta > 0 {
			idx = (idx + 1) % len(themeList)
		} else {
			idx = (idx - 1 + len(themeList)) % len(themeList)
		}
		m.Config.Theme = themeList[idx]
		m.Styles = MakeStyles(m.Config.Theme)
	}
}

func (m ConfigViewModel) View(containerWidth int) string {
	var sb strings.Builder

	innerWidth := containerWidth - 10
	if innerWidth < 48 {
		innerWidth = 48
	}
	if innerWidth > 72 {
		innerWidth = 72
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(m.Styles.Theme.Primary).
		MarginBottom(1)

	header := titleStyle.Render("⚙️  SETTINGS & PREFERENCES")
	sb.WriteString(lipgloss.NewStyle().Width(innerWidth).Align(lipgloss.Center).Render(header) + "\n\n")

	themeName := m.Config.Theme
	if t, exists := Themes[m.Config.Theme]; exists {
		themeName = t.Name
	}

	fields := []struct {
		field ConfigField
		label string
		value string
	}{
		{FieldWorkDuration, "Focus Duration", fmt.Sprintf("%d min", m.Config.WorkDuration)},
		{FieldShortBreakDuration, "Short Break", fmt.Sprintf("%d min", m.Config.ShortBreakDuration)},
		{FieldLongBreakDuration, "Long Break", fmt.Sprintf("%d min", m.Config.LongBreakDuration)},
		{FieldLongBreakInterval, "Long Break Interval", fmt.Sprintf("%d cycles", m.Config.LongBreakInterval)},
		{FieldAutoStartBreak, "Auto-start Breaks", formatBool(m.Config.AutoStartBreak)},
		{FieldAutoStartWork, "Auto-start Focus", formatBool(m.Config.AutoStartWork)},
		{FieldSoundEnabled, "Sound Effects", formatBool(m.Config.SoundEnabled)},
		{FieldNotificationEnable, "Desktop Notifications", formatBool(m.Config.NotificationEnable)},
		{FieldTheme, "Color Theme", themeName},
	}

	labelStyle := lipgloss.NewStyle().Foreground(m.Styles.Theme.Foreground)
	selectedLabelStyle := lipgloss.NewStyle().Bold(true).Foreground(m.Styles.Theme.Accent)
	valStyle := lipgloss.NewStyle().Foreground(m.Styles.Theme.Secondary)
	selectedValStyle := lipgloss.NewStyle().Bold(true).Foreground(m.Styles.Theme.Primary)
	cursorStyle := lipgloss.NewStyle().Foreground(m.Styles.Theme.Accent).Bold(true)

	for _, f := range fields {
		isSel := (f.field == m.Selected)
		cursor := "  "
		if isSel {
			cursor = cursorStyle.Render("▶ ")
		}

		var leftPart string
		if isSel {
			leftPart = cursor + selectedLabelStyle.Render(f.label)
		} else {
			leftPart = cursor + labelStyle.Render(f.label)
		}

		var rightPart string
		if isSel {
			rightPart = selectedValStyle.Render(fmt.Sprintf("◄ %s ►", f.value))
		} else {
			rightPart = valStyle.Render(fmt.Sprintf("  %s  ", f.value))
		}

		rowLine := FormatSpaceBetween([]string{leftPart, rightPart}, innerWidth)
		sb.WriteString(rowLine + "\n")
	}

	divider := lipgloss.NewStyle().Foreground(m.Styles.Theme.Muted).Render(strings.Repeat("─", innerWidth))
	sb.WriteString("\n" + divider + "\n")

	helpItems := []string{
		m.Styles.HelpKey.Render("[↑/↓]") + " " + m.Styles.HelpDesc.Render("Navigate"),
		m.Styles.HelpKey.Render("[←/→]") + " " + m.Styles.HelpDesc.Render("Change"),
		m.Styles.HelpKey.Render("[Esc/c]") + " " + m.Styles.HelpDesc.Render("Save & Exit"),
	}
	sb.WriteString(FormatSpaceBetween(helpItems, innerWidth) + "\n")

	return m.Styles.Box.Width(innerWidth + 4).Render(sb.String())
}

func formatBool(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}
