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
