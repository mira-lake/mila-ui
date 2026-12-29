package sessioncanvas_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCachePolicyCornersAncestorDirection(t *testing.T) {
	mountView := func() (*testkit.Harness, ui.Element) {
		var state sessioncanvas.CachePolicyState
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() {
				sessioncanvas.CachePolicyControl(&state, sessioncanvas.CachePolicyOptions{OnChange: func(sessioncanvas.CachePolicyMode) {}})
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
		for _, h := range []*testkit.Harness{local, window} {
			h.SettleFrames(3)
			h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Enable auto compact").Bounds.Center())
			h.SettleFrames(2)
		}
		if n := testkit.DiffPixels(local.Image(), window.Image()); n != 0 {
			t.Fatalf("%v local and window rendering differ by %d pixels", dir, n)
		}
	}
}

func TestCanvasFadeAncestorDirection(t *testing.T) {
	var state sessioncanvas.State
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			sessioncanvas.Canvas(&state, sessioncanvas.Options{ExpandBody: true, BodyPaddingX: 1,
				Body:       func() { ui.Box().Style(s.Width(s.Fill), s.Height(900), s.Background(s.RGB(0, 0, 0))) },
				BottomDock: func() { ui.Box().Style(s.Height(50)) },
			})
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		r := state.ScrollBounds()
		img := h.Image()
		y := int(r.Y+r.H) - 6
		left, right := img.RGBAAt(5, y), img.RGBAAt(634, y)
		if left == right || (left.R < right.R) != (dir == ui.RightToLeft) {
			t.Fatalf("%v fade gutter: left=%v right=%v", dir, left, right)
		}
	}
}
