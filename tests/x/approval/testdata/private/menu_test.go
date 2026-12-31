package approval

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuOpensAfterRejectedPointer(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(false).OwnedWrite()
	var editor ui.TextAreaElement
	ime := &imeTracker{blocked: func(bool) bool { return false }}
	tt := ui.NewTester(func() {
		host := ui.Column()
		mount.ObserveInput(host, ime.observe)
		host.Children(func() {
			_, parts := button.SplitButton(open, "Reject", button.SplitOptions{MenuLabel: prop.Str("More")})
			g := decisionGuard{ime: ime, expanded: func() bool { return true }}
			g.mountMenu(parts, []MenuItem{{Label: "Stop", OnClick: func() { t.Fatal("unexpected decision") }}}, make(keyutil.Occurrences), new(ui.Element))
		})
	}, 400, 250)
	defer tt.Close()
	tt.Frame()
	arrow, ok := tt.Find("More")
	if !ok {
		t.Fatal("missing trigger")
	}
	p := arrow.Center()
	// An accessibility action opens the menu without a new pointer or key event.
	check := func(kind string) {
		t.Helper()
		if open.Peek() {
			t.Fatalf("%s opened menu", kind)
		}
		ime.owner = nil
		open.Set(true)
		tt.Frame()
		if !tt.HasText("Stop") {
			t.Errorf("%s blocked subsequent activation", kind)
		}
		open.Set(false)
		tt.Frame()
	}
	tt.RightClickAt(p)
	check("secondary click")
	ime.owner = &editor
	tt.ClickAt(p)
	check("composition")
	ime.owner = &editor
	tt.FingerDown(p)
	tt.FingerCancel()
	check("canceled touch")
	ime.owner = &editor
	tt.FingerDown(p)
	tt.FingerUp(p)
	check("touch during composition")
	tt.FingerDown(p)
	tt.FingerUp(p)
	if !tt.HasText("Stop") {
		t.Fatal("fresh touch failed to open menu")
	}
}

func TestDirectMenuItemActivation(t *testing.T) {
	for _, gesture := range []string{"secondary", "cancel", "padding", "item", "held-secondary"} {
		t.Run(gesture, func(t *testing.T) {
			ui.TakeTurn(t)
			open := ui.NewSignal(false).OwnedWrite()
			var c *ui.Context
			var arrow, label, panel, row ui.Element
			var hits int
			tt := ui.NewTester(func() {
				c = ui.Current()
				parts := ui.MenuBase(open)
				arrow = parts.Trigger.Style(s.Width(80), s.Height(32))
				g := decisionGuard{ime: &imeTracker{blocked: func(bool) bool { return false }}}
				mount.ObserveInput(arrow, g.ime.observe)
				parts.Popup(func(popup ui.Element) {
					// A label outside the observed panel activates the item
					// directly, without resetting the panel's pointer state.
					label = ui.Text("Activate")
					panel = ui.Column().Style(s.Padding(8))
					bindItem := g.menuBinder(parts, panel)
					panel.Children(func() {
						row = parts.Item().KeepOpen().Role(ui.RoleSwitch).LabelledBy(label).Style(s.Width(100), s.Height(32))
						bindItem(row, func() { hits++ })
					})
				})
			}, 400, 250)
			defer tt.Close()
			tt.Frame()
			if gesture == "held-secondary" {
				tt.PressButton(arrow.Bounds().Center(), 1, 1)
			}
			tt.Press(arrow.Bounds().Center(), 0)
			p := row.Bounds().Center()
			activate := func() { tt.ClickAt(label.Bounds().Center()) }
			switch gesture {
			case "secondary":
				tt.Release(arrow.Bounds().Center())
				c.Post(activate) // Run before callbacks posted by the release.
				tt.RightClickAt(p)
			case "cancel":
				tt.Release(arrow.Bounds().Center())
				tt.Press(label.Bounds().Center(), 0)
				tt.MoveTo(p)
				c.Post(activate)
				tt.CancelPress()
			case "padding":
				p.X = panel.Bounds().X + 2
				tt.MoveTo(p)
				c.Post(activate)
				tt.Release(p)
			case "item", "held-secondary":
				tt.MoveTo(p)
				if gesture == "held-secondary" {
					tt.ReleaseButton(p, 1)
				}
				tt.Release(p)
				if hits != 0 || !open.Peek() {
					t.Fatal("drag chose item")
				}
				activate()
			}
			if hits != 1 || open.Peek() {
				t.Fatalf("direct activation: decisions=%d open=%v", hits, open.Peek())
			}
		})
	}
}
