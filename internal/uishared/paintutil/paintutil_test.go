package paintutil

import (
	"math"
	"math/big"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
		{"zero height", ui.Rect{Y: 2, W: 2}, false},
		{"negative height", ui.Rect{Y: 3, W: 2, H: -1}, false},
		{"nan x", ui.Rect{X: float32(math.NaN()), W: 2, H: 2}, false},
		{"nan y", ui.Rect{Y: float32(math.NaN()), W: 2, H: 2}, false},
		{"nan width", ui.Rect{W: float32(math.NaN()), H: 2}, false},
		{"nan height", ui.Rect{W: 2, H: float32(math.NaN())}, false},
		{"infinite extent", ui.Rect{W: float32(math.Inf(1)), H: 2}, false},
		{"overflow", ui.Rect{X: 2e38, W: 2e38, H: 2}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := VisibleOverlap(tc.r, visible); got != tc.want {
				t.Errorf("paint %v clipped to %v: got %t, want %t", tc.r, visible, got, tc.want)
			}
			if got := VisibleOverlap(visible, tc.r); got != tc.want {
				t.Errorf("paint %v clipped to %v: got %t, want %t", visible, tc.r, got, tc.want)
			}
		})
	}
}

func TestCyclePhase(t *testing.T) {
	for _, now := range []time.Time{
		time.Unix(0, -1), time.Unix(0, 0), time.Unix(0, 1),
		time.Unix(0, 1<<53+1), time.Unix(0, 1<<53+3), // halfway cases for a 2^54 ns period
		time.Time{}, time.Date(9999, 12, 31, 23, 59, 59, 987654321, time.UTC),
		time.Unix(math.MinInt64, 0), time.Unix(math.MaxInt64, 999999999),
		// Adding the subsecond part carries out of the low 64-bit word.
		time.Unix(18446744073, 709551616),
	} {
		for _, period := range []time.Duration{
			-time.Second, 0, 1, 7, 1200 * time.Millisecond,
			1<<53 - 1, 1 << 53, 1<<53 + 1, 1 << 54, math.MaxInt64,
		} {
			want := 0.0
			if period > 0 {
				ns := big.NewInt(now.Unix())
				ns.Mul(ns, big.NewInt(int64(time.Second)))
				ns.Add(ns, big.NewInt(int64(now.Nanosecond())))
				p := big.NewInt(int64(period))
				fraction := new(big.Rat).SetFrac(ns.Mod(ns, p), p)
				want, _ = fraction.Float64()
				want = min(want, math.Nextafter(1, 0))
			}
			if got := CyclePhase(now, period); got != want {
				t.Errorf("CyclePhase(%v, %v) = %.17g, want %.17g", now, period, got, want)
			}
		}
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
		if got := CosinePulse(epoch.Add(tc.elapsed), period); got != tc.want {
			t.Errorf("pulse at %v = %v, want %v", tc.elapsed, got, tc.want)
		}
	}
	for _, midnight := range []time.Time{{}, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)} {
		if got := CosinePulse(midnight.Add(period/2), period); got != 1 {
			t.Errorf("pulse half a period after %v = %v, want 1", midnight, got)
		}
	}
	for _, invalid := range []time.Duration{0, -period} {
		if got := CosinePulse(epoch.Add(period/2), invalid); got != 0 {
			t.Errorf("pulse for period %v = %v, want resting value 0", invalid, got)
		}
	}
}

func TestPaintActiveAndRepaintOnWindowState(t *testing.T) {
	ui.TakeTurn(t)
	bounds := ui.Rect{X: 8, W: 8, H: 8}
	clip := ui.Rect{W: 12, H: 8}
	var active bool
	paints := 0
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			paints++
			active = PaintActive(c, bounds, clip)
		})
		RepaintOnWindowState(box)
	}, 32, 32)
	t.Cleanup(tt.Close)

	if PaintActive(nil, bounds, clip) {
		t.Fatal("PaintActive(nil, ...) = true, want false")
	}

	check := func(want bool, forceRepaint bool) {
		t.Helper()
		if forceRepaint {
			box.Repaint()
		}
		tt.Frame()
		if active != want {
			t.Fatalf("PaintActive=%t, want %t", active, want)
		}
	}
	check(true, false)
	before := paints
	tt.SetWindowActive(false)
	check(false, false)
	if paints <= before {
		t.Fatalf("RepaintOnWindowState did not repaint on WindowActive=false (paints=%d)", paints)
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	check(false, false)
	tt.SetWindowHidden(false)
	check(true, false)
	clip.W = bounds.X
	check(false, true)
	clip.W = float32(math.NaN())
	check(false, true)
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestInsideStrokeStylePaintsInsideBounds(t *testing.T) {
	ui.TakeTurn(t)
	strokeColor := s.RGB(0xFF, 0x00, 0x00)
	bgColor := s.RGB(0x00, 0x00, 0x00)
	var boxEl, noopEl ui.Element
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Size(s.Fill), s.Background(bgColor), s.Padding(10), s.Gap(10), s.Align(s.Start)).Children(func() {
			boxEl = ui.Box().Style(s.Size(20), s.Background(bgColor), s.Radius(4), InsideStrokeStyle(2, strokeColor))
			noopEl = ui.Box().Style(s.Size(20), s.Background(bgColor), InsideStrokeStyle(0, strokeColor), InsideStrokeStyle(2, s.Transparent))
		})
	}, 80, 60)
	t.Cleanup(tt.Close)
	img := tt.Image()
	boxBounds := boxEl.Bounds()
	noopBounds := noopEl.Bounds()
	cx := int(boxBounds.X + boxBounds.W/2)
	if got := img.RGBAAt(cx, int(boxBounds.Y+1)); got.R < 200 {
		t.Fatalf("expected inset shadow stroke inside bounds at (%d,%d), got %+v", cx, int(boxBounds.Y+1), got)
	}
	if got := img.RGBAAt(cx, int(boxBounds.Y-2)); got.R > 10 {
		t.Fatalf("expected outside pixel to remain background, got %+v", got)
	}
	if got := img.RGBAAt(int(noopBounds.X+noopBounds.W/2), int(noopBounds.Y+1)); got.R > 10 {
		t.Fatalf("expected noop InsideStrokeStyle to remain background, got %+v", got)
	}
}

func TestLeadingSelectionMarkStylePaintsLeadingEdgeOnly(t *testing.T) {
	ui.TakeTurn(t)
	markColor := s.RGB(0x00, 0xCC, 0x66)
	bgColor := s.RGB(0x00, 0x00, 0x00)
	var ltrEl, rtlEl, noopEl ui.Element
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Size(s.Fill), s.Background(bgColor), s.Padding(8), s.Gap(8), s.Align(s.Start)).Children(func() {
			ltrEl = ui.Box().Style(s.Size(24), s.Background(bgColor), LeadingSelectionMarkStyle(3, markColor, false))
			rtlEl = ui.Box().Style(s.Size(24), s.Background(bgColor), LeadingSelectionMarkStyle(3, markColor, true))
			noopEl = ui.Box().Style(s.Size(24), s.Background(bgColor), LeadingSelectionMarkStyle(0, markColor, false))
		})
	}, 100, 48)
	t.Cleanup(tt.Close)
	img := tt.Image()
	ltrB, rtlB, noopB := ltrEl.Bounds(), rtlEl.Bounds(), noopEl.Bounds()
	midY := int(ltrB.Y + ltrB.H/2)
	if got := img.RGBAAt(int(ltrB.X+1), midY); got.G < 180 {
		t.Fatalf("expected LTR leading bar on left edge, got %+v", got)
	}
	if got := img.RGBAAt(int(ltrB.X+ltrB.W/2), int(ltrB.Y)); got.G > 10 {
		t.Fatalf("expected LTR top edge to remain background, got %+v", got)
	}
	if got := img.RGBAAt(int(rtlB.X+rtlB.W-2), midY); got.G < 180 {
		t.Fatalf("expected RTL leading bar on right edge, got %+v", got)
	}
	if got := img.RGBAAt(int(rtlB.X+1), midY); got.G > 10 {
		t.Fatalf("expected RTL left edge to remain background, got %+v", got)
	}
	if got := img.RGBAAt(int(noopB.X+1), midY); got.G > 10 {
		t.Fatalf("expected noop LeadingSelectionMarkStyle to remain background, got %+v", got)
	}
}

func TestStrokeArcSweepsClockwiseAndIgnoresNonPositiveSpan(t *testing.T) {
	ui.TakeTurn(t)
	arcInk := s.RGB(0xFF, 0x00, 0x00)
	bg := s.RGB(0x00, 0x00, 0x00)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			StrokeArc(p, cx, cy, 18, 4, -math.Pi/2, 0, arcInk)
			// Non-positive span must be a no-op and not paint the left side.
			StrokeArc(p, cx, cy, 18, 4, math.Pi, math.Pi/2, arcInk)
		})
	}, 60, 60)
	t.Cleanup(tt.Close)
	img := tt.Image()
	if got := img.RGBAAt(48, 30); got.R < 200 {
		t.Fatalf("expected clockwise quarter arc pixel at 3 o'clock, got %+v", got)
	}
	if got := img.RGBAAt(12, 30); got.R > 10 {
		t.Fatalf("unexpected arc pixel at 9 o'clock, got %+v", got)
	}
}

func TestStrokeArcGuardsInvalidAndTransparentInputs(t *testing.T) {
	ui.TakeTurn(t)
	arcInk := s.RGB(0xFF, 0x00, 0x00)
	bg := s.RGB(0x00, 0x00, 0x00)
	nan32 := float32(math.NaN())
	inf32 := float32(math.Inf(1))
	nan64 := math.NaN()
	inf64 := math.Inf(1)

	cases := []struct {
		name                   string
		cx, cy, radius, stroke float32
		start, end             float64
		col                    s.Color
	}{
		{"nan cx", nan32, 30, 18, 4, 0, math.Pi, arcInk},
		{"nan cy", 30, nan32, 18, 4, 0, math.Pi, arcInk},
		{"inf radius", 30, 30, inf32, 4, 0, math.Pi, arcInk},
		{"zero radius", 30, 30, 0, 4, 0, math.Pi, arcInk},
		{"negative radius", 30, 30, -5, 4, 0, math.Pi, arcInk},
		{"zero stroke", 30, 30, 18, 0, 0, math.Pi, arcInk},
		{"nan stroke", 30, 30, 18, nan32, 0, math.Pi, arcInk},
		{"nan start", 30, 30, 18, 4, nan64, math.Pi, arcInk},
		{"inf end", 30, 30, 18, 4, 0, inf64, arcInk},
		{"span overflow", 30, 30, 18, 4, -math.MaxFloat64, math.MaxFloat64, arcInk},
		{"transparent color", 30, 30, 18, 4, 0, math.Pi, s.Transparent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
					StrokeArc(p, tc.cx, tc.cy, tc.radius, tc.stroke, tc.start, tc.end, tc.col)
				})
			}, 60, 60)
			defer tt.Close()
			pix := tt.Image().Pix
			for i := 0; i < len(pix); i += 4 {
				if pix[i] != 0 || pix[i+1] != 0 || pix[i+2] != 0 {
					t.Fatalf("case %s painted non-background pixel at offset %d: (%d,%d,%d,%d)",
						tc.name, i/4, pix[i], pix[i+1], pix[i+2], pix[i+3])
				}
			}
		})
	}
}

func TestStrokeArcLargeSpanCoversCircle(t *testing.T) {
	ui.TakeTurn(t)
	for _, span := range []float64{128 * 2 * math.Pi, math.MaxFloat64} {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
				StrokeArc(p, 30, 30, 18, 4, 0, span, s.RGB(255, 0, 0))
			})
		}, 60, 60)
		img := tt.Image()
		tt.Close()
		if got := img.RGBAAt(12, 30); got.R < 200 {
			t.Errorf("span %g missed left edge: %v", span, got)
		}
	}
}
