package app

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up              key.Binding
	Down            key.Binding
	Enter           key.Binding
	Tab             key.Binding
	ComposeUp       key.Binding
	ComposeDown     key.Binding
	ComposeRestart  key.Binding
	ComposePull     key.Binding
	ComposeRecreate key.Binding
	GlobalUp        key.Binding
	GlobalPull      key.Binding
	GlobalDown      key.Binding
	EditCompose     key.Binding
	EditEnv         key.Binding
	Logs            key.Binding
	LogSwitch       key.Binding
	Shell           key.Binding
	Favorite        key.Binding
	ToggleEnabled   key.Binding
	Filter          key.Binding
	ThemeToggle     key.Binding
	History         key.Binding
	Prune           key.Binding
	Help            key.Binding
	Quit            key.Binding
	Escape          key.Binding
	Number1         key.Binding
	Number2         key.Binding
	Number3         key.Binding
	Number4         key.Binding
	Number5         key.Binding
	Number6         key.Binding
	Number7         key.Binding
	Number8         key.Binding
	Number9         key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:              key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:            key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Enter:           key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		Tab:             key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "cycle panel")),
		ComposeUp:       key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "compose up")),
		ComposeDown:     key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "compose down")),
		ComposeRestart:  key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "restart")),
		ComposePull:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "pull")),
		ComposeRecreate: key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "recreate")),
		GlobalUp:        key.NewBinding(key.WithKeys("U"), key.WithHelp("U", "up all")),
		GlobalPull:      key.NewBinding(key.WithKeys("P"), key.WithHelp("P", "pull all")),
		GlobalDown:      key.NewBinding(key.WithKeys("D"), key.WithHelp("D", "down all")),
		EditCompose:     key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit compose")),
		EditEnv:         key.NewBinding(key.WithKeys("E"), key.WithHelp("E", "edit .env")),
		Logs:            key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "logs")),
		LogSwitch:       key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "switch log")),
		Shell:           key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "shell")),
		Favorite:        key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "favorite")),
		ToggleEnabled:   key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "enable/disable")),
		Filter:          key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		ThemeToggle:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "toggle theme")),
		History:         key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "history")),
		Prune:           key.NewBinding(key.WithKeys("ctrl+p"), key.WithHelp("ctrl+p", "prune")),
		Help:            key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:            key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Escape:          key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Number1:         key.NewBinding(key.WithKeys("1")),
		Number2:         key.NewBinding(key.WithKeys("2")),
		Number3:         key.NewBinding(key.WithKeys("3")),
		Number4:         key.NewBinding(key.WithKeys("4")),
		Number5:         key.NewBinding(key.WithKeys("5")),
		Number6:         key.NewBinding(key.WithKeys("6")),
		Number7:         key.NewBinding(key.WithKeys("7")),
		Number8:         key.NewBinding(key.WithKeys("8")),
		Number9:         key.NewBinding(key.WithKeys("9")),
	}
}
