package changespanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestDockedPanesAncestorDirection(t *testing.T) {
	mountView := func() (*testkit.Harness, ui.Element) {
		var st changespanel.State
		data := sampleChangesData()
		prefs := changespanel.Prefs{IndexPosition: changespanel.IndexLeft, IndexWidth: 220}
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() { changespanel.Panel(&st, ui.NewSignal(&data), changespanel.Options{Width: 820, Prefs: &prefs}) })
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
