package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nihiluis/dockmeister/internal/stack"
)

type StackListModel struct {
	Styles   *Styles
	Width    int
	Height   int
	Stacks   []*stack.Stack
	cursor   int
	offset   int
	filter   string
	filtered []*stack.Stack
	filtering bool
}

func NewStackListModel(styles *Styles) StackListModel {
	return StackListModel{
		Styles: styles,
	}
}

func (m *StackListModel) SetStacks(stacks []*stack.Stack) {
	m.Stacks = stacks
	m.applyFilter()
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m *StackListModel) SelectedStack() *stack.Stack {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return nil
	}
	return m.filtered[m.cursor]
}

func (m *StackListModel) SelectedIndex() int {
	return m.cursor
}

func (m StackListModel) Update(msg tea.Msg, focused bool) (StackListModel, tea.Cmd) {
	if !focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if m.cursor > 0 {
				m.cursor--
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("/"))):
			m.filtering = true
			m.filter = ""
		case key.Matches(msg, key.NewBinding(key.WithKeys("G"))):
			m.cursor = max(0, len(m.filtered)-1)
			m.ensureVisible()
		case key.Matches(msg, key.NewBinding(key.WithKeys("g"))):
			m.cursor = 0
			m.ensureVisible()
		}
	}

	return m, nil
}

func (m *StackListModel) updateFilter(msg tea.KeyMsg) (StackListModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filtering = false
		m.filter = ""
		m.applyFilter()
	case "enter":
		m.filtering = false
	case "backspace":
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
			m.applyFilter()
		}
	default:
		if len(msg.String()) == 1 {
			m.filter += msg.String()
			m.applyFilter()
		}
	}
	return *m, nil
}

func (m *StackListModel) applyFilter() {
	if m.filter == "" {
		m.filtered = m.Stacks
		return
	}
	lower := strings.ToLower(m.filter)
	m.filtered = nil
	for _, s := range m.Stacks {
		if strings.Contains(strings.ToLower(s.Name), lower) {
			m.filtered = append(m.filtered, s)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m *StackListModel) ensureVisible() {
	visibleH := m.Height - 2 // leave room for title + filter
	if visibleH < 1 {
		visibleH = 1
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleH {
		m.offset = m.cursor - visibleH + 1
	}
}

func (m StackListModel) View() string {
	s := m.Styles

	var b strings.Builder

	visibleH := m.Height
	if visibleH < 1 {
		return ""
	}

	// Render items
	items := m.filtered
	lineCount := 0
	for i := m.offset; i < len(items) && lineCount < visibleH; i++ {
		st := items[i]
		selected := i == m.cursor

		// Status indicator
		var indicator string
		if st.HasUnhealthy() {
			indicator = s.Unhealthy.Render("◉")
		} else if st.Status == stack.StackRunning || st.Status == stack.StackPartial {
			indicator = s.Running.Render("●")
		} else {
			indicator = s.Stopped.Render("○")
		}

		// Name and count
		countStr := ""
		if len(st.Containers) > 0 {
			countStr = fmt.Sprintf(" (%d/%d)", st.RunningCount(), len(st.Containers))
		}
		name := st.Name + countStr

		// Favorite
		fav := ""
		if st.Favorite {
			fav = " ★"
		}

		// Update indicator
		upd := ""
		if st.UpdateAvail {
			upd = s.UpdateAvail.Render(" ⬆")
		}

		// Disabled styling
		line := fmt.Sprintf(" %s %s%s%s", indicator, name, fav, upd)

		if !st.Enabled {
			line = s.Dimmed.Render(line)
		} else if selected {
			line = s.Selected.Render(line)
		} else {
			line = s.Normal.Render(line)
		}

		// Pad to width
		lineWidth := lipgloss.Width(line)
		if lineWidth < m.Width {
			line += strings.Repeat(" ", m.Width-lineWidth)
		}

		b.WriteString(line)
		lineCount++
		if lineCount < visibleH {
			b.WriteByte('\n')
		}
	}

	// Fill remaining lines
	for lineCount < visibleH {
		b.WriteString(strings.Repeat(" ", m.Width))
		lineCount++
		if lineCount < visibleH {
			b.WriteByte('\n')
		}
	}

	result := b.String()

	// Filter prompt overlay
	if m.filtering {
		filterLine := s.Normal.Render("/ " + m.filter + "█")
		lines := strings.Split(result, "\n")
		if len(lines) > 0 {
			lines[len(lines)-1] = filterLine
		}
		result = strings.Join(lines, "\n")
	}

	return result
}
