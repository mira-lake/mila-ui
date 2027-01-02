package spinnerpaint

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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

func BenchmarkTransparentArc(b *testing.B) {
	b.ReportAllocs()
	measured := false
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(20)).Draw(func(p *ui.Painter, r ui.Rect) {
			if measured {
				return
			}
			measured = true
			for b.Loop() {
				PaintArc(p, r, s.RGBA(7, 0, 0, 0), s.Transparent, 0)
			}
		})
	}, 32, 32)
	defer tt.Close()
}

func TestPaintArcRejectsInvalidGeometry(t *testing.T) {
	ui.TakeTurn(t)
	base := ui.Rect{X: 4, Y: 5, W: 20, H: 20}
	testPaint := func(t *testing.T, rect ui.Rect, head float64) {
		t.Helper()
		paint := false
		var box ui.Element
		tt := ui.NewTester(func() {
			box = ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#333333"))).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				if paint {
					PaintArc(p, rect, s.Hex("#ffffff"), s.Hex("#ff0000"), head)
				}
			})
		}, 32, 32)
		defer tt.Close()
		before := tt.Image()
		paint = true
		box.Repaint()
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
	ui.TakeTurn(t)
	// Straddle the half-pixel threshold including the renderer's 0.001 pixel tolerance at 1.25x.
	box := ui.Rect{X: 15.399199, Y: 15.399199, W: 20, H: 20}
	track := s.Hex("#ff0000")
	render := func(draw func(*ui.Painter)) []byte {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(s.Fill)).DrawOver(func(p *ui.Painter, _ ui.Rect) { draw(p) })
		}, 48, 48)
		defer tt.Close()
		tt.SetScale(1.25)
		return append([]byte(nil), tt.Image().Pix...)
	}
	diameter := box.W
	stroke := diameter * .075
	inset := stroke * 1.2
	size := diameter - 2*inset
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	centered := ui.Rect{X: float32(float64(cx) - float64(size)/2), Y: float32(float64(cy) - float64(size)/2), W: size, H: size}
	insetRect := ui.Rect{X: cx - diameter/2 + inset, Y: cy - diameter/2 + inset, W: size, H: size}
	empty := render(func(*ui.Painter) {})
	var tracks [2][]byte
	for i, tc := range []struct {
		name  string
		paint func(*ui.Painter, ui.Rect, s.Color, s.Color, float64)
		rect  ui.Rect
	}{{"centered", PaintArc, centered}, {"inset", PaintArcWithInsetTrack, insetRect}} {
		paint := func(track s.Color) []byte {
			return render(func(p *ui.Painter) { tc.paint(p, box, s.RGBA(7, 0, 0, 0), track, 0) })
		}
		if !bytes.Equal(paint(s.Transparent), empty) {
			t.Errorf("%s: transparent ink and track changed the image", tc.name)
		}
		want := render(func(p *ui.Painter) { p.Border(tc.rect, track, stroke, size/2) })
		tracks[i] = paint(track)
		if bytes.Equal(want, empty) || !bytes.Equal(tracks[i], want) {
			t.Errorf("%s: transparent arc differs from the visible track alone", tc.name)
		}
	}
	if bytes.Equal(tracks[0], tracks[1]) {
		t.Fatal("test box does not distinguish centered from inset track pixel snapping")
	}
}

func BenchmarkVisibleArc(b *testing.B) {
	for _, mode := range []string{"light", "dark"} {
		b.Run(mode, func(b *testing.B) {
			var box ui.Element
			var head float64
			tt := ui.NewTester(func() {
				c := ui.Current()
				th := *ui.Untrack(c.Theme)
				th.Dark = mode == "dark"
				c.SetTheme(&th)
				box = ui.Box().Style(s.Size(20)).Draw(func(p *ui.Painter, r ui.Rect) {
					PaintArc(p, r, s.RGB(30, 110, 210), s.Transparent, head)
				})
			}, 32, 32)
			defer tt.Close()
			b.ReportAllocs()
			for b.Loop() {
				head += 0.05
				box.Repaint()
				tt.Frame()
			}
		})
	}
}

func TestPaintArcNilPainterAndArcGeometryInvalidDiameter(t *testing.T) {
	t.Run("nil painter", func(t *testing.T) {
		PaintArc(nil, ui.Rect{W: 20, H: 20}, s.RGB(255, 255, 255), s.RGB(120, 120, 120), 0)
		PaintArcWithInsetTrack(nil, ui.Rect{W: 20, H: 20}, s.RGB(255, 255, 255), s.RGB(120, 120, 120), 0)
	})

	t.Run("invalid diameter", func(t *testing.T) {
		for _, d := range []float32{
			0,
			-10,
			float32(math.NaN()),
			float32(math.Inf(1)),
			float32(math.Inf(-1)),
		} {
			if stroke, radius := ArcGeometry(d); stroke != 0 || radius != 0 {
				t.Fatalf("ArcGeometry(%v) = (%v, %v), want (0, 0)", d, stroke, radius)
			}
		}
	})
}
