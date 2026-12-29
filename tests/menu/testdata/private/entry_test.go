package menu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDirectActivationOnUnownedSpaceUp(t *testing.T) {
	ui.TakeTurn(t)
	var press entryPress
	var post func(func())
	var calls int
	tt := ui.NewTester(func() {
		post = ui.Current().Post
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			label := ui.Text("Direct").Style(s.Width(100), s.Height(34))
			elem := ui.ButtonBase().Role(ui.RoleSwitch).Style(s.Width(100), s.Height(34)).LabelledBy(label)
			press.bind(elem, ui.NewSignal(false), nil, func() { calls++ })
		})
	}, 320, 120)
	defer tt.Close()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(ui.Shift, ui.KeySpace)
	pt, ok := tt.Find("Direct")
	if !ok {
		t.Fatal("missing label")
	}
	// A label activates its switch directly, before any posted click restoration.
	post(func() { tt.ClickAt(pt.Center()) })
	tt.KeyRelease(ui.Shift, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("direct calls=%d", calls)
	}
}
