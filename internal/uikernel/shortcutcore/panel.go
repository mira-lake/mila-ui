package shortcutcore

// PanelLink lets the settings panel configure a recorder without adding
// panel-specific options to standalone recorders.
type PanelLink struct{ panel Panel }

func (l *PanelLink) bindingPanel() *Panel { return &l.panel }

// PanelFor returns the panel configuration attached to a recorder.
func PanelFor(r interface{ bindingPanel() *Panel }) *Panel { return r.bindingPanel() }

// Panel connects a settings row to its recorder's conflict policy and reset flow.
type Panel struct {
	Enabled, Transfer bool
	RequestReset      func(RowReset)
}

// RowReset describes the target of a reset while its confirmation is open.
type RowReset struct {
	Scope   string
	Valid   func() bool
	Confirm func(Conflict)
}
