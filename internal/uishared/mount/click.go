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
	childFocusClick
	focusClick
	rootClick
)

// BindGuardedClick guards a child click against secondary-button capture steal,
// synchronous disable during press focus, and mid-press input suppression.
// It leaves el.ObserveInput free. Mount static content before binding or use
// IgnoreInput on it so a release over text still reaches the observer.
// Mount interactive children after binding so they receive their own presses.
// Hosts placing a sibling PassThrough(false) overlay over el should gate
// overlay-suppressed input through allow or a shared ancestor observer.
// Native menu items need KeepOpen so validation precedes menu teardown.
func BindGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, childClick, allow, onClick)
}

// BindGuardedToggle ignores repeated activation keys and drops a release
// when the requested state has already been applied during the press.
func BindGuardedToggle(b ui.Element, current func() bool, toggle func()) {
	blocked := GuardTargetRelease(b, func() func() bool {
		before := current()
		return func() bool { return current() == before }
	})
	b.OnKey(RepeatActivation).OnClick(func() {
		if !blocked() {
			toggle()
		}
	})
}

// BindFocusedClick also requires that a button which took focus on press
// still owns it at release. Passive overlays may own the input observation
// while the button underneath still owns the native pointer gesture.
// Native menu items need KeepOpen so validation precedes menu teardown.
func BindFocusedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, focusClick, allow, onClick)
}

// BindRootGuardedClick guards clicks on a returned root leaf control using a
// passive child input observer so el's own ObserveInput and OnKey slots stay
// completely free for callers. Do not call on containers holding interactive
// child controls.
// Native menu items need KeepOpen so validation precedes menu teardown.
func BindRootGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	bindGuardedClick(el, rootClick, allow, onClick)
}

func bindGuardedClick(el ui.Element, mode clickMode, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	guard := newPressGuard(el, mode, nil, nil)
	el.OnClick(func() {
		if !guard.consumeBlocked() && (allow == nil || allow() && guard.afterCheck()) {
			onClick()
		}
	})
}

// BindAvailableClick cancels a pending press if the control becomes unavailable
// while its native Disabled property remains under the caller's control.
// Native menu items need KeepOpen so validation precedes menu teardown.
func BindAvailableClick(el ui.Element, unavailable func() bool, onClick func()) {
	bindAvailableClick(el, focusClick, unavailable, unavailable, onClick)
}

// BindAvailableRootClick guards a leaf action whose row may move focus
// during the press. The action must still receive the release.
// Native menu items need KeepOpen so validation precedes menu teardown.
func BindAvailableRootClick(el ui.Element, unavailable ui.Reader[bool], onClick func()) {
	if readers.IsNil(unavailable) {
		bindGuardedClick(el, rootClick, nil, onClick)
		return
	}
	bindAvailableClick(el, rootClick, unavailable.Get, unavailable.Peek, onClick)
}

func bindAvailableClick(el ui.Element, mode clickMode, read, unavailable func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	if unavailable == nil {
		bindGuardedClick(el, mode, nil, onClick)
		return
	}
	guard := newPressGuard(el, mode, nil, unavailable)
	ui.Watch(read, func(off, _ bool) {
		if off {
			guard.pointer.active = false
			guard.space.active = false
		}
	})
	el.OnClick(func() {
		if !guard.consumeBlocked() && !ui.Untrack(unavailable) && guard.afterCheck() {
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
// Space press. Its predicate checks that target when the click is consumed.
// Native menu items need KeepOpen because choosing one moves focus before OnClick.
func GuardTargetRelease(el ui.Element, capture func() func() bool) func() bool {
	if !el.Valid() {
		return readers.False
	}
	guard := newPressGuard(el, focusClick, capture, nil)
	return func() bool { return guard.consumeBlocked() }
}

// GuardChildTargetRelease guards clicks on a container holding interactive
// child controls by placing the release observer leaf in normal stacking order.
// As with BindGuardedClick, mount static content first or use IgnoreInput.
// Call it before mounting interactive children so nested controls retain
// release observation while target snapshots and focus checks match
// GuardTargetRelease.
func GuardChildTargetRelease(el ui.Element, capture func() func() bool) func() bool {
	if !el.Valid() {
		return readers.False
	}
	guard := newPressGuard(el, childFocusClick, capture, nil)
	return func() bool { return guard.consumeBlocked() }
}
