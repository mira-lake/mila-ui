package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFocusRevealBeforeFirstSample(t *testing.T) {
	ui.TakeTurn(t)
	var row ui.Element
	var r FocusReveal
	h := ui.NewTester(func() {
		row = ui.Button("Choice").Style(s.Size(120, 30))
		r.Track(row)
	}, 320, 180)
	defer h.Close()
	h.Frame()
	row.Focus(ui.FocusOptions{FocusVisible: true})
	if !row.Focused() || row.Shown().Empty() {
		t.Fatal("target not visible and focused")
	}
	if r.ScrolledAway(row) {
		t.Fatal("visible target treated as scrolled away before presentation")
	}
}
