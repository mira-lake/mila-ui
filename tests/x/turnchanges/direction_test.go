package turnchanges_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TestCardChevronAncestorDirection(t *testing.T) {
	mountView := func() (*testkit.Harness, ui.Element) {
		var st turnchanges.State
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() {
				turnchanges.Card(&st, []turnchanges.FileChange{{ID: "a", Path: "file.go"}}, turnchanges.Options{})
			})
		}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		return h, parent
	}
	local, parent := mountView()
	window, _ := mountView()
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		window.SetDirection(dir)
		local.SettleFrames(3)
		window.SettleFrames(3)
		if n := testkit.DiffPixels(local.Image(), window.Image()); n != 0 {
			t.Fatalf("%v local and window rendering differ by %d pixels", dir, n)
		}
	}
}
