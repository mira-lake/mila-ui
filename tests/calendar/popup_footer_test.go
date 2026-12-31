package calendar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarConfirmedRangeFooterStaysVisible(t *testing.T) {
	for _, viewport := range []struct {
		width, height, offset float32
	}{{1280, 900, 340}, {900, 500, 160}, {390, 650, 220}, {320, 650, 220}, {320, 400, 146}} {
		t.Run(fmt.Sprintf("%.0fx%.0f", viewport.width, viewport.height), func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, 11, 12)
			original := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			value := ui.NewSignal(original)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					ui.Box().Style(s.Height(viewport.offset), s.NoShrink(true))
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:     prop.Str("Period"),
						Today:     constTime(today),
						ShowToday: true,
						Months:    2,
						Presets: constRangePresets([]calendar.DateRangePreset{
							{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}},
							{ID: "week", Label: "Last seven", Range: original},
							{ID: "month", Label: "This month", Range: calendar.DateRange{Start: calDay(2026, 11, 1), End: calDay(2026, 11, 30)}},
						}),
					})
				})
			}, testkit.WithSize(viewport.width, viewport.height), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("zh-Hans")
			calClick(t, tt.Tester, "Period")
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
			calClick(t, tt.Tester, "Today")
			if value.Peek() != original {
				t.Fatal("preset adopted before confirmation")
			}
			apply, _ := tt.AccessByRole(ui.RoleButton, "确定")
			tt.Wheel(ui.Point{X: popup.Bounds.X + 100, Y: popup.Bounds.Y + 100}, 0, 120, false, 0)
			tt.Frame()
			afterScroll, ok := tt.AccessByRole(ui.RoleButton, "确定")
			if !ok || afterScroll.Bounds != apply.Bounds {
				t.Fatalf("scroll moved the confirmation footer: before=%v after=%v", apply.Bounds, afterScroll.Bounds)
			}
			tt.ClickAt(ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2})
			if state.Open() || value.Peek().Start != today || value.Peek().End != today {
				t.Fatalf("visible confirmation action did not adopt the draft: open=%v value=%v today=%v apply=%v texts=%v", state.Open(), value.Peek(), today, apply.Bounds, tt.Texts())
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
		{calendar.Day, "November 14, 2026", calDay(2026, 11, 14)}, // Saturday is the rightmost column.
		{calendar.Month, "Dec", calDay(2026, 12, 1)},
	} {
		t.Run(tc.cell, func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, 11, 12)
			value := ui.NewSignal(today)
			first := time.Sunday
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					calendar.DatePicker(&state, value, calendar.DatePickerOptions{
						Label:        prop.Str("Due"),
						Today:        constTime(today),
						Mode:         tc.mode,
						WeekStartsOn: &first,
						ShowToday:    true,
					})
				})
			}, testkit.WithSize(320, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Due")
			popup, popupOK := tt.AccessByRole(ui.RolePopup, "Due")
			cell, cellOK := tt.AccessByRole(ui.RoleButton, tc.cell)
			if !popupOK || !cellOK || cell.Bounds.W < 32 || cell.Bounds.X+cell.Bounds.W > popup.Bounds.X+popup.Bounds.W-12 {
				t.Fatalf("last column does not fit inside the popup padding: cell=%+v popup=%+v", cell.Bounds, popup.Bounds)
			}
			tt.ClickAt(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
			if !value.Peek().Equal(tc.want) || state.Open() {
				t.Fatal("last column pick did not adopt and close", value.Peek(), state.Open())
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
		value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
		first := time.Monday
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				ui.Box().Style(s.Height(390), s.NoShrink(true))
				calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
					Label:        prop.Str("Period"),
					Today:        constTime(today),
					WeekStartsOn: &first,
					ShowToday:    true,
					Months:       2,
					Presets:      constRangePresets(presets),
				})
			})
		}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		clickDateField(t, tt.Tester, "Period")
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
				value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
				first := time.Monday
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						ui.Box().Style(s.Height(tc.topOffset), s.NoShrink(true))
						calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
							Label:        prop.Str("Period"),
							Today:        constTime(today),
							WeekStartsOn: &first,
							ShowToday:    true,
							Months:       2,
							Presets:      constRangePresets(presets),
						})
					})
				}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceLight))
				tt.SetLocale("en")
				clickDateField(t, tt.Tester, "Period")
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
		value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
		first := time.Monday
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				ui.Box().Style(s.Height(20), s.NoShrink(true))
				calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
					Label:        prop.Str("Period"),
					Today:        constTime(today),
					WeekStartsOn: &first,
					ShowToday:    true,
					Months:       2,
					Presets:      constRangePresets(presets),
				})
			})
		}, testkit.WithSize(390, 380), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		clickDateField(t, tt.Tester, "Period")
		popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
		if !ok {
			t.Fatal("popup did not open")
		}
		headingBefore, ok := tt.AccessByRole(ui.RoleButton, "November 2026")
		nov30Before, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
		if !ok || !ok30 {
			t.Fatalf("missing heading (%v) or nov30 (%v)", ok, ok30)
		}
		tt.Scroll(ui.Point{X: popup.Bounds.X + 120, Y: headingBefore.Bounds.Y + 60}, 0, 120)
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
			value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
			first := time.Monday
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:        prop.Str("Period"),
						Today:        constTime(today),
						WeekStartsOn: &first,
						ShowToday:    true,
						Months:       2,
						Presets:      constRangePresets(many),
					})
				})
			}, testkit.WithSize(390, 900), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Period")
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
			calClick(t, tt.Tester, "November 10, 2026")
			calClick(t, tt.Tester, "November 14, 2026")
			apply, _ = tt.AccessByRole(ui.RoleButton, "Apply")
			tt.ClickAt(ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2})
			if state.Open() || !value.Peek().Start.Equal(calDay(2026, 11, 10)) || !value.Peek().End.Equal(calDay(2026, 11, 14)) {
				t.Fatalf("could not select range and Apply with 60 presets: open=%v value=%+v", state.Open(), value.Peek())
			}
		})

		t.Run("390x460-scroll-to-date-and-apply", func(t *testing.T) {
			var state calendar.DateFieldState
			value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
			first := time.Monday
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:        prop.Str("Period"),
						Today:        constTime(today),
						WeekStartsOn: &first,
						ShowToday:    true,
						Months:       2,
						Presets:      constRangePresets(many),
					})
				})
			}, testkit.WithSize(390, 460), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Period")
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
			tt.Scroll(ui.Point{X: popup.Bounds.X + 120, Y: heading.Bounds.Y + 60}, 0, 180)
			tt.Frame()
			nov28, ok28 := tt.AccessByRole(ui.RoleButton, "November 28, 2026")
			nov30, ok30 := tt.AccessByRole(ui.RoleButton, "November 30, 2026")
			if !ok28 || !ok30 {
				t.Fatalf("missing scrolled target dates nov28=%v nov30=%v", ok28, ok30)
			}
			tt.ClickAt(ui.Point{X: nov28.Bounds.X + nov28.Bounds.W/2, Y: nov28.Bounds.Y + nov28.Bounds.H/2})
			tt.ClickAt(ui.Point{X: nov30.Bounds.X + nov30.Bounds.W/2, Y: nov30.Bounds.Y + nov30.Bounds.H/2})
			applyAfter, _ := tt.AccessByRole(ui.RoleButton, "Apply")
			tt.ClickAt(ui.Point{X: applyAfter.Bounds.X + applyAfter.Bounds.W/2, Y: applyAfter.Bounds.Y + applyAfter.Bounds.H/2})
			if state.Open() || !value.Peek().Start.Equal(calDay(2026, 11, 28)) || !value.Peek().End.Equal(calDay(2026, 11, 30)) {
				t.Fatalf("scrolling calendar with 60 presets did not complete range selection: open=%v value=%+v", state.Open(), value.Peek())
			}
		})

		t.Run("wrapping-presets-accounted-in-placement", func(t *testing.T) {
			wrapped := many[:12]
			var state calendar.DateFieldState
			value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
			first := time.Monday
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					ui.Box().Style(s.Height(424), s.NoShrink(true))
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:        prop.Str("Period"),
						Today:        constTime(today),
						WeekStartsOn: &first,
						ShowToday:    true,
						Months:       2,
						Presets:      constRangePresets(wrapped),
					})
				})
			}, testkit.WithSize(390, 920), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Period")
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

func TestDateRangeFooterTracksReversePreview(t *testing.T) {
	var state calendar.DateFieldState
	value := ui.NewSignal(calendar.DateRange{})
	tt := testkit.New(t, func() {
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{Label: prop.Str("Period"), Today: constTime(calDay(2026, 11, 12)), Months: 2})
	}, testkit.WithSize(1200, 800))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "December 10, 2026")
	p, ok := tt.Find("December 8, 2026")
	if !ok {
		t.Fatal("missing preview target")
	}
	tt.MoveTo(p.Center())
	tt.Frame()
	for _, heading := range []string{"", "December 2026", "November 2026"} {
		if heading != "" {
			tt.MustClick(heading)
			tt.Frame()
		}
		if !tt.HasText("12/8/2026 – 12/10/2026") {
			t.Fatalf("lost preview after %q", heading)
		}
	}
	tt.MustClick("December 8, 2026")
	tt.MustClick("Apply")
	if got := value.Peek(); !got.Start.Equal(calDay(2026, 12, 8)) || !got.End.Equal(calDay(2026, 12, 10)) {
		t.Fatal(got)
	}
}

func TestPairedZoomPreviewLeave(t *testing.T) {
	var field calendar.DateFieldState
	value := ui.NewSignal(calendar.DateRange{})
	h := testkit.New(t, func() {
		calendar.DateRangePicker(&field, value, calendar.DateRangePickerOptions{Label: prop.Str("Period"), Months: 2, Today: constTime(calDay(2026, 11, 12))})
	}, testkit.WithSize(940, 760))
	h.SetLocale("en")
	clickDateField(t, h.Tester, "Period")
	h.MustClick("December 10, 2026")
	hover := func(label string) { h.MoveTo(h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()); h.Frame() }
	hover("December 8, 2026")
	if !h.HasText("12/8/2026 – 12/10/2026") {
		t.Fatal("missing initial preview")
	}
	h.MustClick("December 2026")
	h.MustClick("2026")
	h.MustClick("December 2026")
	if h.HasText("12/8/2026 – 12/10/2026") {
		t.Error("preview survived an earlier zoom session")
	}
	h.MustClick("2026")
	hover("December 8, 2026")
	hover("Cancel")
	h.MustClick("December 2026")
	if h.HasText("12/8/2026 – 12/10/2026") {
		t.Error("old preview returned on zoom")
	}
	h.MustClick("November 2026")
	hover("December 15, 2026")
	if !h.HasText("12/10/2026 – 12/15/2026") {
		t.Fatal("missing adjacent preview")
	}
	hover("Cancel")
	if h.HasText("12/10/2026 – 12/15/2026") {
		t.Error("adjacent preview stuck")
	}
	h.MustClick("December 13, 2026")
	h.MustClick("Apply")
	if !value.Peek().Start.Equal(calDay(2026, 12, 10)) {
		t.Fatal("lost start")
	}
}

func TestRangePickerRevealsKeyboardDayBetweenHeaderAndFooter(t *testing.T) {
	var state calendar.DateFieldState
	today := calDay(2026, 11, 12)
	value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, 11, 6), End: today})
	first := time.Monday
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Box().Style(s.Height(325), s.NoShrink(true))
			calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
				Label: prop.Str("Period"), Today: constTime(today), WeekStartsOn: &first, Months: 2,
				Presets: constRangePresets([]calendar.DateRangePreset{{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}}}),
			})
		})
	}, testkit.WithSize(1152, 720))
	tt.SetLocale("en")
	clickDateField(t, tt.Tester, "Period")
	check := func(label string) {
		t.Helper()
		day, ok := tt.AccessByRole(ui.RoleButton, label)
		header, h := tt.AccessByRole(ui.RoleColumnHeader, "Mo")
		footer, f := tt.AccessByRole(ui.RoleButton, "Cancel")
		if !ok || !day.Focused || !h || !f || day.Bounds.Y < header.Bounds.Y+header.Bounds.H || day.Bounds.Y+day.Bounds.H > footer.Bounds.Y {
			t.Errorf("focus %s (%v) day=%v header=%v footer=%v", label, day.Focused, day.Bounds, header.Bounds, footer.Bounds)
		}
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	check("November 30, 2026")
	tt.Key(0, ui.KeyRight)
	check("December 1, 2026")
	tt.Key(0, ui.KeyLeft)
	tt.MustClick("November 2026")
	for range 3 {
		tt.Key(0, ui.KeyUp)
	}
	unit := tt.MustAccessByRole(ui.RoleButton, "Feb")
	heading := tt.MustAccessByRole(ui.RoleButton, "2026")
	if !unit.Focused || unit.Bounds.Y < heading.Bounds.Y+heading.Bounds.H {
		t.Fatalf("focused month behind heading: month=%v heading=%v", unit.Bounds, heading.Bounds)
	}
	tt.Key(0, ui.KeyEnter)
	check("February 1, 2026")
}
