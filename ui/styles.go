package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Name       string
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Accent     lipgloss.Color
	Background lipgloss.Color
	Foreground lipgloss.Color
	Muted      lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
}

var Themes = map[string]Theme{
	"dracula": {
		Name:       "Dracula",
		Primary:    lipgloss.Color("#BD93F9"), // Purple
		Secondary:  lipgloss.Color("#8BE9FD"), // Cyan
		Accent:     lipgloss.Color("#FF79C6"), // Pink
		Background: lipgloss.Color("#282A36"),
		Foreground: lipgloss.Color("#F8F8F2"),
		Muted:      lipgloss.Color("#6272A4"),
		Success:    lipgloss.Color("#50FA7B"), // Green
		Warning:    lipgloss.Color("#FFB86C"), // Orange
	},
	"nord": {
		Name:       "Nord",
		Primary:    lipgloss.Color("#88C0D0"), // Frost Cyan
		Secondary:  lipgloss.Color("#81A1C1"),
		Accent:     lipgloss.Color("#B48EAD"), // Purple
		Background: lipgloss.Color("#2E3440"),
		Foreground: lipgloss.Color("#ECEFF4"),
		Muted:      lipgloss.Color("#4C566A"),
		Success:    lipgloss.Color("#A3BE8C"), // Green
		Warning:    lipgloss.Color("#EBCB8B"), // Yellow
	},
	"tokyo_night": {
		Name:       "Tokyo Night",
		Primary:    lipgloss.Color("#7AA2F7"), // Blue
		Secondary:  lipgloss.Color("#BB9AF7"), // Magenta
		Accent:     lipgloss.Color("#F7768E"), // Red/Pink
		Background: lipgloss.Color("#1A1B26"),
		Foreground: lipgloss.Color("#C0CAF5"),
		Muted:      lipgloss.Color("#565F89"),
		Success:    lipgloss.Color("#9ECE6A"), // Green
		Warning:    lipgloss.Color("#E0AF68"), // Yellow
	},
	"gruvbox": {
		Name:       "Gruvbox",
		Primary:    lipgloss.Color("#FE8019"), // Orange
		Secondary:  lipgloss.Color("#FABD2F"), // Yellow
		Accent:     lipgloss.Color("#FB4934"), // Red
		Background: lipgloss.Color("#282828"),
		Foreground: lipgloss.Color("#EBDBB2"),
		Muted:      lipgloss.Color("#928374"),
		Success:    lipgloss.Color("#B8BB26"), // Green
		Warning:    lipgloss.Color("#D3869B"), // Purple
	},
	"rose_pine": {
		Name:       "Rosé Pine",
		Primary:    lipgloss.Color("#EBBCBA"), // Rose
		Secondary:  lipgloss.Color("#9CCFD8"), // Foam
		Accent:     lipgloss.Color("#EB6F92"), // Love
		Background: lipgloss.Color("#191724"), // Base
		Foreground: lipgloss.Color("#E0DEF4"), // Text
		Muted:      lipgloss.Color("#908CAA"), // Muted
		Success:    lipgloss.Color("#31748F"), // Pine
		Warning:    lipgloss.Color("#F6C177"), // Gold
	},
	"rose_pine_moon": {
		Name:       "Rosé Pine Moon",
		Primary:    lipgloss.Color("#EA9A97"), // Rose
		Secondary:  lipgloss.Color("#9CCFD8"), // Foam
		Accent:     lipgloss.Color("#EB6F92"), // Love
		Background: lipgloss.Color("#232136"), // Base
		Foreground: lipgloss.Color("#E0DEF4"), // Text
		Muted:      lipgloss.Color("#908CAA"), // Muted
		Success:    lipgloss.Color("#3E8FB0"), // Pine
		Warning:    lipgloss.Color("#F6C177"), // Gold
	},
	"rose_pine_dawn": {
		Name:       "Rosé Pine Dawn",
		Primary:    lipgloss.Color("#D7827E"), // Rose
		Secondary:  lipgloss.Color("#56949F"), // Foam
		Accent:     lipgloss.Color("#B4637A"), // Love
		Background: lipgloss.Color("#FAF4ED"), // Base (Light)
		Foreground: lipgloss.Color("#575279"), // Text
		Muted:      lipgloss.Color("#797593"), // Muted
		Success:    lipgloss.Color("#286983"), // Pine
		Warning:    lipgloss.Color("#EA9D34"), // Gold
	},
	"default": {
		Name:       "Default Neon",
		Primary:    lipgloss.Color("#00E5FF"), // Neon Cyan
		Secondary:  lipgloss.Color("#7C4DFF"), // Neon Violet
		Accent:     lipgloss.Color("#FF4081"), // Pink
		Background: lipgloss.Color("#121212"),
		Foreground: lipgloss.Color("#FFFFFF"),
		Muted:      lipgloss.Color("#757575"),
		Success:    lipgloss.Color("#00E676"), // Bright Green
		Warning:    lipgloss.Color("#FFEA00"), // Yellow
	},
}

type Styles struct {
	Title        lipgloss.Style
	BadgeWork    lipgloss.Style
	BadgeShort   lipgloss.Style
	BadgeLong    lipgloss.Style
	BadgePaused  lipgloss.Style
	TimerDisplay lipgloss.Style
	CycleCounter lipgloss.Style
	HelpText     lipgloss.Style
	HelpKey      lipgloss.Style
	HelpDesc     lipgloss.Style
	Box          lipgloss.Style
	Theme        Theme
}

func MakeStyles(themeName string) Styles {
	theme, exists := Themes[themeName]
	if !exists {
		theme = Themes["dracula"]
	}

	return Styles{
		Theme: theme,

		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			MarginBottom(1),

		BadgeWork: lipgloss.NewStyle().
			Bold(true).
			Background(theme.Accent).
			Foreground(theme.Background).
			Padding(0, 1).
			MarginRight(1),

		BadgeShort: lipgloss.NewStyle().
			Bold(true).
			Background(theme.Secondary).
			Foreground(theme.Background).
			Padding(0, 1).
			MarginRight(1),

		BadgeLong: lipgloss.NewStyle().
			Bold(true).
			Background(theme.Primary).
			Foreground(theme.Background).
			Padding(0, 1).
			MarginRight(1),

		BadgePaused: lipgloss.NewStyle().
			Bold(true).
			Background(theme.Warning).
			Foreground(theme.Background).
			Padding(0, 1).
			MarginRight(1),

		TimerDisplay: lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Foreground).
			MarginTop(1).
			MarginBottom(1),

		CycleCounter: lipgloss.NewStyle().
			Foreground(theme.Success).
			Bold(true).
			MarginBottom(1),

		HelpText: lipgloss.NewStyle().
			Foreground(theme.Muted).
			MarginTop(1),

		HelpKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary),

		HelpDesc: lipgloss.NewStyle().
			Foreground(theme.Muted),

		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(1, 2).
			Align(lipgloss.Center),
	}
}

// FormatSpaceBetween distribui os itens igualmente ao longo de targetWidth (estilo Space-Between)
func FormatSpaceBetween(items []string, targetWidth int) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}

	totalItemWidth := 0
	for _, item := range items {
		totalItemWidth += lipgloss.Width(item)
	}

	totalSpace := targetWidth - totalItemWidth
	if totalSpace <= 0 {
		return strings.Join(items, " ")
	}

	gaps := len(items) - 1
	baseGap := totalSpace / gaps
	extra := totalSpace % gaps

	var sb strings.Builder
	for i, item := range items {
		sb.WriteString(item)
		if i < gaps {
			spaces := baseGap
			if i < extra {
				spaces++
			}
			sb.WriteString(strings.Repeat(" ", spaces))
		}
	}
	return sb.String()
}
