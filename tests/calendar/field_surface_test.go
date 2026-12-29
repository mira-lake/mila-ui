package calendar_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateTriggersEditableWhiteAndLockedGrayAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var editSt, roSt, disSt, rangeSt calendar.DateFieldState
			var reelSt calendar.DateReelFieldState
			day := ui.NewSignal(time.Time{})
			rng := ui.NewSignal(calendar.DateRange{})
			moment := ui.NewSignal(time.Time{})

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
					calendar.DatePicker(&editSt, day, calendar.DatePickerOptions{Label: prop.Str("EditDate")})
					calendar.DatePicker(&roSt, day, calendar.DatePickerOptions{Label: prop.Str("ReadOnlyDate"), ReadOnly: prop.True})
					calendar.DatePicker(&disSt, day, calendar.DatePickerOptions{Label: prop.Str("DisabledDate")}).Disabled(true)
					calendar.DateRangePicker(&rangeSt, rng, calendar.DateRangePickerOptions{Label: prop.Str("RangeDate")})
					calendar.DateReelPicker(&reelSt, moment, calendar.DateReelPickerOptions{
						DateReelOptions: calendar.DateReelOptions{Label: prop.Str("ReelDate")},
					})
				})
			}, testkit.WithSize(420, 420), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			sec := color.RGBA{R: tok.Action.Secondary.R, G: tok.Action.Secondary.G, B: tok.Action.Secondary.B, A: 255}
			dis := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: 255}
			wantEdit := sec
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sampleInterior := func(name string) color.RGBA {
				t.Helper()
				tr := h.MustAccessByRole(ui.RolePopUpButton, name)
				return img.RGBAAt(int(tr.Bounds.X+tr.Bounds.W-36), int(tr.Bounds.Y+4))
			}

			if got := sampleInterior("EditDate"); got != wantEdit {
				t.Errorf("%s editable DatePicker trigger = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleInterior("RangeDate"); got != wantEdit {
				t.Errorf("%s editable DateRangePicker trigger = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleInterior("ReelDate"); got != wantEdit {
				t.Errorf("%s editable DateReelPicker trigger = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleInterior("ReadOnlyDate"); got != sec {
				t.Errorf("%s readonly DatePicker trigger = %v, want Action.Secondary %v", mode, got, sec)
			}
			if got := sampleInterior("DisabledDate"); got != dis {
				t.Errorf("%s disabled DatePicker trigger = %v, want Disabled.Surface %v", mode, got, dis)
			}

			// Hovering an editable trigger still switches to Action.SecondaryHover.
			tr := h.MustAccessByRole(ui.RolePopUpButton, "EditDate")
			h.MoveTo(ui.Point{X: tr.Bounds.X + tr.Bounds.W/2, Y: tr.Bounds.Y + tr.Bounds.H/2})
			h.Frame()
			hoverWant := color.RGBA{R: tok.Action.SecondaryHover.R, G: tok.Action.SecondaryHover.G, B: tok.Action.SecondaryHover.B, A: 255}
			if got := h.Image().RGBAAt(int(tr.Bounds.X+tr.Bounds.W-36), int(tr.Bounds.Y+4)); got != hoverWant {
				t.Errorf("%s hovered DatePicker trigger = %v, want SecondaryHover %v", mode, got, hoverWant)
			}
		})
	}
}
