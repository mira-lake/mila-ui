package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestResetReturnsToEditedColumn(t *testing.T) {
	var reel calendar.DateReelState
	confirmed := false
	h := testkit.New(t, func() {
		calendar.DateReel(&reel, ui.NewSignal(time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)), calendar.DateReelOptions{
			OnConfirm: func(time.Time) { confirmed = true },
			Today:     func() time.Time { return time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC) },
			Title:     prop.Str("Schedule"),
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)
	h.MustFocus("Minute")
	h.Key(0, ui.KeyDown)
	h.MustFocus("Reset")
	h.KeyPress(0, ui.KeyEnter)
	h.SettleFrames(3)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("Minute") || confirmed {
		t.Fatal("expected focus on Minute")
	}
}
