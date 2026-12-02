package calendar_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

func TestTodayDotAndNumeralInRangeWash(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				checkTodayDotAndNumeralInRangeWash(t, a, a.Tokens().Surface.Canvas)
			})
		}
	}
}

func TestTranslucentTodayDotAndNumeralInRangeWash(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent})
	checkTodayDotAndNumeralInRangeWash(t, a, ui.RGB(255, 255, 255))
}

func checkTodayDotAndNumeralInRangeWash(t *testing.T, a *theme.Appearance, host ui.Color) {
	t.Helper()
	tok := a.Tokens()
	overlay := theme.Composite(tok.Surface.Overlay, host)
	today := calDay(2026, 5, 15)
	start, end := today.AddDate(0, 0, -2), today.AddDate(0, 0, 2)
	value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: start, End: end}}
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, a)
		ui.Box(c).Fill().Background(host).Children(func() {
			ui.Box(c).Fill().Background(tok.Surface.Overlay).Children(func() {
				calendar.Calendar(c, &state, calendar.Options{Mode: calendar.CalendarRange, Value: value, Today: today})
			})
		})
	}, 340, 410)
	tt.SetLocale("en")
	cell := func(d time.Time) ui.Rect {
		t.Helper()
		r, ok := tt.Find(d.Format("January 2, 2006"))
		if !ok {
			t.Fatalf("missing day %v", d)
		}
		return r
	}
	r := cell(today)
	x, y := r.X+r.W/2, r.Y+r.H/2
	check := func(state string, wash ui.Color) {
		t.Helper()
		img := tt.Image()
		px := img.RGBAAt(int(x), int(r.Y+r.H-5.5))
		dot := ui.RGB(px.R, px.G, px.B)
		backdrop := theme.Composite(wash, overlay)
		if ratio := theme.ContrastRatio(dot, backdrop); ratio < theme.ContrastNormalText {
			t.Errorf("%s: today dot contrast %.2f", state, ratio)
		}
		var numeralMatchesDot bool
		for py := int(y) - 7; py < int(y)+7; py++ {
			for pxX := int(x) - 10; pxX < int(x)+10; pxX++ {
				numeralMatchesDot = numeralMatchesDot || img.RGBAAt(pxX, py) == px
			}
		}
		if !numeralMatchesDot {
			t.Errorf("%s: today numeral does not use the dot ink", state)
		}
	}
	check("confirmed middle", tok.Selection.Surface)
	tt.Move(x, y)
	check("hovered confirmed middle", tok.Selection.SurfaceHover)
	tt.Press(x, y)
	check("pressed confirmed middle", tok.Selection.SurfacePressed)
	tt.CancelPress()

	value.End = time.Time{}
	tt.Frame()
	e := cell(end)
	tt.Move(e.X+e.W/2, e.Y+e.H/2)
	check("preview middle", tok.Selection.Surface)
	tt.Move(x, y)
	check("preview end", tok.Selection.SurfaceHover)
	tt.Press(x, y)
	check("pressed preview end", tok.Selection.SurfacePressed)
}
