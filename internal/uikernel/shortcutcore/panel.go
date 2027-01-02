package shortcutcore

// PanelLink lets the settings panel configure a recorder without adding
// panel-specific options to standalone recorders.
type PanelLink[T any] struct{ panel Panel[T] }

func (l *PanelLink[T]) bindingPanel() *Panel[T] { return &l.panel }

// PanelFor returns the panel configuration attached to a recorder.
func PanelFor[T any](r interface{ bindingPanel() *Panel[T] }) *Panel[T] { return r.bindingPanel() }

// Panel connects a settings row to its recorder's conflict policy and reset flow.
type Panel[T any] struct {
	Trigger           T
	Enabled, Transfer bool
	RequestReset      func(RowReset)
	// First is the actual binding behind the latest aggregate lookup.
	First Conflict
}

// RowReset describes the target of a reset while its confirmation is open.
type RowReset struct {
	Scope string
	Valid func() bool
	// FocusKept reports whether focus still rests on the originating reset
	// control before transfer to the recorder trigger.
	FocusKept func() bool
	Confirm   func(confirmed Conflict, hasConflict bool)
}
