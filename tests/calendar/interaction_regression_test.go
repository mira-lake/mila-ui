package calendar_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarDaySlotTargetReleaseGuardsTargetChanges(t *testing.T) {
	t.Run("pointer-host-month-shift", func(t *testing.T) {
		nov16 := calDay(2026, time.November, 16)
		dec10 := calDay(2026, time.December, 10)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov16}})
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today:    constTime(nov16),
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "November 16, 2026")
		if !ok {
			t.Fatal("missing November 16, 2026")
		}
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: dec10, End: dec10}})
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if picks != 0 || !val.Peek().Start.Equal(dec10) {
			t.Fatalf("pointer release committed shifted date: picks=%d start=%v", picks, val.Peek().Start)
		}
	})

	t.Run("space-host-month-shift", func(t *testing.T) {
		nov16 := calDay(2026, time.November, 16)
		dec10 := calDay(2026, time.December, 10)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov16}})
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today:    constTime(nov16),
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
		tt.Frame()

		if err := tt.Focus("November 16, 2026"); err != nil {
			t.Fatal(err)
		}
		tt.KeyPress(0, ui.KeySpace)
		val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: dec10, End: dec10}})
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if picks != 0 || !val.Peek().Start.Equal(dec10) {
			t.Fatalf("Space release committed shifted date: picks=%d start=%v", picks, val.Peek().Start)
		}
	})

	t.Run("pointer-weekday-start-shift", func(t *testing.T) {
		nov16 := calDay(2026, time.November, 16)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov16}})
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today:    constTime(nov16),
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "November 16, 2026")
		if !ok {
			t.Fatal("missing November 16, 2026")
		}
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday})
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if picks != 0 || !val.Peek().Start.Equal(nov16) {
			t.Fatalf("weekday shift during press committed another day: picks=%d start=%v", picks, val.Peek().Start)
		}
	})

	t.Run("pointer-pagedown-while-pressed", func(t *testing.T) {
		nov16 := calDay(2026, time.November, 16)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov16}})
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today:    constTime(nov16),
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "November 16, 2026")
		if !ok {
			t.Fatal("missing November 16, 2026")
		}
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		tt.Key(0, ui.KeyPageDown)
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if picks != 0 || !val.Peek().Start.Equal(nov16) {
			t.Fatalf("PageDown during pointer press committed another day: picks=%d start=%v", picks, val.Peek().Start)
		}
	})
}

func TestCalendarTwoMonthRightPaneSelectionKeepsLogicalFocus(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode calendar.CalendarMode
	}{
		{"day", calendar.Day},
		{"range", calendar.Range},
		{"week", calendar.Week},
	} {
		t.Run(tc.name, func(t *testing.T) {
			today := calDay(2026, time.November, 12)
			val := newCalValue(calendar.CalendarValue{})
			var state calendar.State
			first := time.Sunday
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:         tc.mode,
					Months:       2,
					Today:        constTime(today),
					WeekStartsOn: &first,
				})
			}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			calClick(t, tt.Tester, "December 16, 2026")
			tt.Frame()

			// Focus must stay on December (Dec 16 for Day/Range, or Dec 13 week start for Week),
			// never jumping onto January 2027.
			if tt.Focused("January 13, 2027") {
				t.Fatalf("%s: focus jumped to January 13, 2027 after picking December 16, 2026", tc.name)
			}
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			got := val.Peek()
			switch tc.mode {
			case calendar.Day:
				if got.Start.Year() != 2026 || got.Start.Month() != time.December || got.Start.Day() != 17 {
					t.Fatalf("day: expected December 17, 2026 after Right+Enter, got %v", got.Start)
				}
			case calendar.Range:
				if got.Start.Month() != time.December || got.Start.Day() != 16 || got.End.Month() != time.December || got.End.Day() != 17 {
					t.Fatalf("range: expected Dec 16-17, got %v..%v", got.Start, got.End)
				}
			case calendar.Week:
				if got.Start.Year() != 2026 || got.Start.Month() != time.December || got.Start.Day() != 13 {
					t.Fatalf("week: expected week starting Dec 13, 2026, got %v..%v", got.Start, got.End)
				}
			}
		})
	}

	t.Run("relocates-focus-on-weekday-change", func(t *testing.T) {
		nov16 := calDay(2026, time.November, 16)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov16}})
		var state calendar.State
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today: constTime(nov16),
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
		tt.Frame()

		calClick(t, tt.Tester, "November 16, 2026")
		if !tt.Focused("November 16, 2026") {
			t.Fatal("expected focus on November 16, 2026")
		}
		tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday})
		tt.Frame()
		if !tt.Focused("November 16, 2026") {
			t.Fatalf("focus drifted after FirstWeekday change; texts=%v", tt.Texts())
		}
	})
}

func TestDatePickerCommitRevalidatesAfterAnchorFocusCallback(t *testing.T) {
	cases := []string{"readonly", "tighten-max", "disable-trigger", "close", "close-and-reopen"}
	for _, kind := range cases {
		t.Run(kind, func(t *testing.T) {
			nov12 := calDay(2026, time.November, 12)
			nov16 := calDay(2026, time.November, 16)
			val := ui.NewSignal(nov12)
			readOnly := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			maxDay := ui.NewSignal(time.Time{})
			var state calendar.DateFieldState
			changes := 0
			armed := false

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					trig := calendar.DatePicker(&state, val, calendar.DatePickerOptions{
						Label:    prop.Str("Due"),
						Today:    constTime(nov12),
						Confirm:  true,
						ReadOnly: readOnly.Get,
						Constraints: func() calendar.DateConstraints {
							return calendar.DateConstraints{Max: maxDay.Get()}
						},
						OnChange: func(time.Time) { changes++ },
					}).Disabled(disabled)
					trig.OnFocus(func(focused bool) {
						if !focused || !armed {
							return
						}
						armed = false
						switch kind {
						case "readonly":
							readOnly.Set(true)
						case "tighten-max":
							maxDay.Set(nov12)
						case "disable-trigger":
							disabled.Set(true)
						case "close":
							state.SetOpen(false)
						case "close-and-reopen":
							state.SetOpen(false)
							state.SetOpen(true)
						}
					})
				})
			}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")

			clickDateField(t, tt.Tester, "Due")
			calClick(t, tt.Tester, "November 16, 2026")
			armed = true
			calClick(t, tt.Tester, "Apply")
			tt.Frame()

			if changes != 0 || !val.Peek().Equal(nov12) {
				t.Fatalf("%s: focus callback failed to block commit: changes=%d val=%v (nov16=%v)", kind, changes, val.Peek(), nov16)
			}
			if kind == "close-and-reopen" && !state.Open() {
				t.Fatalf("close-and-reopen: stale commit closed the newly opened session")
			}
			if kind == "close" && state.Open() {
				t.Fatalf("close: popup unexpectedly remained open")
			}
		})
	}
}

func TestDatePickerWeekModeUpdatesDraftOnRegionWeekdayChange(t *testing.T) {
	nov12 := calDay(2026, time.November, 12) // Thursday
	val := ui.NewSignal(time.Time{})
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, val, calendar.DatePickerOptions{
				Label:   prop.Str("Sprint week"),
				Mode:    calendar.Week,
				Confirm: true,
				Today:   constTime(nov12),
			})
		})
	}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday})
	tt.Frame()

	clickDateField(t, tt.Tester, "Sprint week")
	calClick(t, tt.Tester, "November 12, 2026")
	// Switch region to Monday-start while popup is still open.
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday})
	tt.Frame()

	if tt.MustAccessByRole(ui.RoleButton, "November 8, 2026").Selected {
		t.Fatal("Sunday November 8 remained selected after switching to Monday-first week")
	}
	if !tt.MustAccessByRole(ui.RoleButton, "November 9, 2026").Selected || !tt.MustAccessByRole(ui.RoleButton, "November 15, 2026").Selected {
		t.Fatal("Monday-first week Nov 9..15 was not selected after region change")
	}

	calClick(t, tt.Tester, "Apply")
	tt.Frame()
	wantStart := calDay(2026, time.November, 9)
	if !val.Peek().Equal(wantStart) {
		t.Fatalf("Week Apply committed %v, want Monday %v", val.Peek(), wantStart)
	}
}

func TestCalendarDefaultClockRefreshesAcrossMidnight(t *testing.T) {
	start := time.Date(2026, time.November, 12, 23, 0, 0, 0, time.UTC)
	nov13 := time.Date(2026, time.November, 13, 0, 0, 0, 0, time.UTC)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			ShowToday: true,
			Constraints: constConstraints(calendar.DateConstraints{
				Min: nov13,
			}),
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()

	todayBtn, ok := tt.AccessByRole(ui.RoleButton, "Today")
	if !ok || !todayBtn.Disabled {
		t.Fatalf("before midnight Today should be disabled (Min=Nov 13): ok=%v disabled=%v", ok, todayBtn.Disabled)
	}

	// Advance clock across midnight by 24 hours.
	tt.Advance(24 * time.Hour)
	tt.Frame()

	todayBtn, ok = tt.AccessByRole(ui.RoleButton, "Today")
	if !ok || todayBtn.Disabled {
		t.Fatalf("after midnight Today should become enabled: ok=%v disabled=%v", ok, todayBtn.Disabled)
	}
	if err := tt.Focus("Today"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val.Peek().Start.Day() != 13 || val.Peek().Start.Month() != time.November {
		t.Fatalf("Today after midnight selected %v, want November 13, 2026", val.Peek().Start)
	}
}

func TestDateRangePickerPresetsScrollToLastItem(t *testing.T) {
	today := calDay(2026, time.November, 12)
	presets := make([]calendar.DateRangePreset, 60)
	for i := range presets {
		d := today.AddDate(0, 0, i%20-10)
		presets[i] = calendar.DateRangePreset{
			ID:    fmt.Sprintf("preset-%d", i+1),
			Label: fmt.Sprintf("Range %d", i+1),
			Range: calendar.DateRange{Start: d, End: d.AddDate(0, 0, 1)},
		}
	}
	val := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:   prop.Str("Period"),
				Today:   constTime(today),
				Months:  2,
				Presets: constRangePresets(presets),
			})
		})
	}, testkit.WithSize(720, 760), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	clickDateField(t, tt.Tester, "Period")
	first, ok := tt.AccessByRole(ui.RoleButton, "Range 1")
	if !ok || first.Bounds.H <= 0 {
		t.Fatalf("missing first preset: ok=%v bounds=%+v", ok, first.Bounds)
	}
	scrollPt := first.Bounds.Center()
	for range 12 {
		tt.Scroll(scrollPt, 0, 200)
		tt.Frame()
	}
	last, ok := tt.AccessByRole(ui.RoleButton, "Range 60")
	if !ok || last.Bounds.W <= 0 || last.Bounds.H <= 0 {
		t.Fatalf("last preset unreachable after scrolling presets strip: ok=%v bounds=%+v", ok, last.Bounds)
	}
	tt.ClickAt(last.Bounds.Center())
	calClick(t, tt.Tester, "Apply")
	want := presets[59].Range
	if !val.Peek().Start.Equal(want.Start) || !val.Peek().End.Equal(want.End) {
		t.Fatalf("clicking scrolled last preset adopted %+v, want %+v", val.Peek(), want)
	}
}

func TestDateRangePickerPresetFromMonthZoomRestoresTwoMonthWidth(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:  prop.Str("Period"),
				Today:  constTime(today),
				Months: 2,
				Presets: constRangePresets([]calendar.DateRangePreset{
					{ID: "oct", Label: "October", Range: calendar.DateRange{Start: calDay(2026, time.October, 1), End: calDay(2026, time.October, 10)}},
				}),
			})
		})
	}, testkit.WithSize(930, 720), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	clickDateField(t, tt.Tester, "Period")
	popupWide, _ := tt.AccessByRole(ui.RolePopup, "Period")
	calClick(t, tt.Tester, "November 2026")
	tt.Frame()
	popupZoomed, _ := tt.AccessByRole(ui.RolePopup, "Period")
	if popupZoomed.Bounds.W >= popupWide.Bounds.W-100 {
		t.Fatalf("expected month zoom popup to narrow: wide=%.1f zoomed=%.1f", popupWide.Bounds.W, popupZoomed.Bounds.W)
	}
	calClick(t, tt.Tester, "October")
	tt.Frame()
	popupRestored, _ := tt.AccessByRole(ui.RolePopup, "Period")
	oct10, ok := tt.AccessByRole(ui.RoleButton, "October 10, 2026")
	if !ok {
		t.Fatal("missing October 10, 2026 after preset exit from month zoom")
	}
	if popupRestored.Bounds.W < popupWide.Bounds.W-2 || oct10.Bounds.W < 36 {
		t.Fatalf("two-month width not restored after clicking preset from month zoom: wide=%.1f restored=%.1f cellW=%.1f",
			popupWide.Bounds.W, popupRestored.Bounds.W, oct10.Bounds.W)
	}
}

func TestDateRangePickerIncompleteEndpointsConsistent(t *testing.T) {
	today := calDay(2026, time.November, 12)

	t.Run("start-only-shows-end-placeholder", func(t *testing.T) {
		val := ui.NewSignal(calendar.DateRange{Start: today})
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:     prop.Str("Period"),
				Today:     constTime(today),
				Clearable: true,
			})
		}, testkit.WithSize(500, 560), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Period")
		if !ok {
			t.Fatal("missing trigger")
		}
		if strings.HasSuffix(strings.TrimSpace(trig.Value), "–") {
			t.Fatalf("start-only range left dangling separator: %q", trig.Value)
		}
		if !strings.Contains(trig.Value, "Choose end date") {
			t.Fatalf("start-only range missing end placeholder: %q", trig.Value)
		}
	})

	t.Run("end-only-does-not-select-month-prefix-and-is-clearable", func(t *testing.T) {
		val := ui.NewSignal(calendar.DateRange{End: today})
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:     prop.Str("Period"),
				Today:     constTime(today),
				Clearable: true,
			})
		}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleButton, "Clear date"); !ok {
			t.Fatal("end-only malformed range must be clearable")
		}
		clickDateField(t, tt.Tester, "Period")
		if tt.MustAccessByRole(ui.RoleButton, "November 5, 2026").Selected {
			t.Fatal("end-only range falsely marked November 1..11 as selected")
		}
	})
}

func TestCalendarRangeRestartsWhenPendingStartBecomesDisabled(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	nov13 := calDay(2026, time.November, 13)
	nov15 := calDay(2026, time.November, 15)
	val := newCalValue(calendar.CalendarValue{})
	minDay := ui.NewSignal(time.Time{})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:  calendar.Range,
			Today: constTime(nov12),
			Constraints: func() calendar.DateConstraints {
				return calendar.DateConstraints{Min: minDay.Get()}
			},
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "November 12, 2026")
	if !val.Peek().Start.Equal(nov12) || !val.Peek().End.IsZero() {
		t.Fatalf("expected pending start Nov 12, got %+v", val.Peek())
	}

	// Host tightens Min past the pending Start; host value must NOT mutate silently.
	minDay.Set(nov13)
	tt.Frame()
	if !val.Peek().Start.Equal(nov12) {
		t.Fatalf("constraint update mutated host value silently: %+v", val.Peek())
	}

	btn15, ok := tt.AccessByRole(ui.RoleButton, "November 15, 2026")
	if !ok || btn15.Disabled {
		t.Fatalf("valid day Nov 15 stayed deadlocked after Start became disabled: ok=%v disabled=%v", ok, btn15.Disabled)
	}
	calClick(t, tt.Tester, "November 15, 2026")
	if !val.Peek().Start.Equal(nov15) || !val.Peek().End.IsZero() {
		t.Fatalf("clicking valid day after invalid Start did not start a new range: %+v", val.Peek())
	}
}

func TestCalendarArrowNavigationAvoidsRedundantSnapshotRebuilds(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         calendar.CalendarMode
		months       int
		maxPredicate int
	}{
		{"two-month-day", calendar.Day, 2, 1},
		{"two-month-week", calendar.Week, 2, 7},
		{"year-grid", calendar.Year, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			today := calDay(2026, time.November, 12)
			val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}})
			var state calendar.State
			todayCalls := 0
			predCalls := 0
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:   tc.mode,
					Months: tc.months,
					Today: func() time.Time {
						todayCalls++
						return today
					},
					Constraints: func() calendar.DateConstraints {
						return calendar.DateConstraints{
							DisabledDate: func(time.Time) bool {
								predCalls++
								return false
							},
						}
					},
				})
			}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			if tc.mode == calendar.Year {
				calClick(t, tt.Tester, "2026")
			} else {
				calClick(t, tt.Tester, "November 12, 2026")
			}
			tt.Frame()

			todayCalls = 0
			predCalls = 0
			tt.Key(0, ui.KeyRight)
			tt.Frame()

			if todayCalls > 0 {
				t.Fatalf("%s: single in-page Right arrow triggered %d Today/grid evaluations, want 0", tc.name, todayCalls)
			}
			if predCalls > tc.maxPredicate {
				t.Fatalf("%s: single in-page Right arrow invoked DisabledDate %d times, want <= %d", tc.name, predCalls, tc.maxPredicate)
			}
		})
	}
}

func TestCalendarUnhandledModifierAndFocusLeavePreviewCleanup(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2026, time.November, 10)}})
	var state calendar.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			calendar.Calendar(&state, val, calendar.Options{
				Mode:  calendar.Range,
				Today: constTime(today),
			})
		})
	}, testkit.WithSize(360, 440), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.Frame()
	tok := tt.Tokens().Peek()
	canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	nov12, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
	nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	sample := func(r ui.Rect) color.RGBA {
		return tt.Image().RGBAAt(int(r.X+6), int(r.Y+6))
	}

	// Focus a day cell inside body so ObserveInput sees key events, then hover Nov 14
	// to establish pointer preview on Nov 12 and press Ctrl+Right (unhandled).
	calClick(t, tt.Tester, "November 10, 2026")
	calClick(t, tt.Tester, "November 10, 2026")
	tt.MoveTo(nov14.Bounds.Center())
	if sample(nov12.Bounds) == canvasRGBA {
		t.Fatal("hover preview did not appear before Ctrl+Right")
	}
	tt.Key(ui.Ctrl, ui.KeyRight)
	tt.Frame()
	if sample(nov12.Bounds) == canvasRGBA {
		t.Fatal("unhandled Ctrl+Right cleared active pointer range preview")
	}

	// Switch to keyboard preview on Nov 12, then Shift+Tab out to Next page header button.
	calClick(t, tt.Tester, "November 10, 2026")
	calClick(t, tt.Tester, "November 10, 2026")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight) // cursor on Nov 12, previewing Nov 11
	nov11, _ := tt.AccessByRole(ui.RoleButton, "November 11, 2026")
	if sample(nov11.Bounds) == canvasRGBA {
		t.Fatal("keyboard preview did not tint Nov 11")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Next page") {
		t.Fatalf("Shift+Tab did not move focus to Next page")
	}
	if sample(nov11.Bounds) != canvasRGBA {
		t.Fatalf("keyboard preview lingered on Nov 11 after focus left day grid: got %v want %v", sample(nov11.Bounds), canvasRGBA)
	}
}

func TestCalendarAccessibilityTriggerValueAndMultiselectable(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	nov15 := calDay(2026, time.November, 15)
	day := ui.NewSignal(nov12)
	var field calendar.DateFieldState
	multiVal := newCalValue(calendar.CalendarValue{Days: []time.Time{nov12, nov15}})
	var calState calendar.State

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			calendar.DatePicker(&field, day, calendar.DatePickerOptions{
				Label:       prop.Str("Due"),
				Placeholder: prop.Str("Choose date"),
				Today:       constTime(nov12),
			})
			calendar.Calendar(&calState, multiVal, calendar.Options{
				Mode:  calendar.Multiple,
				Today: constTime(nov12),
			}).Label("Multi dates")
		})
	}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if !ok {
		t.Fatal("missing Due trigger")
	}
	if trig.Value == "" {
		t.Fatalf("labeled DatePicker trigger exposed empty accessibility Value")
	}
	firstVal := trig.Value

	day.Set(nov15)
	tt.Frame()
	trig2, _ := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if trig2.Value == "" || trig2.Value == firstVal {
		t.Fatalf("DatePicker accessibility Value did not update: before=%q after=%q", firstVal, trig2.Value)
	}

	day.Set(time.Time{})
	tt.Frame()
	trigEmpty, _ := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if trigEmpty.Value != "" {
		t.Fatalf("empty DatePicker accessibility expected empty Value, got Value=%q", trigEmpty.Value)
	}
	if _, ok := tt.Find("Choose date"); !ok {
		t.Fatalf("empty DatePicker missing placeholder text; texts=%v", tt.Texts())
	}

	tbl, ok := tt.AccessByRole(ui.RoleTable, "Multi dates")
	if !ok {
		t.Fatal("missing Multi dates table")
	}
	if !tbl.Multiselectable {
		t.Fatal("Multiple mode Calendar table did not declare Multiselectable=true")
	}
}

func TestCalendarRangeHoverPreviewAllocationBudget(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2026, time.November, 10)}})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:   calendar.Range,
			Months: 2,
			Today:  constTime(today),
		})
	}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	nov15, _ := tt.AccessByRole(ui.RoleButton, "November 15, 2026")
	pt14 := nov14.Bounds.Center()
	pt15 := nov15.Bounds.Center()
	tt.MoveTo(pt14)
	tt.MoveTo(pt15)

	toggle := false
	allocs := testing.AllocsPerRun(20, func() {
		if toggle {
			tt.MoveTo(pt14)
		} else {
			tt.MoveTo(pt15)
		}
		toggle = !toggle
	})
	if allocs > 60 {
		t.Fatalf("two-month range preview hover allocated %.1f allocs/move, want <= 60", allocs)
	}
}

func TestCalendarReadOnlyTransientPressSemantics(t *testing.T) {
	// Press while ReadOnly or entering ReadOnly mid-press blocks selection adoption.
	nov12 := calDay(2026, time.November, 12)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov12, End: nov12}})
	readOnly := ui.NewSignal(true)
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Today:    constTime(nov12),
			ReadOnly: readOnly.Get,
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	btn, _ := tt.AccessByRole(ui.RoleButton, "November 16, 2026")
	pt := btn.Bounds.Center()
	// Release while still ReadOnly blocks adoption.
	tt.Press(pt, 0)
	tt.Release(pt)
	tt.Frame()
	if !val.Peek().Start.Equal(nov12) {
		t.Fatalf("release while ReadOnly mutated selection: %v", val.Peek().Start)
	}
	// Press while ReadOnly, clear ReadOnly before release -> must not adopt.
	tt.Press(pt, 0)
	readOnly.Set(false)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if !val.Peek().Start.Equal(nov12) {
		t.Fatalf("press started while ReadOnly adopted after becoming editable: %v", val.Peek().Start)
	}
	// Press while editable, toggle ReadOnly on then off mid-press -> must not adopt.
	tt.Press(pt, 0)
	readOnly.Set(true)
	tt.Frame()
	readOnly.Set(false)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if !val.Peek().Start.Equal(nov12) {
		t.Fatalf("mid-press ReadOnly transition did not cancel adoption: %v", val.Peek().Start)
	}
}

func TestCalendarUnitSlotTargetReleaseGuardsPagingAndReadOnly(t *testing.T) {
	t.Run("pointer-pagedown-during-month-press", func(t *testing.T) {
		nov := calDay(2026, time.November, 1)
		day := ui.NewSignal(nov)
		var state calendar.DateFieldState
		changes := 0
		tt := testkit.New(t, func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:    prop.Str("Month"),
				Mode:     calendar.Month,
				Today:    constTime(nov),
				OnChange: func(time.Time) { changes++ },
			})
		}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		clickDateField(t, tt.Tester, "Month")
		btn, ok := tt.AccessByRole(ui.RoleButton, "Nov")
		if !ok {
			t.Fatal("missing Nov unit button")
		}
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		tt.Key(0, ui.KeyPageDown) // 2026 -> 2027
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if changes != 0 || day.Peek().Year() != 2026 {
			t.Fatalf("PageDown during unit press committed new year: changes=%d day=%v", changes, day.Peek())
		}
	})

	t.Run("space-host-year-shift", func(t *testing.T) {
		nov := calDay(2026, time.November, 1)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov, End: calDay(2026, time.November, 30)}})
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Mode:     calendar.Month,
				Today:    constTime(nov),
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Nov"); err != nil {
			t.Fatal(err)
		}
		tt.KeyPress(0, ui.KeySpace)
		val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2027, time.November, 1), End: calDay(2027, time.November, 30)}})
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if picks != 0 {
			t.Fatalf("Space release after year shift committed unit: picks=%d start=%v", picks, val.Peek().Start)
		}
	})

	t.Run("readonly-press-cleared-before-release", func(t *testing.T) {
		nov := calDay(2026, time.November, 1)
		val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov, End: calDay(2026, time.November, 30)}})
		readOnly := ui.NewSignal(true)
		var state calendar.State
		picks := 0
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				Mode:     calendar.Month,
				Today:    constTime(nov),
				ReadOnly: readOnly.Get,
				OnChange: func(calendar.CalendarValue) { picks++ },
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		btn, _ := tt.AccessByRole(ui.RoleButton, "May")
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		readOnly.Set(false)
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if picks != 0 || val.Peek().Start.Month() != time.November {
			t.Fatalf("unit press started in ReadOnly committed after clearing ReadOnly: picks=%d start=%v", picks, val.Peek().Start)
		}
	})
}

func TestDatePickerClearButtonGuardsHostValueUpdateAndRestoresFocus(t *testing.T) {
	t.Run("pointer-value-change-cancels-clear", func(t *testing.T) {
		nov12 := calDay(2026, time.November, 12)
		nov18 := calDay(2026, time.November, 18)
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		changes := 0
		tt := testkit.New(t, func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(nov12),
				Clearable: true,
				OnChange:  func(time.Time) { changes++ },
			})
		}, testkit.WithSize(460, 260), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
		if !ok {
			t.Fatal("missing Clear date button")
		}
		pt := clearBtn.Bounds.Center()
		tt.Press(pt, 0)
		day.Set(nov18)
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if changes != 0 || !day.Peek().Equal(nov18) {
			t.Fatalf("Clear released after host update wiped new date: changes=%d day=%v", changes, day.Peek())
		}
	})

	t.Run("space-value-change-cancels-clear", func(t *testing.T) {
		nov12 := calDay(2026, time.November, 12)
		nov18 := calDay(2026, time.November, 18)
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		changes := 0
		tt := testkit.New(t, func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(nov12),
				Clearable: true,
				OnChange:  func(time.Time) { changes++ },
			})
		}, testkit.WithSize(460, 260), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Clear date"); err != nil {
			t.Fatal(err)
		}
		tt.KeyPress(0, ui.KeySpace)
		day.Set(nov18)
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if changes != 0 || !day.Peek().Equal(nov18) {
			t.Fatalf("Space Clear after host update wiped new date: changes=%d day=%v", changes, day.Peek())
		}
	})

	t.Run("keyboard-clear-restores-trigger-focus-for-tab", func(t *testing.T) {
		nov12 := calDay(2026, time.November, 12)
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				ui.ButtonBase().Label("Before").Style(s.Width(80), s.Height(28))
				calendar.DatePicker(&state, day, calendar.DatePickerOptions{
					Label:     prop.Str("Due"),
					Today:     constTime(nov12),
					Clearable: true,
				})
				ui.ButtonBase().Label("Next").Style(s.Width(80), s.Height(28))
			})
		}, testkit.WithSize(460, 320), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Clear date"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !day.Peek().IsZero() {
			t.Fatalf("Clear Enter did not clear date: %v", day.Peek())
		}
		if !tt.Focused("Due") {
			t.Fatalf("keyboard Clear did not return focus to Due trigger")
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("Next") {
			t.Fatalf("Tab after keyboard Clear jumped away from Next")
		}
	})
}

func TestDatePickerOpenSignalBatchedBounceResetsDraft(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	day := ui.NewSignal(nov12)
	var state calendar.DateFieldState
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:   prop.Str("Due"),
				Today:   constTime(nov12),
				Confirm: true,
			})
		})
	}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	clickDateField(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "November 17, 2026")
	// Batched close+reopen via OpenSignal must re-seed draft just like SetOpen.
	ctx.Post(func() {
		state.OpenSignal().Set(false)
		state.OpenSignal().Set(true)
	})
	tt.Frame()
	calClick(t, tt.Tester, "Apply")
	tt.Frame()
	if state.Open() {
		t.Fatal("Apply after OpenSignal batched bounce left popup open (unresponsive session)")
	}
	if !day.Peek().Equal(nov12) {
		t.Fatalf("OpenSignal batched bounce kept stale draft: got %v want %v", day.Peek(), nov12)
	}
}

func TestDatePickerSetOpenIdempotentAndResponsive(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	nov16 := calDay(2026, time.November, 16)
	nov18 := calDay(2026, time.November, 18)

	t.Run("direct-set-open-allows-apply", func(t *testing.T) {
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				calendar.DatePicker(&state, day, calendar.DatePickerOptions{
					Label:   prop.Str("Due"),
					Today:   constTime(nov12),
					Confirm: true,
				})
			})
		}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		state.SetOpen(true)
		tt.Frame()
		calClick(t, tt.Tester, "November 16, 2026")
		calClick(t, tt.Tester, "Apply")
		tt.Frame()
		if state.Open() || !day.Peek().Equal(nov16) {
			t.Fatalf("direct SetOpen(true) session failed Apply: open=%v day=%v want=%v", state.Open(), day.Peek(), nov16)
		}
	})

	t.Run("direct-set-open-allows-cancel", func(t *testing.T) {
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				calendar.DatePicker(&state, day, calendar.DatePickerOptions{
					Label:   prop.Str("Due"),
					Today:   constTime(nov12),
					Confirm: true,
				})
			})
		}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		state.SetOpen(true)
		tt.Frame()
		calClick(t, tt.Tester, "Cancel")
		tt.Frame()
		if state.Open() {
			t.Fatal("direct SetOpen(true) session failed Cancel")
		}
	})

	t.Run("repeated-set-open-while-open-stays-responsive", func(t *testing.T) {
		day := ui.NewSignal(nov12)
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				calendar.DatePicker(&state, day, calendar.DatePickerOptions{
					Label:   prop.Str("Due"),
					Today:   constTime(nov12),
					Confirm: true,
				})
			})
		}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		clickDateField(t, tt.Tester, "Due")
		state.SetOpen(true)
		tt.Frame()
		calClick(t, tt.Tester, "November 18, 2026")
		calClick(t, tt.Tester, "Apply")
		tt.Frame()
		if state.Open() || !day.Peek().Equal(nov18) {
			t.Fatalf("repeated SetOpen(true) broke open session: open=%v day=%v want=%v", state.Open(), day.Peek(), nov18)
		}
	})
}

func TestCalendarDaySlotTargetReleaseGuardsSelectionOperation(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	nov16 := calDay(2026, time.November, 16)
	nov20 := calDay(2026, time.November, 20)

	for _, viaSpace := range []bool{false, true} {
		inputName := "pointer"
		if viaSpace {
			inputName = "space"
		}

		t.Run("multiple-"+inputName, func(t *testing.T) {
			val := newCalValue(calendar.CalendarValue{Days: []time.Time{nov12}})
			var state calendar.State
			picks := 0
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:     calendar.Multiple,
					Today:    constTime(nov16),
					OnChange: func(calendar.CalendarValue) { picks++ },
				})
			}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			btn := tt.MustAccessByRole(ui.RoleButton, "November 16, 2026")
			pt := btn.Bounds.Center()
			if viaSpace {
				if err := tt.Focus("November 16, 2026"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			// Host adds Nov 16 while user holds it expecting to select it.
			val.Set(calendar.CalendarValue{Days: []time.Time{nov12, nov16}})
			tt.Frame()
			if viaSpace {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(pt)
			}
			tt.Frame()
			if picks != 0 || len(val.Peek().Days) != 2 {
				t.Fatalf("Multiple %s release inverted host-added day: picks=%d days=%v", inputName, picks, val.Peek().Days)
			}
		})

		t.Run("range-"+inputName, func(t *testing.T) {
			val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16}})
			var state calendar.State
			picks := 0
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:     calendar.Range,
					Today:    constTime(nov12),
					OnChange: func(calendar.CalendarValue) { picks++ },
				})
			}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			btn := tt.MustAccessByRole(ui.RoleButton, "November 16, 2026")
			pt := btn.Bounds.Center()
			if viaSpace {
				if err := tt.Focus("November 16, 2026"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			// Host completes End=Nov 20 while user holds Nov 16 expecting to close single-day range.
			val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov16, End: nov20}})
			tt.Frame()
			if viaSpace {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(pt)
			}
			tt.Frame()
			if picks != 0 || !val.Peek().Start.Equal(nov16) || !val.Peek().End.Equal(nov20) {
				t.Fatalf("Range %s release cleared host-completed end: picks=%d val=%+v", inputName, picks, val.Peek())
			}
		})
	}
}

func TestDatePickerTodayActionDoesNotPolluteReopenedSession(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	dec12 := calDay(2026, time.December, 12)
	day := ui.NewSignal(nov12)
	var state calendar.DateFieldState
	changes := 0
	armed := false

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			trig := calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(dec12),
				ShowToday: true,
				OnChange:  func(time.Time) { changes++ },
			})
			trig.OnFocus(func(focused bool) {
				if !focused || !armed {
					return
				}
				armed = false
				state.SetOpen(false)
				state.SetOpen(true)
			})
		})
	}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	clickDateField(t, tt.Tester, "Due")
	if _, ok := tt.AccessByRole(ui.RoleButton, "November 2026"); !ok {
		t.Fatal("expected November 2026 header before clicking Today")
	}
	armed = true
	calClick(t, tt.Tester, "Today")
	tt.Frame()

	if changes != 0 || !day.Peek().Equal(nov12) || !state.Open() {
		t.Fatalf("reopened session state mismatch: changes=%d day=%v open=%v", changes, day.Peek(), state.Open())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "November 2026"); !ok {
		t.Fatalf("stale Today click jumped reopened popover away from November 2026; texts=%v", tt.Texts())
	}
}

func TestCalendarZeroTodayCallbackRefreshesAcrossMidnight(t *testing.T) {
	t.Run("always-zero-today-callback", func(t *testing.T) {
		start := time.Date(2026, time.November, 12, 23, 0, 0, 0, time.UTC)
		nov13 := time.Date(2026, time.November, 13, 0, 0, 0, 0, time.UTC)
		val := newCalValue(calendar.CalendarValue{})
		var state calendar.State
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				ShowToday: true,
				Today:     func() time.Time { return time.Time{} },
				Constraints: constConstraints(calendar.DateConstraints{
					Min: nov13,
				}),
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Today")
		if !ok || !btn.Disabled {
			t.Fatalf("before midnight Today should be disabled: ok=%v disabled=%v", ok, btn.Disabled)
		}
		tt.Advance(24 * time.Hour)
		tt.Frame()
		btn, ok = tt.AccessByRole(ui.RoleButton, "Today")
		if !ok || btn.Disabled {
			t.Fatalf("zero Today callback did not refresh across midnight: ok=%v disabled=%v", ok, btn.Disabled)
		}
	})

	t.Run("dynamic-zero-to-fixed-toggles-timer", func(t *testing.T) {
		start := time.Date(2026, time.November, 12, 23, 0, 0, 0, time.UTC)
		fixed := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
		todaySig := ui.NewSignal(fixed)
		val := newCalValue(calendar.CalendarValue{})
		var state calendar.State
		tt := testkit.New(t, func() {
			calendar.Calendar(&state, val, calendar.Options{
				ShowToday: true,
				Today:     todaySig.Get,
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
		tt.SetLocale("en")
		tt.Frame()

		if n := tt.Timers(); n != 0 {
			t.Fatalf("non-zero Today callback should not arm midnight timer: timers=%d", n)
		}
		todaySig.Set(time.Time{})
		tt.Frame()
		if n := tt.Timers(); n != 1 {
			t.Fatalf("switching Today callback to zero did not arm midnight timer: timers=%d", n)
		}
		todaySig.Set(fixed)
		tt.Frame()
		if n := tt.Timers(); n != 0 {
			t.Fatalf("restoring non-zero Today callback did not cancel midnight timer: timers=%d", n)
		}
	})
}

func TestCalendarReadOnlyOutsideMonthClickKeepsGridTabStop(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: nov12, End: nov12}})
	var state calendar.State
	first := time.Sunday
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			calendar.Calendar(&state, val, calendar.Options{
				Today:        constTime(nov12),
				WeekStartsOn: &first,
				ReadOnly:     prop.Flag(true),
			})
			ui.ButtonBase().Label("After").Style(s.Width(80), s.Height(28))
		})
	}, testkit.WithSize(420, 500), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "December 1, 2026")
	tt.Frame()
	if !val.Peek().Start.Equal(nov12) {
		t.Fatalf("ReadOnly outside-month click mutated value: %v", val.Peek().Start)
	}
	if err := tt.Focus("After"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("December 1, 2026") {
		t.Fatalf("Shift+Tab from After missed day grid after ReadOnly outside-month click")
	}
}

func TestDateRangePickerPresetSameStartFromMonthZoomRestoresTwoMonthWidth(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:  prop.Str("Period"),
				Today:  constTime(today),
				Months: 2,
				Presets: constRangePresets([]calendar.DateRangePreset{
					{ID: "three-days", Label: "3 Days", Range: calendar.DateRange{Start: today, End: calDay(2026, time.November, 14)}},
				}),
			})
		})
	}, testkit.WithSize(930, 720), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	clickDateField(t, tt.Tester, "Period")
	popupWide, _ := tt.AccessByRole(ui.RolePopup, "Period")
	calClick(t, tt.Tester, "November 2026")
	tt.Frame()
	calClick(t, tt.Tester, "3 Days")
	tt.Frame()
	popupRestored, _ := tt.AccessByRole(ui.RolePopup, "Period")
	nov14, ok := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	if !ok {
		t.Fatal("day grid did not return after same-start preset from month zoom")
	}
	if popupRestored.Bounds.W < popupWide.Bounds.W-2 || nov14.Bounds.W < 36 {
		t.Fatalf("two-month width not restored on same-start preset: wide=%.1f restored=%.1f cellW=%.1f",
			popupWide.Bounds.W, popupRestored.Bounds.W, nov14.Bounds.W)
	}
}

func TestCalendarMidnightTimerSkipsNonexistentCivilDay(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	// Pacific/Apia skipped 2011-12-30 completely (2011-12-29 23:59:59 -10 -> 2011-12-31 00:00:00 +14).
	start := time.Date(2011, time.December, 29, 12, 0, 0, 0, apia)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			ShowToday: true,
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()

	delay, ok := tt.NextTimer()
	if !ok {
		t.Fatal("expected midnight timer to be armed")
	}
	if delay < 11*time.Hour || delay > 13*time.Hour {
		t.Fatalf("midnight timer degraded on skipped civil day: got %v, want ~12h", delay)
	}
	tt.Advance(13 * time.Hour)
	tt.Frame()
	calClick(t, tt.Tester, "Today")
	tt.Frame()
	if val.Peek().Start.Year() != 2011 || val.Peek().Start.Month() != time.December || val.Peek().Start.Day() != 31 {
		t.Fatalf("Today after skipped civil day selected %v, want 2011-12-31", val.Peek().Start)
	}
}

func TestDatePickerMonthClearGuardsRawHostDateChange(t *testing.T) {
	nov12 := calDay(2026, time.November, 12)
	nov18 := calDay(2026, time.November, 18)
	day := ui.NewSignal(nov12)
	var state calendar.DateFieldState
	changes := 0
	tt := testkit.New(t, func() {
		calendar.DatePicker(&state, day, calendar.DatePickerOptions{
			Label:     prop.Str("Month"),
			Mode:      calendar.Month,
			Today:     constTime(nov12),
			Clearable: true,
			OnChange:  func(time.Time) { changes++ },
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	clearBtn := tt.MustAccessByRole(ui.RoleButton, "Clear date")
	pt := clearBtn.Bounds.Center()
	tt.Press(pt, 0)
	// Host updates to another day inside the same month while Clear is held.
	day.Set(nov18)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if changes != 0 || !day.Peek().Equal(nov18) {
		t.Fatalf("Month Clear wiped newly written host date within same month: changes=%d day=%v", changes, day.Peek())
	}
}

func TestCalendarClockRecalibratesOnWindowResumeAndActivation(t *testing.T) {
	start := time.Date(2026, time.November, 12, 23, 0, 0, 0, time.UTC)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			ShowToday: true,
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()

	if n := tt.Timers(); n != 1 {
		t.Fatalf("expected 1 midnight timer on mount, got %d", n)
	}
	// Deactivating a visible window keeps the midnight timer armed; reactivating re-arms cleanly without duplicating timers.
	tt.SetWindowActive(false)
	tt.Frame()
	if n := tt.Timers(); n != 1 {
		t.Fatalf("visible inactive window dropped midnight timer: %d", n)
	}
	tt.Advance(17 * time.Minute)
	tt.SetWindowActive(true)
	tt.Frame()
	if n := tt.Timers(); n != 1 {
		t.Fatalf("window reactivation leaked or dropped midnight timer: %d", n)
	}
	if delay, ok := tt.NextTimer(); !ok || delay != time.Date(2026, 11, tt.Now().Day()+1, 0, 0, 0, 0, time.UTC).Sub(tt.Now()) {
		t.Fatalf("timer delay %v at %v", delay, tt.Now())
	}
	// Hiding pauses timer; unhiding re-arms exactly one timer.
	tt.SetWindowHidden(true)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("hidden window kept midnight timer: %d", n)
	}
	tt.Advance(47 * time.Minute)
	tt.SetWindowHidden(false)
	tt.Frame()
	if n := tt.Timers(); n != 1 {
		t.Fatalf("unhidden window did not re-arm midnight timer: %d", n)
	}
	if delay, ok := tt.NextTimer(); !ok || delay != time.Date(2026, 11, tt.Now().Day()+1, 0, 0, 0, 0, time.UTC).Sub(tt.Now()) {
		t.Fatalf("timer delay %v at %v", delay, tt.Now())
	}
}

func TestCalendarUnitGridSyncsFocusOnExternalValueChange(t *testing.T) {
	may2026 := calDay(2026, time.May, 1)
	dec2027 := calDay(2027, time.December, 1)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: may2026, End: calDay(2026, time.May, 31)}})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:  calendar.Month,
			Today: constTime(may2026),
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "May")
	if !tt.Focused("May") {
		t.Fatal("expected focus on May")
	}
	val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: dec2027, End: calDay(2027, time.December, 31)}})
	tt.Frame()
	if !tt.Focused("Dec") {
		t.Fatalf("external value update to Dec 2027 left focus desynchronized from cursor")
	}
}

func TestCalendarDayGridUnmountClearsGhostRangeHoverPreview(t *testing.T) {
	start := calDay(2026, time.November, 10)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: start}})
	var state calendar.State
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(20)).Children(func() {
			calendar.Calendar(&state, val, calendar.Options{
				Mode:   calendar.Range,
				Months: 2,
				Today:  constTime(start),
			})
		})
	}, testkit.WithSize(800, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Hover November 20 (slot 19) to populate hoverSlotSig.
	nov20 := tt.MustAccessByRole(ui.RoleButton, "November 20, 2026")
	tt.MoveTo(nov20.Bounds.Center())
	tt.Frame()

	// Enter zoom view via keyboard on month heading while keeping pointer over body.
	if err := tt.Focus("November 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	// Click "Dec" (bottom-right of month grid, inside body) to return to Dec 2026 | Jan 2027.
	// The pointer now rests on a hidden trailing cell of Dec 2026 (2027-01-01) without leaving body.
	decBtn := tt.MustAccessByRole(ui.RoleButton, "Dec")
	tt.ClickAt(decBtn.Bounds.Center())
	tt.Frame()

	dec10 := tt.MustAccessByRole(ui.RoleButton, "December 10, 2026")
	afterReturn := captureRectPixels(t, tt, dec10.Bounds)

	// Move pointer completely outside calendar to establish a clean non-hovered baseline.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	cleanBaseline := captureRectPixels(t, tt, dec10.Bounds)

	if !bytes.Equal(afterReturn, cleanBaseline) {
		t.Fatal("stale hoverSlotSig painted a ghost range preview band after returning from month zoom")
	}
}

func captureRectPixels(t *testing.T, tt *testkit.Harness, r ui.Rect) []byte {
	t.Helper()
	b := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
	out := image.NewRGBA(b)
	draw.Draw(out, b, tt.Image(), b.Min, draw.Src)
	return out.Pix
}

var _ = bytes.Equal

func TestCalendarTodayUsesBoundLocation(t *testing.T) {
	loc := time.FixedZone("UTC-10", -10*3600)
	start := time.Date(2026, 11, 10, 0, 0, 0, 0, loc)
	val := newCalValue(calendar.CalendarValue{Start: start})
	var st calendar.State
	h := testkit.New(t, func() {
		calendar.Calendar(&st, val, calendar.Options{ShowToday: true})
	}, testkit.WithSize(420, 440), testkit.WithNow(calDay(2026, 11, 13).Add(8*time.Hour)))
	h.SetLocale("en")
	h.Frame()
	calClick(t, h.Tester, "Today")
	if got, want := val.Peek().Start, start.AddDate(0, 0, 2); got != want {
		t.Fatalf("Today selected %v, want %v", got, want)
	}
}
