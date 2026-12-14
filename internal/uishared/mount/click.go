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

// BindRootGuardedClick guards clicks on a returned root leaf control using a
// passive child input observer so el's own ObserveInput and OnKey slots stay
// completely free for callers. Do not call on containers holding interactive
// child controls.
func BindRootGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	c := ui.Current()
	alive := true
	disSentinel := paintutil.DisabledProbe(el)
	ui.OnCleanup(func() {
		alive = false
		disSentinel = ui.Element{}
	})

	var (
		pressLive      bool
		pressRevoked   bool
		releaseEnabled bool
		blockClick     bool
	)

	leaf, obsMounted := observeReleaseWithLeaf(el, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				releaseEnabled = true
			}
		case ui.InputPointerDown:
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
		if pressLive && !releaseEnabled && paintutil.DisabledNow(el, disSentinel) {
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
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			inLeaf := false
			if obsMounted && leaf.Valid() {
				lr := leaf.LayoutBounds()
				lx, ly := r.X+ev.X, r.Y+ev.Y
				inLeaf = lr.W > 0 && lr.H > 0 && lx >= lr.X && ly >= lr.Y && lx < lr.X+lr.W && ly < lr.Y+lr.H
			}
			blocked := pressRevoked
			if !blocked && !releaseEnabled {
				if inLeaf {
					blocked = true
				} else {
					ui.Flush()
					blocked = paintutil.DisabledNow(el, disSentinel)
				}
			}
			pressLive = false
			pressRevoked = false
			releaseEnabled = false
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

// GuardSelfRelease checks the element's own disabled state as well as its
// host. The returned function consumes a rejected release once.
func GuardSelfRelease(el ui.Element, probe *paintutil.HostProbe) func() bool {
	return GuardTargetRelease(el, probe, nil)
}

// GuardTargetRelease additionally snapshots the target at each pointer or
// Space press. Its predicate checks that same target at release.
func GuardTargetRelease(el ui.Element, probe *paintutil.HostProbe, capture func() func() bool) func() bool {
	if !el.Valid() {
		return readers.False
	}
	sentinel := paintutil.DisabledProbe(el)
	guard := GuardPress(el, probe, nil, func() bool {
		return paintutil.DisabledNow(el, sentinel)
	})
	if capture != nil {
		guard.capture = capture
		// After focus moves, Space is canceled and its key-up goes elsewhere.
		el.OnFocusLeave(func() { guard.space = press{} })
	}
	return func() bool { return guard.consumeBlocked() }
}
