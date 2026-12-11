package paintutil_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestRevealSweepLifecycleAndExpiry(t *testing.T) {
	t0 := time.Unix(1000, 0)
	dur := paintutil.RevealSweepDuration
	if dur != 520*time.Millisecond {
		t.Fatalf("RevealSweepDuration = %v, want 520ms", dur)
	}

	// Nil receiver is safe.
	var nilSweep *paintutil.RevealSweep
	nilSweep.Trigger("row-1", t0)
	nilSweep.Clear()
	if _, ok := nilSweep.ActiveFor("row-1", t0, dur); ok {
		t.Fatal("nil RevealSweep reported active")
	}

	var sweep paintutil.RevealSweep
	if _, ok := sweep.ActiveFor("row-1", t0, dur); ok {
		t.Fatal("zero RevealSweep reported active")
	}

	sweep.Trigger("row-1", t0)
	// Non-matching target returns false without clearing the armed target.
	if _, ok := sweep.ActiveFor("row-2", t0.Add(100*time.Millisecond), dur); ok {
		t.Fatal("ActiveFor matched wrong target")
	}
	if _, ok := sweep.ActiveFor("row-2", t0.Add(2*dur), dur); ok {
		t.Fatal("ActiveFor matched wrong target past expiry")
	}
	elapsed, ok := sweep.ActiveFor("row-1", t0, dur)
	if !ok || elapsed != 0 {
		t.Fatalf("ActiveFor at start = (%v, %t), want (0, true)", elapsed, ok)
	}
	elapsed, ok = sweep.ActiveFor("row-1", t0.Add(dur/2), dur)
	if !ok || elapsed != dur/2 {
		t.Fatalf("ActiveFor at midpoint = (%v, %t), want (%v, true)", elapsed, ok, dur/2)
	}
	// Exact duration clears active so even an earlier query stays inactive.
	if _, ok := sweep.ActiveFor("row-1", t0.Add(dur), dur); ok {
		t.Fatal("ActiveFor remained active at exact duration")
	}
	if _, ok := sweep.ActiveFor("row-1", t0.Add(10*time.Millisecond), dur); ok {
		t.Fatal("ActiveFor did not clear active state upon expiry")
	}

	// Negative elapsed time also clears active.
	sweep.Trigger("row-1", t0)
	if _, ok := sweep.ActiveFor("row-1", t0.Add(-time.Millisecond), dur); ok {
		t.Fatal("ActiveFor remained active for negative elapsed")
	}
	if _, ok := sweep.ActiveFor("row-1", t0.Add(10*time.Millisecond), dur); ok {
		t.Fatal("ActiveFor did not clear active state on negative elapsed")
	}

	// Non-positive duration clears active.
	sweep.Trigger("row-1", t0)
	if _, ok := sweep.ActiveFor("row-1", t0, 0); ok {
		t.Fatal("ActiveFor remained active for zero duration")
	}
	if _, ok := sweep.ActiveFor("row-1", t0, dur); ok {
		t.Fatal("ActiveFor did not clear active state on zero duration")
	}

	// Retargeting replaces prior target, empty target clears, Clear stops.
	sweep.Trigger("row-1", t0)
	sweep.Trigger("row-2", t0.Add(50*time.Millisecond))
	if _, ok := sweep.ActiveFor("row-1", t0.Add(60*time.Millisecond), dur); ok {
		t.Fatal("old target remained active after retarget")
	}
	if elapsed, ok := sweep.ActiveFor("row-2", t0.Add(60*time.Millisecond), dur); !ok || elapsed != 10*time.Millisecond {
		t.Fatalf("new target = (%v, %t), want (10ms, true)", elapsed, ok)
	}
	sweep.Trigger("", t0.Add(70*time.Millisecond))
	if _, ok := sweep.ActiveFor("row-2", t0.Add(70*time.Millisecond), dur); ok {
		t.Fatal("empty target did not clear active sweep")
	}
	sweep.Trigger("row-3", t0)
	sweep.Clear()
	if _, ok := sweep.ActiveFor("row-3", t0, dur); ok {
		t.Fatal("Clear did not stop active sweep")
	}
}

func TestPaintRevealSweepClampingDirectionAndExpiry(t *testing.T) {
	ui.TakeTurn(t)
	ink := s.RGB(0xFF, 0x00, 0x00)
	bg := s.RGB(0x00, 0x00, 0x00)
	dur := paintutil.RevealSweepDuration

	if paintutil.PaintRevealSweep(nil, ui.Rect{W: 100, H: 20}, 4, 100*time.Millisecond, dur, ink, 0.5, false) {
		t.Fatal("nil painter returned true")
	}

	render := func(bounds ui.Rect, radius float32, elapsed, d time.Duration, col s.Color, alpha float32, rtl bool) (bool, *ui.Tester) {
		var active bool
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
				active = paintutil.PaintRevealSweep(p, bounds, radius, elapsed, d, col, alpha, rtl)
			})
		}, 200, 40)
		tt.Frame()
		return active, tt
	}

	assertAllBlack := func(t *testing.T, tt *ui.Tester, label string) {
		t.Helper()
		pix := tt.Image().Pix
		for i := 0; i < len(pix); i += 4 {
			if pix[i] != 0 || pix[i+1] != 0 || pix[i+2] != 0 {
				t.Fatalf("%s painted non-background pixel at %d: %v",
					label, i/4, color.RGBA{R: pix[i], G: pix[i+1], B: pix[i+2], A: pix[i+3]})
			}
		}
	}

	box := ui.Rect{X: 20, Y: 8, W: 160, H: 24}

	// Start (elapsed == 0): returns true to schedule next frame, paints nothing (sin(0) == 0).
	active, tt := render(box, 6, 0, dur, ink, 0.5, false)
	if !active {
		tt.Close()
		t.Fatal("elapsed == 0 should return active=true")
	}
	assertAllBlack(t, tt, "elapsed=0")
	tt.Close()

	// Early sweep (t = 0.25): LTR brighter on left side, RTL brighter on right side, clipped outside box.
	early := dur / 4
	activeLTR, ttLTR := render(box, 6, early, dur, ink, 0.6, false)
	defer ttLTR.Close()
	activeRTL, ttRTL := render(box, 6, early, dur, ink, 0.6, true)
	defer ttRTL.Close()
	if !activeLTR || !activeRTL {
		t.Fatalf("expected active early sweep: ltr=%t rtl=%t", activeLTR, activeRTL)
	}
	imgLTR, imgRTL := ttLTR.Image(), ttRTL.Image()
	leftX, rightX, midY := int(box.X+28), int(box.X+box.W-28), int(box.Y+box.H/2)
	if imgLTR.RGBAAt(leftX, midY).R <= imgLTR.RGBAAt(rightX, midY).R+20 {
		t.Fatalf("LTR early sweep not weighted left: left=%v right=%v", imgLTR.RGBAAt(leftX, midY), imgLTR.RGBAAt(rightX, midY))
	}
	if imgRTL.RGBAAt(rightX, midY).R <= imgRTL.RGBAAt(leftX, midY).R+20 {
		t.Fatalf("RTL early sweep not weighted right: left=%v right=%v", imgRTL.RGBAAt(leftX, midY), imgRTL.RGBAAt(rightX, midY))
	}
	if out := imgLTR.RGBAAt(4, midY); out.R != 0 || out.G != 0 || out.B != 0 {
		t.Fatalf("sweep escaped clip bounds on left: %v", out)
	}
	if out := imgLTR.RGBAAt(196, midY); out.R != 0 || out.G != 0 || out.B != 0 {
		t.Fatalf("sweep escaped clip bounds on right: %v", out)
	}

	// Midpoint peak > early and peakAlpha > 1 clamps cleanly without panic or overflow.
	activeMid, ttMid := render(box, -4, dur/2, dur, ink, 2.5, false)
	defer ttMid.Close()
	if !activeMid {
		t.Fatal("midpoint with clamped alpha should return true")
	}
	if got := ttMid.Image().RGBAAt(int(box.X+box.W/2), midY).R; got < 180 {
		t.Fatalf("clamped midpoint intensity too low: %d", got)
	}

	// Late sweep (t = 0.75): LTR moves to right side.
	activeLate, ttLate := render(box, 6, 3*dur/4, dur, ink, 0.6, false)
	defer ttLate.Close()
	if !activeLate {
		t.Fatal("late sweep should return true")
	}
	imgLate := ttLate.Image()
	if imgLate.RGBAAt(rightX, midY).R <= imgLate.RGBAAt(leftX, midY).R+20 {
		t.Fatalf("LTR late sweep did not travel right: left=%v right=%v", imgLate.RGBAAt(leftX, midY), imgLate.RGBAAt(rightX, midY))
	}

	// Expired and invalid inputs return false and paint zero pixels.
	nan32 := float32(math.NaN())
	inf32 := float32(math.Inf(1))
	for _, tc := range []struct {
		name    string
		bounds  ui.Rect
		elapsed time.Duration
		dur     time.Duration
		col     s.Color
		alpha   float32
	}{
		{"exact expiry", box, dur, dur, ink, 0.5},
		{"past expiry", box, dur + 50*time.Millisecond, dur, ink, 0.5},
		{"negative elapsed", box, -time.Millisecond, dur, ink, 0.5},
		{"zero duration", box, 10 * time.Millisecond, 0, ink, 0.5},
		{"negative duration", box, 10 * time.Millisecond, -dur, ink, 0.5},
		{"zero width", ui.Rect{X: 10, Y: 10, W: 0, H: 20}, dur / 2, dur, ink, 0.5},
		{"zero height", ui.Rect{X: 10, Y: 10, W: 20, H: 0}, dur / 2, dur, ink, 0.5},
		{"nan bounds", ui.Rect{X: nan32, Y: 10, W: 20, H: 20}, dur / 2, dur, ink, 0.5},
		{"overflow bounds", ui.Rect{X: 2e38, Y: 10, W: 2e38, H: 20}, dur / 2, dur, ink, 0.5},
		{"transparent ink", box, dur / 2, dur, s.Transparent, 0.5},
		{"zero alpha", box, dur / 2, dur, ink, 0},
		{"negative alpha", box, dur / 2, dur, ink, -0.2},
		{"nan alpha", box, dur / 2, dur, ink, nan32},
		{"inf alpha", box, dur / 2, dur, ink, inf32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, tester := render(tc.bounds, 4, tc.elapsed, tc.dur, tc.col, tc.alpha, false)
			defer tester.Close()
			if got {
				t.Fatalf("%s returned active=true, want false", tc.name)
			}
			assertAllBlack(t, tester, tc.name)
		})
	}
}
