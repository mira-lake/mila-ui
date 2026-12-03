package calendar_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDatePickersEmbedClearButtonInsideTrigger(t *testing.T) {
	today := time.Date(2026, time.November, 12, 14, 30, 0, 0, time.UTC)

	t.Run("DatePicker", func(t *testing.T) {
		var st calendar.DateFieldState
		val := today
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DatePicker(c, &st, &val, calendar.DatePickerOptions{
				Label:     "Due date",
				Today:     today,
				Clearable: true,
			})
		}, 480, 200)
		tt.SetLocale("en")
		tt.Frame()
		trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Due date")
		if !ok {
			t.Fatal("missing DatePicker trigger")
		}
		clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
		if !ok {
			t.Fatal("missing DatePicker clear button")
		}
		if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W ||
			clr.Bounds.Y < trig.Bounds.Y || clr.Bounds.Y+clr.Bounds.H > trig.Bounds.Y+trig.Bounds.H {
			t.Fatalf("clear button must sit inside trigger frame: clear=%+v trigger=%+v", clr.Bounds, trig.Bounds)
		}
		if err := tt.Click("Clear date"); err != nil {
			t.Fatal(err)
		}
		if !val.IsZero() || st.Open {
			t.Fatalf("clicking inline clear failed or opened popup: val=%v open=%v", val, st.Open)
		}
	})

	t.Run("DateRangePicker", func(t *testing.T) {
		var st calendar.DateFieldState
		val := calendar.DateRange{Start: today, End: today.AddDate(0, 0, 5)}
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DateRangePicker(c, &st, &val, calendar.DateRangePickerOptions{
				Label:     "Period",
				Today:     today,
				Clearable: true,
			})
		}, 480, 200)
		tt.SetLocale("en")
		tt.Frame()
		trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Period")
		if !ok {
			t.Fatal("missing DateRangePicker trigger")
		}
		clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
		if !ok {
			t.Fatal("missing DateRangePicker clear button")
		}
		if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W {
			t.Fatalf("range clear button outside trigger: clear=%+v trigger=%+v", clr.Bounds, trig.Bounds)
		}
		if err := tt.Click("Clear date"); err != nil {
			t.Fatal(err)
		}
		if !val.Start.IsZero() || !val.End.IsZero() || st.Open {
			t.Fatalf("clicking inline range clear failed or opened popup: val=%+v open=%v", val, st.Open)
		}
	})

	t.Run("DateReelPicker", func(t *testing.T) {
		var st calendar.DateReelFieldState
		val := today
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DateReelPicker(c, &st, &val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:        "Schedule",
					Today:        today,
					ReduceMotion: true,
				},
				Clearable: true,
			})
		}, 480, 200)
		tt.SetLocale("en")
		tt.Frame()
		trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Schedule")
		if !ok {
			t.Fatal("missing DateReelPicker trigger")
		}
		clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date and time")
		if !ok {
			t.Fatal("missing DateReelPicker clear button")
		}
		if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W {
			t.Fatalf("reel clear button outside trigger: clear=%+v trigger=%+v", clr.Bounds, trig.Bounds)
		}
		if err := tt.Click("Clear date and time"); err != nil {
			t.Fatal(err)
		}
		if !val.IsZero() || st.Open {
			t.Fatalf("clicking inline reel clear failed or opened popup: val=%v open=%v", val, st.Open)
		}
	})
}

func TestDateReelCJKColumnOrderAndLensScopedFocus(t *testing.T) {
	today := time.Date(2026, time.November, 12, 14, 30, 0, 0, time.UTC)

	t.Run("CJK-YMD-order", func(t *testing.T) {
		val := today
		var state calendar.DateReelState
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
				Label:        "日期时间",
				Layout:       calendar.DateReelCalendar,
				Clock:        calendar.DateReelClock24,
				Today:        today,
				ReduceMotion: true,
			})
		}, 620, 460)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		year, okY := tt.AccessByRole(ui.RoleStepper, "年份")
		month, okM := tt.AccessByRole(ui.RoleStepper, "月份")
		day, okD := tt.AccessByRole(ui.RoleStepper, "日期")
		hour, okH := tt.AccessByRole(ui.RoleStepper, "小时")
		minute, okMin := tt.AccessByRole(ui.RoleStepper, "分钟")
		if !okY || !okM || !okD || !okH || !okMin {
			t.Fatalf("missing Chinese calendar reel columns: y=%v m=%v d=%v h=%v min=%v", okY, okM, okD, okH, okMin)
		}
		if !(year.Bounds.X < month.Bounds.X && month.Bounds.X < day.Bounds.X && day.Bounds.X < hour.Bounds.X && hour.Bounds.X < minute.Bounds.X) {
			t.Fatalf("expected zh-Hans Y-M-D-H-M order, got X: year=%.1f month=%.1f day=%.1f hour=%.1f min=%.1f",
				year.Bounds.X, month.Bounds.X, day.Bounds.X, hour.Bounds.X, minute.Bounds.X)
		}

		// English locale retains Month-Day-Year order.
		tt.SetLocale("en")
		tt.Frame()
		enMonth, okEM := tt.AccessByRole(ui.RoleStepper, "Month")
		enDay, okED := tt.AccessByRole(ui.RoleStepper, "Day")
		enYear, okEY := tt.AccessByRole(ui.RoleStepper, "Year")
		if !okEM || !okED || !okEY {
			t.Fatalf("missing English calendar reel columns: m=%v d=%v y=%v", okEM, okED, okEY)
		}
		if !(enMonth.Bounds.X < enDay.Bounds.X && enDay.Bounds.X < enYear.Bounds.X) {
			t.Fatalf("expected en M-D-Y order, got X: month=%.1f day=%.1f year=%.1f", enMonth.Bounds.X, enDay.Bounds.X, enYear.Bounds.X)
		}
	})

	t.Run("LensScopedFocusRing", func(t *testing.T) {
		val := today
		var state calendar.DateReelState
		darkTheme := theme.Theme(true)
		tok := theme.TokensFor(darkTheme)
		ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(darkTheme)
			calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
				Label:        "Reel",
				Layout:       calendar.DateReelCalendar,
				Clock:        calendar.DateReelClock24,
				Today:        today,
				ReduceMotion: true,
			})
		}, 620, 460)
		tt.SetLocale("en")
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		col, ok := tt.AccessByRole(ui.RoleStepper, "Month")
		if !ok || !col.Focused {
			t.Fatalf("expected Month column focused after Tab, got %+v", col)
		}
		img := tt.Image()
		// Upper edge of the drum (well above the center lens) must NOT show the focus ring.
		topEdgeY := int(col.Bounds.Y) + 2
		for x := int(col.Bounds.X) + 4; x < int(col.Bounds.X+col.Bounds.W)-4; x++ {
			if img.RGBAAt(x, topEdgeY) == ring {
				t.Fatalf("full-column focus ring leaked above lens band at (%d,%d)", x, topEdgeY)
			}
		}
		// Center lens band MUST display the focused contour.
		centerY := int(col.Bounds.Y + col.Bounds.H/2)
		foundInLens := false
		for y := centerY - 22; y <= centerY+22; y++ {
			for x := int(col.Bounds.X); x < int(col.Bounds.X+col.Bounds.W); x++ {
				if img.RGBAAt(x, y) == ring {
					foundInLens = true
					break
				}
			}
			if foundInLens {
				break
			}
		}
		if !foundInLens {
			t.Fatalf("focused drum missing lens-scoped focus contour (%v) around centerY=%d", ring, centerY)
		}
	})
}
