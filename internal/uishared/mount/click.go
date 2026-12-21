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

type clickMode uint8

const (
	childClick clickMode = iota
	focusClick
	rootClick
)

// BindGuardedClick guards a child click against secondary-button capture steal,
// synchronous disable during press focus, and mid-press input suppression.
// Hosts placing a sibling PassThrough(false) overlay over el should gate
// overlay-suppressed input through allow or a shared ancestor observer.
func BindGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, childClick, allow, onClick)
}

// BindFocusedClick also requires that a button which took focus on press
// still owns it at release. Passive overlays may own the input observation
// while the button underneath still owns the native pointer gesture.
func BindFocusedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, focusClick, allow, onClick)
}

// BindRootGuardedClick guards clicks on a returned root leaf control using a
// passive child input observer so el's own ObserveInput and OnKey slots stay
// completely free for callers. Do not call on containers holding interactive
// child controls.
func BindRootGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, rootClick, allow, onClick)
}

func bindGuardedClick(el ui.Element, mode clickMode, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	useLeaf := mode == rootClick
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
		checkFocus     bool
		releaseEnabled bool
		blockClick     bool
		leaf           ui.Element
		obsMounted     bool
	)

	onInput := func(ev ui.InputEvent) {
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
			blockClick = false
		}
	}
	if useLeaf {
		leaf, obsMounted = observeReleaseWithLeaf(el, onInput)
	} else {
		observeInput(c, el, onInput)
	}

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			obsActive = sawInputDown
			sawInputDown = false
			releaseEnabled = false
			blockClick = false
			primaryOwned = ev.Button == 0 && !disabledSync(el, disSentinel)
			checkFocus = mode == focusClick && ui.Untrack(el.Focused)
		case ui.PointerCancel:
			sawInputDown = false
			obsActive = false
			primaryOwned = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryOwned = false
				return
			}
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			inObs := inBox
			if useLeaf {
				inObs = false
				if obsMounted && leaf.Valid() {
					lr := leaf.LayoutBounds()
					lx, ly := r.X+ev.X, r.Y+ev.Y
					inObs = lr.W > 0 && lr.H > 0 && lx >= lr.X && ly >= lr.Y && lx < lr.X+lr.W && ly < lr.Y+lr.H
				}
			}
			ui.Flush()
			wasObs := obsActive
			wasOwned := primaryOwned && (!checkFocus || ui.Untrack(el.Focused))
			wasEnabled := releaseEnabled
			sawInputDown = false
			obsActive = false
			primaryOwned = false
			releaseEnabled = false

			blocked := !wasOwned || (!wasEnabled && inObs && (useLeaf || wasObs))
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
		if allow != nil && !allow() {
			return
		}
		onClick()
	})
}

// GuardSelfRelease guards clicks against secondary-button capture steal,
// mid-press focus loss, and mid-press input suppression.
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
	return func() bool { return guard.consumeBlocked() }
}
