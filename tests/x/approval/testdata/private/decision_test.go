package approval

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestDirectDecisionActivation(t *testing.T) {
	ui.TakeTurn(t)
	var hits int
	var busy bool
	ime := &imeTracker{blocked: func(bool) bool { return false }}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			// A toggle's external label uses the same direct activation as
			// assistive press, without sending the control pointer or key input.
			label := ui.Text("Activate")
			b := button.Button("Approve", button.Options{}).Role(ui.RoleSwitch).LabelledBy(label)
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
	activate(1)
	activate(1)
	busy = false
	activate(2)
}
