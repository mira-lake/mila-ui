package paintutil_test

import (
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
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
			if got := paintutil.VisibleOverlap(tc.r, visible); got != tc.want {
				t.Errorf("paint %v clipped to %v: got %t, want %t", tc.r, visible, got, tc.want)
			}
			if got := paintutil.VisibleOverlap(visible, tc.r); got != tc.want {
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
			if got := paintutil.CyclePhase(now, period); got != want {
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
		if got := paintutil.CosinePulse(epoch.Add(tc.elapsed), period); got != tc.want {
			t.Errorf("pulse at %v = %v, want %v", tc.elapsed, got, tc.want)
		}
	}
	for _, midnight := range []time.Time{{}, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)} {
		if got := paintutil.CosinePulse(midnight.Add(period/2), period); got != 1 {
			t.Errorf("pulse half a period after %v = %v, want 1", midnight, got)
		}
	}
	for _, invalid := range []time.Duration{0, -period} {
		if got := paintutil.CosinePulse(epoch.Add(period/2), invalid); got != 0 {
			t.Errorf("pulse for period %v = %v, want resting value 0", invalid, got)
		}
	}
}

func TestDisabledWatchRebuildsOnlyOnTransitions(t *testing.T) {
	var early, late, chained, last, atBuild, atPaint bool
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		parent := ui.Box(c).Fill().Disabled(early)
		parent.Children(func() {
			child := ui.Box(c).Fill()
			atBuild = child.IsDisabled()
			watch := paintutil.BindDisabledWatch(c, child)
			child.Draw(func(_ *ui.Painter, _ ui.Rect) { atPaint, _ = watch.Sample(c, &last) })
			child.Disabled(chained)
		})
		if late {
			parent.Disabled(true)
		}
	}, 32, 32)

	check := func(wantBuild, wantPaint bool, wantPasses int) {
		t.Helper()
		before := builds
		tt.Frame()
		if atBuild != wantBuild || atPaint != wantPaint || last != wantPaint {
			t.Fatalf("build=%t paint=%t remembered=%t, want %t/%t/%t", atBuild, atPaint, last, wantBuild, wantPaint, wantPaint)
		}
		if got := builds - before; got != wantPasses || tt.FramePending() {
			t.Fatalf("builds=%d pending=%t, want %d builds then idle", got, tt.FramePending(), wantPasses)
		}
	}
	check(false, false, 1)
	early = true
	check(true, true, 2)
	early, late = false, true
	check(false, true, 1)
	late = false
	check(false, false, 2)
	chained = true
	check(false, true, 2)
	check(false, true, 1)
	chained = false
	check(false, false, 2)
	check(false, false, 1)
}

func TestDisabledWatchReleasesHandleOnUnmount(t *testing.T) {
	mounted := true
	var stale paintutil.DisabledWatch
	var recycled ui.Handle
	var last, disabled, changed bool
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			child := ui.Box(c.Key("watched")).Fill()
			stale = paintutil.BindDisabledWatch(c, child)
			return
		}
		replacement := ui.Box(c.Key("replacement")).Fill()
		if recycled == (ui.Handle{}) {
			recycled = handlepool.For(c).Take()
		}
		if recycled != (ui.Handle{}) {
			replacement.Bind(&recycled)
		}
		replacement.Draw(func(_ *ui.Painter, _ ui.Rect) { disabled, changed = stale.Sample(c, &last) })
	}, 32, 32)
	mounted = false
	tt.Frame()
	tt.Frame()
	if recycled == (ui.Handle{}) || !disabled || changed || last || tt.FramePending() {
		t.Fatalf("recycled=%t stale disabled=%t changed=%t remembered=%t pending=%t", recycled != (ui.Handle{}), disabled, changed, last, tt.FramePending())
	}
}

func TestDisabledWatchMissingTargetDoesNotCommitPeerState(t *testing.T) {
	for _, missing := range []string{"renderer", "owner"} {
		t.Run(missing, func(t *testing.T) {
			var renderer, owner paintutil.DisabledWatch
			var retire, last, disabled bool
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				root := ui.Row(c).Fill()
				root.Children(func() {
					if !retire || missing != "renderer" {
						el := ui.Box(c.Key("renderer")).Size(8, 8).Disabled(retire)
						renderer = paintutil.BindDisabledWatch(c, el)
					}
					if !retire || missing != "owner" {
						el := ui.Box(c.Key("owner")).Size(8, 8).Disabled(retire)
						owner = paintutil.BindDisabledWatch(c, el)
					}
				})
				root.Draw(func(_ *ui.Painter, _ ui.Rect) {
					var changed bool
					disabled, changed = renderer.Sample(c, &last, owner)
					if changed {
						changes++
					}
				})
			}, 32, 32)
			retire = true
			tt.Frame()
			if !disabled || last || changes != 0 || tt.FramePending() {
				t.Fatalf("retired %s: disabled=%t last=%t changes=%d pending=%t", missing, disabled, last, changes, tt.FramePending())
			}
		})
	}
}

func TestPaintActive(t *testing.T) {
	bounds := ui.Rect{X: 8, W: 8, H: 8}
	clip := ui.Rect{W: 12, H: 8}
	var active bool
	tt := ui.NewTester(func(c *ui.Context) {
		active = paintutil.PaintActive(c, bounds, clip)
	}, 32, 32)
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		if active != want || tt.FramePending() {
			t.Fatalf("PaintActive=%t pending=%t, want %t then idle", active, tt.FramePending(), want)
		}
	}
	check(true)
	tt.SetWindowActive(false)
	check(false)
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	check(false)
	tt.SetWindowHidden(false)
	check(true)
	clip.W = bounds.X
	check(false)
	clip.W = float32(math.NaN())
	check(false)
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

func TestDisabledReadLeavesCompletedTreeIdle(t *testing.T) {
	var disabled, retired, suppressed bool
	var owner paintutil.DisabledWatch
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		renderer := ui.Box(c.Key("renderer")).Size(8, 8)
		watch := paintutil.BindDisabledWatch(c, renderer)
		if !retired {
			el := ui.Box(c.Key("owner")).Size(8, 8)
			owner = paintutil.BindDisabledWatch(c, el)
			el.Disabled(disabled)
		}
		renderer.Draw(func(_ *ui.Painter, _ ui.Rect) { suppressed = watch.Disabled(c, owner) })
	}, 32, 32)
	for _, step := range []struct{ disabled, retired bool }{{}, {disabled: true}, {}, {retired: true}} {
		disabled, retired = step.disabled, step.retired
		before := builds
		tt.Frame()
		if suppressed != (disabled || retired) || builds != before+1 || tt.FramePending() {
			t.Fatalf("disabled=%t retired=%t: suppressed=%t builds=%d pending=%t", disabled, retired, suppressed, builds-before, tt.FramePending())
		}
	}
}

func TestStrokeArcSweepsClockwiseAndIgnoresNonPositiveSpan(t *testing.T) {
	arcInk := ui.RGB(0xFF, 0x00, 0x00)
	bg := ui.RGB(0x00, 0x00, 0x00)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(bg).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			paintutil.StrokeArc(p, cx, cy, 18, 4, -math.Pi/2, 0, arcInk)
			// Non-positive span must be a no-op and not paint the left side.
			paintutil.StrokeArc(p, cx, cy, 18, 4, math.Pi, math.Pi/2, arcInk)
		})
	}, 60, 60)
	img := tt.Image()
	if got := img.RGBAAt(48, 30); got.R < 200 {
		t.Fatalf("expected clockwise quarter arc pixel at 3 o'clock, got %+v", got)
	}
	if got := img.RGBAAt(12, 30); got.R > 10 {
		t.Fatalf("unexpected arc pixel at 9 o'clock, got %+v", got)
	}
}

func TestStrokeArcGuardsInvalidAndTransparentInputs(t *testing.T) {
	arcInk := ui.RGB(0xFF, 0x00, 0x00)
	bg := ui.RGB(0x00, 0x00, 0x00)
	nan32 := float32(math.NaN())
	inf32 := float32(math.Inf(1))
	nan64 := math.NaN()
	inf64 := math.Inf(1)

	cases := []struct {
		name                   string
		cx, cy, radius, stroke float32
		start, end             float64
		col                    ui.Color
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
		{"transparent color", 30, 30, 18, 4, 0, math.Pi, ui.Transparent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(bg).Draw(func(p *ui.Painter, _ ui.Rect) {
					paintutil.StrokeArc(p, tc.cx, tc.cy, tc.radius, tc.stroke, tc.start, tc.end, tc.col)
				})
			}, 60, 60)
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
