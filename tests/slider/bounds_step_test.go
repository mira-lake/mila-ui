package slider_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestSliderNaNAndStepConsistency(t *testing.T) {
	low := ui.NewSignal(math.NaN())
	high := ui.NewSignal(80.0)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{
				Label:    prop.Str("Budget"),
				Step:     10,
				OnChange: func() { changes++ },
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	// Keyboard step on low thumb recovers cleanly from NaN and snaps to step grid within [0, high].
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	lo, hi := low.Peek(), high.Peek()
	if math.IsNaN(lo) || lo < 0 || lo > hi || math.Mod(lo, 10) != 0 {
		t.Fatalf("RangeSlider after NaN + KeyRight gave low=%v high=%v, want finite step-aligned in [0,%v]", lo, hi, hi)
	}
	if changes != 1 {
		t.Fatalf("changes = %d, want 1", changes)
	}
}
