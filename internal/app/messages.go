package app

type FocusPanel int

const (
	FocusStackList FocusPanel = iota
	FocusDetail
	FocusLogs
)

type Overlay int

const (
	OverlayNone Overlay = iota
	OverlayHelp
	OverlayHistory
	OverlayPrune
	OverlayEditor
	OverlayConfirm
)

// ChangeFocusMsg switches keyboard focus between panels.
type ChangeFocusMsg struct {
	Panel FocusPanel
}

// ThemeToggledMsg signals the theme was changed.
type ThemeToggledMsg struct{}

// ErrorMsg wraps an error for display in the status bar.
type ErrorMsg struct {
	Err     error
	Context string
}

// StatusMsg sets a transient message in the status bar.
type StatusMsg struct {
	Text string
}

// StacksLoadedMsg is sent when initial stack discovery completes.
type StacksLoadedMsg struct {
	Err error
}

// StacksChangedMsg is sent when filesystem watcher detects changes.
type StacksChangedMsg struct{}

// StackSelectedMsg is sent when the selected stack changes.
type StackSelectedMsg struct {
	Name string
}

// ComposeActionDoneMsg is sent when a compose action completes.
type ComposeActionDoneMsg struct {
	StackName string
	Action    string
	Output    string
	Err       error
	Duration  string
}
