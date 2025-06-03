package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type StatusBarModel struct {
	Width      int
	Styles     *Styles
	StatusText string
	ErrText    string
	StackCount int
	Running    int
}

func NewStatusBarModel(styles *Styles) StatusBarModel {
	return StatusBarModel{Styles: styles}
}

func (m StatusBarModel) View() string {
	if m.Width <= 0 {
		return ""
	}

	s := m.Styles

	// Keybind hints line
	hints := []string{
		s.StatusKey.Render("u") + s.StatusValue.Render(" up"),
		s.StatusKey.Render("d") + s.StatusValue.Render(" down"),
		s.StatusKey.Render("r") + s.StatusValue.Render(" restart"),
		s.StatusKey.Render("p") + s.StatusValue.Render(" pull"),
		s.StatusKey.Render("R") + s.StatusValue.Render(" recreate"),
		s.StatusKey.Render("e") + s.StatusValue.Render(" edit"),
		s.StatusKey.Render("l") + s.StatusValue.Render(" logs"),
		s.StatusKey.Render("s") + s.StatusValue.Render(" shell"),
		s.StatusKey.Render("/") + s.StatusValue.Render(" filter"),
		s.StatusKey.Render("?") + s.StatusValue.Render(" help"),
	}
	hintLine := s.StatusBar.Render(strings.Join(hints, "  "))

	// Status line
	left := ""
	if m.ErrText != "" {
		left = s.Error.Render(m.ErrText)
	} else if m.StatusText != "" {
		left = s.Dimmed.Render(m.StatusText)
	}

	right := s.Dimmed.Render(fmt.Sprintf("%d stacks │ %d running", m.StackCount, m.Running))

	gap := m.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	statusLine := left + strings.Repeat(" ", gap) + right

	return lipgloss.JoinVertical(lipgloss.Left, hintLine, statusLine)
}
