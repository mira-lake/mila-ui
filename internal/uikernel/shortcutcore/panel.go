package shortcutcore

// PanelLink lets the settings panel configure a recorder without adding
// panel-specific options to standalone recorders.
type PanelLink struct{ panel Panel }

func (l *PanelLink) bindingPanel() *Panel { return &l.panel }

func PanelFor(r interface{ bindingPanel() *Panel }) *Panel { return r.bindingPanel() }

type Panel struct {
	Enabled, Transfer, Multiple bool
	RequestReset                func(scope string, confirm func(Conflict))
}
