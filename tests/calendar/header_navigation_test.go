package calendar_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarPairNavigatesOnlyFromOuterArrows(t *testing.T) {
	var state calendar.CalendarState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.CalendarOptions{Months: 2, Today: calDay(2026, 11, 12)})
	}, 900, 500)
	tt.SetLocale("zh-Hans")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("missing initial month pair", tt.Texts())
	}
	// The first month's trailing header slot is between the two months. It
	// must not be a second forward control, even if accessibility de-duplicates it.
	tt.ClickAt(266, 14)
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("middle header slot unexpectedly changed the month pair", tt.Texts())
	}
	calClick(t, tt, "下一页")
	if !tt.HasText("2026年12月") || !tt.HasText("2027年1月") {
		t.Fatal("outer forward arrow did not advance the pair", tt.Texts())
	}
	calClick(t, tt, "上一页")
	if !tt.HasText("2026年11月") || !tt.HasText("2026年12月") {
		t.Fatal("outer back arrow did not restore the pair", tt.Texts())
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
