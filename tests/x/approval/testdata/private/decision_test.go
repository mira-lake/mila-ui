package approval

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestDirectDecisionActivation(t *testing.T) {
	ui.TakeTurn(t)
	var hits int
	var busy, blocked bool
	var b ui.Element
	ime := &imeTracker{blocked: func(bool) bool { return blocked }}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			// A toggle's external label uses the same direct activation as
			// assistive press, without sending the control pointer or key input.
			label := ui.Text("Activate")
			b = button.Button("Approve", button.Options{}).Role(ui.RoleSwitch).LabelledBy(label)
			mount.ObserveInput(b, ime.observe)
			guard := decisionGuard{ime: ime, disabled: func() bool { return busy }}
			guard.bind(b, nil, func() {
				hits++
				busy = true
			})
		})
	}, 320, 160)
	defer tt.Close()
	tt.Frame()
	activate := func(want int) {
		t.Helper()
		if err := tt.Click("Activate"); err != nil {
			t.Fatal(err)
		}
		if hits != want {
			t.Fatalf("got %d decisions, want %d", hits, want)
		}
	}
	ime.owner = new(ui.TextAreaElement)
	activate(0)
	if !ui.Untrack(b.Focused) {
		t.Fatal("label did not focus the decision")
	}
	tt.Key(0, ui.KeyEnter)
	if hits != 0 {
		t.Fatal("focused Enter approved during composition")
	}
	ime.owner = nil
	tt.Key(0, ui.KeyEnter)
	if hits != 1 {
		t.Fatal("focused Enter did not recover after composition")
	}
	hits, busy = 0, false
	blocked = true
	activate(0)
	blocked = false
	tt.ClickCount(b.Bounds().Center(), 2)
	if hits != 0 {
		t.Fatal("double click approved")
	}
	activate(1)
	activate(1)
	busy = false
	activate(2)
}

func TestDecisionLosesFocusOnRelease(t *testing.T) {
	ui.TakeTurn(t)
	var b, other ui.Element
	var hits int
	ime := &imeTracker{blocked: func(bool) bool { return false }}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			other = ui.Button("Other")
			b = button.Button("Approve", button.Options{}).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease {
					other.Focus()
				}
			})
			mount.ObserveInput(b, ime.observe)
			decisionGuard{ime: ime}.bind(b, nil, func() { hits++ })
		})
	}, 320, 160)
	defer tt.Close()
	tt.Frame()
	tt.ClickAt(b.Bounds().Center())
	if !ui.Untrack(other.Focused) || hits != 0 {
		t.Fatalf("focus moved=%v decisions=%d", ui.Untrack(other.Focused), hits)
	}
}
