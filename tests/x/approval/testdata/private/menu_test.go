package approval

import (
	"testing"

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
