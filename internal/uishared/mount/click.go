package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func disabledSync(el, sentinel ui.Element) bool {
	if !el.Valid() {
		return true
	}
	if !sentinel.Valid() || !paintutil.DisabledNow(el, sentinel) {
		return false
	}
	_, _, ok := el.WindowToLocal(0, 0)
	return ok
}

// BindGuardedClick guards a child click against secondary-button capture steal,
// mid-press disable/re-enable resurrection, and ancestor disabling.
func BindGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	c := ui.Current()
	alive := true
	disSentinel := paintutil.DisabledProbe(el)
	ui.OnCleanup(func() {
		alive = false
		el = ui.Element{}
		disSentinel = ui.Element{}
	})

	var (
		sawInputDown   bool
		obsActive      bool
		primaryOwned   bool
		pressLost      bool
		pressCanceled  bool
		releaseEnabled bool
		blockClick     bool
	)

	observeInput(c, el, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				sawInputDown = true
				releaseEnabled = false
				blockClick = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				sawInputDown = false
				if !ev.Canceled {
					releaseEnabled = true
				}
			}
		case ui.InputKeyDown, ui.InputKeyUp:
			pressCanceled = false
			blockClick = false
		}
	})

	observePress(c, el, func(down bool) {
		if down {
			blockClick = false
			return
		}
		if primaryOwned && !releaseEnabled {
			if obsActive {
				pressCanceled = true
				primaryOwned = false
			} else {
				// A sibling catcher (such as a row context-menu catcher) can
				// intercept deepHit before ObserveInput runs on el. Defer
				// cancellation past a synchronous PointerRelease in the same turn.
				pressLost = true
				c.Post(func() {
					if alive && pressLost {
						pressCanceled = true
						primaryOwned = false
					}
				})
			}
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			obsActive = sawInputDown
			sawInputDown = false
			pressLost = false
			releaseEnabled = false
			blockClick = false
			if ev.Button == 0 {
				primaryOwned = !disabledSync(el, disSentinel)
				pressCanceled = !primaryOwned
			} else {
				primaryOwned = false
				pressCanceled = true
			}
		case ui.PointerCancel:
			sawInputDown = false
			obsActive = false
			primaryOwned = false
			pressLost = false
			pressCanceled = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryOwned = false
				return
			}
			ui.Flush()
			wasObs := obsActive
			wasOwned := primaryOwned
			wasCanceled := pressCanceled
			wasEnabled := releaseEnabled
			sawInputDown = false
			obsActive = false
			primaryOwned = false
			pressLost = false
			pressCanceled = false
			releaseEnabled = false
			blocked := !wasOwned || wasCanceled || (wasObs && !wasEnabled) || disabledSync(el, disSentinel)
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if blocked && (inBox || wasEnabled) {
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
		ui.Flush()
		if alive && el.Valid() && disabledSync(el, disSentinel) {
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
		el = ui.Element{}
		disSentinel = ui.Element{}
	})

	var (
		primaryOwned   bool
		pressLost      bool
		pressCanceled  bool
		releaseEnabled bool
		blockClick     bool
	)

	leaf, obsMounted := observeReleaseWithLeaf(el, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				releaseEnabled = false
				blockClick = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				releaseEnabled = true
			}
		}
	})

	observePress(c, el, func(down bool) {
		if down {
			blockClick = false
			return
		}
		if primaryOwned && !releaseEnabled {
			pressLost = true
			c.Post(func() {
				if alive && pressLost {
					pressCanceled = true
					primaryOwned = false
				}
			})
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressLost = false
			releaseEnabled = false
			blockClick = false
			if ev.Button == 0 {
				primaryOwned = !disabledSync(el, disSentinel)
				pressCanceled = !primaryOwned
			} else {
				primaryOwned = false
				pressCanceled = true
			}
		case ui.PointerCancel:
			primaryOwned = false
			pressLost = false
			pressCanceled = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryOwned = false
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
			ui.Flush()
			wasOwned := primaryOwned
			wasLost := pressLost
			wasCanceled := pressCanceled
			wasEnabled := releaseEnabled
			primaryOwned = false
			pressLost = false
			pressCanceled = false
			releaseEnabled = false

			disNow := disabledSync(el, disSentinel)
			blocked := !wasOwned || wasCanceled || disNow
			if !blocked && wasLost && (wasEnabled || inLeaf) {
				blocked = true
			}
			if !blocked && !wasEnabled && inLeaf {
				blocked = true
			}
			if blocked && (inBox || wasEnabled) {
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
		ui.Flush()
		if alive && el.Valid() && disabledSync(el, disSentinel) {
			return
		}
		if allow != nil && !allow() {
			return
		}
		onClick()
	})
}

// GuardSelfRelease checks the element's own and inherited disabled state.
// The returned function consumes a rejected release once.
func GuardSelfRelease(el ui.Element) func() bool {
	return GuardTargetRelease(el, nil)
}

// GuardTargetRelease additionally snapshots the target at each pointer or
// Space press. Its predicate checks that same target at release.
func GuardTargetRelease(el ui.Element, capture func() func() bool) func() bool {
	if !el.Valid() {
		return readers.False
	}
	sentinel := paintutil.DisabledProbe(el)
	ui.OnCleanup(func() {
		el = ui.Element{}
		sentinel = ui.Element{}
	})
	guard := newPressGuard(el, func() bool {
		return disabledSync(el, sentinel)
	})
	if capture != nil {
		guard.capture = capture
		// After focus moves, Space is canceled and its key-up goes elsewhere.
		el.OnFocusLeave(func() { guard.space = press{} })
	}
	return func() bool {
		if guard.consumeBlocked() {
			return true
		}
		ui.Flush()
		return el.Valid() && disabledSync(el, sentinel)
	}
}
