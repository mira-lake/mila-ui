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

func TestResetReturnsToAvailableDrum(t *testing.T) {
	for _, mode := range []string{"preset", "removed period", "current hour"} {
		t.Run(mode, func(t *testing.T) {
			today := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
			h := testkit.New(t, func() {
				calendar.DateReel(nil, ui.NewSignal(today), calendar.DateReelOptions{
					Today:       constTime(today),
					CancelLabel: prop.Str("Reset"),
					Presets: func() []calendar.DateReelPreset {
						return []calendar.DateReelPreset{{Label: "Later", Time: today.Add(2 * time.Hour)}}
					},
				})
			}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)
			if mode == "removed period" {
				h.MustFocus("AM or PM")
				h.Key(0, ui.KeyDown)
				h.SetLocale("de")
				h.SettleFrames(4)
				if _, ok := h.Find("AM or PM"); ok {
					t.Fatal("period still present")
				}
			} else {
				if mode == "current hour" {
					h.MustFocus("Day")
					h.Key(0, ui.KeyRight)
				}
				h.MustClick("Later")
			}
			h.SettleFrames(3)
			h.MustFocus("Reset")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)
			want := "Day"
			if mode == "current hour" {
				want = "Hour"
			}
			if mode == "removed period" {
				var drums []string
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleStepper {
						drums = append(drums, a.Name)
					}
				}
				if len(drums) != 3 {
					t.Fatalf("expected three drums after locale change, got %v", drums)
				}
				want = drums[2]
			}
			if !h.Focused(want) {
				t.Fatalf("expected focus on %s", want)
			}
		})
	}
}
