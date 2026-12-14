package calendar_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodayDotAndNumeralInRangeWash(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				tok := theme.ResolveOptions(o, false)
				checkTodayDotAndNumeralInRangeWash(t, o, tok.Surface.Canvas)
			})
		}
	}
}

func TestTranslucentTodayDotAndNumeralInRangeWash(t *testing.T) {
	o := theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent}
	checkTodayDotAndNumeralInRangeWash(t, o, s.RGB(255, 255, 255))
}

func checkTodayDotAndNumeralInRangeWash(t *testing.T, o theme.AppearanceOptions, host s.Color) {
	t.Helper()
	today := calDay(2026, 5, 15)
	start, end := today.AddDate(0, 0, -2), today.AddDate(0, 0, 2)
	value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: start, End: end}})
	var state calendar.State
	tt := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host)).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Get().Surface.Overlay))
			})).Children(func() {
				calendar.Calendar(&state, value, calendar.Options{
					Mode:  calendar.CalendarRange,
					Today: constTime(today),
				})
			})
		})
	}, testkit.WithSize(340, 410), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(o.HighContrast))
	tt.SetLocale("en")
	tok := tt.Tokens().Peek()
	overlayBg := theme.Composite(tok.Surface.Overlay, host)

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
	check := func(stateName string, wash s.Color) {
		t.Helper()
		img := tt.Image()
		px := img.RGBAAt(int(x), int(r.Y+r.H-5.5))
		dot := s.RGB(px.R, px.G, px.B)
		backdrop := theme.Composite(wash, overlayBg)
		if ratio := theme.ContrastRatio(dot, backdrop); ratio < theme.ContrastNormalText {
			t.Errorf("%s: today dot contrast %.2f", stateName, ratio)
		}
		var numeralMatchesDot bool
		for py := int(y) - 7; py < int(y)+7; py++ {
			for pxX := int(x) - 10; pxX < int(x)+10; pxX++ {
				numeralMatchesDot = numeralMatchesDot || img.RGBAAt(pxX, py) == px
			}
		}
		if !numeralMatchesDot {
			t.Errorf("%s: today numeral does not use the dot ink", stateName)
		}
	}
	check("confirmed middle", tok.Selection.Surface)
	tt.MoveTo(ui.Point{X: x, Y: y})
	check("hovered confirmed middle", tok.Selection.SurfaceHover)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	check("pressed confirmed middle", tok.Selection.SurfacePressed)
	tt.CancelPress()

	v := value.Peek()
	v.End = time.Time{}
	value.Set(v)
	tt.Frame()
	e := cell(end)
	tt.MoveTo(ui.Point{X: e.X + e.W/2, Y: e.Y + e.H/2})
	check("preview middle", tok.Selection.Surface)
	tt.MoveTo(ui.Point{X: x, Y: y})
	check("preview end", tok.Selection.SurfaceHover)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	check("pressed preview end", tok.Selection.SurfacePressed)
}
