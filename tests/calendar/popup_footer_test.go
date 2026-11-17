package calendar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarConfirmedRangeFooterStaysVisible(t *testing.T) {
	for _, viewport := range []struct{ width, height, offset int }{{1280, 900, 340}, {900, 500, 160}, {390, 650, 220}} {
		t.Run(fmt.Sprintf("%dx%d", viewport.width, viewport.height), func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, 11, 12)
			value := calendar.DateRange{Start: calDay(2026, 11, 6), End: today}
			original := value
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Children(func() {
					ui.Box(c).Height(float32(viewport.offset)).Shrink(0)
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						DatePickerOptions: calendar.DatePickerOptions{Label: "Period", Today: today, ShowToday: true}, Months: 2,
						Presets: []calendar.DateRangePreset{
							{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}},
							{ID: "week", Label: "Last seven", Range: original},
							{ID: "month", Label: "This month", Range: calendar.DateRange{Start: calDay(2026, 11, 1), End: calDay(2026, 11, 30)}},
						},
					})
				})
			}, viewport.width, viewport.height)
			tt.SetLocale("zh-Hans")
			calClick(t, tt, "Period")
			popup, ok := tt.AccessByRole(ui.RolePopup, "Period")
			if !ok {
				t.Fatal("range popup did not open")
			}
			for _, label := range []string{"取消", "确定"} {
				action, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || action.Bounds.Y < popup.Bounds.Y || action.Bounds.Y+action.Bounds.H > popup.Bounds.Y+popup.Bounds.H-12 {
					t.Fatalf("%s not fully visible on opening: action=%v popup=%v", label, action.Bounds, popup.Bounds)
				}
			}
			calClick(t, tt, "Today")
			if value != original {
				t.Fatal("preset adopted before confirmation")
			}
			apply, _ := tt.AccessByRole(ui.RoleButton, "确定")
			tt.Wheel(popup.Bounds.X+100, popup.Bounds.Y+100, 0, 120)
			tt.Frame()
			afterScroll, ok := tt.AccessByRole(ui.RoleButton, "确定")
			if !ok || afterScroll.Bounds != apply.Bounds {
				t.Fatalf("scroll moved the confirmation footer: before=%v after=%v", apply.Bounds, afterScroll.Bounds)
			}
			tt.ClickAt(apply.Bounds.X+apply.Bounds.W/2, apply.Bounds.Y+apply.Bounds.H/2)
			if state.Open || value.Start != today || value.End != today {
				t.Fatalf("visible confirmation action did not adopt the draft: open=%v value=%v today=%v apply=%v texts=%v", state.Open, value, today, apply.Bounds, tt.Texts())
			}
		})
	}
}
