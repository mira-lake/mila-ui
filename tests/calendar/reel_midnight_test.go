package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDateReelMidnightConfirmation(t *testing.T) {
	today := time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		start time.Time
	}{
		{"home", time.Time{}.Add(5 * time.Minute)},
		{"rounded", time.Time{}.Add(time.Minute)},
		{"ordinary", time.Date(2026, 6, 2, 0, 5, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.start)
			var state calendar.DateReelFieldState
			var changes []time.Time
			h := testkit.New(t, func() {
				calendar.DateReelPicker(&state, value, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label:      func() string { return "Reminder" },
						Layout:     calendar.DateReelTime,
						Clock:      calendar.DateReelClock24,
						MinuteStep: 5,
						Today:      constTime(today),
						Presets:    constReelPresets([]calendar.DateReelPreset{{ID: "pm", Label: "Afternoon", Time: today}}),
					},
					OnChange: func(x time.Time) { changes = append(changes, x) },
				})
			}, testkit.WithSize(640, 680), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			h.MustFocus("Minute")
			if tc.name != "rounded" {
				h.Key(0, ui.KeyHome)
			}
			want := tc.start.Truncate(24 * time.Hour)
			if state.Draft() != want || value.Peek() != tc.start || len(changes) != 0 {
				t.Fatal("before Enter", state.Draft(), value.Peek(), changes)
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if want.IsZero() {
				if !state.Open() || value.Peek() != tc.start || len(changes) != 0 {
					t.Fatalf("reserved midnight cleared value: %v changes=%v", value.Peek(), changes)
				}
				h.MustClick("Afternoon")
				want = want.Add(14 * time.Hour)
				if state.Draft() != want {
					t.Fatalf("preset=%v want %v", state.Draft(), want)
				}
				h.MustFocus("Minute")
				h.Key(0, ui.KeyEnter)
				h.SettleFrames(2)
			}
			if state.Open() || len(changes) != 1 || changes[0] != want || value.Peek() != want {
				t.Fatalf("confirmed=%v changes=%v want %v", value.Peek(), changes, want)
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if !state.Open() || state.Draft() != want {
				t.Errorf("reopened draft=%v want %v", state.Draft(), want)
			}
		})
	}
}
