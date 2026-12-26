package dashpath

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRoundedRect(t *testing.T) {
	r := ui.Rect{X: 10, Y: 20, W: 80, H: 20}
	for _, tc := range []struct {
		name      string
		radius    float32
		period    float64
		wantHalf  float64
		hasCorner bool
	}{
		{"square", 0, 12, 200.0 / (2 * 17), true},
		{"negative radius", -5, 100, 200.0 / (2 * 8), true},
		{"rounded", 5, 10, (160 + 10*math.Pi) / (2 * 19), false},
		{"clamped radius", 40, 10, (120 + 20*math.Pi) / (2 * 18), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p ui.Path
			p.Circle(-30, -30, 4)
			got := RoundedRect(&p, r, tc.radius, tc.period, ui.ButtCap)
			if math.Abs(float64(got)-tc.wantHalf) > 1e-5 {
				t.Errorf("half-period = %v, want %v", got, tc.wantHalf)
			}
			if got := p.Bounds(); got != r {
				t.Errorf("path bounds = %v, want %v", got, r)
			}
			if !p.Contains(50, 30) || p.Contains(10.5, 20.5) != tc.hasCorner {
				t.Errorf("unexpected interior for radius %v", tc.radius)
			}
		})
	}
}

func TestRoundedRectEmptyClearsPath(t *testing.T) {
	var p ui.Path
	p.Circle(20, 20, 10)
	if got := RoundedRect(&p, ui.Rect{}, 10, 7, ui.RoundCap); got != 0 || p.Bounds() != (ui.Rect{}) {
		t.Errorf("empty perimeter returned %v, bounds %v", got, p.Bounds())
	}
}

func TestRoundedRectWithoutPath(t *testing.T) {
	if got := RoundedRect(nil, ui.Rect{W: 20, H: 10}, 2, 7, ui.RoundCap); got != 0 {
		t.Errorf("nil path returned half-period %v", got)
	}
}

func TestRoundedRectLargeFinitePerimeter(t *testing.T) {
	const side = 0x1p126
	r := ui.Rect{W: side, H: side}
	var p ui.Path
	if got := RoundedRect(&p, r, 0, side, ui.RoundCap); got != side/4 || p.Bounds() != r {
		t.Errorf("large perimeter: half-period %v, bounds %v, want %v and %v", got, p.Bounds(), float32(side/4), r)
	}
}

func TestRoundedRectPeriodTie(t *testing.T) {
	var p ui.Path
	r := ui.Rect{W: 40, H: math.Nextafter32(3.75, 0)}
	const want = float32(87.5 / (2 * 13))
	if got := RoundedRect(&p, r, 0, 7, ui.RoundCap); got != want {
		t.Errorf("half-period = %v, want %v for 12.5 periods rounded up", got, want)
	}
}

func TestRoundedRectUnusableGeometry(t *testing.T) {
	r := ui.Rect{W: 100, H: 20}
	for _, tc := range []struct {
		name   string
		rect   ui.Rect
		radius float32
		period float64
	}{
		{"collapsed height", ui.Rect{W: 100}, 2, 7},
		{"negative width", ui.Rect{W: -1, H: 20}, 2, 7},
		{"NaN origin", ui.Rect{X: float32(math.NaN()), W: 100, H: 20}, 2, 7},
		{"infinite origin", ui.Rect{Y: float32(math.Inf(-1)), W: 100, H: 20}, 2, 7},
		{"infinite width", ui.Rect{W: float32(math.Inf(1)), H: 20}, 2, 7},
		{"overflowing endpoint", ui.Rect{X: math.MaxFloat32, W: math.MaxFloat32, H: 20}, 2, 7},
		{"collapsed endpoint", ui.Rect{X: math.MaxFloat32, W: 1, H: 20}, 2, 7},
		{"NaN radius", r, float32(math.NaN()), 7},
		{"infinite radius", r, float32(math.Inf(1)), 7},
		{"zero period", r, 2, 0},
		{"negative period", r, 2, -1},
		{"infinite period", r, 2, math.Inf(1)},
		{"NaN period", r, 2, math.NaN()},
		{"unrepresentable half-period", r, 2, math.SmallestNonzeroFloat64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p ui.Path
			p.Circle(20, 20, 10)
			if got := RoundedRect(&p, tc.rect, tc.radius, tc.period, ui.ButtCap); got != 0 || p.Bounds() != (ui.Rect{}) {
				t.Errorf("half-period = %v, path bounds %v, want zero and empty", got, p.Bounds())
			}
		})
	}
}

func TestRoundedRectLargeCoordinateControlBounds(t *testing.T) {
	// At X = 2^24, ULP above X is 2 while ULP below X is 1; control points
	// must never escape [x, right] x [y, bottom].
	r := ui.Rect{X: 1 << 24, Y: 0, W: 10, H: 10}
	var p ui.Path
	seg := RoundedRect(&p, r, 1, 7, ui.ButtCap)
	if seg <= 0 {
		t.Fatalf("expected positive half-period, got %v", seg)
	}
	b := p.Bounds()
	wantRight := r.X + r.W
	wantBottom := r.Y + r.H
	if b.X < r.X || b.Y < r.Y || b.X+b.W > wantRight || b.Y+b.H > wantBottom {
		t.Fatalf("path bounds %+v escaped [%v,%v] x [%v,%v]", b, r.X, wantRight, r.Y, wantBottom)
	}
}

func TestRoundedRectLargeCoordinateTangentOrder(t *testing.T) {
	cases := []struct {
		name   string
		rect   ui.Rect
		radius float32
		period float64
	}{
		{"large-x-inverted-tangents", ui.Rect{X: 1 << 24, Y: 0, W: 10.9, H: 10.9}, 6, 7},
		{"large-y-inverted-tangents", ui.Rect{X: 0, Y: 1 << 24, W: 10.9, H: 10.9}, 6, 7},
		{"large-xy-narrow-pill", ui.Rect{X: 1 << 24, Y: 1 << 24, W: 2.1, H: 10.9}, 6, 7},
		{"large-x-small-radius", ui.Rect{X: 1 << 24, Y: 0, W: 10, H: 10}, 1, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, ok := roundedGeometry(tc.rect, tc.radius, tc.period)
			if !ok || !(g.seg > 0) {
				t.Fatalf("roundedGeometry(%+v, %v) failed: ok=%v seg=%v", tc.rect, tc.radius, ok, g.seg)
			}
			if !(g.x <= g.cx0 && g.cx0 <= g.x0 && g.x0 <= g.x1 && g.x1 <= g.cx1 && g.cx1 <= g.right) {
				t.Fatalf("non-monotonic X tangents/controls: x=%v cx0=%v x0=%v x1=%v cx1=%v right=%v", g.x, g.cx0, g.x0, g.x1, g.cx1, g.right)
			}
			if !(g.y <= g.cy0 && g.cy0 <= g.y0 && g.y0 <= g.y1 && g.y1 <= g.cy1 && g.cy1 <= g.bottom) {
				t.Fatalf("non-monotonic Y tangents/controls: y=%v cy0=%v y0=%v y1=%v cy1=%v bottom=%v", g.y, g.cy0, g.y0, g.y1, g.cy1, g.bottom)
			}
			var p ui.Path
			seg := RoundedRect(&p, tc.rect, tc.radius, tc.period, ui.ButtCap)
			if seg != g.seg {
				t.Fatalf("RoundedRect seg=%v, want %v", seg, g.seg)
			}
			b := p.Bounds()
			if b.X < g.x || b.Y < g.y || b.X+b.W > g.right || b.Y+b.H > g.bottom {
				t.Fatalf("path bounds %+v escaped [%v,%v] x [%v,%v]", b, g.x, g.right, g.y, g.bottom)
			}
		})
	}
}
