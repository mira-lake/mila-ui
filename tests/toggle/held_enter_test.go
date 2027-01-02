package toggle_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchAndSwitchRowHeldEnterDoesNotRepeat(t *testing.T) {
	t.Run("standalone-switch", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("Airplane mode"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(280, 120), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Airplane mode")
		h.KeyPress(0, ui.KeyEnter)
		h.Advance(400 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if changes != 1 || !on.Peek() {
			t.Fatalf("Switch held Enter: changes=%d on=%v, want 1/true", changes, on.Peek())
		}

		// Fresh Enter after release toggles back off.
		h.Key(0, ui.KeyEnter)
		if changes != 2 || on.Peek() {
			t.Fatalf("Switch fresh Enter: changes=%d on=%v, want 2/false", changes, on.Peek())
		}

		// Space still toggles once cleanly.
		h.KeyPress(0, ui.KeySpace)
		h.KeyRepeat(0, ui.KeySpace)
		h.KeyRelease(0, ui.KeySpace)
		if changes != 3 || !on.Peek() {
			t.Fatalf("Switch Space: changes=%d on=%v, want 3/true", changes, on.Peek())
		}
	})

	t.Run("switch-row", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Width(320)).Children(func() {
				toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title: prop.Str("Auto save"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Auto save")
		h.KeyPress(0, ui.KeyEnter)
		h.Advance(400 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if changes != 1 || !on.Peek() {
			t.Fatalf("SwitchRow held Enter: changes=%d on=%v, want 1/true", changes, on.Peek())
		}

		h.Key(0, ui.KeyEnter)
		if changes != 2 || on.Peek() {
			t.Fatalf("SwitchRow fresh Enter: changes=%d on=%v, want 2/false", changes, on.Peek())
		}
	})
}
