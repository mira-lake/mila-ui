package inlineedit_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestSelectionAnchorAncestorDirection(t *testing.T) {
	mountView := func() (*testkit.Harness, ui.Element) {
		const doc = "123456789"
		var state inlineedit.State
		selectText(t, &state, doc, 1, 4)
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() { inlineedit.View(&state, doc, inlineedit.Options{OnRequest: func(inlineedit.Request) {}}) })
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
		got := local.MustAccessByRole(ui.RolePopup, "").Bounds
		want := window.MustAccessByRole(ui.RolePopup, "").Bounds
		if got != want {
			t.Fatalf("%v selection popup = %v, want %v", dir, got, want)
		}
	}
}
