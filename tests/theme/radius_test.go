package theme_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
)

func TestRadiusLadders(t *testing.T) {
	for _, tc := range []struct {
		style theme.RadiusStyle
		want  [5]float32
	}{
		{theme.RadiusCompact, [5]float32{2, 3, 4, 5, 6}}, {theme.RadiusSoft, [5]float32{3, 5, 8, 10, 12}}, {theme.RadiusSharp, [5]float32{}},
	} {
		app := theme.NewAppearance(theme.AppearanceOptions{Radius: tc.style})
		r := app.Tokens().Radius
		if r.Style != tc.style || [5]float32{r.Micro, r.Small, r.Control, r.Card, r.Panel} != tc.want || app.Theme.Radius != r.Control || r.Pill != 999 {
			t.Fatalf("radius %v = %+v", tc.style, r)
		}
	}
	for n := -1; n <= 16; n++ {
		raw := theme.Theme(true)
		raw.Radius = float32(n)
		tok := theme.TokensFor(raw)
		if tok.Radius.Control != max(0, float32(n)) {
			t.Fatalf("control radius %d = %v", n, tok.Radius.Control)
		}
		tok.Radius.Card, tok.Radius.Panel = float32(n), float32(n)
		for _, panel := range []bool{false, true} {
			base := 14.
			if panel {
				base = 18
			}
			want := float32(max(base, math.Ceil(1.528665*float64(n)+6.3)))
			if got := tok.OLEDCornerSpec(panel, theme.CornerBracketRest).Arm; got != want {
				t.Fatalf("radius %d panel %v: arm %v, want %v", n, panel, got, want)
			}
		}
	}
	for _, tc := range [][3]float32{{0, 4, 0}, {3, 2, 5}, {3, -2, 3}, {999, 4, 999}, {-3, 4, 0}} {
		if got := theme.OuterRadius(tc[0], tc[1]); got != tc[2] {
			t.Fatalf("outer %v = %v", tc, got)
		}
	}
}

func TestNarrowBracketSeams(t *testing.T) {
	spec := theme.CornerBracketSpec{Arm: 14, StrokeWidth: 1, Bracket: ui.RGB(255, 255, 255)}
	for _, zoom := range []float32{1, 1.5} {
		for _, size := range [][2]float32{{20, 80}, {80, 20}, {20, 20}} {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetZoom(zoom)
				ui.Box(c).Size(size[0], size[1]).Background(ui.RGB(0, 0, 0)).DrawOver(func(p *ui.Painter, r ui.Rect) { theme.PaintCornerBrackets(p, r, 3, spec) })
			}, 160, 160)
			img := tt.Image()
			// Compare both sides of the seam with its center on the short edge.
			x, y := 0, 0
			if size[0] <= size[1] {
				x = int(size[0] * zoom / 2)
			} else {
				y = int(size[1] * zoom / 2)
			}
			center := img.RGBAAt(x, y)
			if center.R < 200 {
				t.Fatalf("size %v zoom %v: missing short edge at %d,%d: %v", size, zoom, x, y, center)
			}
			for _, offset := range []int{-2, -1, 1, 2} {
				px, py := x, y
				if x == 0 {
					py += offset
				} else {
					px += offset
				}
				if img.RGBAAt(px, py) != center {
					t.Fatalf("seam at %d,%d", px, py)
				}
			}
		}
	}
}
