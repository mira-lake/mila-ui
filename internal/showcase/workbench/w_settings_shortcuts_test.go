package workbench

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestSettingsShortcutScopeAndRecorderLifetime(t *testing.T) {
	var state keybindings.State
	t.Cleanup(state.Close)
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	items := ui.NewSignalFunc([]keybindings.Item{{
		ID: "sidebar", Title: "Sidebar", Group: "view", Scope: "global", DefaultScope: "global",
		Chord: initial, Default: initial,
	}}, nil)
	scope := ui.NewSignal(shortcutScope{settings: true, editing: true})
	mounted := ui.NewSignal(true)
	var calls []string
	tt := newWorkbenchTester(t, func() {
		ui.Show(mounted, func() {
			bindWorkbenchShortcuts(&state, items.Get, scope.Get, func(id string) { calls = append(calls, id) })
			keybindings.Panel(&state, func() keybindings.Data {
				return keybindings.Data{
					Groups: []keybindings.Group{{ID: "view", Title: "View"}},
					Scopes: []keybindings.ScopeOption{{ID: "global", Label: "Global"}},
					Items:  items.Get(),
				}
			}, keybindings.Options{ReduceMotion: true, OnChordChange: func(id string, detail shortcut.ChangeDetail) {
				next := slices.Clone(items.Peek())
				next[0].Chord = detail.Current
				items.Set(next)
			}})
		})
	}, 920, 600)
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Key(ui.Cmd, ui.KeyB)
	if !slices.Equal(calls, []string{"sidebar", "sidebar"}) {
		t.Fatalf("primary shortcuts: %v", calls)
	}
	rec, ok := tt.AccessByRole(ui.RoleButton, "Sidebar: "+initial.Spoken(shortcut.PlatformAuto))
	if !ok {
		t.Fatalf("missing recorder: %v", tt.Texts())
	}
	tt.ClickAt(rec.Bounds.Center())
	if !state.Recorder("sidebar").Recording() {
		t.Fatal("recorder inactive")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	tt.Frame()
	if len(calls) != 2 || items.Peek()[0].Chord != shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyB) {
		t.Fatalf("capture calls=%v chord=%v", calls, items.Peek()[0].Chord)
	}
	tt.Key(ui.Ctrl, ui.KeyB)
	if len(calls) != 2 {
		t.Fatal("previous chord still registered")
	}
	next := slices.Clone(items.Peek())
	next[0].Scope = "workspace"
	items.Set(next)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	if len(calls) != 2 {
		t.Fatal("workspace binding escaped into settings")
	}
	scope.Set(shortcutScope{})
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	if len(calls) != 3 {
		t.Fatalf("rebound shortcut calls=%v", calls)
	}
	mounted.Set(false)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	if len(calls) != 3 {
		t.Fatal("shortcut survived unmount")
	}
}
