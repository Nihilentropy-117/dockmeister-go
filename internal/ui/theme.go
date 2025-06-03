package ui

import "github.com/charmbracelet/lipgloss"

type ThemeMode int

const (
	ThemeGreenP1 ThemeMode = iota
	ThemeAmberP3
)

type Theme struct {
	Mode      ThemeMode
	BG        lipgloss.Color
	Primary   lipgloss.Color
	Dim       lipgloss.Color
	Borders   lipgloss.Color
	Selection lipgloss.Color
	Error     lipgloss.Color
	Warning   lipgloss.Color
}

type Styles struct {
	Theme Theme

	// Panel frames
	ActiveBorder   lipgloss.Style
	InactiveBorder lipgloss.Style

	// Text
	Title    lipgloss.Style
	Normal   lipgloss.Style
	Dimmed   lipgloss.Style
	Selected lipgloss.Style
	Error    lipgloss.Style
	Warning  lipgloss.Style

	// Status indicators
	Running     lipgloss.Style
	Stopped     lipgloss.Style
	Unhealthy   lipgloss.Style
	UpdateAvail lipgloss.Style

	// Status bar
	StatusBar   lipgloss.Style
	StatusKey   lipgloss.Style
	StatusValue lipgloss.Style
}

func NewTheme(mode ThemeMode) Theme {
	switch mode {
	case ThemeAmberP3:
		return Theme{
			Mode:      ThemeAmberP3,
			BG:        lipgloss.Color("#050400"),
			Primary:   lipgloss.Color("#ffaa00"),
			Dim:       lipgloss.Color("#8c5e00"),
			Borders:   lipgloss.Color("#4d3600"),
			Selection: lipgloss.Color("#2b1e00"),
			Error:     lipgloss.Color("#ff3333"),
			Warning:   lipgloss.Color("#ff6600"),
		}
	default:
		return Theme{
			Mode:      ThemeGreenP1,
			BG:        lipgloss.Color("#050505"),
			Primary:   lipgloss.Color("#33ff33"),
			Dim:       lipgloss.Color("#1a8c1a"),
			Borders:   lipgloss.Color("#0d4d0d"),
			Selection: lipgloss.Color("#0d2b0d"),
			Error:     lipgloss.Color("#ff3333"),
			Warning:   lipgloss.Color("#ffaa00"),
		}
	}
}

func (t Theme) Toggle() Theme {
	if t.Mode == ThemeGreenP1 {
		return NewTheme(ThemeAmberP3)
	}
	return NewTheme(ThemeGreenP1)
}

func NewStyles(t Theme) Styles {
	border := lipgloss.NormalBorder()

	s := Styles{Theme: t}

	s.ActiveBorder = lipgloss.NewStyle().
		Border(border).
		BorderForeground(t.Primary).
		Background(t.BG)

	s.InactiveBorder = lipgloss.NewStyle().
		Border(border).
		BorderForeground(t.Borders).
		Background(t.BG)

	s.Title = lipgloss.NewStyle().
		Foreground(t.Primary).
		Background(t.BG).
		Bold(true)

	s.Normal = lipgloss.NewStyle().
		Foreground(t.Primary).
		Background(t.BG)

	s.Dimmed = lipgloss.NewStyle().
		Foreground(t.Dim).
		Background(t.BG)

	s.Selected = lipgloss.NewStyle().
		Foreground(t.Primary).
		Background(t.Selection).
		Bold(true)

	s.Error = lipgloss.NewStyle().
		Foreground(t.Error).
		Background(t.BG)

	s.Warning = lipgloss.NewStyle().
		Foreground(t.Warning).
		Background(t.BG)

	s.Running = lipgloss.NewStyle().
		Foreground(t.Primary).
		Background(t.BG)

	s.Stopped = lipgloss.NewStyle().
		Foreground(t.Dim).
		Background(t.BG)

	s.Unhealthy = lipgloss.NewStyle().
		Foreground(t.Error).
		Background(t.BG)

	s.UpdateAvail = lipgloss.NewStyle().
		Foreground(t.Warning).
		Background(t.BG)

	s.StatusBar = lipgloss.NewStyle().
		Foreground(t.Dim).
		Background(t.BG)

	s.StatusKey = lipgloss.NewStyle().
		Foreground(t.Primary).
		Background(t.BG).
		Bold(true)

	s.StatusValue = lipgloss.NewStyle().
		Foreground(t.Dim).
		Background(t.BG)

	return s
}
