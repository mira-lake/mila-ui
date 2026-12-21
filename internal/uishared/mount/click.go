package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// DisabledSync checks inherited disablement before the next paint. A
// singular host transform alone does not indicate a disabled control.
func DisabledSync(el, sentinel ui.Element) bool {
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
	guard := newPressGuard(el, mode, nil, nil)
	el.OnClick(func() {
		if !guard.consumeBlocked() && (allow == nil || allow()) {
			onClick()
		}
	})
}

// BindAvailableClick cancels a pending press if the control becomes unavailable
// while its native Disabled property remains under the caller's control.
func BindAvailableClick(el ui.Element, unavailable func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	if unavailable == nil {
		bindGuardedClick(el, focusClick, nil, onClick)
		return
	}
	guard := newPressGuard(el, focusClick, nil, unavailable)
	ui.Watch(unavailable, func(off, _ bool) {
		if off {
			guard.pointer.active = false
			guard.space.active = false
		}
	})
	el.OnClick(func() {
		if !guard.consumeBlocked() && !ui.Untrack(unavailable) {
			onClick()
		}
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
	guard := newPressGuard(el, focusClick, capture, nil)
	return func() bool { return guard.consumeBlocked() }
}
