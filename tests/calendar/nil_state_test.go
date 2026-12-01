package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarAndPickersNilStateSafeNoOp(t *testing.T) {
	now := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
	var rng calendar.DateRange
	var calEl, pickEl, rangeEl ui.Element
	tt := ui.NewTester(func(c *ui.Context) {
		calEl = calendar.Calendar(c, nil, calendar.Options{})
		pickEl = calendar.DatePicker(c, nil, &now, calendar.DatePickerOptions{})
		rangeEl = calendar.DateRangePicker(c, nil, &rng, calendar.DateRangePickerOptions{})
		_ = calendar.DatePicker(c, &calendar.DateFieldState{}, nil, calendar.DatePickerOptions{})
		_ = calendar.DateRangePicker(c, &calendar.DateFieldState{}, nil, calendar.DateRangePickerOptions{})
	}, 320, 240)
	tt.Frame()
	if calEl.Valid() || pickEl.Valid() || rangeEl.Valid() {
		t.Fatalf("nil state elements should be invalid: cal=%v pick=%v range=%v", calEl.Valid(), pickEl.Valid(), rangeEl.Valid())
	}
}
