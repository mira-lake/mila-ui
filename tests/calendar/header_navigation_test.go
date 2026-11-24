package calendar_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarPairSharesTrailingNavigation(t *testing.T) {
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{Months: 2, Today: calDay(2026, 11, 12)})
	}, 900, 500)
	tt.SetLocale("zh-Hans")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("missing initial month pair", tt.Texts())
	}
	// Both arrows belong to the second header and navigate the shared pair.
	previous, ok := tt.AccessByRole(ui.RoleButton, "上一页")
	if !ok || previous.Bounds.X < 280 {
		t.Fatal("previous arrow is not in the shared trailing group", previous.Bounds)
	}
	next, ok := tt.AccessByRole(ui.RoleButton, "下一页")
	if !ok || next.Bounds.X <= previous.Bounds.X || next.Bounds.Y != previous.Bounds.Y {
		t.Fatal("navigation arrows are not grouped", previous.Bounds, next.Bounds)
	}
	tt.ClickAt(next.Bounds.X+next.Bounds.W/2, next.Bounds.Y+next.Bounds.H/2)
	if !tt.HasText("2026年12月") || !tt.HasText("2027年1月") {
		t.Fatal("forward arrow did not advance the pair", tt.Texts())
	}
	calClick(t, tt, "上一页")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("back arrow did not restore the pair", tt.Texts())
	}
}

func TestCalendarSingleVisibleMonthKeepsForwardNavigation(t *testing.T) {
	for _, months := range []int{1, 2} {
		t.Run(strconv.Itoa(months), func(t *testing.T) {
			var state calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.Calendar(c, &state, calendar.Options{Months: months, Today: calDay(2026, 11, 12)})
			}, 390, 500)
			tt.SetLocale("zh-Hans")
			calClick(t, tt, "下一页")
			if !tt.HasText("2026年12月") {
				t.Fatal("single visible month lost forward navigation", tt.Texts())
			}
		})
	}
}

func TestCalendarHeadingLeavesHeaderWhitespaceInactive(t *testing.T) {
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{Today: calDay(2026, 11, 12)})
	}, 390, 500)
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
	tt.ClickAt(x, heading.Bounds.Y+heading.Bounds.H/2)
	if !tt.HasText("November 2026") || tt.HasText("Jan") {
		t.Fatal("header whitespace opened month navigation")
	}
	tt.ClickAt(heading.Bounds.X+heading.Bounds.W/2, heading.Bounds.Y+heading.Bounds.H/2)
	if !tt.HasText("Jan") || !tt.HasText("Dec") {
		t.Fatal("fitted heading no longer opens month navigation", tt.Texts())
	}
}

func TestCalendarReadOnlySecondHeadingOpensItsYear(t *testing.T) {
	today := calDay(2026, 12, 12)
	value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}}
	var state calendar.State
	var picks int
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Today: today, Value: value, Months: 2, ReadOnly: true,
			OnChange: func(calendar.CalendarValue) { picks++ },
		})
	}, 900, 500)
	tt.SetLocale("en")
	calClick(t, tt, "January 2027")
	if !tt.HasText("2027") || !tt.Focused("Jan") {
		t.Fatal("second month did not open its year and focus itself", tt.Texts())
	}
	calClick(t, tt, "Mar")
	if !tt.HasText("March 2027") || picks != 0 {
		t.Fatal("read-only month navigation did not return to the day grid", tt.Texts(), picks)
	}
}

func TestCalendarHeaderChevronsPointInReadingDirection(t *testing.T) {
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			calendar.Calendar(c, &state, calendar.Options{Today: calDay(2026, 11, 12)})
		})
	}, 600, 450)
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
			button, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing %s header button", label)
			}
			r := button.Bounds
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
			// The tip is the only part of the chevron in its center scanlines.
			pointsLeft := luminance(x-7, x) < luminance(x, x+7)
			if pointsLeft != (previous != rtl) {
				t.Fatalf("%s chevron points the wrong way in RTL=%v", label, rtl)
			}
		}
	}
}
