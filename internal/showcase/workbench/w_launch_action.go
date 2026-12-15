package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// wbDisabledProbe mounts a zero-size passive leaf whose disabled transform is
// singular and widens to 1px, supporting both synchronous effective-disabled
// checks via WindowToLocal and reactive disable-transition observation via Size.
func wbDisabledProbe() ui.Element {
	return ui.Box().Style(style.Position(style.Absolute), style.Size(0),
		style.Disabled(style.Width(1), style.Skew(45, 45))).
		IgnoreInput(true).PassThrough(true).AccessHidden(true)
}

func wbProbeEnabled(probe ui.Element) bool {
	if !probe.Valid() {
		return false
	}
	_, _, ok := probe.WindowToLocal(0, 0)
	return ok
}

// A secondary press can transfer capture to another button while the
// primary button is held. Only accept the matching primary release.
// Keyboard and accessibility activation do not require a pointer press.
func wbGuardedClick(control ui.Element, action func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var probe ui.Element
	control.Children(func() {
		probe = wbDisabledProbe()
	})
	var pressed, hadFocus, reject bool
	if probe.Valid() {
		probeSize := probe.Size()
		ui.Watch(func() bool { return hidden.Get() || probeSize.Get().Width > 0 }, func(dis, _ bool) {
			if dis {
				pressed = false
			}
		})
	}
	control.OnFocusLeave(func() {
		if pressed || hadFocus {
			pressed = false
		}
	})
	control.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				pressed = false
				hadFocus = false
				return
			}
			pressed = !hidden.Peek() && wbProbeEnabled(probe)
			hadFocus = pressed && ui.Untrack(control.Focused)
			reject = false
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !pressed || hadFocus && !ui.Untrack(control.Focused) {
					reject = true
					// A release outside the button may have no click.
					c.Post(func() { reject = false })
				}
				pressed = false
				hadFocus = false
			}
		case ui.PointerCancel:
			pressed, hadFocus, reject = false, false, false
		}
	}).OnKey(func(ui.KeyEvent) bool {
		reject = false
		return false
	}).OnClick(func() {
		if reject {
			reject = false
			return
		}
		ui.Flush()
		if !control.Valid() || hidden.Peek() || !wbProbeEnabled(probe) {
			return
		}
		action()
	})
}

func onLaunchClick(control ui.Element, action func()) {
	wbGuardedClick(control, action)
}
