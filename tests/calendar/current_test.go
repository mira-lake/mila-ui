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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarCurrentUnitShortcutAdoption(t *testing.T) {
	for _, tc := range []struct {
		mode  calendar.CalendarMode
		label string
		month time.Month
		day   int
	}{
		{calendar.Day, "Today", time.November, 12},
		{calendar.Week, "This week", time.November, 9},
		{calendar.Month, "This month", time.November, 1},
		{calendar.Quarter, "This quarter", time.October, 1},
		{calendar.Year, "This year", time.January, 1},
	} {
		for _, confirm := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/confirm=%t", tc.label, confirm), func(t *testing.T) {
				today, original := calDay(2026, 11, 12), calDay(2026, 4, 1)
				if tc.mode == calendar.Week {
					original = calDay(2026, 4, 6)
				} else if tc.mode == calendar.Year {
					original = calDay(2025, 1, 1)
				}
				value := ui.NewSignal(original)
				events := 0
				var state calendar.DateFieldState
				first := time.Monday
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						calendar.DatePicker(&state, value, calendar.DatePickerOptions{
							Label:        prop.Str("Due"),
							Mode:         tc.mode,
							Today:        constTime(today),
							ShowToday:    true,
							WeekStartsOn: &first,
							Confirm:      confirm,
							OnChange: func(d time.Time) {
								events++
								if d != value.Peek() {
									t.Fatal("callback before binding")
								}
							},
						})
					})
				}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
				tt.SetLocale("en")
				calClick(t, tt.Tester, "Due")
				calClick(t, tt.Tester, tc.label)
				if confirm {
					if value.Peek() != original || events != 0 || !state.Open() {
						t.Fatal("shortcut adopted before confirmation", value.Peek(), events, state.Open())
					}
					calClick(t, tt.Tester, "Cancel")
					calClick(t, tt.Tester, "Due")
					calClick(t, tt.Tester, "Apply")
					if value.Peek() != original {
						t.Fatal("cancelled shortcut survived reopening", value.Peek())
					}
					events = 0
					calClick(t, tt.Tester, "Due")
					calClick(t, tt.Tester, tc.label)
					calClick(t, tt.Tester, "Apply")
				}
				want := calDay(2026, tc.month, tc.day)
				if !value.Peek().Equal(want) || value.Peek().Location() != today.Location() || events != 1 || state.Open() {
					t.Fatal("current-unit shortcut did not adopt and close", value.Peek(), want, events, state.Open())
				}
				// Explicit same-value adoption still notifies the host exactly once.
				calClick(t, tt.Tester, "Due")
				calClick(t, tt.Tester, tc.label)
				if confirm {
					calClick(t, tt.Tester, "Apply")
				}
				if !value.Peek().Equal(want) || events != 2 || state.Open() {
					t.Fatal("same-value adoption", value.Peek(), events, state.Open())
				}
			})
		}
	}
}

func TestCalendarCurrentShortcutValidatesWholeUnit(t *testing.T) {
	for _, tc := range []struct {
		name, label        string
		mode               calendar.CalendarMode
		constraints        calendar.DateConstraints
		readOnly, disabled bool
	}{
		{"day", "Today", calendar.Day, calendar.DateConstraints{Min: calDay(2026, 11, 13)}, false, false},
		{"week", "This week", calendar.Week, calendar.DateConstraints{Max: calDay(2026, 11, 13)}, false, false},
		{"month", "This month", calendar.Month, calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 20 }}, false, false},
		{"quarter", "This quarter", calendar.Quarter, calendar.DateConstraints{MaxDays: 7}, false, false},
		{"year", "This year", calendar.Year, calendar.DateConstraints{Min: calDay(2026, 2, 1)}, false, false},
		{"read-only", "Today", calendar.Day, calendar.DateConstraints{}, true, false},
		{"disabled", "Today", calendar.Day, calendar.DateConstraints{}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			events := 0
			tt := testkit.New(t, func() {
				el := calendar.Calendar(&state, val, calendar.Options{
					Mode:        tc.mode,
					Today:       constTime(calDay(2026, 11, 12)),
					ShowToday:   true,
					Constraints: constConstraints(tc.constraints),
					ReadOnly:    prop.Flag(tc.readOnly),
					OnChange:    func(calendar.CalendarValue) { events++ },
				})
				if tc.disabled {
					el.Disabled(true)
				}
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			b, ok := tt.AccessByRole(ui.RoleButton, tc.label)
			if !ok || !b.Disabled {
				t.Fatal("invalid current-unit shortcut is enabled", b, tt.Texts())
			}
			tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
			if events != 0 {
				t.Fatal("disabled shortcut emitted a selection", events)
			}
		})
	}
}

func TestCalendarCollectionCurrentActionOnlyNavigates(t *testing.T) {
	for _, mode := range []calendar.CalendarMode{calendar.Multiple, calendar.Range} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var state calendar.State
			original := calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2025, 1, 3)}, Days: []time.Time{calDay(2025, 1, 3)}}
			value := newCalValue(original)
			events := 0
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, value, calendar.Options{
					Mode:      mode,
					Today:     constTime(calDay(2026, 11, 12)),
					ShowToday: true,
					Months:    2,
					ReadOnly:  prop.Flag(true),
					OnChange:  func(_ calendar.CalendarValue) { events++ },
				})
			}, testkit.WithSize(900, 500), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Back to today")
			if value.Peek().DateRange != original.DateRange || !slices.Equal(value.Peek().Days, original.Days) || events != 0 {
				t.Fatal("collection navigation changed a selection", value.Peek(), events)
			}
			if !tt.HasText("November 2026") {
				t.Fatal("navigation did not return to today", tt.Texts())
			}
			action, ok := tt.AccessByRole(ui.RoleButton, "Back to today")
			if !ok || !action.Disabled {
				t.Fatal("already-visible navigation is still enabled", action)
			}
			tok := tt.Tokens().Peek()
			if !tt.AreaHasColor(action.Bounds, tok.Disabled.Text, 4) {
				t.Fatal("visible month shortcut missing disabled ink")
			}
			calClick(t, tt.Tester, "Next page")
			action, ok = tt.AccessByRole(ui.RoleButton, "Back to today")
			if !ok || action.Disabled {
				t.Fatal("navigation stayed disabled after leaving today", action)
			}
			if !tt.AreaHasColor(action.Bounds, tok.Action.OnGhost, 4) {
				t.Fatal("available shortcut missing action ink")
			}
		})
	}
}

func TestCalendarCurrentShortcutWeekStartAndZoom(t *testing.T) {
	for _, first := range []time.Weekday{time.Sunday, time.Monday} {
		t.Run(first.String(), func(t *testing.T) {
			var state calendar.State
			value := newCalValue(calendar.CalendarValue{})
			today := calDay(2027, 1, 3) // Sunday; Monday-first week begins in 2026.
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, value, calendar.Options{
					Mode:         calendar.Week,
					Today:        constTime(today),
					ShowToday:    true,
					WeekStartsOn: &first,
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "January 2027") // The month navigation view must not change shortcut semantics.
			calClick(t, tt.Tester, "This week")
			want := today
			if first == time.Monday {
				want = calDay(2026, 12, 28)
			}
			if !value.Peek().Start.Equal(want) || !value.Peek().End.Equal(want.AddDate(0, 0, 6)) {
				t.Fatal("wrong week boundary", value.Peek())
			}
		})
	}
}
