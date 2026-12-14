package calendar_test

import (
	"strconv"
	"testing"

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
	x := (heading.Bounds.X + heading.Bounds.W + previous.Bounds.X) / 2
	tt.ClickAt(ui.Point{X: x, Y: heading.Bounds.Y + heading.Bounds.H/2})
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
	if !tt.HasText("March 2027") || picks != 0 {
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
