package hold

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPointerHoldDeadlineAndRearm(t *testing.T) {
	const duration = time.Second
	var fired int
	var start time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		b := ui.ButtonBase(c).Size(80, 40)
		if Input(c, b, b, b.Focused(), duration) {
			fired++
		}
		start = Start(b)
	}, 120, 60)

	tt.PressButton(1, 20, 20)
	tt.Advance(duration)
	tt.ReleaseButton(1, 20, 20)
	if !start.IsZero() || fired != 0 {
		t.Fatal("secondary press started a hold")
	}
	tt.Press(20, 20)
	tt.Advance(duration / 2)
	tt.Release(20, 20)
	if !start.IsZero() || fired != 0 {
		t.Fatal("early release left an active or completed hold")
	}
	for want := 1; want <= 2; want++ {
		tt.Press(20, 20)
		tt.Advance(duration - time.Millisecond)
		if start.IsZero() || fired != want-1 {
			t.Fatalf("before deadline: start=%v fired=%d", start, fired)
		}
		tt.Advance(time.Millisecond)
		if !start.IsZero() || fired != want {
			t.Fatalf("at deadline: start=%v fired=%d, want %d", start, fired, want)
		}
		tt.Advance(2 * duration)
		if fired != want {
			t.Fatalf("continuous hold fired %d times, want %d", fired, want)
		}
		tt.Release(20, 20)
	}
}

func TestInterruptedKeyboardHoldNeedsFreshPress(t *testing.T) {
	for _, cause := range []string{"cancel", "disabled ancestor", "inactive", "duration changed", "Escape", "menu navigation"} {
		t.Run(cause, func(t *testing.T) {
			duration, active := time.Second, true
			var disabled, cancel bool
			var start time.Time
			var fired int
			tt := ui.NewTester(func(c *ui.Context) {
				panel := ui.Column(c).Disabled(disabled)
				menu := cause == "menu navigation"
				if menu {
					panel.Focusable()
				}
				panel.Children(func() {
					b := ui.ButtonBase(c).Size(80, 40)
					keyboardTarget := b
					if menu {
						keyboardTarget = panel
					}
					if cancel {
						Cancel(b)
						cancel = false
					}
					if Input(c, b, keyboardTarget, active && keyboardTarget.Focused(), duration) {
						fired++
					}
					start = Start(b)
				})
			}, 120, 60)
			tt.Key(0, ui.KeyTab)
			tt.KeyDown(ui.KeySpace)
			tt.Advance(duration / 2)
			if start.IsZero() {
				t.Fatal("Space did not start the hold")
			}
			switch cause {
			case "cancel":
				cancel = true
			case "disabled ancestor":
				disabled = true
			case "inactive":
				active = false
			case "duration changed":
				duration *= 2
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "menu navigation":
				tt.Key(0, ui.KeyDown)
			}
			tt.Frame()
			active, disabled = true, false
			tt.Frame()
			tt.KeyRepeat(0, ui.KeySpace)
			tt.Advance(2 * duration)
			if !start.IsZero() || fired != 0 {
				t.Fatalf("interrupted hold: start=%v fired=%d", start, fired)
			}
			tt.KeyUp(ui.KeySpace)
			// Disabling the original target can clear its focus.
			if cause == "disabled ancestor" {
				tt.Key(0, ui.KeyTab)
			}
			tt.KeyDown(ui.KeyEnter)
			tt.Advance(duration)
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.Advance(duration)
			if fired != 1 {
				t.Fatalf("fresh held Enter fired %d times, want once", fired)
			}
			tt.KeyUp(ui.KeyEnter)
		})
	}
}
