package theme_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadiusLadders(t *testing.T) {
	for _, tc := range []struct {
		style theme.RadiusStyle
		want  [5]float32
	}{
		{theme.RadiusCompact, [5]float32{2, 3, 4, 5, 6}},
		{theme.RadiusSoft, [5]float32{3, 5, 8, 10, 12}},
		{theme.RadiusSharp, [5]float32{}},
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
	}
	for _, tc := range [][3]float32{{0, 4, 0}, {3, 2, 5}, {3, -2, 3}, {999, 4, 999}, {-3, 4, 0}} {
		if got := theme.OuterRadius(tc[0], tc[1]); got != tc[2] {
			t.Fatalf("outer %v = %v", tc, got)
		}
	}
}
