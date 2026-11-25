package timer_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestDurationFormatting(t *testing.T) {
	for _, tc := range []struct {
		value  time.Duration
		format timer.Format
		want   string
	}{
		{0, timer.Clock, "00:00"}, {-time.Hour, timer.Decimal, "00.00"},
		{12809 * time.Millisecond, timer.Decimal, "12.80"}, {12349 * time.Millisecond, timer.Decimal, "12.34"}, {83450 * time.Millisecond, timer.Clock, "01:23"},
		{time.Hour, timer.Clock, "1:00:00"}, {27*time.Hour + 3*time.Second, timer.Hours, "27:00:03"},
		{time.Second, timer.Hours, "00:00:01"}, {time.Second, timer.Format(255), "00:01"},
		{time.Duration(1<<63 - 1), timer.Clock, "2562047:47:16"},
	} {
		if got := timer.FormatDuration(tc.value, tc.format); got != tc.want {
			t.Errorf("FormatDuration(%v,%v)=%q, want %q", tc.value, tc.format, got, tc.want)
		}
	}
}

func TestReadoutFactsNoClockAndStableTicks(t *testing.T) {
	value, builds := 12800*time.Millisecond, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		timer.Timer(c, timer.Options{Label: "Task duration", Duration: value, Format: timer.Decimal, Status: timer.Running})
	}, 390, 100)
	a, ok := tt.AccessByRole(ui.RoleTimer, "Task duration")
	if !ok || a.Value != "12.80" || a.Focusable || a.Description == "" {
		t.Fatalf("incorrect timer semantics: %+v", a)
	}
	before := builds
	tt.Advance(3 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("readout scheduled its own clock")
	}
	for _, next := range []time.Duration{11800 * time.Millisecond, 88880 * time.Millisecond} {
		value = next
		tt.Frame()
		b, _ := tt.AccessByRole(ui.RoleTimer, "Task duration")
		if b.Bounds != a.Bounds || b.Value != timer.FormatDuration(value, timer.Decimal) {
			t.Fatalf("ordinary tick resized or lost value: before=%+v after=%+v", a, b)
		}
	}
}

func TestStatusesCountdownAndUnavailable(t *testing.T) {
	for _, tc := range []struct {
		status    timer.Status
		value     time.Duration
		format    timer.Format
		countdown bool
		want      string
	}{
		{timer.Idle, 0, timer.Clock, false, "00:00"},
		{timer.Finished, 15 * time.Second, timer.Clock, false, "00:15"},
		{timer.Running, time.Nanosecond, timer.Clock, true, "00:01"},
		{timer.Ending, 1250 * time.Millisecond, timer.Clock, true, "00:02"},
		{timer.Ending, time.Second, timer.Clock, true, "00:01"},
		{timer.Running, 1250 * time.Millisecond, timer.Decimal, true, "01.25"},
		{timer.Running, time.Duration(1<<63 - 1), timer.Clock, true, "2562047:47:17"},
		{timer.Overdue, 12 * time.Second, timer.Clock, false, "+00:12"},
		{timer.Running, 1250 * time.Millisecond, timer.Format(255), true, "00:02"},
		{timer.Running, -time.Nanosecond, timer.Clock, true, "00:00"},
		{timer.Overdue, -time.Nanosecond, timer.Clock, true, "+00:00"},
		{timer.Unknown, 0, timer.Clock, false, "—"},
		{timer.Status(255), 12 * time.Second, timer.Clock, false, "—"},
	} {
		tt := ui.NewTester(func(c *ui.Context) {
			timer.Timer(c, timer.Options{Label: "Reading", Duration: tc.value, Format: tc.format, Status: tc.status, Countdown: tc.countdown})
		}, 390, 80)
		a, ok := tt.AccessByRole(ui.RoleTimer, "Reading")
		if !ok || a.Value != tc.want {
			t.Errorf("status %d, duration %v: %+v, want %s", tc.status, tc.value, a, tc.want)
		}
	}
}

func TestControlsKeyboardDisableAndFocusIdentity(t *testing.T) {
	status, disabled, shown := timer.Idle, false, true
	starts, pauses, resets := 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		if !shown {
			return
		}
		c.Key("original-clock")
		timer.Controls(c, timer.Options{Label: "Clock", Status: status, Disabled: disabled}, timer.ControlOptions{
			ReduceMotion: true,
			OnStart:      func() { starts++; status = timer.Running },
			OnPause:      func() { pauses++; status = timer.Paused },
			OnReset:      func() { resets++; status = timer.Idle },
		})
	}, 390, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if starts != 1 {
		t.Fatal("Tab/Enter did not start")
	}
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause timer")
	if !ok || !pause.Focused {
		t.Fatalf("toggle lost focus when label changed: %+v", pause)
	}
	tt.Key(0, ui.KeySpace)
	if pauses != 1 {
		t.Fatal("Space did not pause")
	}
	if err := tt.Click("Resume timer"); err != nil {
		t.Fatal(err)
	}
	if starts != 2 {
		t.Fatal("cannot resume")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if resets != 1 {
		t.Fatal("keyboard reset failed")
	}
	disabled = true
	tt.Frame()
	tt.Click("Start timer")
	tt.Click("Reset timer")
	if starts != 2 || resets != 1 {
		t.Fatal("disabled callbacks fired")
	}
	shown = false
	tt.Frame()
	tt.Advance(time.Second)
	shown = true
	disabled = false
	tt.Frame()
	if starts != 2 || pauses != 1 || resets != 1 {
		t.Fatal("rendering or remount dispatched action")
	}
}

func TestMissingActionsAndUnknownAreDisabled(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		timer.Controls(c, timer.Options{Status: timer.Unknown}, timer.ControlOptions{OnStart: func() { calls++ }})
	}, 390, 80)
	tt.SetLocale("en")
	for _, label := range []string{"Start timer", "Reset timer"} {
		a, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || !a.Disabled {
			t.Fatalf("%s should be unavailable: %+v", label, a)
		}
		tt.Click(label)
	}
	if calls != 0 {
		t.Fatal("unknown readout started a clock")
	}
}

func TestControlsActionChangesBeforeRelease(t *testing.T) {
	status := timer.Ending
	starts, pauses := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		timer.Controls(c, timer.Options{Status: status}, timer.ControlOptions{
			ReduceMotion: true,
			OnStart:      func() { starts++ },
			OnPause:      func() { pauses++ },
		})
	}, 390, 120)
	tt.SetLocale("en")
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause timer")
	if !ok {
		t.Fatal("Pause timer missing")
	}
	x, y := pause.Bounds.X+pause.Bounds.W/2, pause.Bounds.Y+pause.Bounds.H/2
	tt.Press(x, y)
	status = timer.Finished
	tt.Frame()
	tt.Release(x, y)
	if starts != 0 || pauses != 0 {
		t.Fatalf("stale pause gesture dispatched %d start and %d pause actions", starts, pauses)
	}
	if err := tt.Click("Start timer"); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("fresh gesture dispatched %d start actions, want 1", starts)
	}
}

func TestReadoutLayoutMatrix(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1280} {
			for _, size := range []timer.Size{timer.Small, timer.Medium, timer.Large} {
				t.Run(fmt.Sprintf("%t/%d/%d", dark, width, size), func(t *testing.T) {
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Row(c).Wrap().Gap(12).Children(func() {
							for _, v := range []timer.Variant{timer.Soft, timer.Outline, timer.Plain} {
								c.Key(v)
								timer.Timer(c, timer.Options{Label: fmt.Sprint(v), Caption: "剩余", Duration: 90 * time.Second, Countdown: true, Status: timer.Ending, Size: size, Variant: v})
							}
						})
					}, width, 180)
					wantHeight := float32(36)
					if size == timer.Small {
						wantHeight = 28
					} else if size == timer.Large {
						wantHeight = 44
					}
					for _, v := range []timer.Variant{timer.Soft, timer.Outline, timer.Plain} {
						a, ok := tt.AccessByRole(ui.RoleTimer, fmt.Sprint(v))
						if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+1 || a.Bounds.H != wantHeight {
							t.Fatalf("clipped or incorrect geometry: %+v", a)
						}
					}
				})
			}
		}
	}
}

func TestControlsMissingCallbacksInKnownStates(t *testing.T) {
	for _, status := range []timer.Status{timer.Idle, timer.Running, timer.Paused, timer.Ending, timer.Finished, timer.Overdue} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			resets := 0
			tt := ui.NewTester(func(c *ui.Context) {
				timer.Controls(c, timer.Options{Status: status}, timer.ControlOptions{StartLabel: "Run clock", PauseLabel: "Hold clock", ResetLabel: "Clear clock", OnReset: func() { resets++ }, ReduceMotion: true})
			}, 390, 100)
			label := "Run clock"
			if status == timer.Running || status == timer.Ending {
				label = "Hold clock"
			}
			action, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !action.Disabled {
				t.Fatalf("missing callback should disable %q: %+v", label, action)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Clear clock"); err != nil {
				t.Fatal(err)
			}
			if resets != 1 {
				t.Fatal("missing primary action affected independent reset")
			}
		})
	}
}
