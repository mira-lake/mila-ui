package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDatePickerRawBindingDuringApply(t *testing.T) {
	for _, phase := range []string{"held", "focus"} {
		t.Run(phase, func(t *testing.T) {
			start := calDay(2026, 11, 12)
			replacement := start.AddDate(0, 0, 6)
			v := ui.NewSignal(start)
			var state calendar.DateFieldState
			armed := false
			changes := 0
			tt := testkit.New(t, func() {
				trig := calendar.DatePicker(&state, v, calendar.DatePickerOptions{Mode: calendar.Month, Label: prop.Str("Due"), Confirm: true, Today: constTime(start), OnChange: func(time.Time) { changes++ }})
				trig.OnFocus(func(focused bool) {
					if focused && armed && phase == "focus" {
						v.Set(replacement)
					}
				})
			}, testkit.WithSize(520, 620), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Due")
			pt := tt.MustAccessByRole(ui.RoleButton, "Apply").Bounds.Center()
			armed = true
			tt.Press(pt, 0)
			if phase == "held" {
				v.Set(replacement)
				tt.Frame()
			}
			tt.Release(pt)
			tt.Frame()
			if changes != 0 || v.Peek() != replacement {
				t.Fatalf("apply overwrote host: %v (%d changes)", v.Peek(), changes)
			}
		})
	}
}

func TestDateTriggerReleaseAfterHostOpen(t *testing.T) {
	for _, kind := range []string{"date", "reel"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal(calDay(2026, 11, 12))
			var date calendar.DateFieldState
			var reel calendar.DateReelFieldState
			open, set := date.Open, date.SetOpen
			tt := testkit.New(t, func() {
				if kind == "reel" {
					open, set = reel.Open, reel.SetOpen
					calendar.DateReelPicker(&reel, value, calendar.DateReelPickerOptions{DateReelOptions: calendar.DateReelOptions{Label: prop.Str("Due")}})
				} else {
					calendar.DatePicker(&date, value, calendar.DatePickerOptions{Label: prop.Str("Due")})
				}
			}, testkit.WithSize(520, 620), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			pt := tt.MustAccessByRole(ui.RolePopUpButton, "Due").Bounds.Center()
			tt.Press(pt, 0)
			set(true)
			tt.Frame()
			tt.Release(pt)
			tt.Frame()
			if !open() {
				t.Fatal("release closed the host session")
			}
		})
	}
}

func TestReelRelativeInputChunks(t *testing.T) {
	for _, parts := range [][]string{{"15"}, {"1", "5"}, {"fri"}, {"fr", "i"}, {"f", "r", "i"}} {
		start := calDay(2026, 5, 10)
		v := ui.NewSignal(start)
		var state calendar.DateReelState
		tt := testkit.New(t, func() {
			calendar.DateReel(&state, v, calendar.DateReelOptions{Today: constTime(start)})
		}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		calClick(t, tt.Tester, "Day")
		for _, part := range parts {
			tt.Type(part)
		}
		if got := state.Draft(); !got.Equal(calDay(2026, 5, 15)) {
			t.Errorf("typing %q selected %v", parts, got)
		}
	}
}

func TestDateReelChunkedMonthAndYearTypeaheadPreservesDay(t *testing.T) {
	t.Run("month-jul-from-jan-31", func(t *testing.T) {
		start := calDay(2026, 1, 31).Add(10 * time.Hour)
		for _, parts := range [][]string{{"jul"}, {"j", "u", "l"}} {
			v := ui.NewSignal(start)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, v, calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(start),
				})
			}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Month")
			for _, part := range parts {
				tt.Type(part)
			}
			want := calDay(2026, 7, 31).Add(10 * time.Hour)
			if got := state.Draft(); !got.Equal(want) {
				t.Fatalf("typing %q produced draft %v, want %v", parts, got, want)
			}
			tt.Key(0, ui.KeyEnter)
			if got := v.Peek(); !got.Equal(want) {
				t.Fatalf("Enter after typing %q committed %v, want %v", parts, got, want)
			}
		}
	})

	t.Run("year-2012-from-leap-day", func(t *testing.T) {
		start := calDay(2024, 2, 29).Add(10 * time.Hour)
		for _, parts := range [][]string{{"2012"}, {"2", "0", "1", "2"}} {
			v := ui.NewSignal(start)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, v, calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(start),
				})
			}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Year")
			for _, part := range parts {
				tt.Type(part)
			}
			want := calDay(2012, 2, 29).Add(10 * time.Hour)
			if got := state.Draft(); !got.Equal(want) {
				t.Fatalf("typing %q produced draft %v, want %v", parts, got, want)
			}
		}
	})

	t.Run("other-column-edit-retires-month-typeahead-origin", func(t *testing.T) {
		start := calDay(2026, 1, 31).Add(10 * time.Hour)
		v := ui.NewSignal(start)
		var state calendar.DateReelState
		tt := testkit.New(t, func() {
			calendar.DateReel(&state, v, calendar.DateReelOptions{
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(start),
			})
		}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		calClick(t, tt.Tester, "Month")
		tt.Type("j")
		// Scroll Day column without moving focus away from Month; day becomes 30.
		day := tt.MustAccessByRole(ui.RoleStepper, "Day")
		tt.Scroll(day.Bounds.Center(), 0, -42)
		tt.Frame()
		if state.Draft().Day() != 30 {
			t.Fatalf("expected day scroll to move day to 30, got %v", state.Draft())
		}
		// Now typing "mar" on Month must use the updated day 30, not stale origin 31.
		tt.Type("mar")
		want := calDay(2026, 3, 30).Add(10 * time.Hour)
		if got := state.Draft(); !got.Equal(want) {
			t.Fatalf("Month typeahead after sibling Day scroll = %v, want %v", got, want)
		}
	})
}

func TestReelMidnightTracksBindingZone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 11, 13, 4, 59, 0, 0, time.UTC)
	v := ui.NewSignal(start)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, v, calendar.DateReelOptions{Clock: calendar.DateReelClock24})
	}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true), testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()
	v.Set(start.In(ny))
	tt.Frame()
	if delay, ok := tt.NextTimer(); !ok || delay > time.Minute {
		t.Errorf("next midnight in %v", delay)
	}
	if got := tt.MustAccessByRole(ui.RoleStepper, "Day").Value; got != "Today" {
		t.Fatalf("before midnight = %q", got)
	}
	tt.Advance(2 * time.Minute)
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleStepper, "Day").Value; got == "Today" {
		t.Error("day still reads Today after local midnight")
	}
}
