package calendar_test

import (
	"bytes"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarPairSharesTrailingNavigation(t *testing.T) {
	var state calendar.State
	val := newCalValue(calendar.CalendarValue{})
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{Months: 2, Today: constTime(calDay(2026, 11, 12))})
	}, testkit.WithSize(900, 500), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("missing initial month pair", tt.Texts())
	}
	previous, ok := tt.AccessByRole(ui.RoleButton, "上一页")
	if !ok || previous.Bounds.X < 280 {
		t.Fatal("previous arrow is not in the shared trailing group", previous.Bounds)
	}
	next, ok := tt.AccessByRole(ui.RoleButton, "下一页")
	if !ok || next.Bounds.X <= previous.Bounds.X || next.Bounds.Y != previous.Bounds.Y {
		t.Fatal("navigation arrows are not grouped", previous.Bounds, next.Bounds)
	}
	tt.ClickAt(ui.Point{X: next.Bounds.X + next.Bounds.W/2, Y: next.Bounds.Y + next.Bounds.H/2})
	if !tt.HasText("2026年12月") || !tt.HasText("2027年1月") {
		t.Fatal("forward arrow did not advance the pair", tt.Texts())
	}
	calClick(t, tt.Tester, "上一页")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("back arrow did not restore the pair", tt.Texts())
	}
}

func TestCalendarSingleVisibleMonthKeepsForwardNavigation(t *testing.T) {
	for _, months := range []int{1, 2} {
		t.Run(strconv.Itoa(months), func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{Months: months, Today: constTime(calDay(2026, 11, 12))})
			}, testkit.WithSize(390, 500), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("zh-Hans")
			calClick(t, tt.Tester, "下一页")
			if !tt.HasText("2026年12月") {
				t.Fatal("single visible month lost forward navigation", tt.Texts())
			}
		})
	}
}

func TestCalendarHeadingLeavesHeaderWhitespaceInactive(t *testing.T) {
	var state calendar.State
	val := newCalValue(calendar.CalendarValue{})
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{Today: constTime(calDay(2026, 11, 12))})
	}, testkit.WithSize(390, 500), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	heading, ok := tt.AccessByRole(ui.RoleButton, "November 2026")
	if !ok {
		t.Fatal("missing month heading")
	}
	previous, ok := tt.AccessByRole(ui.RoleButton, "Previous page")
	if !ok || previous.Bounds.X-heading.Bounds.X-heading.Bounds.W < 24 {
		t.Fatal("month heading still consumes the header whitespace", heading.Bounds, previous.Bounds)
	}
	tt.MustFocus("November 12, 2026")
	x := (heading.Bounds.X + heading.Bounds.W + previous.Bounds.X) / 2
	tt.ClickAt(ui.Point{X: x, Y: heading.Bounds.Y + heading.Bounds.H/2})
	if !tt.Focused("November 12, 2026") {
		t.Error("header whitespace cleared the focused date")
	}
	if !tt.HasText("November 2026") || tt.HasText("Jan") {
		t.Fatal("header whitespace opened month navigation")
	}
	tt.ClickAt(ui.Point{X: heading.Bounds.X + heading.Bounds.W/2, Y: heading.Bounds.Y + heading.Bounds.H/2})
	if !tt.HasText("Jan") || !tt.HasText("Dec") {
		t.Fatal("fitted heading no longer opens month navigation", tt.Texts())
	}
}

func TestCalendarReadOnlySecondHeadingOpensItsYear(t *testing.T) {
	today := calDay(2026, 12, 12)
	value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}})
	var state calendar.State
	var picks int
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{
			Today:    constTime(today),
			Months:   2,
			ReadOnly: prop.Flag(true),
			OnChange: func(calendar.CalendarValue) { picks++ },
		})
	}, testkit.WithSize(900, 500), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "January 2027")
	if !tt.HasText("2027") || !tt.Focused("Jan") {
		t.Fatal("second month did not open its year and focus itself", tt.Texts())
	}
	calClick(t, tt.Tester, "Mar")
	if !tt.HasText("February 2027") || !tt.HasText("March 2027") || picks != 0 {
		t.Fatal("read-only month navigation did not return to the day grid", tt.Texts(), picks)
	}
}

func TestCalendarHeaderChevronsPointInReadingDirection(t *testing.T) {
	var state calendar.State
	val := newCalValue(calendar.CalendarValue{})
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			calendar.Calendar(&state, val, calendar.Options{Today: constTime(calDay(2026, 11, 12))})
		})
	}, testkit.WithSize(600, 450), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	for _, rtl := range []bool{false, true} {
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		for _, previous := range []bool{true, false} {
			label := "Next page"
			if previous {
				label = "Previous page"
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing %s header button", label)
			}
			r := btn.Bounds
			x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
			luminance := func(from, to int) uint32 {
				var sum uint32
				for px := from; px < to; px++ {
					for py := y - 1; py <= y+1; py++ {
						red, green, blue, _ := tt.Image().At(px, py).RGBA()
						sum += red + green + blue
					}
				}
				return sum
			}
			pointsLeft := luminance(x-7, x) < luminance(x, x+7)
			if pointsLeft != (previous != rtl) {
				t.Fatalf("%s chevron points the wrong way in RTL=%v", label, rtl)
			}
		}
	}
}

func TestCalendarEmptyUnitPageArrowKeyNavAnchorsPointer(t *testing.T) {
	may2026 := calDay(2026, time.May, 15)
	min2027 := calDay(2027, time.January, 1)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			calendar.Calendar(&state, val, calendar.Options{
				Mode:        calendar.Month,
				Today:       constTime(may2026),
				Constraints: constConstraints(calendar.DateConstraints{Min: min2027}),
			})
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Place pointer over the Feb cell area inside body while viewing the all-disabled 2026 page.
	feb := tt.MustAccessByRole(ui.RoleButton, "Feb")
	restPt := feb.Bounds.Center()
	tt.MoveTo(restPt)
	tt.Frame()

	// Focus Next page arrow and press PageDown to reach 2027 in KeyNav mode.
	if err := tt.Focus("Next page"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	if !tt.HasText("2027") {
		t.Fatalf("PageDown from empty unit page arrow did not advance to 2027; texts=%v", tt.Texts())
	}

	mar2027 := tt.MustAccessByRole(ui.RoleButton, "Mar")
	beforeFirstMove := captureRectPixels(t, tt, mar2027.Bounds)

	// A single real pointer movement onto an enabled unit cell must immediately
	// exit KeyNav and paint hover, rather than spending the first move merely
	// establishing a missing pointer anchor.
	tt.MoveTo(mar2027.Bounds.Center())
	tt.Frame()
	afterFirstMove := captureRectPixels(t, tt, mar2027.Bounds)
	if bytes.Equal(beforeFirstMove, afterFirstMove) {
		t.Fatal("first pointer movement after PageDown from empty unit page arrow failed to exit KeyNav and restore hover")
	}
}

func TestCalendarSecondHeadingBounds(t *testing.T) {
	for _, tc := range []struct {
		name, month, first, second string
		cons                       calendar.DateConstraints
		rtl                        bool
	}{
		{"minimum", "Mar", "March 2026", "April 2026", calendar.DateConstraints{Min: calDay(2026, 3, 1)}, false},
		{"maximum", "Dec", "November 2026", "December 2026", calendar.DateConstraints{Max: calDay(2026, 12, 15)}, false},
		{"disabled first", "Nov", "October 2026", "November 2026", calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 1 }}, false},
		{"previous year", "Jan", "December 2025", "January 2026", calendar.DateConstraints{}, false},
		{"rtl", "Jan", "December 2025", "January 2026", calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 1 }}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{Today: constTime(calDay(2026, 5, 12)), Months: 2, Constraints: constConstraints(tc.cons)})
			}, testkit.WithSize(900, 510), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
			}
			calClick(t, tt.Tester, "June 2026")
			calClick(t, tt.Tester, tc.month)
			tt.SettleFrames(3)
			if !tt.HasText(tc.first) || !tt.HasText(tc.second) {
				t.Errorf("expected %s and %s, got %v", tc.first, tc.second, tt.Texts())
			}
		})
	}
}
