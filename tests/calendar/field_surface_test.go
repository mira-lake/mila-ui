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
			ancestorDis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
					ui.Box().Disabled(ancestorDis).Style(s.Width(s.Fill)).Children(func() {
						calendar.DatePicker(&editSt, day, calendar.DatePickerOptions{Label: prop.Str("EditDate")})
					})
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
			sec := color.RGBA{R: tok.Action.Secondary.R, G: tok.Action.Secondary.G, B: tok.Action.Secondary.B, A: 255}
			dis := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: 255}
			wantEdit := sec
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sampleInterior := func(name string) color.RGBA {
				t.Helper()
				tr := h.MustAccessByRole(ui.RolePopUpButton, name)
				return h.Image().RGBAAt(int(tr.Bounds.X+tr.Bounds.W-36), int(tr.Bounds.Y+4))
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

			// Hover, press, release (open) + leave, then Escape: verify background and focus return.
			tr := h.MustAccessByRole(ui.RolePopUpButton, "EditDate")
			center := ui.Point{X: tr.Bounds.X + tr.Bounds.W/2, Y: tr.Bounds.Y + tr.Bounds.H/2}
			outside := ui.Point{X: 4, Y: 4}

			h.MoveTo(center)
			h.Frame()
			hoverWant := color.RGBA{R: tok.Action.SecondaryHover.R, G: tok.Action.SecondaryHover.G, B: tok.Action.SecondaryHover.B, A: 255}
			if got := sampleInterior("EditDate"); got != hoverWant {
				t.Errorf("%s hovered DatePicker trigger = %v, want SecondaryHover %v", mode, got, hoverWant)
			}

			h.Press(center, 0)
			h.Frame()
			pressWant := color.RGBA{R: tok.Action.SecondaryPressed.R, G: tok.Action.SecondaryPressed.G, B: tok.Action.SecondaryPressed.B, A: 255}
			if got := sampleInterior("EditDate"); got != pressWant {
				t.Errorf("%s pressed DatePicker trigger = %v, want SecondaryPressed %v", mode, got, pressWant)
			}

			h.Release(center)
			h.MoveTo(outside)
			h.Frame()
			if !editSt.Open() {
				t.Fatalf("%s releasing trigger did not open DatePicker popup", mode)
			}
			if got := sampleInterior("EditDate"); got != wantEdit {
				t.Errorf("%s open DatePicker trigger after pointer leave = %v, want %v", mode, got, wantEdit)
			}

			h.Key(0, ui.KeyEscape)
			h.Frame()
			if editSt.Open() {
				t.Fatalf("%s Escape did not close DatePicker popup", mode)
			}
			if !h.Focused("EditDate") {
				t.Errorf("%s Escape did not restore focus to DatePicker trigger", mode)
			}
			if got := sampleInterior("EditDate"); got != wantEdit {
				t.Errorf("%s DatePicker trigger after Escape = %v, want %v", mode, got, wantEdit)
			}

			// Ancestor disable and restore must update on the first frame without stale fill.
			ancestorDis.Set(true)
			h.Frame()
			if got := sampleInterior("EditDate"); got != dis {
				t.Errorf("%s ancestor-disabled frame 1 DatePicker trigger = %v, want Disabled.Surface %v", mode, got, dis)
			}
			h.Frame()
			if got := sampleInterior("EditDate"); got != dis {
				t.Errorf("%s ancestor-disabled settled DatePicker trigger = %v, want Disabled.Surface %v", mode, got, dis)
			}

			ancestorDis.Set(false)
			h.Frame()
			if got := sampleInterior("EditDate"); got != wantEdit {
				t.Errorf("%s ancestor-restore frame 1 DatePicker trigger = %v, want %v", mode, got, wantEdit)
			}
			h.Frame()
			if got := sampleInterior("EditDate"); got != wantEdit {
				t.Errorf("%s ancestor-restore settled DatePicker trigger = %v, want %v", mode, got, wantEdit)
			}
		})
	}
}
