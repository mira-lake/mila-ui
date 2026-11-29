package calendar_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarConfirmedRangeFooterStaysVisible(t *testing.T) {
	for _, viewport := range []struct{ width, height, offset int }{{1280, 900, 340}, {900, 500, 160}, {390, 650, 220}, {320, 650, 220}, {320, 400, 146}} {
		t.Run(fmt.Sprintf("%dx%d", viewport.width, viewport.height), func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, 11, 12)
			value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			original := value
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Children(func() {
					ui.Box(c).Height(float32(viewport.offset)).Shrink(0)
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						Label: "Period", Today: today, ShowToday: true, Months: 2,
						Presets: []calendar.DateRangePreset{
							{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}},
							{ID: "week", Label: "Last seven", Range: original},
							{ID: "month", Label: "This month", Range: calendar.DateRange{Start: calDay(2026, 11, 1), End: calDay(2026, 11, 30)}},
						},
					})
				})
			}, viewport.width, viewport.height)
			tt.SetLocale("zh-Hans")
			calClick(t, tt, "Period")
			popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
			if !ok {
				t.Fatal("range popup did not open")
			}
			for _, label := range []string{"取消", "确定"} {
				action, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || action.Bounds.Y < popup.Bounds.Y || action.Bounds.Y+action.Bounds.H > popup.Bounds.Y+popup.Bounds.H-12 {
					t.Fatalf("%s not fully visible on opening: action=%v popup=%v", label, action.Bounds, popup.Bounds)
				}
			}
			calClick(t, tt, "Today")
			if value != original {
				t.Fatal("preset adopted before confirmation")
			}
			apply, _ := tt.AccessByRole(ui.RoleButton, "确定")
			tt.Wheel(popup.Bounds.X+100, popup.Bounds.Y+100, 0, 120)
			tt.Frame()
			afterScroll, ok := tt.AccessByRole(ui.RoleButton, "确定")
			if !ok || afterScroll.Bounds != apply.Bounds {
				t.Fatalf("scroll moved the confirmation footer: before=%v after=%v", apply.Bounds, afterScroll.Bounds)
			}
			tt.ClickAt(apply.Bounds.X+apply.Bounds.W/2, apply.Bounds.Y+apply.Bounds.H/2)
			if state.Open || value.Start != today || value.End != today {
				t.Fatalf("visible confirmation action did not adopt the draft: open=%v value=%v today=%v apply=%v texts=%v", state.Open, value, today, apply.Bounds, tt.Texts())
			}
		})
	}
}

func TestCalendarNarrowPopupKeepsLastColumnUsable(t *testing.T) {
	for _, tc := range []struct {
		mode calendar.CalendarMode
		cell string
		want time.Time
	}{
		{calendar.CalendarDay, "November 14, 2026", calDay(2026, 11, 14)}, // Saturday is the rightmost column.
		{calendar.CalendarMonth, "Dec", calDay(2026, 12, 1)},
	} {
		t.Run(tc.cell, func(t *testing.T) {
			var state calendar.DateFieldState
			value := calDay(2026, 11, 12)
			first := time.Sunday
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(12).Children(func() {
					calendar.DatePicker(c, &state, &value, calendar.DatePickerOptions{
						Label: "Due", Today: value, Mode: tc.mode, WeekStartsOn: &first, ShowToday: true,
					})
				})
			}, 320, 650)
			tt.SetLocale("en")
			calClick(t, tt, "Due")
			popup, popupOK := tt.AccessByRole(ui.RolePopup, "Due")
			cell, cellOK := tt.AccessByRole(ui.RoleButton, tc.cell)
			if !popupOK || !cellOK || cell.Bounds.W < 32 || cell.Bounds.X+cell.Bounds.W > popup.Bounds.X+popup.Bounds.W-12 {
				t.Fatalf("last column does not fit inside the popup padding: cell=%+v popup=%+v", cell.Bounds, popup.Bounds)
			}
			tt.ClickAt(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
			if !value.Equal(tc.want) || state.Open {
				t.Fatal("last column pick did not adopt and close", value, state.Open)
			}
		})
	}
}

func TestDateRangePickerSixWeekVisibilityAndViewportPlacement(t *testing.T) {
	today := calDay(2026, time.November, 12)
	presets := []calendar.DateRangePreset{
		{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}},
		{ID: "week", Label: "Last 7 days", Range: calendar.DateRange{Start: calDay(2026, 11, 6), End: today}},
		{ID: "month", Label: "This month", Range: calendar.DateRange{Start: calDay(2026, 11, 1), End: calDay(2026, 11, 30)}},
	}

	t.Run("desktop-1440x900-six-weeks-visible", func(t *testing.T) {
		var state calendar.DateFieldState
		value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
		first := time.Monday
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Padding(20).Children(func() {
				ui.Box(c).Height(390).Shrink(0)
				calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
					Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: presets,
				})
			})
		}, 1440, 900)
		tt.SetLocale("en")
		clickDateField(t, tt, "Period")
		popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
		if !ok {
			t.Fatal("popup did not open")
		}
		trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Period")
		nov30, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
		apply, okApply := tt.AccessByRole(ui.RoleButton, "Apply")
		if !ok30 || !okApply {
			t.Fatalf("missing nov30 (%v) or apply (%v)", ok30, okApply)
		}
		if popup.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H {
			t.Fatalf("expected desktop popup to open below trigger when full height fits: trigger=%+v popup=%+v", trigger.Bounds, popup.Bounds)
		}
		if popup.Bounds.Y+popup.Bounds.H > 900-11 {
			t.Fatalf("desktop popup clipped past bottom viewport edge: %+v", popup.Bounds)
		}
		// Footer divider sits 9 DIP above Apply; Nov 30 must sit completely above the footer with zero clipping.
		if nov30.Bounds.Y+nov30.Bounds.H > apply.Bounds.Y-16 {
			t.Fatalf("6th week row (Nov 30) clipped behind footer: nov30=%+v apply=%+v", nov30.Bounds, apply.Bounds)
		}
	})

	t.Run("narrow-390x844-prefers-larger-side", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			topOffset float32
			wantAbove bool
		}{
			{"lower-half-opens-above", 430, true},
			{"upper-half-opens-below", 220, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var state calendar.DateFieldState
				value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
				first := time.Monday
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Padding(16).Children(func() {
						ui.Box(c).Height(tc.topOffset).Shrink(0)
						calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
							Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: presets,
						})
					})
				}, 390, 844)
				tt.SetLocale("en")
				clickDateField(t, tt, "Period")
				trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Period")
				popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
				if !ok {
					t.Fatal("popup did not open")
				}
				if popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > 844-11.5 {
					t.Fatalf("narrow popup escaped viewport margin: popup=%+v", popup.Bounds)
				}
				openedAbove := popup.Bounds.Y+popup.Bounds.H <= trigger.Bounds.Y
				if openedAbove != tc.wantAbove {
					t.Fatalf("openedAbove=%v, want %v (trigger=%+v popup=%+v)", openedAbove, tc.wantAbove, trigger.Bounds, popup.Bounds)
				}
			})
		}
	})

	t.Run("constrained-overflow-keeps-sticky-header", func(t *testing.T) {
		var state calendar.DateFieldState
		value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
		first := time.Monday
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Padding(12).Children(func() {
				ui.Box(c).Height(20).Shrink(0)
				calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
					Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: presets,
				})
			})
		}, 390, 380)
		tt.SetLocale("en")
		clickDateField(t, tt, "Period")
		popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
		if !ok {
			t.Fatal("popup did not open")
		}
		headingBefore, ok := tt.AccessByRole(ui.RoleButton, "November 2026")
		nov30Before, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
		if !ok || !ok30 {
			t.Fatalf("missing heading (%v) or nov30 (%v)", ok, ok30)
		}
		// Scroll down inside the constrained calendar scroll region.
		tt.Scroll(popup.Bounds.X+120, headingBefore.Bounds.Y+60, 0, 120)
		tt.Frame()
		headingAfter, ok := tt.AccessByRole(ui.RoleButton, "November 2026")
		nov30After, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
		if !ok || !ok30 {
			t.Fatalf("missing heading (%v) or nov30 (%v) after scroll", ok, ok30)
		}
		if nov30After.Bounds.Y >= nov30Before.Bounds.Y {
			t.Fatalf("calendar scroll did not advance week rows: before=%+v after=%+v", nov30Before.Bounds, nov30After.Bounds)
		}
		if headingAfter.Bounds.Y != headingBefore.Bounds.Y {
			t.Fatalf("month heading did not stay sticky while scrolling: before=%+v after=%+v", headingBefore.Bounds, headingAfter.Bounds)
		}
	})

	t.Run("many-wrapping-presets-keep-calendar-and-apply-usable", func(t *testing.T) {
		many := make([]calendar.DateRangePreset, 60)
		for i := range many {
			many[i] = calendar.DateRangePreset{
				ID:    fmt.Sprintf("p%d", i+1),
				Label: fmt.Sprintf("P%d", i+1),
				Range: calendar.DateRange{Start: today, End: today},
			}
		}

		t.Run("390x900-reachable-calendar-and-apply", func(t *testing.T) {
			var state calendar.DateFieldState
			value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			first := time.Monday
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(16).Children(func() {
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: many,
					})
				})
			}, 390, 900)
			tt.SetLocale("en")
			clickDateField(t, tt, "Period")
			popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
			if !ok {
				t.Fatal("popup did not open")
			}
			apply, okApply := tt.AccessByRole(ui.RoleButton, "Apply")
			heading, okHead := tt.AccessByRole(ui.RoleButton, "November 2026")
			if !okApply || !okHead {
				t.Fatalf("missing apply (%v) or heading (%v)", okApply, okHead)
			}
			if popup.Bounds.Y+popup.Bounds.H > 900-11 {
				t.Fatalf("popup escaped 390x900 viewport: %+v", popup.Bounds)
			}
			if apply.Bounds.Y < popup.Bounds.Y || apply.Bounds.Y+apply.Bounds.H > popup.Bounds.Y+popup.Bounds.H {
				t.Fatalf("Apply pushed outside popup by wrapping presets: apply=%+v popup=%+v", apply.Bounds, popup.Bounds)
			}
			if heading.Bounds.Y < popup.Bounds.Y || heading.Bounds.Y+heading.Bounds.H > apply.Bounds.Y {
				t.Fatalf("month heading pushed outside visible calendar area: heading=%+v apply=%+v popup=%+v", heading.Bounds, apply.Bounds, popup.Bounds)
			}
			calClick(t, tt, "November 10, 2026")
			calClick(t, tt, "November 14, 2026")
			apply, _ = tt.AccessByRole(ui.RoleButton, "Apply")
			tt.ClickAt(apply.Bounds.X+apply.Bounds.W/2, apply.Bounds.Y+apply.Bounds.H/2)
			if state.Open || !value.Start.Equal(calDay(2026, 11, 10)) || !value.End.Equal(calDay(2026, 11, 14)) {
				t.Fatalf("could not select range and Apply with 60 presets: open=%v value=%+v", state.Open, value)
			}
		})

		t.Run("390x460-scroll-to-date-and-apply", func(t *testing.T) {
			var state calendar.DateFieldState
			value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			first := time.Monday
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(12).Children(func() {
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: many,
					})
				})
			}, 390, 460)
			tt.SetLocale("en")
			clickDateField(t, tt, "Period")
			popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
			if !ok {
				t.Fatal("popup did not open")
			}
			apply, okApply := tt.AccessByRole(ui.RoleButton, "Apply")
			heading, okHead := tt.AccessByRole(ui.RoleButton, "November 2026")
			if !okApply || !okHead {
				t.Fatalf("missing apply (%v) or heading (%v)", okApply, okHead)
			}
			if apply.Bounds.Y+apply.Bounds.H > popup.Bounds.Y+popup.Bounds.H {
				t.Fatalf("Apply pushed outside constrained popup: apply=%+v popup=%+v", apply.Bounds, popup.Bounds)
			}
			// Scroll inside the calendar scroll area to bring week 6 (Nov 30) into view above Apply.
			tt.Scroll(popup.Bounds.X+120, heading.Bounds.Y+60, 0, 180)
			tt.Frame()
			nov28, ok28 := tt.AccessByRole(ui.RoleButton, "November 28, 2026")
			nov30, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
			if !ok28 || !ok30 {
				t.Fatalf("missing scrolled target dates nov28=%v nov30=%v", ok28, ok30)
			}
			tt.ClickAt(nov28.Bounds.X+nov28.Bounds.W/2, nov28.Bounds.Y+nov28.Bounds.H/2)
			tt.ClickAt(nov30.Bounds.X+nov30.Bounds.W/2, nov30.Bounds.Y+nov30.Bounds.H/2)
			applyAfter, _ := tt.AccessByRole(ui.RoleButton, "Apply")
			tt.ClickAt(applyAfter.Bounds.X+applyAfter.Bounds.W/2, applyAfter.Bounds.Y+applyAfter.Bounds.H/2)
			if state.Open || !value.Start.Equal(calDay(2026, 11, 28)) || !value.End.Equal(calDay(2026, 11, 30)) {
				t.Fatalf("scrolling calendar with 60 presets did not complete range selection: open=%v value=%+v", state.Open, value)
			}
		})

		t.Run("wrapping-presets-accounted-in-placement", func(t *testing.T) {
			wrapped := many[:12]
			var state calendar.DateFieldState
			value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			first := time.Monday
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(12).Children(func() {
					// With viewport height 920: trigger sits around y=460..496, so above (~442) > below (~406),
					// while a single-row preset height (~415) would have underestimated naturalH.
					ui.Box(c).Height(424).Shrink(0)
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						Label: "Period", Today: today, WeekStartsOn: &first, ShowToday: true, Months: 2, Presets: wrapped,
					})
				})
			}, 390, 920)
			tt.SetLocale("en")
			clickDateField(t, tt, "Period")
			tt.Frame()
			trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Period")
			popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
			if !ok {
				t.Fatal("popup did not open")
			}
			if popup.Bounds.Y+popup.Bounds.H > trigger.Bounds.Y {
				t.Fatalf("wrapping presets did not flip popover to taller upper side: trigger=%+v popup=%+v", trigger.Bounds, popup.Bounds)
			}
		})
	})
}
