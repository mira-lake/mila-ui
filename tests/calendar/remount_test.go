package calendar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarRemountLeavesFocusOnOpener(t *testing.T) {
	for _, mode := range []string{"adjacent", "today", "derived"} {
		t.Run(mode, func(t *testing.T) {
			var s calendar.State
			v := newCalValue(calendar.CalendarValue{})
			show := ui.NewSignal(mode != "derived")
			calls := 0

			h := testkit.New(t, func() {
				visible := ui.NewMemo(func() bool {
					return show.Get() ||
						(mode == "derived" && v.Get().Start.IsZero())
				})
				ui.Column().Children(func() {
					ui.Button("Reopen").OnClick(func() {
						show.Set(true)
					})
					ui.Show(visible, func() {
						calendar.Calendar(&s, v, calendar.Options{
							ShowToday: true,
							Today:     constTime(calDay(2026, 11, 12)),
							OnChange: func(calendar.CalendarValue) {
								calls++
								if mode != "derived" {
									show.Set(false)
								}
							},
						})
					})
				})
			}, testkit.WithSize(480, 540))
			h.SetLocale("en")
			h.Frame()

			if mode == "today" {
				h.MustClick("Next page")
				h.MustClick("Today")
			} else {
				h.MustClick("December 1, 2026")
			}
			h.Frame()

			if _, ok := h.AccessNamed("Next page"); ok || calls != 1 {
				t.Fatal("not hidden", calls)
			}

			if !h.Focused("Reopen") {
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused("Reopen") {
				t.Fatal("opener")
			}

			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if _, ok := h.AccessNamed("Next page"); !ok || calls != 1 {
				t.Fatal("not reopened", calls)
			}

			if !h.Focused("Reopen") {
				t.Error("calendar took focus from opener")
			}
			h.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Errorf("second Enter caused %d changes, want 1", calls)
			}
		})
	}
}
