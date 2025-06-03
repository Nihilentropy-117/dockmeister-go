package app

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nihiluis/dockmeister/internal/ui"
)

type Model struct {
	width  int
	height int

	theme  ui.Theme
	styles ui.Styles

	focus         FocusPanel
	activeOverlay Overlay

	statusBar ui.StatusBarModel

	keys KeyMap

	ready bool
}

func New() Model {
	theme := ui.NewTheme(ui.ThemeGreenP1)
	styles := ui.NewStyles(theme)

	return Model{
		theme:     theme,
		styles:    styles,
		statusBar: ui.NewStatusBarModel(&styles),
		keys:      DefaultKeyMap(),
		focus:     FocusStackList,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		if m.activeOverlay != OverlayNone {
			return m.updateOverlay(msg)
		}
		return m.updateKeys(msg)
	}

	return m, nil
}

func (m Model) updateKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.ThemeToggle):
		m.theme = m.theme.Toggle()
		m.styles = ui.NewStyles(m.theme)
		m.statusBar.Styles = &m.styles
		return m, nil

	case key.Matches(msg, m.keys.Tab):
		m.focus = (m.focus + 1) % 3
		return m, nil

	case key.Matches(msg, m.keys.Help):
		m.activeOverlay = OverlayHelp
		return m, nil

	case key.Matches(msg, m.keys.Escape):
		m.activeOverlay = OverlayNone
		return m, nil
	}

	return m, nil
}

func (m Model) updateOverlay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape), key.Matches(msg, m.keys.Quit):
		m.activeOverlay = OverlayNone
	}
	return m, nil
}

func (m *Model) recalcLayout() {
	m.statusBar.Width = m.width
}

func (m Model) View() string {
	if !m.ready {
		return ""
	}

	s := &m.styles

	// Calculate panel dimensions
	statusH := 2
	availH := m.height - statusH - 2 // 2 for top border
	if availH < 1 {
		availH = 1
	}

	logH := availH * 30 / 100
	if logH < 5 {
		logH = 5
	}
	topH := availH - logH
	if topH < 3 {
		topH = 3
	}

	listW := m.width * 30 / 100
	if listW < 20 {
		listW = 20
	}
	if listW > 40 {
		listW = 40
	}
	detailW := m.width - listW

	// Determine which borders are active
	listBorder := s.InactiveBorder
	detailBorder := s.InactiveBorder
	logBorder := s.InactiveBorder
	switch m.focus {
	case FocusStackList:
		listBorder = s.ActiveBorder
	case FocusDetail:
		detailBorder = s.ActiveBorder
	case FocusLogs:
		logBorder = s.ActiveBorder
	}

	// Build stack list panel
	listInnerW := listW - 2 // border
	listInnerH := topH - 2
	if listInnerW < 1 {
		listInnerW = 1
	}
	if listInnerH < 1 {
		listInnerH = 1
	}
	listTitle := s.Title.Render(" STACKS ")
	listContent := lipgloss.Place(listInnerW, listInnerH, lipgloss.Left, lipgloss.Top,
		s.Dimmed.Render("  No stacks found"))
	listPanel := listBorder.
		Width(listInnerW).
		Height(listInnerH).
		Render(listTitle + "\n" + listContent)

	// Build detail panel
	detailInnerW := detailW - 2
	detailInnerH := topH - 2
	if detailInnerW < 1 {
		detailInnerW = 1
	}
	if detailInnerH < 1 {
		detailInnerH = 1
	}
	detailTitle := s.Title.Render(" DETAIL ")
	detailContent := lipgloss.Place(detailInnerW, detailInnerH, lipgloss.Left, lipgloss.Top,
		s.Dimmed.Render("  Select a stack"))
	detailPanel := detailBorder.
		Width(detailInnerW).
		Height(detailInnerH).
		Render(detailTitle + "\n" + detailContent)

	// Build log panel
	logInnerW := m.width - 2
	logInnerH := logH - 2
	if logInnerW < 1 {
		logInnerW = 1
	}
	if logInnerH < 1 {
		logInnerH = 1
	}
	logTitle := s.Title.Render(" LOGS ")
	logContent := lipgloss.Place(logInnerW, logInnerH, lipgloss.Left, lipgloss.Top,
		s.Dimmed.Render("  No logs"))
	logPanel := logBorder.
		Width(logInnerW).
		Height(logInnerH).
		Render(logTitle + "\n" + logContent)

	// Compose layout
	topPanels := lipgloss.JoinHorizontal(lipgloss.Top, listPanel, detailPanel)
	main := lipgloss.JoinVertical(lipgloss.Left, topPanels, logPanel)

	// Status bar
	statusView := m.statusBar.View()

	return lipgloss.JoinVertical(lipgloss.Left, main, statusView)
}
