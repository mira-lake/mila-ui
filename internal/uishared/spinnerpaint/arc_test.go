package spinnerpaint

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestArcHead(t *testing.T) {
	for _, tc := range []struct {
		at               time.Time
		regular, reduced time.Duration // elapsed within each revolution
	}{
		{time.Unix(0, -1), ArcPeriod - 1, ArcReducedPeriod - ArcReducedStep},
		{time.Unix(0, 0), 0, 0},
		{time.Unix(0, 1), 1, 0},
		{time.Unix(0, int64(ArcReducedStep)-1), ArcReducedStep - 1, 0},
		{time.Unix(0, int64(ArcReducedStep)), ArcReducedStep, ArcReducedStep},
		{time.Time{}, 0, 0},
		{time.Date(9999, 12, 31, 0, 0, 0, 350000000, time.UTC), 350 * time.Millisecond, 300 * time.Millisecond},
	} {
		for _, reduced := range []bool{false, true} {
			elapsed, period := tc.regular, ArcPeriod
			if reduced {
				elapsed, period = tc.reduced, ArcReducedPeriod
			}
			want := -math.Pi/2 + float64(elapsed)/float64(period)*2*math.Pi
			if got := ArcHead(tc.at, reduced); got != want {
				t.Errorf("ArcHead(%v, %t) = %v, want %v", tc.at, reduced, got, want)
			}
		}
	}
}

func TestPaintArcRejectsInvalidGeometry(t *testing.T) {
	base := ui.Rect{X: 4, Y: 5, W: 20, H: 20}
	testPaint := func(t *testing.T, rect ui.Rect, head float64) {
		t.Helper()
		paint := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#333333")).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				if paint {
					PaintArc(p, rect, ui.Hex("#ffffff"), ui.Hex("#ff0000"), head)
				}
			})
		}, 32, 32)
		before := tt.Image()
		paint = true
		tt.Frame()
		if changed := !bytes.Equal(before.Pix, tt.Image().Pix); changed != (rect == base && head == 0) {
			t.Errorf("paint changed pixels = %t for rect %+v, head %v", changed, rect, head)
		}
	}
	t.Run("valid", func(t *testing.T) { testPaint(t, base, 0) })
	for _, tc := range []struct {
		name string
		rect ui.Rect
	}{
		{"zero width", ui.Rect{H: 20}},
		{"negative height", ui.Rect{W: 20, H: -1}},
		{"tiny", ui.Rect{W: 1, H: 1}},
		{"track fits but arc does not", ui.Rect{W: 3, H: 3}},
		{"overflowing bounds", ui.Rect{X: math.MaxFloat32, W: math.MaxFloat32, H: 20}},
	} {
		t.Run(tc.name, func(t *testing.T) { testPaint(t, tc.rect, 0) })
	}
	for _, tc := range []struct {
		name  string
		value float64
	}{
		{"NaN", math.NaN()},
		{"positive infinity", math.Inf(1)},
		{"negative infinity", math.Inf(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testPaint(t, base, tc.value)
			bad := float32(tc.value)
			testPaint(t, ui.Rect{X: bad, Y: base.Y, W: base.W, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: bad, W: base.W, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: base.Y, W: bad, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: base.Y, W: base.W, H: bad}, 0)
		})
	}
}

func TestInsetTrackPreservesFractionalPixelSnapping(t *testing.T) {
	box := ui.Rect{X: 15.4, Y: 15.4, W: 20, H: 20}
	track := ui.Hex("#ff0000")
	render := func(draw func(*ui.Painter)) []byte {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().DrawOver(func(p *ui.Painter, _ ui.Rect) { draw(p) })
		}, 48, 48)
		tt.SetScale(1.25)
		return tt.Image().Pix
	}
	want := render(func(p *ui.Painter) {
		diameter := box.W
		stroke := diameter * .075
		inset := stroke * 1.2
		cx, cy := box.X+box.W/2, box.Y+box.H/2
		rect := ui.Rect{
			X: cx - diameter/2 + inset,
			Y: cy - diameter/2 + inset,
			W: diameter - 2*inset,
			H: diameter - 2*inset,
		}
		p.Stroke(rect, track, rect.W/2, stroke)
	})
	got := render(func(p *ui.Painter) {
		PaintArcWithInsetTrack(p, box, ui.Transparent, track, 0)
	})
	if !bytes.Equal(got, want) {
		t.Fatal("inset track differs from the reference at 1.25x scale")
	}
	centered := render(func(p *ui.Painter) {
		PaintArc(p, box, ui.Transparent, track, 0)
	})
	if bytes.Equal(centered, want) {
		t.Fatal("test box does not distinguish centered from inset track pixel snapping")
	}
}
