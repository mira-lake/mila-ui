// Package keybindingsexamples contains canonical, compilable Mila UI keybindings panel examples.
package keybindingsexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

// Host holds host-owned keybindings state and mutation handlers.
// Call Close when retiring the owning window or settings view.
type Host struct {
	Panel            keybindings.State
	Groups           []keybindings.Group
	Scopes           []keybindings.ScopeOption
	Items            *ui.Signal[[]keybindings.Item]
	ScopesOverlap    func(a, b string) bool
	ApplyChordChange func(id string, detail shortcut.ChangeDetail)
	ApplyScopeChange func(id, scope string)
	AddCustomBinding func(req keybindings.AddRequest) error
	ResetAll         func()
}

// Close releases retained keybindings panel state.
func (h *Host) Close() {
	h.Panel.Reset()
}

// Keybindings01 demonstrates a searchable, grouped keybindings settings panel with conflict replacement and custom bindings.
//
//mila:example Keybindings-01
func Keybindings01(host *Host) {
	// Retain host.Panel (keybindings.State) on the window model and call host.Panel.Reset() to clear transient state.
	// host.Items is a signal. Publish updated items in each host action.
	keybindings.Panel(&host.Panel, func() keybindings.Data {
		return keybindings.Data{
			Groups: host.Groups,
			Scopes: host.Scopes,
			Items:  host.Items.Get(),
		}
	}, keybindings.Options{
		Platform:          shortcut.PlatformAuto,
		ReplaceOnConflict: true,
		ScopesOverlap:     host.ScopesOverlap,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			host.ApplyChordChange(id, detail)
		},
		OnScopeChange: func(id, scope string) {
			host.ApplyScopeChange(id, scope)
		},
		OnAdd: func(req keybindings.AddRequest) error {
			return host.AddCustomBinding(req)
		},
		OnResetAll: host.ResetAll,
	})
}
