package approval

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func menuTester(scroll bool, content func()) *ui.Tester {
	return ui.NewTester(func() {
		if scroll {
			ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
				ui.Column().Style(s.Height(800)).Children(content)
			})
		} else {
			ui.Column().Children(content)
		}
	}, 400, 250)
}

func TestDirectActionActivation(t *testing.T) {
	ui.TakeTurn(t)
	var label, b ui.Element
	var hits int
	ime := &imeTracker{blocked: func(bool) bool { return false }}
	tt := menuTester(false, func() {
		// A switch label invokes the same native activation as assistive
		// press without sending pointer events to the button.
		label = ui.Text("Activate")
		b = button.Button("Allow", button.Options{}).Role(ui.RoleSwitch).LabelledBy(label)
		g := decisionGuard{ime: ime}
		g.bind(b, nil, func() { hits++ })
	})
	defer tt.Close()
	tt.Frame()
	ime.owner = new(ui.TextAreaElement)
	tt.ClickAt(label.Bounds().Center())
	if hits != 0 {
		t.Fatal("assistive press approved during composition")
	}
	if !b.Focused() {
		t.Fatal("label did not focus the decision")
	}
	tt.Key(0, ui.KeyEnter)
	if hits != 0 {
		t.Fatal("focused Enter approved during composition")
	}
	ime.owner = nil
	tt.ClickAt(label.Bounds().Center())
	if hits != 1 {
		t.Fatalf("assistive press fired %d times, want 1", hits)
	}
}

func TestDirectMenuActivation(t *testing.T) {
	for _, layout := range []string{"plain", "scroll"} {
		t.Run(layout, func(t *testing.T) {
			ui.TakeTurn(t)
			open := ui.NewSignal(false).OwnedWrite()
			var triggerLabel, itemLabel, row ui.Element
			var blocked bool
			var hits int
			ime := &imeTracker{blocked: func(bool) bool { return blocked }}
			g := decisionGuard{ime: ime, expanded: func() bool { return true }}
			tt := menuTester(layout == "scroll", func() {
				// External labels use the same native direct activation as
				// assistive press without sending input to the target.
				triggerLabel = ui.Text("Open")
				parts := ui.MenuBase(open)
				parts.Trigger.Role(ui.RoleSwitch).LabelledBy(triggerLabel).Style(s.Width(80), s.Height(32))
				parts.Popup(func(ui.Element) {
					itemLabel = ui.Text("Activate")
					panel := ui.Column()
					bind := g.menuBinder(parts, panel)
					panel.Children(func() {
						row = parts.Item().KeepOpen().Role(ui.RoleSwitch).LabelledBy(itemLabel).Style(s.Width(100), s.Height(32))
						bind(row, func() { hits++ })
					})
				})
			})
			defer tt.Close()
			tt.Frame()
			tt.ClickAt(triggerLabel.Bounds().Center())
			if !open.Peek() {
				t.Fatal("direct activation did not open menu")
			}
			for _, reason := range []string{"composition", "host"} {
				if reason == "composition" {
					ime.owner = new(ui.TextAreaElement)
				} else {
					blocked = true
				}
				tt.ClickAt(row.Bounds().Center())
				tt.ClickAt(itemLabel.Bounds().Center())
				if hits != 0 || !open.Peek() {
					t.Fatalf("%s: decisions=%d open=%v", reason, hits, open.Peek())
				}
				ime.owner, blocked = nil, false
			}
			tt.RightClickAt(row.Bounds().Center())
			tt.ClickAt(itemLabel.Bounds().Center())
			if hits != 1 || open.Peek() {
				t.Fatalf("direct activation: decisions=%d open=%v", hits, open.Peek())
			}
		})
	}
}

func TestMenuTriggerActivation(t *testing.T) {
	for _, layout := range []string{"plain", "scroll"} {
		t.Run(layout, func(t *testing.T) {
			ui.TakeTurn(t)
			open := ui.NewSignal(false).OwnedWrite()
			var label, arrow ui.Element
			ime := &imeTracker{blocked: func(bool) bool { return false }}
			tt := menuTester(layout == "scroll", func() {
				label = ui.Text("Open")
				_, parts := button.SplitButton(open, "Reject", button.SplitOptions{MenuLabel: prop.Str("More")})
				arrow = parts.Trigger.Role(ui.RoleSwitch).LabelledBy(label)
				g := decisionGuard{ime: ime, expanded: func() bool { return true }}
				g.mountMenu(parts, []MenuItem{{Label: "Stop", OnClick: func() { t.Fatal("unexpected decision") }}}, make(keyutil.Occurrences), new(ui.Element))
			})
			defer tt.Close()
			tt.Frame()
			p := arrow.Bounds().Center()
			tt.RightClickAt(p)
			if open.Peek() {
				t.Fatal("secondary click opened menu")
			}
			ime.owner = new(ui.TextAreaElement)
			tt.FingerDown(p)
			tt.FingerCancel()
			if open.Peek() {
				t.Fatal("canceled touch opened menu")
			}
			tt.FingerDown(p)
			tt.FingerUp(p)
			if !tt.HasText("Stop") {
				t.Fatal("fresh touch failed to open menu during composition")
			}
			tt.ClickCount(p, 2)
			if open.Peek() {
				t.Fatal("second click did not dismiss menu")
			}
			tt.ClickAt(label.Bounds().Center())
			if !tt.HasText("Stop") {
				t.Fatal("direct activation did not reopen menu")
			}
		})
	}
}
