package paintutil_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestVisibleOverlap(t *testing.T) {
	visible := ui.Rect{W: 10, H: 10}
	for _, tc := range []struct {
		name string
		r    ui.Rect
		want bool
	}{
		{"equal", visible, true},
		{"inside", ui.Rect{X: 1, Y: 2, W: 3, H: 4}, true},
		{"partial", ui.Rect{X: -2, Y: 8, W: 4, H: 4}, true},
		{"touching x", ui.Rect{X: 10, W: 2, H: 1}, false},
		{"touching y", ui.Rect{Y: -2, W: 1, H: 2}, false},
		{"disjoint", ui.Rect{Y: 11, W: 2, H: 2}, false},
		{"zero width", ui.Rect{X: 2, H: 2}, false},
		{"negative height", ui.Rect{Y: 3, W: 2, H: -1}, false},
		{"nan", ui.Rect{X: float32(math.NaN()), W: 2, H: 2}, false},
		{"infinite extent", ui.Rect{W: float32(math.Inf(1)), H: 2}, false},
		{"overflow", ui.Rect{X: 2e38, W: 2e38, H: 2}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := paintutil.VisibleOverlap(tc.r, visible); got != tc.want {
				t.Errorf("paint %v clipped to %v: got %t, want %t", tc.r, visible, got, tc.want)
			}
			if got := paintutil.VisibleOverlap(visible, tc.r); got != tc.want {
				t.Errorf("paint %v clipped to %v: got %t, want %t", visible, tc.r, got, tc.want)
			}
		})
	}
}

func TestCosinePulse(t *testing.T) {
	const period = 1600 * time.Millisecond
	epoch := time.Unix(0, 0)
	for _, tc := range []struct {
		elapsed time.Duration
		want    float32
	}{
		{0, 0}, {period / 4, .5}, {period / 2, 1}, {3 * period / 4, .5},
		{period, 0}, {17*period + period/4, .5}, {-period / 4, .5},
	} {
		if got := paintutil.CosinePulse(epoch.Add(tc.elapsed), period); got != tc.want {
			t.Errorf("pulse at %v = %v, want %v", tc.elapsed, got, tc.want)
		}
	}
	for _, invalid := range []time.Duration{0, -period} {
		if got := paintutil.CosinePulse(epoch.Add(period/2), invalid); got != 0 {
			t.Errorf("pulse for period %v = %v, want resting value 0", invalid, got)
		}
	}
}

func TestInsideStrokePaintsInsideBoundsAndIgnoresZero(t *testing.T) {
	strokeColor := ui.RGB(0xFF, 0x00, 0x00)
	bgColor := ui.RGB(0x00, 0x00, 0x00)
	var boxBounds, noopBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(bgColor).Padding(10).Gap(10).AlignItems(ui.Start).Children(func() {
			box := ui.Box(c).Size(20, 20).Background(bgColor)
			paintutil.InsideStroke(box, 2, strokeColor, 4)
			boxBounds = box.Bounds()

			noop := ui.Box(c).Size(20, 20).Background(bgColor)
			paintutil.InsideStroke(noop, 0, strokeColor, 4)
			paintutil.InsideStroke(noop, 2, ui.Transparent, 4)
			noopBounds = noop.Bounds()
		})
	}, 80, 60)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("expected rendered image")
	}
	if boxBounds.W != 20 || boxBounds.H != 20 {
		t.Fatalf("unexpected box bounds: %+v", boxBounds)
	}
	// Top-center pixel strictly inside boxBounds must be stroked, while pixel
	// strictly outside above the top edge and the noop box remain background.
	cx := int(boxBounds.X + boxBounds.W/2)
	inside := img.RGBAAt(cx, int(boxBounds.Y+1))
	outside := img.RGBAAt(cx, int(boxBounds.Y-2))
	noopPixel := img.RGBAAt(int(noopBounds.X+noopBounds.W/2), int(noopBounds.Y+1))
	if inside.R < 200 {
		t.Fatalf("expected inside stroke pixel at (%d,%d) for bounds %+v, got %+v", cx, int(boxBounds.Y+1), boxBounds, inside)
	}
	if outside.R > 10 {
		t.Fatalf("expected outside pixel at (%d,%d) to stay background, got %+v", cx, int(boxBounds.Y-2), outside)
	}
	if noopPixel.R > 10 {
		t.Fatalf("expected zero/transparent stroke box to stay background, got %+v", noopPixel)
	}
}
