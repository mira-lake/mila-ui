package hold

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestHoldNonFiniteMathAndPaintFillNilGuard(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	for _, u := range []float32{nan, posInf, negInf} {
		if got := Smoothstep(u); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got != 0 {
			t.Errorf("Smoothstep(%v) = %v, want 0", u, got)
		}
	}

	for _, tc := range []struct{ from, elapsed float32 }{
		{nan, 0.5},
		{0.5, nan},
		{nan, nan},
		{posInf, 0.5},
		{0.5, posInf},
		{negInf, negInf},
	} {
		fraction, fill, edge := RetractSample(tc.from, tc.elapsed)
		for _, v := range []float32{fraction, fill, edge} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Errorf("RetractSample(%v, %v) returned non-finite (%v, %v, %v)", tc.from, tc.elapsed, fraction, fill, edge)
				break
			}
		}
	}

	// Nil painter must return cleanly without panicking.
	PaintFill(nil, ui.Rect{X: 0, Y: 0, W: 80, H: 24}, 4, 0.5, s.RGB(255, 0, 0), s.Transparent, s.Transparent, false, true)

	// Non-finite fraction or bounds must draw zero pixels without panicking.
	ui.TakeTurn(t)
	bg := s.RGB(0, 0, 0)
	fill := s.RGB(255, 0, 0)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
			PaintFill(p, ui.Rect{X: 0, Y: 0, W: 80, H: 24}, 4, nan, fill, s.Transparent, s.Transparent, false, false)
			PaintFill(p, ui.Rect{X: 0, Y: 0, W: 80, H: 24}, 4, posInf, fill, s.Transparent, s.Transparent, false, false)
			PaintFill(p, ui.Rect{X: 0, Y: 0, W: posInf, H: 24}, 4, 0.5, fill, s.Transparent, s.Transparent, false, false)
			PaintFill(p, ui.Rect{X: nan, Y: 0, W: 80, H: 24}, 4, 0.5, fill, s.Transparent, s.Transparent, false, false)
		})
	}, 80, 24)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	img := tt.Image()
	want := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := 0; y < 24; y++ {
		for x := 0; x < 80; x++ {
			if got := img.RGBAAt(x, y); got != want {
				t.Fatalf("non-finite PaintFill drew pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestRetractTrackerZeroDurationDoesNotStayActive(t *testing.T) {
	start := time.Unix(10, 0)
	for _, tc := range []struct {
		name        string
		base, extra time.Duration
	}{
		{"zero", 0, 0},
		{"negative", -50 * time.Millisecond, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r RetractTracker
			r.TrackActive(start, time.Second)
			if r.Sync(start.Add(500*time.Millisecond), true, false, tc.base, tc.extra) {
				at, dur, from := r.RetractTiming()
				t.Fatalf("Sync(%s) remained active: start=%v dur=%v from=%v", tc.name, !at.IsZero(), dur, from)
			}
			if at, _, _ := r.RetractTiming(); !at.IsZero() {
				t.Fatalf("Sync(%s) recorded non-zero retractStart=%v", tc.name, at)
			}
		})
	}
}

func TestBindTypedNilDisabledDoesNotPanic(t *testing.T) {
	ui.TakeTurn(t)
	const duration = 500 * time.Millisecond
	var typedNil *ui.Signal[bool]
	var fired int
	var binding *Binding

	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		binding = Bind(b, Options{
			Duration:  func() time.Duration { return duration },
			Disabled:  typedNil,
			OnConfirm: func() { fired++ },
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(duration)
	tt.Release(ui.Point{X: 20, Y: 20})
	if !binding.Start().Peek().IsZero() || fired != 1 {
		t.Fatalf("typed-nil Disabled hold failed: start=%v fired=%d", binding.Start().Peek(), fired)
	}
}
