package keybindings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestKeybindingsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := keybindings.NewState()
	t.Cleanup(st.Close)

	data := keybindings.Data{
		Groups: []keybindings.Group{
			{ID: "nav", Title: "Navigation"},
			{ID: "editor", Title: "Editor"},
		},
		Scopes: []keybindings.ScopeOption{
			{ID: "Always", Label: "Always", Description: "Active everywhere"},
			{ID: "editorFocus", Label: "editorFocus", Description: "Inside editor"},
		},
		Items: []keybindings.Item{
			{
				ID: "nav.palette", Group: "nav", Title: "Command Palette",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyK),
				Chord:   shortcut.NewChord(ui.Cmd, ui.KeyK),
			},
			{
				ID: "editor.find", Group: "editor", Title: "Find in File",
				DefaultScope: "editorFocus", Scope: "editorFocus",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyF),
				Chord:   shortcut.NewChord(ui.Cmd, ui.KeyF),
			},
		},
	}
	dataSig := ui.NewSignalFunc(data, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				keybindings.Panel(st, dataSig, keybindings.Options{
					OnChordChange: func(id string, detail shortcut.ChangeDetail) {
						cur := dataSig.Peek()
						for i := range cur.Items {
							if cur.Items[i].ID == id {
								cur.Items[i].Chord = detail.Current
							}
						}
						dataSig.Set(cur)
					},
					OnScopeChange: func(id, scope string) {
						cur := dataSig.Peek()
						for i := range cur.Items {
							if cur.Items[i].ID == id {
								cur.Items[i].Scope = scope
							}
						}
						dataSig.Set(cur)
					},
				}).Key("keybindings-idle")
			})
		})
	}, testkit.WithSize(760, 540))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger a chord update through host data and verify return to zero idle repaints.
	next := dataSig.Peek()
	next.Items = append([]keybindings.Item(nil), next.Items...)
	next.Items[0].Chord = shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyP)
	dataSig.Set(next)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Start active shortcut recording on a row, step frames, and verify clean unmount tears down capture and timers.
	if rec := st.Recorder("nav.palette"); rec != nil {
		rec.Start()
	}
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Close()
}
