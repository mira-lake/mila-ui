package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// BindGuardedClick guards a child click when an ancestor disables the target during a press.
func BindGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		pressLive      bool
		pressRevoked   bool
		releaseEnabled bool
		blockClick     bool
	)

	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				releaseEnabled = true
			}
		case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown:
			blockClick = false
		}
	})

	el.OnPress(func(down bool) {
		if down {
			pressLive = true
			pressRevoked = false
			blockClick = false
			return
		}
		if pressLive && !releaseEnabled {
			pressRevoked = true
		}
		pressLive = false
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressLive = true
				pressRevoked = false
				releaseEnabled = false
				blockClick = false
			}
		case ui.PointerCancel:
			pressLive = false
			pressRevoked = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			blocked := pressRevoked || !releaseEnabled
			pressLive = false
			pressRevoked = false
			releaseEnabled = false
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if blocked && inBox {
				blockClick = true
				c.Post(func() {
					if alive {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
		}
	})

	el.OnClick(func() {
		if blockClick {
			blockClick = false
			return
		}
		if allow != nil && !allow() {
			return
		}
		onClick()
	})
}

// GuardSelfRelease returns a one-shot check for a blocked click. It tracks
// primary-button press ownership,
// secondary-button capture hijacks, off-element/cancelled releases, focus loss,
// and synchronous ancestor disablement without modifying el.Disabled or
// suppressing keyboard/assistive activation.
func GuardSelfRelease(el ui.Element, probe *paintutil.HostProbe) func() bool {
	if !el.Valid() {
		return readers.False
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	disSentinel := paintutil.DisabledProbe(el)
	var armed, hadFocus, blocked bool
	var blockSeq uint64
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp {
			armed = false
			hadFocus = false
			blocked = false
			blockSeq++
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		armed = false
		hadFocus = false
		blocked = false
		blockSeq++
		return false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blocked = false
			blockSeq++
			if ev.Button == 0 {
				disabledNow := paintutil.DisabledNow(el, disSentinel) || probe.IsDisabledSync()
				armed = !disabledNow
				hadFocus = ui.Untrack(el.Focused)
			} else {
				// A secondary press takes capture. Invalidate any
				// prior primary press ticket so a subsequent primary release cannot
				// fire a synthetic click on this element.
				armed = false
				hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				armed = false
				hadFocus = false
				return
			}
			wasArmed := armed
			lostFocus := hadFocus && !ui.Untrack(el.Focused)
			armed = false
			hadFocus = false
			disabledNow := paintutil.DisabledNow(el, disSentinel) || probe.IsDisabledSync()
			if !wasArmed || lostFocus || disabledNow {
				blocked = true
				blockSeq++
				seq := blockSeq
				c.Post(func() {
					if alive && blockSeq == seq {
						blocked = false
					}
				})
			} else {
				blocked = false
			}
		case ui.PointerCancel:
			armed = false
			hadFocus = false
			blocked = false
			blockSeq++
		}
	})
	return func() bool {
		if blocked {
			blocked = false
			return true
		}
		return false
	}
}
