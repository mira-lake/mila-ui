package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func oracleRangeAllows(c calendar.DateConstraints, start, day time.Time) bool {
	if start.IsZero() || day.IsZero() {
		return false
	}
	a, b := start, day
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	if ay*10000+int(am)*100+ad > by*10000+int(bm)*100+bd {
		a, b = b, a
	}
	return c.AllowsRange(calendar.DateRange{Start: a, End: b})
}

func TestCalendarRangeEndSlotParityWithOracle(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	utc := time.UTC

	dayIn := func(y int, m time.Month, d int, loc *time.Location) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, loc)
	}
	parseDayLabel := func(t *testing.T, label string, loc *time.Location) (time.Time, bool) {
		t.Helper()
		parsed, err := time.Parse("January 2, 2006", label)
		if err != nil {
			return time.Time{}, false
		}
		d := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, loc)
		if d.Year() != parsed.Year() || d.Month() != parsed.Month() || d.Day() != parsed.Day() {
			noon := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 12, 0, 0, 0, loc)
			if start, _ := noon.ZoneBounds(); !start.IsZero() && start.Year() == parsed.Year() && start.Month() == parsed.Month() && start.Day() == parsed.Day() {
				return start, true
			}
			return noon, true
		}
		return d, true
	}

	type testCase struct {
		name         string
		months       int
		width        int
		start        time.Time
		navMonths    int // positive = click Next page, negative = click Previous page
		constraints  calendar.DateConstraints
		loc          *time.Location
		maxCalls     int // if > 0, assert DisabledDate calls during one steady rebuild <= maxCalls
		wantEnabled  string
		wantDisabled string
	}

	cases := []testCase{
		{
			name:   "two-month-six-week-both-directions-with-barriers",
			months: 2,
			width:  900,
			// March 2026 spans 6 rows when Sunday-first or Monday-first; April follows.
			start: dayIn(2026, time.March, 15, utc),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					// Block March 8 (backward barrier) and April 5 (forward barrier).
					return (d.Month() == time.March && d.Day() == 8) || (d.Month() == time.April && d.Day() == 5)
				},
			},
			loc:      utc,
			maxCalls: 90,
		},
		{
			name:   "leap-year-feb-29-single-month-adjacent-cells",
			months: 1,
			width:  420,
			start:  dayIn(2024, time.February, 27, utc),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					return d.Month() == time.February && d.Day() == 20
				},
			},
			loc:      utc,
			maxCalls: 50,
		},
		{
			name:   "leap-year-feb-29-blocked-mid-range",
			months: 1,
			width:  420,
			start:  dayIn(2024, time.February, 25, utc),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					return d.Month() == time.February && d.Day() == 29
				},
			},
			loc:      utc,
			maxCalls: 50,
		},
		{
			name:   "single-month-outside-adjacent-cells-forward-and-backward",
			months: 1,
			width:  420,
			start:  dayIn(2026, time.May, 2, utc),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					return d.Month() == time.April && d.Day() == 28
				},
			},
			loc:      utc,
			maxCalls: 50,
		},
		{
			name:   "max-days-1",
			months: 1,
			width:  420,
			start:  dayIn(2026, time.June, 10, utc),
			constraints: calendar.DateConstraints{
				MaxDays:      1,
				DisabledDate: func(time.Time) bool { return false },
			},
			loc:      utc,
			maxCalls: 10,
		},
		{
			name:   "max-days-2",
			months: 1,
			width:  420,
			start:  dayIn(2026, time.June, 10, utc),
			constraints: calendar.DateConstraints{
				MaxDays:      2,
				DisabledDate: func(time.Time) bool { return false },
			},
			loc:      utc,
			maxCalls: 15,
		},
		{
			name:   "max-days-3-with-blocked-neighbor",
			months: 1,
			width:  420,
			start:  dayIn(2026, time.June, 10, utc),
			constraints: calendar.DateConstraints{
				MaxDays:      3,
				DisabledDate: func(d time.Time) bool { return d.Day() == 11 },
			},
			loc:      utc,
			maxCalls: 15,
		},
		{
			name:   "min-equals-max",
			months: 1,
			width:  420,
			start:  dayIn(2026, time.July, 15, utc),
			constraints: calendar.DateConstraints{
				Min:          dayIn(2026, time.July, 15, utc),
				Max:          dayIn(2026, time.July, 15, utc),
				DisabledDate: func(time.Time) bool { return false },
			},
			loc:      utc,
			maxCalls: 10,
		},
		{
			name:   "start-itself-disabled-blocks-all",
			months: 2,
			width:  900,
			start:  dayIn(2026, time.March, 15, utc),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool { return d.Month() == time.March && d.Day() == 15 },
			},
			loc:      utc,
			maxCalls: 10,
		},
		{
			name:      "start-before-visible-month-within-window",
			months:    1,
			width:     420,
			start:     dayIn(2026, time.January, 20, utc),
			navMonths: 1, // browse February 2026 while Start is Jan 20
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool { return d.Month() == time.February && d.Day() == 12 },
			},
			loc:      utc,
			maxCalls: 70,
		},
		{
			name:      "start-after-visible-month-within-window",
			months:    1,
			width:     420,
			start:     dayIn(2026, time.March, 10, utc),
			navMonths: -1, // browse February 2026 while Start is Mar 10
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool { return d.Month() == time.February && d.Day() == 14 },
			},
			loc:      utc,
			maxCalls: 70,
		},
		{
			name:      "3660-3661-day-boundary",
			months:    1,
			width:     420,
			start:     dayIn(2020, time.January, 1, utc),
			navMonths: 120, // 2030-01: 2020-01-01 + 3659 days = 2030-01-07 (3660th inclusive day); Jan 8 is 3661st
			constraints: calendar.DateConstraints{
				DisabledDate: func(time.Time) bool { return false },
			},
			loc:          utc,
			wantEnabled:  "January 7, 2030",
			wantDisabled: "January 8, 2030",
		},
		{
			name:      "completely-beyond-3660-window-fast-rejects",
			months:    2,
			width:     900,
			start:     dayIn(2010, time.January, 1, utc),
			navMonths: 132, // 2021-01 (> 4000 days away)
			constraints: calendar.DateConstraints{
				DisabledDate: func(time.Time) bool { return false },
			},
			loc:          utc,
			maxCalls:     10,
			wantDisabled: "January 1, 2021",
		},
		{
			name:   "apia-missing-day-forward-from-dec-28",
			months: 1,
			width:  420,
			start:  dayIn(2011, time.December, 28, apia),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool { return d.Day() == 20 },
			},
			loc: apia,
		},
		{
			name:   "apia-missing-day-backward-from-dec-31",
			months: 1,
			width:  420,
			start:  dayIn(2011, time.December, 31, apia),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool { return d.Day() == 25 },
			},
			loc: apia,
		},
		{
			name:   "sao-paulo-missing-midnight-crossing",
			months: 1,
			width:  420,
			start:  dayIn(2018, time.November, 4, saoPaulo),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					return d.Month() == time.November && (d.Day() == 1 || d.Day() == 10)
				},
			},
			loc:      saoPaulo,
			maxCalls: 50,
		},
		{
			name:   "sao-paulo-missing-midnight-start-before-jump",
			months: 2,
			width:  900,
			start:  dayIn(2018, time.October, 28, saoPaulo),
			constraints: calendar.DateConstraints{
				DisabledDate: func(d time.Time) bool {
					return d.Month() == time.November && d.Day() == 8
				},
			},
			loc:      saoPaulo,
			maxCalls: 90,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			calls := 0
			builds := 0
			counting := false
			origDisabled := tc.constraints.DisabledDate
			constraints := tc.constraints
			constraints.DisabledDate = func(d time.Time) bool {
				if counting {
					calls++
				}
				return origDisabled(d)
			}

			tt := ui.NewTester(func(c *ui.Context) {
				if counting {
					builds++
				}
				calendar.Calendar(c, &state, calendar.Options{
					Mode:        calendar.CalendarRange,
					Months:      tc.months,
					Value:       calendar.CalendarValue{DateRange: calendar.DateRange{Start: tc.start}},
					Constraints: constraints,
					Today:       tc.start,
				})
			}, tc.width, 460)
			tt.SetLocale("en")

			// Navigate to target month if requested (using header arrows for small jumps,
			// or zoom-free month steps; for large jumps step via year mode if needed).
			if tc.navMonths != 0 {
				step := 1
				btn := "Next page"
				n := tc.navMonths
				if n < 0 {
					step = -1
					btn = "Previous page"
					n = -n
				}
				// Use month-zoom year jumps for >= 12 months to keep test fast.
				years := n / 12
				rem := n % 12
				if years > 0 {
					heading := tc.start.Format("January 2006")
					calClick(t, tt, heading)
					tt.Frame()
					for range years {
						calClick(t, tt, btn)
					}
					calClick(t, tt, tc.start.Format("Jan"))
					tt.Frame()
				}
				for range rem {
					calClick(t, tt, btn)
				}
				_ = step
			}

			// Settle any navigation button transition before measuring one steady rebuild.
			tt.Advance(time.Second)
			tt.Frame()
			calls = 0
			builds = 0
			counting = true
			tt.Frame()
			counting = false

			if builds != 1 {
				t.Fatalf("expected 1 steady rebuild, got %d", builds)
			}
			if tc.maxCalls > 0 && calls > tc.maxCalls {
				t.Fatalf("DisabledDate called %d times across %d builds, want <= %d (texts=%v)", calls, builds, tc.maxCalls, tt.Texts()[:min(8, len(tt.Texts()))])
			}

			// Verify every rendered day button matches oracle 100%.
			checked := 0
			for _, a := range tt.AccessAll() {
				if a.Role != ui.RoleButton {
					continue
				}
				day, ok := parseDayLabel(t, a.Name, tc.loc)
				if !ok {
					continue
				}
				checked++
				wantAllowed := oracleRangeAllows(tc.constraints, tc.start, day)
				gotAllowed := !a.Disabled
				if gotAllowed != wantAllowed {
					t.Fatalf("day %s (%v): enabled=%t, oracle=%t", a.Name, day, gotAllowed, wantAllowed)
				}
			}
			if checked == 0 {
				t.Fatal("no day buttons inspected")
			}
			if tc.wantEnabled != "" {
				btn, ok := tt.AccessByRole(ui.RoleButton, tc.wantEnabled)
				if !ok || btn.Disabled {
					t.Fatalf("expected %q to be present and enabled, got ok=%t disabled=%t", tc.wantEnabled, ok, btn.Disabled)
				}
			}
			if tc.wantDisabled != "" {
				btn, ok := tt.AccessByRole(ui.RoleButton, tc.wantDisabled)
				if !ok || !btn.Disabled {
					t.Fatalf("expected %q to be present and disabled, got ok=%t disabled=%t", tc.wantDisabled, ok, btn.Disabled)
				}
			}
		})
	}
}

func TestCalendarRangeEndFallbackOnMismatchedLocation(t *testing.T) {
	east := time.FixedZone("UTC+09", 9*60*60)
	// Start in UTC while State was previously browsing in UTC+09 via a non-zero Start
	// switch, or vice versa: verify location-sensitive DisabledDate matches oracle.
	start := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)
	today := time.Date(2026, time.May, 10, 0, 0, 0, 0, east)
	var state calendar.State
	constraints := calendar.DateConstraints{
		DisabledDate: func(d time.Time) bool {
			return d.Day() == 14
		},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Mode:        calendar.CalendarRange,
			Value:       calendar.CalendarValue{DateRange: calendar.DateRange{Start: start}},
			Today:       today,
			Constraints: constraints,
		})
	}, 420, 420)
	tt.SetLocale("en")

	for day := 1; day <= 31; day++ {
		d := time.Date(2026, time.May, day, 0, 0, 0, 0, time.UTC)
		label := d.Format("January 2, 2006")
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing day button %q", label)
		}
		want := oracleRangeAllows(constraints, start, d)
		if (!btn.Disabled) != want {
			t.Fatalf("day %s: enabled=%t, oracle=%t", label, !btn.Disabled, want)
		}
	}
}
