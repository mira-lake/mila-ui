package toggle_test

import (
	"testing"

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

	for _, mode := range []string{"keep", "touch", "touchAllowed", "keepAllowed"} {
		t.Run(mode, func(t *testing.T) {
			keep := mode == "keep" || mode == "keepAllowed"
			allowed := mode == "touchAllowed" || mode == "keepAllowed"
			on, stop := ui.NewSignal(false), ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.TextInput(ui.NewSignal("edit")).Label("Editor")
					box := ui.Column()
					if keep {
						box.KeepFocus().IgnoreInput(stop)
					} else {
						box.Hidden(stop)
					}
					box.Children(func() {
						toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Sync")}).
							OnChange(func() { changes++ })
					})
				})
			}, testkit.WithSize(320, 180))
			h.MustFocus("Editor")
			r := h.MustAccessByRole(ui.RoleSwitch, "Sync").Bounds
			p, q := r.Center(), r.Center()
			q.X = r.X + r.W + 32
			if keep {
				h.Press(p, 0)
				h.MoveTo(q)
			} else {
				h.FingerDown(p)
				h.FingerMove(q)
			}
			if !h.Focused("Editor") || on.Peek() || changes != 0 {
				t.Fatal("invalid drag setup")
			}
			stop.Set(!allowed)
			if keep {
				h.Frame()
				h.Release(q)
			} else {
				h.FingerUp(q)
			}
			want := 0
			if allowed {
				want = 1
			}
			if on.Peek() != allowed || changes != want {
				t.Errorf("on=%v changes=%d want %d", on.Peek(), changes, want)
			}
		})
	}
}
