package toggle_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestToggleCallerOnFocusAndOnHoverPreserveInternalBehavior(t *testing.T) {
	t.Run("caller-OnFocus-does-not-defeat-busy-blur", func(t *testing.T) {
		on := ui.NewSignal(false)
		var sw ui.Element
		callerFocusCalls := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				sw = toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("Sync"),
					Busy:  prop.True,
				}).OnFocus(func(bool) { callerFocusCalls++ })
			})
		}, testkit.WithSize(240, 100), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		sw.Focus()
		h.Frame()
		if h.Focused("Sync") {
			t.Fatal("chaining OnFocus on a Busy switch defeated internal focus blur")
		}
		if callerFocusCalls == 0 {
			t.Fatal("caller OnFocus listener never ran")
		}
	})

	t.Run("caller-OnHover-does-not-defeat-press-rollback", func(t *testing.T) {
		on := ui.NewSignal(false)
		callerHoverCalls := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("Sync"),
				}).OnHover(func(bool) { callerHoverCalls++ })
			})
		}, testkit.WithSize(240, 100))
		h.SettleFrames(2)

		sw := h.MustAccessByRole(ui.RoleSwitch, "Sync")
		center := ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2}
		outsideBelow := ui.Point{X: center.X, Y: sw.Bounds.Y + sw.Bounds.H + 40}

		restImg := bytes.Clone(h.Image().Pix)
		h.MoveTo(center)
		h.Frame()
		if callerHoverCalls == 0 {
			t.Fatal("caller OnHover listener did not fire on pointer enter")
		}
		hoveredImg := bytes.Clone(h.Image().Pix)

		h.Press(center, 0)
		h.Advance(80 * time.Millisecond)
		h.Frame()
		pressedImg := bytes.Clone(h.Image().Pix)
		if bytes.Equal(hoveredImg, pressedImg) {
			t.Fatal("switch showed no pressed visual before vertical leave")
		}

		// Move vertically outside (zero horizontal delta so drag never activates)
		// and verify the thumb settles back to its resting unpressed pixels.
		h.MoveTo(outsideBelow)
		h.SettleMotion(2 * time.Second)
		afterLeaveImg := bytes.Clone(h.Image().Pix)
		h.Release(outsideBelow)
		h.Frame()

		if bytes.Equal(pressedImg, afterLeaveImg) {
			t.Fatal("chaining OnHover on Switch defeated internal press rollback on vertical pointer leave")
		}
		if !bytes.Equal(restImg, afterLeaveImg) {
			t.Fatal("thumb after vertical pointer leave did not return to resting unpressed appearance")
		}
		if on.Peek() {
			t.Fatal("vertical leave and release outside unexpectedly toggled switch")
		}
	})
}
