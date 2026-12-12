package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A secondary press can transfer capture to another button while the
// primary button is held. Only accept the matching primary release.
// Keyboard and accessibility activation do not require a pointer press.
func onLaunchClick(button ui.Element, action func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var probe ui.Element
	button.Children(func() {
		// The disabled pose has no inverse, even before the next layout.
		probe = ui.Box().Style(style.Position(style.Absolute), style.Size(0),
			style.Disabled(style.Pose(style.Transform{SkewX: 45, SkewY: 45}))).
			IgnoreInput(true).PassThrough(true).AccessHidden(true)
	})
	var pressed, hadFocus, reject bool
	button.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed = ev.Button == 0
			hadFocus = pressed && ui.Untrack(button.Focused)
			reject = false
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !pressed || hadFocus && !ui.Untrack(button.Focused) {
					reject = true
					// A release outside the button may have no click.
					c.Post(func() { reject = false })
				}
				pressed = false
			}
		case ui.PointerCancel:
			pressed, reject = false, false
		}
	})
	button.OnClick(func() {
		if reject {
			reject = false
			return
		}
		ui.Flush()
		if !button.Valid() || hidden.Peek() {
			return
		}
		if _, _, ok := probe.WindowToLocal(0, 0); ok {
			action()
		}
	})
}
