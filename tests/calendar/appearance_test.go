package calendar_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarRangeSelectionColors(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := theme.TokensForAppearance(a)
			today := calDay(2026, time.November, 20)
			start := calDay(2026, time.November, 10)
			value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: start, End: start.AddDate(0, 0, 2)}}
			var state calendar.CalendarState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					calendar.Calendar(c, &state, calendar.CalendarOptions{
						Today: today, Value: value, Mode: calendar.CalendarRange,
						OnChange: func(next calendar.CalendarValue) { value = next },
					})
				})
			}, 340, 420)
			tt.SetLocale("en")
			day := func(label string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || !info.Checked {
					t.Fatalf("selected range day %q was not exposed: %+v", label, info)
				}
				return info.Bounds
			}
			endpoint := day("November 10, 2026")
			middle := day("November 11, 2026")
			check := func(label string, x, y float32, c ui.Color) {
				t.Helper()
				want := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
				got := tt.Image().RGBAAt(int(x), int(y))
				// The software rasterizer can round source-over blending by one byte.
				dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
				if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
					t.Errorf("%s = %v, want %v", label, got, want)
				}
			}
			face := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			check("endpoint", endpoint.X+10, endpoint.Y+6, face)
			check("endpoint edge", endpoint.X+endpoint.W/2, endpoint.Y, tok.Selection.Border)
			check("range interior", middle.X+6, middle.Y+6, face)
			if o.Mode == theme.AppearanceBlack {
				check("OLED range edge", middle.X+middle.W/2, middle.Y, tok.Selection.Border)
			}
			tt.Move(endpoint.X+endpoint.W/2, endpoint.Y+endpoint.H/2)
			check("selected hover", endpoint.X+10, endpoint.Y+6, theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Canvas))
			tt.Press(endpoint.X+endpoint.W/2, endpoint.Y+endpoint.H/2)
			check("selected press", endpoint.X+10, endpoint.Y+6, theme.Composite(tok.Selection.SurfacePressed, tok.Surface.Canvas))
		})
	}
}
