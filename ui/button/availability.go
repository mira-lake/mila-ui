package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// A busy face still paints, but takes no focus or activation. A disabled
// native hit target covers its box so a press cannot fall through to a
// clickable parent. The face's own Disabled bit stays available to the host.
func busyHitTarget(c *ui.Context, face ui.Element) {
	face.AccessDisabled(true).Children(func() {
		ui.ButtonBase(c.Key("busy-hit-target")).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Disabled(true).AccessHidden(true)
	})
	// A release or key delivered to the preceding enabled face can still
	// be waiting in this build. Discard that click before native actions run.
	if face.Clicked() {
		face.Disabled(true)
		c.After(0)
	}
}

func motionButtonBase(c *ui.Context, busy bool) ui.Element {
	if busy {
		return ui.Row(c).Center().Shrink(0).Role(ui.RoleButton)
	}
	return ui.ButtonBase(c)
}

type buttonAvailability struct {
	watch    paintutil.DisabledWatch
	disabled bool
}

type buttonAvailabilityKey struct{}

func watchButton(c *ui.Context, b ui.Element) *buttonAvailability {
	a := ui.Local(b, buttonAvailabilityKey{}, func() buttonAvailability { return buttonAvailability{} })
	a.watch = paintutil.BindDisabledWatch(c, b)
	return a
}

func (a *buttonAvailability) disabledAtPaint(c *ui.Context) bool {
	disabled, _ := a.watch.Sample(c, &a.disabled)
	return disabled
}

// Deliver the threshold as a native change action. The notice inherits the
// completed button tree's availability, including modifiers applied by the host.
// Keeping it private leaves the button's own Changed and OnChange untouched.
func onButtonDeadline(c *ui.Context, b ui.Element, action func()) {
	b.Children(func() {
		ui.Box(c.Key("button-deadline")).Absolute().Size(0, 0).AccessHidden(true).
			SetChanged().OnChange(action)
	})
}
