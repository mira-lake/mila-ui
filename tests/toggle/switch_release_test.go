package toggle_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchRelease(t *testing.T) {
	for _, mode := range []string{"title", "save"} {
		t.Run(mode, func(t *testing.T) {
			on, ignore := ui.NewSignal(false), ui.NewSignal(false)
			f := settings.PreferenceField[bool]{
				Ref: settings.PreferenceRef{Target: "app", Window: "main", Scope: "user"},
				ID:  "notify", Known: true, StoredKnown: true,
			}
			t.Cleanup(f.Close)
			calls := 0
			label := prop.Str("Notifications")
			h := testkit.New(t, func() {
				ui.Column().IgnoreInput(ignore).Children(func() {
					if mode == "save" {
						settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{
							Title: label, Card: true, OnSave: func(settings.PreferenceChange) { calls++ },
						})
					} else {
						toggle.SwitchRow(on, toggle.SwitchRowOptions{Title: label, Card: true}).
							OnChange(func() { calls++ })
					}
				})
			}, testkit.WithSize(360, 180))
			r := h.MustAccessByRole(ui.RoleSwitch, "Notifications").Bounds
			p := r.Center()
			p.X = r.X + 28
			h.Press(p, 0)
			ignore.Set(true)
			h.Frame()
			h.Release(p)
			if id := f.PendingRequest().Request; on.Peek() || f.Value || calls != 0 || id != 0 {
				t.Errorf("on=%v field=%v calls=%d pending=%d", on.Peek(), f.Value, calls, id)
			}
			ignore.Set(false)
			h.Frame()
			h.ClickAt(p)
			if calls != 1 {
				t.Errorf("fresh title click got %d calls", calls)
			}
		})
	}
}

func TestUnfocusedSwitchGesture(t *testing.T) {
	for _, input := range []string{"keepFocus", "touch"} {
		for _, mode := range []string{"sibling", "nextRow", "clip", "scroll", "slop", "fast", "jump"} {
			t.Run(input+"/"+mode, func(t *testing.T) {
				on := ui.NewSignal(false)
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(12)).Children(func() {
						ui.TextInput(ui.NewSignal("edit")).Label("Editor")
						box := ui.Row()
						if mode == "scroll" {
							box = ui.ScrollView().Style(s.Size(64, 48))
						} else if mode == "clip" {
							box.Style(s.Size(64, 48), s.Overflow(s.Clip))
						}
						if input == "keepFocus" {
							box.KeepFocus()
						}
						box.Children(func() {
							b := toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Sync")}).
								OnChange(func() { changes++ })
							if mode == "slop" {
								b.Style(s.HitSlop(8))
							}
							if mode == "sibling" {
								ui.Text("Send notifications")
							}
							if mode == "scroll" {
								ui.Box().Style(s.Height(200))
							}
						})
						if mode == "nextRow" {
							ui.Button("Next").Style(s.Width(180))
						}
					})
				}, testkit.WithSize(320, 200))
				h.MustFocus("Editor")
				r := h.MustAccessByRole(ui.RoleSwitch, "Sync").Bounds
				p, q := r.Center(), r.Center()
				q.X = r.X + r.W + 36
				if mode == "slop" {
					p.X = r.X + r.W + 4
					q = p
				}
				if mode == "nextRow" {
					q = h.MustFind("Next").Center()
				}
				move, up := h.MoveTo, h.Release
				if input == "touch" {
					h.FingerDown(p)
					move, up = h.FingerMove, h.FingerUp
				} else {
					h.Press(p, 0)
				}
				if mode != "jump" && mode != "slop" {
					move(ui.Point{X: p.X + 14, Y: p.Y})
					if mode != "fast" {
						move(q)
					}
				}
				if !h.Focused("Editor") || on.Peek() || changes != 0 {
					t.Fatal("invalid press setup")
				}
				up(q)
				if !on.Peek() || changes != 1 {
					t.Errorf("on=%v changes=%d, want one toggle", on.Peek(), changes)
				}
			})
		}
	}
}
