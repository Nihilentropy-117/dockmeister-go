package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nihiluis/dockmeister/internal/docker"
	"github.com/nihiluis/dockmeister/internal/stack"
	"github.com/nihiluis/dockmeister/internal/ui"
)

type Model struct {
	width  int
	height int

	theme  ui.Theme
	styles ui.Styles

	focus         FocusPanel
	activeOverlay Overlay

	stackList ui.StackListModel
	statusBar ui.StatusBarModel

	stackMgr      *stack.Manager
	composeClient *docker.ComposeClient
	keys          KeyMap
	ready         bool
	prevSelected  string
}

func New() Model {
	theme := ui.NewTheme(ui.ThemeGreenP1)
	styles := ui.NewStyles(theme)

	return Model{
		theme:         theme,
		styles:        styles,
		stackList:     ui.NewStackListModel(&styles),
		statusBar:     ui.NewStatusBarModel(&styles),
		composeClient: docker.NewComposeClient(),
		keys:          DefaultKeyMap(),
		focus:         FocusStackList,
	}
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		// Find stacks directory
		stacksDir := os.Getenv("DOCKMEISTER_STACKS")
		if stacksDir == "" {
			stacksDir = "./stacks"
		}

		// Create stacks dir if needed
		if _, err := os.Stat(stacksDir); os.IsNotExist(err) {
			// Try relative to executable
			exe, _ := os.Executable()
			if exe != "" {
				alt := filepath.Join(filepath.Dir(exe), "stacks")
				if _, err := os.Stat(alt); err == nil {
					stacksDir = alt
				}
			}
		}

		return initMsg{stacksDir: stacksDir}
	}
}

type initMsg struct {
	stacksDir string
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()
		m.ready = true
		return m, nil

	case initMsg:
		mgr, err := stack.NewManager(msg.stacksDir)
		if err != nil {
			m.statusBar.ErrText = fmt.Sprintf("Stack dir error: %v", err)
			return m, nil
		}
		m.stackMgr = mgr
		return m, m.loadStacks()

	case StacksLoadedMsg:
		if msg.Err != nil {
			m.statusBar.ErrText = fmt.Sprintf("Load error: %v", msg.Err)
		} else {
			stacks := m.stackMgr.GetStacks()
			stack.SortStacks(stacks)
			m.stackList.SetStacks(stacks)
			m.statusBar.StackCount = len(stacks)
			m.statusBar.ErrText = ""
			running := 0
			for _, s := range stacks {
				running += s.RunningCount()
			}
			m.statusBar.Running = running
		}
		return m, nil

	case ComposeActionDoneMsg:
		if msg.Err != nil {
			m.statusBar.ErrText = fmt.Sprintf("%s %s failed: %v", msg.Action, msg.StackName, msg.Err)
		} else {
			m.statusBar.StatusText = fmt.Sprintf("%s %s done (%s)", msg.Action, msg.StackName, msg.Duration)
			m.statusBar.ErrText = ""
		}
		// Reload stacks to refresh container states
		return m, m.loadStacks()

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
		if m.stackMgr != nil {
			m.stackMgr.Close()
		}
		return m, tea.Quit

	case key.Matches(msg, m.keys.ThemeToggle):
		m.theme = m.theme.Toggle()
		m.styles = ui.NewStyles(m.theme)
		m.stackList.Styles = &m.styles
		m.statusBar.Styles = &m.styles
		return m, nil

	case key.Matches(msg, m.keys.Tab):
		m.focus = (m.focus + 1) % 3
		return m, nil

	case key.Matches(msg, m.keys.Help):
		m.activeOverlay = OverlayHelp
		return m, nil

	case key.Matches(msg, m.keys.Escape):
		return m, nil

	case key.Matches(msg, m.keys.Favorite):
		if s := m.stackList.SelectedStack(); s != nil && m.stackMgr != nil {
			m.stackMgr.SetFavorite(s.Name, !s.Favorite)
			stacks := m.stackMgr.GetStacks()
			stack.SortStacks(stacks)
			m.stackList.SetStacks(stacks)
		}
		return m, nil

	case key.Matches(msg, m.keys.ToggleEnabled):
		if s := m.stackList.SelectedStack(); s != nil && m.stackMgr != nil {
			m.stackMgr.SetEnabled(s.Name, !s.Enabled)
			stacks := m.stackMgr.GetStacks()
			stack.SortStacks(stacks)
			m.stackList.SetStacks(stacks)
		}
		return m, nil

	case key.Matches(msg, m.keys.ComposeUp):
		return m, m.runComposeAction(docker.ActionUp)
	case key.Matches(msg, m.keys.ComposeDown):
		return m, m.runComposeAction(docker.ActionDown)
	case key.Matches(msg, m.keys.ComposeRestart):
		return m, m.runComposeAction(docker.ActionRestart)
	case key.Matches(msg, m.keys.ComposePull):
		return m, m.runComposeAction(docker.ActionPull)
	case key.Matches(msg, m.keys.ComposeRecreate):
		return m, m.runComposeAction(docker.ActionRecreate)

	case key.Matches(msg, m.keys.GlobalUp):
		return m, m.runGlobalAction(docker.ActionUp)
	case key.Matches(msg, m.keys.GlobalPull):
		return m, m.runGlobalAction(docker.ActionPull)
	case key.Matches(msg, m.keys.GlobalDown):
		return m, m.runGlobalAction(docker.ActionDown)
	}

	// Delegate to focused panel
	if m.focus == FocusStackList {
		var cmd tea.Cmd
		m.stackList, cmd = m.stackList.Update(msg, true)

		// Check if selection changed
		if sel := m.stackList.SelectedStack(); sel != nil && sel.Name != m.prevSelected {
			m.prevSelected = sel.Name
			m.statusBar.StatusText = sel.Name
		}
		return m, cmd
	}

	return m, nil
}

func (m Model) updateOverlay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape), key.Matches(msg, m.keys.Quit):
		if m.activeOverlay == OverlayNone {
			return m, tea.Quit
		}
		m.activeOverlay = OverlayNone
	}
	return m, nil
}

func (m Model) loadStacks() tea.Cmd {
	return func() tea.Msg {
		_, err := m.stackMgr.LoadStacks(context.Background())
		return StacksLoadedMsg{Err: err}
	}
}

func (m Model) runComposeAction(action docker.ComposeAction) tea.Cmd {
	s := m.stackList.SelectedStack()
	if s == nil {
		return nil
	}
	name := s.Name
	dir := s.Dir
	client := m.composeClient
	m.statusBar.StatusText = fmt.Sprintf("%s %s...", action, name)

	return func() tea.Msg {
		result := client.Run(context.Background(), dir, action)
		return ComposeActionDoneMsg{
			StackName: name,
			Action:    string(result.Action),
			Output:    result.Output,
			Err:       result.Err,
			Duration:  result.Duration.Round(100 * time.Millisecond).String(),
		}
	}
}

func (m Model) runGlobalAction(action docker.ComposeAction) tea.Cmd {
	if m.stackMgr == nil {
		return nil
	}
	stacks := m.stackMgr.GetStacks()
	client := m.composeClient

	var cmds []tea.Cmd
	for _, s := range stacks {
		if !s.Enabled {
			continue
		}
		name := s.Name
		dir := s.Dir
		cmds = append(cmds, func() tea.Msg {
			result := client.Run(context.Background(), dir, action)
			return ComposeActionDoneMsg{
				StackName: name,
				Action:    string(result.Action),
				Output:    result.Output,
				Err:       result.Err,
				Duration:  result.Duration.Round(100 * time.Millisecond).String(),
			}
		})
	}
	return tea.Batch(cmds...)
}

func (m *Model) recalcLayout() {
	m.statusBar.Width = m.width

	listW := m.width * 30 / 100
	if listW < 20 {
		listW = 20
	}
	if listW > 40 {
		listW = 40
	}

	statusH := 2
	availH := m.height - statusH - 4 // borders
	logH := availH * 30 / 100
	if logH < 5 {
		logH = 5
	}
	topH := availH - logH
	if topH < 3 {
		topH = 3
	}

	m.stackList.Width = listW - 2
	m.stackList.Height = topH - 2
}

func (m Model) View() string {
	if !m.ready {
		return ""
	}

	s := &m.styles

	statusH := 2
	availH := m.height - statusH - 4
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

	// Borders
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

	listInnerW := listW - 2
	listInnerH := topH - 2
	detailInnerW := detailW - 2
	detailInnerH := topH - 2
	logInnerW := m.width - 2
	logInnerH := logH - 2

	// Stack list panel
	listTitle := s.Title.Render(" STACKS ")
	listContent := m.stackList.View()
	listPanel := listBorder.
		Width(listInnerW).
		Height(listInnerH).
		Render(listTitle + "\n" + listContent)

	// Detail panel
	detailTitle := s.Title.Render(" DETAIL ")
	detailContent := s.Dimmed.Render("  Select a stack")
	if sel := m.stackList.SelectedStack(); sel != nil {
		detailContent = m.renderDetail(sel, detailInnerW, detailInnerH)
	}
	detailPanel := detailBorder.
		Width(detailInnerW).
		Height(detailInnerH).
		Render(detailTitle + "\n" + detailContent)

	// Log panel
	logTitle := s.Title.Render(" LOGS ")
	logContent := lipgloss.Place(logInnerW, logInnerH, lipgloss.Left, lipgloss.Top,
		s.Dimmed.Render("  No logs"))
	logPanel := logBorder.
		Width(logInnerW).
		Height(logInnerH).
		Render(logTitle + "\n" + logContent)

	topPanels := lipgloss.JoinHorizontal(lipgloss.Top, listPanel, detailPanel)
	main := lipgloss.JoinVertical(lipgloss.Left, topPanels, logPanel)
	statusView := m.statusBar.View()

	return lipgloss.JoinVertical(lipgloss.Left, main, statusView)
}

func (m Model) renderDetail(st *stack.Stack, w, h int) string {
	s := &m.styles

	var lines []string

	// Stack status line
	statusStr := "STOPPED"
	switch st.Status {
	case stack.StackRunning:
		statusStr = s.Running.Render("RUNNING")
	case stack.StackPartial:
		statusStr = s.Warning.Render("PARTIAL")
	case stack.StackStopped:
		statusStr = s.Stopped.Render("STOPPED")
	}

	header := fmt.Sprintf(" %s  %s  %d/%d containers",
		s.Title.Render(st.Name), statusStr,
		st.RunningCount(), len(st.Containers))
	lines = append(lines, header)
	lines = append(lines, "")

	if len(st.Containers) == 0 {
		lines = append(lines, s.Dimmed.Render("  No containers"))
	} else {
		// Container table header
		lines = append(lines, s.Dimmed.Render("  CONTAINER          STATUS      CPU    MEM      NET"))
		for _, c := range st.Containers {
			var indicator string
			switch c.Status {
			case stack.StatusRunning:
				indicator = s.Running.Render("●")
			case stack.StatusUnhealthy:
				indicator = s.Unhealthy.Render("◉")
			default:
				indicator = s.Stopped.Render("○")
			}

			name := c.Name
			if len(name) > 18 {
				name = name[:18]
			}

			cpu := fmt.Sprintf("%5.1f%%", c.CPUPercent)
			mem := formatBytes(c.MemUsage)
			net := fmt.Sprintf("%s/%s", formatBytes(c.NetRx), formatBytes(c.NetTx))

			line := fmt.Sprintf("  %s %-18s %-10s %s  %6s  %s",
				indicator, name, c.State, cpu, mem, net)
			lines = append(lines, s.Normal.Render(line))
		}
	}

	lines = append(lines, "")
	lines = append(lines, s.Dimmed.Render(fmt.Sprintf("  Dir: %s", st.Dir)))
	lines = append(lines, s.Dimmed.Render(fmt.Sprintf("  Compose: %s", st.ComposeFile)))

	// Ports
	for _, c := range st.Containers {
		for _, p := range c.Ports {
			lines = append(lines, s.Dimmed.Render(
				fmt.Sprintf("  Port: %d:%d/%s", p.HostPort, p.ContPort, p.Proto)))
		}
	}

	result := ""
	for i, line := range lines {
		if i >= h {
			break
		}
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

func formatBytes(b uint64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1fG", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0fM", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0fK", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%dB", b)
	}
}
