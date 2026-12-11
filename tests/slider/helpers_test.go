package slider_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
)

func sliderAccess(t testing.TB, h *testkit.Harness, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(role, label)
}

func sliderPoint(a ui.AccessInfo, at float32) (float32, float32) {
	return a.Bounds.X + 10 + (a.Bounds.W-20)*at, a.Bounds.Y + 10
}

func clickXY(h *testkit.Harness, x, y float32) {
	h.ClickAt(ui.Point{X: x, Y: y})
}

func pressXY(h *testkit.Harness, x, y float32) {
	h.PressButton(ui.Point{X: x, Y: y}, 0, 1)
}

func moveXY(h *testkit.Harness, x, y float32) {
	h.MoveTo(ui.Point{X: x, Y: y})
}

func releaseXY(h *testkit.Harness, x, y float32) {
	h.ReleaseButton(ui.Point{X: x, Y: y}, 0)
}

func framePending(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func colorClose(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}

func uiColorRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func countMatchingPixels(img *image.RGBA, rect image.Rectangle, want color.RGBA, tol int) int {
	b := img.Bounds().Intersect(rect)
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if colorClose(img.RGBAAt(x, y), want, tol) {
				count++
			}
		}
	}
	return count
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
