package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCalendarZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	today := time.Date(2026, time.November, 12, 9, 0, 0, 0, time.UTC)

	t.Run("CalendarAndDatePickers", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var calState calendar.State
		var pickerState calendar.DateFieldState
		var rangeState calendar.DateFieldState

		calVal := ui.NewSignalFunc(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}}, nil)
		pickedDay := ui.NewSignal(today)
		pickedRange := ui.NewSignal(calendar.DateRange{Start: today, End: today.AddDate(0, 0, 3)})

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						calendar.DatePicker(&pickerState, pickedDay, calendar.DatePickerOptions{
							Label: prop.Str("Due date"),
							Today: func() time.Time { return today },
						}).Key("datepicker-idle")

						calendar.DateRangePicker(&rangeState, pickedRange, calendar.DateRangePickerOptions{
							Label: prop.Str("Sprint window"),
							Today: func() time.Time { return today },
						}).Key("daterangepicker-idle")

						calendar.Calendar(&calState, calVal, calendar.Options{
							Today:     func() time.Time { return today },
							ShowToday: true,
						}).Key("calendar-idle")
					})
				})
			})
		}, testkit.WithSize(520, 640), testkit.WithNow(today))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open DatePicker popup, verify it settles with zero idle repaints, then unmount while open.
		h.MustClickRole(ui.RolePopUpButton, "Due date")
		testkit.Settle(t, h, 120)
		if !pickerState.Open() {
			t.Fatal("DatePicker popup did not open before idle/unmount check")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("DateReelAndDateReelPicker", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var reelState calendar.DateReelState
		var reelPickerState calendar.DateReelFieldState

		committed := ui.NewSignal(today.Add(24 * time.Hour))
		pickerVal := ui.NewSignal(today.Add(48 * time.Hour))
		presets := []calendar.DateReelPreset{
			{ID: "evening", Label: "This evening", Time: today.Add(9 * time.Hour)},
			{ID: "tomorrow", Label: "Tomorrow morning", Time: today.Add(24 * time.Hour)},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						calendar.DateReelPicker(&reelPickerState, pickerVal, calendar.DateReelPickerOptions{
							Label: prop.Str("Reminder time"),
							Today: func() time.Time { return today },
						}).Key("datereel-picker-idle")

						calendar.DateReel(&reelState, committed, calendar.DateReelOptions{
							Title:        prop.Str("Schedule send"),
							Today:        func() time.Time { return today },
							Clock:        calendar.DateReelClock24,
							MinuteStep:   5,
							Presets:      func() []calendar.DateReelPreset { return presets },
							ConfirmLabel: prop.Str("Schedule"),
							ShowCancel:   true,
						}).Key("datereel-idle")
					})
				})
			})
		}, testkit.WithSize(560, 680), testkit.WithNow(today))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Click preset to animate reel drum, settle, verify zero idle repaints.
		h.MustClick("This evening")
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open DateReelPicker popup, settle, verify zero idle repaints, then unmount while open.
		h.MustClickRole(ui.RolePopUpButton, "Reminder time")
		testkit.Settle(t, h, 120)
		if !reelPickerState.Open() {
			t.Fatal("DateReelPicker popup did not open before idle/unmount check")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
