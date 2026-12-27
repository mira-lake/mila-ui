package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// A lock written in the same handler as the key press must stop the clear
// button before the batch settles.
func TestDateClearWithPendingLock(t *testing.T) {
	var c *ui.Context
	var state calendar.DateFieldState
	disabled := ui.NewSignal(false)
	today := calDay(2026, 11, 12)
	day := ui.NewSignal(today)
	calls := 0
	h := testkit.New(t, func() {
		c = ui.Current()
		calendar.DatePicker(&state, day, calendar.DatePickerOptions{
			Label: prop.Str("Due"), Today: constTime(today), Clearable: true,
			OnChange: func(time.Time) { calls++ },
		}).Disabled(disabled)
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Focus("Clear date"); err != nil {
		t.Fatal(err)
	}
	c.Post(func() {
		disabled.Set(true)
		h.Key(0, ui.KeySpace)
	})
	h.Frame()
	if calls != 0 || day.Peek().IsZero() {
		t.Fatalf("cleared locked date, calls = %d", calls)
	}
}
