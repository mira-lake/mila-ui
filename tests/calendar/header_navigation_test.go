package calendar_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarPairSharesTrailingNavigation(t *testing.T) {
	var state calendar.CalendarState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.CalendarOptions{Months: 2, Today: calDay(2026, 11, 12)})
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
			var state calendar.CalendarState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.Calendar(c, &state, calendar.CalendarOptions{Months: months, Today: calDay(2026, 11, 12)})
			}, 390, 500)
			tt.SetLocale("zh-Hans")
			calClick(t, tt, "下一页")
			if !tt.HasText("2026年12月") {
				t.Fatal("single visible month lost forward navigation", tt.Texts())
			}
		})
	}
}
