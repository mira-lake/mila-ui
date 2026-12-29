package motion_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestShimmerAncestorDirection(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0)))
		parent.Children(func() {
			motion.TextShimmer("Loading", motion.TextShimmerOptions{
				Active: func() bool { return true }, Started: start,
				BaseColor:      constColor(s.RGB(200, 200, 200)),
				HighlightColor: constColor(s.RGB(255, 255, 255)),
				SingleLine:     true,
			}).Style(s.Width(s.Fill))
		})
	}, testkit.WithSize(360, 60), testkit.WithoutTheme(), testkit.WithNow(start))
	h.Advance(220 * time.Millisecond)
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.Frame()
		img := h.Image()
		var left, right int
		for y := range 60 {
			for x := range 180 {
				if img.RGBAAt(x, y).R > 100 {
					left++
				}
				if img.RGBAAt(x+180, y).R > 100 {
					right++
				}
			}
		}
		if left+right == 0 || (right > left) != (dir == ui.RightToLeft) {
			t.Fatalf("%v shimmer pixels left=%d right=%d", dir, left, right)
		}
	}
	// The subtree now pins LTR, so a window change must not wake the shimmer.
	h.AssertBudget("isolated shimmer", testkit.Budget{Bindings: testkit.Zero}, func() { h.SetDirection(ui.RightToLeft) })
}
