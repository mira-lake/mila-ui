package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarAndPickersNilStateSafeNoOp(t *testing.T) {
	now := ui.NewSignal(time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC))
	rng := ui.NewSignal(calendar.DateRange{})
	calVal := newCalValue(calendar.CalendarValue{})
	var calEl, nilValCalEl, pickEl, rangeEl, nilValPickEl, nilValRangeEl ui.Element
	tt := testkit.New(t, func() {
		calEl = calendar.Calendar(nil, calVal, calendar.Options{})
		nilValCalEl = calendar.Calendar(&calendar.State{}, nil, calendar.Options{})
		pickEl = calendar.DatePicker(nil, now, calendar.DatePickerOptions{})
		rangeEl = calendar.DateRangePicker(nil, rng, calendar.DateRangePickerOptions{})
		nilValPickEl = calendar.DatePicker(&calendar.DateFieldState{}, nil, calendar.DatePickerOptions{})
		nilValRangeEl = calendar.DateRangePicker(&calendar.DateFieldState{}, nil, calendar.DateRangePickerOptions{})
	}, testkit.WithSize(320, 240), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()
	if calEl.Valid() || nilValCalEl.Valid() || pickEl.Valid() || rangeEl.Valid() || nilValPickEl.Valid() || nilValRangeEl.Valid() {
		t.Fatalf("nil state/value elements should be invalid: cal=%v nilCal=%v pick=%v range=%v nilPick=%v nilRange=%v",
			calEl.Valid(), nilValCalEl.Valid(), pickEl.Valid(), rangeEl.Valid(), nilValPickEl.Valid(), nilValRangeEl.Valid())
	}
}
