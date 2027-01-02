package actioncluster

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// One control belongs to one trigger mount. Only the currently open menu
// contributes focus targets, removed by its row and branch cleanups.
type clusterControl struct {
	escapePress      mount.EscapePress
	alive            bool
	open             *ui.Signal[bool]
	st               clusterState
	anchor           clusterAnchor
	items            *ui.Memo[*preparedItems]
	layout           *clusterLayout
	closeBtn         ui.Element
	buttons          map[string]ui.Element
	hoverOpen        bool
	openedByHover    *ui.Signal[bool]
	suppressCloseTip *ui.Signal[bool]
	onSelect         func(string)
}

func (ctrl *clusterControl) placedCountPeek() int {
	if ctrl.layout == nil {
		return 0
	}
	return ctrl.layout.snap.Peek().placedCount()
}

func (ctrl *clusterControl) setTriggerInert(inert bool) {
	if ctrl.anchor.triggerWrap.Valid() {
		ctrl.anchor.triggerWrap.IgnoreInput(inert)
	}
}

func (ctrl *clusterControl) triggerDisabled() bool {
	a := &ctrl.anchor
	if !ctrl.alive || !a.trigger.Valid() || a.avail == nil {
		return true
	}
	av := a.avail.Peek()
	disabledNow := av.Disabled
	if a.disProbe.Valid() {
		if _, _, ok := a.trigger.WindowToLocal(0, 0); ok {
			disabledNow = mount.DisabledSync(a.trigger, a.disProbe)
		}
	}
	triggerHidden := a.triggerInView != nil && !a.triggerInView.Peek() && !av.BeforeLayout
	return av.Hidden || disabledNow || av.IgnoreInput || triggerHidden || (!av.InView && !av.BeforeLayout)
}

func (ctrl *clusterControl) triggerCanAct() bool {
	return ctrl.alive && ctrl.anchor.canAct()
}

func (ctrl *clusterControl) paintDisabled() bool {
	a := &ctrl.anchor
	if !ctrl.alive || !a.trigger.Valid() || a.avail == nil {
		return true
	}
	if a.avail.Peek().Hidden {
		return true
	}
	if a.disLeaf.Valid() {
		return a.disLeaf.LayoutBounds().W > 0
	}
	return a.disabled.Peek()
}

func (ctrl *clusterControl) setHoverOwner(on bool) {
	ctrl.openedByHover.Set(on)
}

func (ctrl *clusterControl) resetHover() {
	ctrl.st.resetHover()
	ctrl.openedByHover.Set(false)
}

func (ctrl *clusterControl) hoverEnabledNow() bool {
	if !ctrl.hoverOpen || !ctrl.triggerCanAct() {
		return false
	}
	return ui.Untrack(func() bool { return ui.Current().Preferences().Hover() })
}

func (ctrl *clusterControl) armHoverSuppress() {
	st := &ctrl.st
	st.hoverSuppress = ctrl.hoverEnabledNow() && (st.hostHovered || st.closeBtnHovered)
}

func (ctrl *clusterControl) syncHoverLeave() {
	st := &ctrl.st
	if !ctrl.alive || !ctrl.open.Peek() || !ctrl.openedByHover.Peek() || !ctrl.hoverEnabledNow() || st.pointerInsideCluster() {
		st.leaveGrace.Reset()
		return
	}
	st.leaveGrace.Start(overlay.HoverPanelCloseDelay, func() {
		if !ctrl.alive || !ctrl.open.Peek() || !ctrl.openedByHover.Peek() || !ctrl.hoverEnabledNow() || st.pointerInsideCluster() {
			return
		}
		ctrl.setHoverOwner(false)
		st.leaveGrace.Reset()
		ctrl.open.Set(false)
	})
}

func (ctrl *clusterControl) canDwell() bool {
	return ctrl.alive && ctrl.hoverEnabledNow() && !ctrl.st.triggerPressed && !ctrl.st.hoverSuppress && !ctrl.open.Peek() && ctrl.st.hostHovered
}

func (ctrl *clusterControl) hoverTrigger(in bool) {
	st := &ctrl.st
	if !in {
		ctrl.anchor.pressed.Set(false)
		st.hoverSuppress = false
		st.hoverDwell.Reset()
		ctrl.syncHoverLeave()
		return
	}
	if ctrl.open.Peek() {
		st.leaveGrace.Reset()
		return
	}
	if !ctrl.canDwell() {
		st.hoverDwell.Reset()
		return
	}
	var delay time.Duration
	readers.Untrack(func() {
		delay = overlay.HoverDelayIn(ui.Current(), overlay.HoverOpenDelay, overlay.HoverOpenFloor)
	})
	opts := overlay.HoverDwellOptions{Disabled: ctrl.anchor.unavailable}
	st.hoverDwell.StartOnWith(ctrl.anchor.trigger, delay, opts, func() {
		if ctrl.canDwell() {
			ctrl.st.keepFocus = ctrl.anchor.knownKeepFocus && !ctrl.ownsFocus()
			ctrl.setHoverOwner(true)
			st.leaveGrace.Reset()
			ctrl.open.Set(true)
		}
	})
}

func (ctrl *clusterControl) toggle() {
	if !ctrl.triggerCanAct() {
		return
	}
	isPointer := ctrl.anchor.pointerToggle
	sawFocus := ctrl.anchor.pressSawFocus
	ctrl.anchor.pointerToggle = false
	ctrl.anchor.pressSawFocus = false
	next := !ctrl.open.Peek()
	ctrl.setHoverOwner(false)
	ctrl.st.leaveGrace.Reset()
	ctrl.st.hoverDwell.Reset()
	if next {
		ctrl.st.focusFirst = false
		ctrl.st.hoverSuppress = false
		switch {
		case isPointer && !sawFocus && !ctrl.ownsFocus():
			ctrl.anchor.knownKeepFocus = true
			ctrl.st.keepFocus = true
		case isPointer && sawFocus:
			ctrl.anchor.knownKeepFocus = false
			ctrl.st.keepFocus = false
		default:
			// Keyboard toggles (Enter/Space) and clicks on an already-focused
			// trigger use normal keyboard focus rules for this session without
			// clearing a previously detected pointer KeepFocus state.
			ctrl.st.keepFocus = false
		}
	} else {
		ctrl.st.keepFocus = false
		ctrl.armHoverSuppress()
	}
	ctrl.open.Set(next)
}

func (ctrl *clusterControl) ownsFocus() bool {
	return ctrl.anchor.trigger.Valid() && ui.Untrack(ctrl.anchor.trigger.Focused) || ctrl.focusedButton().Valid()
}

func (ctrl *clusterControl) restoreFocus(owned bool) {
	if !owned || !ctrl.alive || ctrl.open.Peek() {
		return
	}
	if ctrl.triggerDisabled() {
		if ui.Untrack(ctrl.anchor.focusProbe.Focused) {
			ui.Current().Blur()
		}
		return
	}
	// A callback may flush the close, disposing the focused item, or it
	// may have deliberately handed focus to another control.
	c := ui.Current()
	if !ctrl.ownsFocus() && !ui.Untrack(ctrl.anchor.focusProbe.Focused) && (c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)) {
		return
	}
	ctrl.setTriggerInert(false)
	ctrl.anchor.trigger.Focus(ui.FocusOptions{PreventScroll: true})
}

func (ctrl *clusterControl) dismiss(returnFocus bool) {
	owned := returnFocus && ctrl.ownsFocus()
	ctrl.st.keepFocus = false
	ctrl.setTriggerInert(false)
	ctrl.st.leaveGrace.Reset()
	ctrl.setHoverOwner(false)
	// A callback may reopen synchronously without an intervening layout.
	ctrl.st.openGen++
	ctrl.open.Set(false)
	ctrl.restoreFocus(owned)
}

func (ctrl *clusterControl) escape() {
	ctrl.escapePress.Take()
	ctrl.armHoverSuppress()
	ctrl.dismiss(true)
}

// Floating actions are outside the trigger's disabled subtree. Check it
// before moving focus or dispatching an action, even between paints.
func (ctrl *clusterControl) checkOpenTrigger() bool {
	if !ctrl.alive || !ctrl.open.Peek() {
		return false
	}
	if ctrl.triggerDisabled() {
		ctrl.dismiss(false)
		return false
	}
	return true
}

func (ctrl *clusterControl) focusItemAt(idx int, options ...ui.FocusOptions) {
	items := ctrl.items.Peek().items
	if idx >= 0 && idx < len(items) {
		if btn := ctrl.buttons[items[idx].key]; btn.Valid() {
			btn.Focus(options...)
		}
	}
}

func (ctrl *clusterControl) focusedItemIndex() int {
	for i, ri := range ctrl.items.Peek().items {
		if btn := ctrl.buttons[ri.key]; btn.Valid() && ui.Untrack(btn.Focused) {
			return i
		}
	}
	return -1
}

func (ctrl *clusterControl) triggerKey(k ui.KeyEvent) bool {
	if k.Mods != 0 || !ctrl.triggerCanAct() {
		return false
	}
	if ctrl.open.Peek() {
		return ctrl.navigate(k.Key, true)
	}
	if k.Key != ui.KeyDown && k.Key != ui.KeyUp {
		return false
	}
	ctrl.setHoverOwner(false)
	ctrl.st.keepFocus = false
	ctrl.st.focusFirst = true
	ctrl.open.Set(true)
	return true
}

func (ctrl *clusterControl) itemSelectable(ri resolvedItem) bool {
	return !ri.item.Disabled && ctrl.buttons[ri.key].Valid()
}

func (ctrl *clusterControl) firstSelectableIndex(items []resolvedItem) int {
	for i, ri := range items {
		if ctrl.itemSelectable(ri) {
			return i
		}
	}
	return -1
}

func (ctrl *clusterControl) lastSelectableIndex(items []resolvedItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if ctrl.itemSelectable(items[i]) {
			return i
		}
	}
	return -1
}

func (ctrl *clusterControl) stepSelectableIndex(items []resolvedItem, current, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	if current < 0 || current >= n {
		if delta >= 0 {
			return ctrl.firstSelectableIndex(items)
		}
		return ctrl.lastSelectableIndex(items)
	}
	for step := 1; step <= n; step++ {
		idx := (current + delta*step) % n
		if idx < 0 {
			idx += n
		}
		if ctrl.itemSelectable(items[idx]) {
			return idx
		}
	}
	return -1
}

func (ctrl *clusterControl) focusFallbackInsideOverlay(items []resolvedItem, placed int) {
	limit := min(placed, len(items))
	for i := limit - 1; i >= 0; i-- {
		if ctrl.itemSelectable(items[i]) {
			ctrl.buttons[items[i].key].Focus(ui.FocusOptions{PreventScroll: true})
			return
		}
	}
	if ctrl.closeBtn.Valid() {
		ctrl.closeBtn.Focus(ui.FocusOptions{PreventScroll: true})
		return
	}
	if ctrl.anchor.trigger.Valid() {
		ctrl.anchor.trigger.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (ctrl *clusterControl) transferFocusBeforeOverflow(placed int) {
	items := ctrl.items.Peek().items
	focusedIdx := ctrl.focusedItemIndex()
	if focusedIdx < 0 || focusedIdx < placed && !items[focusedIdx].item.Disabled {
		return
	}
	ctrl.focusFallbackInsideOverlay(items, placed)
}

func (ctrl *clusterControl) navigate(key ui.Key, fromTrigger bool) bool {
	items := ctrl.items.Peek().items
	switch key {
	case ui.KeyEscape:
		ctrl.escape()
	case ui.KeyHome:
		ctrl.focusItemAt(ctrl.firstSelectableIndex(items), ui.FocusOptions{FocusVisible: true})
	case ui.KeyEnd:
		ctrl.focusItemAt(ctrl.lastSelectableIndex(items), ui.FocusOptions{FocusVisible: true})
	case ui.KeyRight, ui.KeyDown, ui.KeyLeft, ui.KeyUp:
		current, delta := -1, 1
		if !fromTrigger {
			current = ctrl.focusedItemIndex()
		}
		if key == ui.KeyLeft || key == ui.KeyUp {
			delta = -1
		}
		kind := ctrl.st.layout.Kind
		if (kind == clustercore.LayoutLineUp && (key == ui.KeyUp || key == ui.KeyDown)) ||
			(kind == clustercore.LayoutLineLeft && (key == ui.KeyLeft || key == ui.KeyRight)) {
			delta = -delta
		}
		ctrl.focusItemAt(ctrl.stepSelectableIndex(items, current, delta), ui.FocusOptions{FocusVisible: true})
	default:
		return false
	}
	return true
}

func (ctrl *clusterControl) focusedButton() ui.Element {
	if ctrl.closeBtn.Valid() && ui.Untrack(ctrl.closeBtn.Focused) {
		return ctrl.closeBtn
	}
	for _, btn := range ctrl.buttons {
		if btn.Valid() && ui.Untrack(btn.Focused) {
			return btn
		}
	}
	return ui.Element{}
}

// Probe inside trigger without scrolling for cluster-owned activations and
// external shortcuts. Temporarily clears only the internal triggerWrap inert
// gate so host Hidden, IgnoreInput, and Disabled still reject focus
// synchronously before paint, then restores the focused overlay button if one
// owned focus.
func (ctrl *clusterControl) probeFocus(keepOpen bool, target ui.Element) bool {
	a := &ctrl.anchor
	restore := ctrl.focusedButton()
	opts := ui.FocusOptions{PreventScroll: true}
	ctrl.setTriggerInert(false)
	if !keepOpen && !restore.Valid() {
		a.trigger.Focus(opts)
		ok := ui.Untrack(a.trigger.Focused)
		if ctrl.open.Peek() && (!a.trigger.Valid() || !ok) {
			ctrl.setTriggerInert(true)
		}
		return ok
	}
	if !a.focusProbe.Valid() {
		return true
	}
	a.focusProbe.Focus(opts)
	ok := ui.Untrack(a.focusProbe.Focused)
	switch {
	case restore.Valid():
		restore.Focus(opts)
	case ok && keepOpen && target.Valid():
		target.Focus(opts)
	case ok && a.trigger.Valid():
		a.trigger.Focus(opts)
	}
	if ctrl.open.Peek() && (!a.trigger.Valid() || !ui.Untrack(a.trigger.Focused)) {
		ctrl.setTriggerInert(true)
	}
	return ok
}

func (ctrl *clusterControl) hostAvailableNow(keepOpen bool, target ui.Element) bool {
	if !ctrl.checkOpenTrigger() {
		return false
	}
	if guard := ctrl.anchor.guard; guard != nil && !guard() {
		return false
	}
	if ui.Untrack(ctrl.anchor.trigger.Focused) {
		return true
	}
	if !ctrl.probeFocus(keepOpen, target) {
		if ctrl.open.Peek() {
			ctrl.open.Set(false)
		}
		return false
	}
	ui.Flush()
	return ctrl.checkOpenTrigger()
}

func (ctrl *clusterControl) activateItemByKey(key string, fromShortcut bool) {
	snapshot := ctrl.items.Peek()
	idx, ri, ok := snapshot.lookup(key)
	btn := ctrl.buttons[key]
	if !ok || ri.item.Disabled || idx >= ctrl.placedCountPeek() || !btn.Valid() {
		return
	}
	it := ri.item
	// Focus handlers can replace the source or reopen the menu with
	// identical keys. Dispatch only for the opening that took the input.
	opening := ctrl.st.openGen
	if !fromShortcut && !ctrl.ownsFocus() {
		if !ctrl.checkOpenTrigger() {
			return
		}
		if guard := ctrl.anchor.guard; guard != nil && !guard() {
			return
		}
		// KeepFocus pointer activations cannot run the focus probe without
		// disturbing external keyboard focus; wait for layout to publish fresh
		// trigger visibility, then re-verify opening, sourceRev, and identity.
		c := ui.Current()
		a := &ctrl.anchor
		a.host.Repaint()
		overlay.AfterLayout(c, func() {
			verify := func() bool {
				if !ctrl.alive || !ctrl.open.Peek() || ctrl.st.openGen != opening ||
					ctrl.items.Peek().sourceRev != snapshot.sourceRev ||
					idx >= ctrl.placedCountPeek() || ctrl.buttons[key] != btn || !btn.Valid() {
					return false
				}
				if a.triggerInView != nil && !a.triggerInView.Peek() {
					ctrl.dismiss(false)
					return false
				}
				if !ctrl.checkOpenTrigger() {
					return false
				}
				if guard := a.guard; guard != nil && !guard() {
					return false
				}
				return true
			}
			if !verify() {
				return
			}
			c.Post(func() {
				if verify() {
					ctrl.dispatchItem(ri, opening)
				}
			})
		})
		return
	}
	if !ctrl.hostAvailableNow(it.KeepOpen, btn) ||
		ctrl.st.openGen != opening || ctrl.items.Peek().sourceRev != snapshot.sourceRev ||
		idx >= ctrl.placedCountPeek() || ctrl.buttons[key] != btn || !btn.Valid() {
		return
	}
	ctrl.dispatchItem(ri, opening)
}

func (ctrl *clusterControl) dispatchItem(ri resolvedItem, opening uint64) {
	it := ri.item
	owned := ctrl.ownsFocus()
	focusedBefore := ctrl.focusedButton()
	if !focusedBefore.Valid() && ctrl.anchor.trigger.Valid() && ui.Untrack(ctrl.anchor.trigger.Focused) {
		focusedBefore = ctrl.anchor.trigger
	}
	ctrl.st.focusedItemBlur = false
	// Lift internal triggerWrap inert before callbacks run so synchronous
	// close-and-focus calls (including inside KeepOpen callbacks) succeed
	// immediately without waiting for flush.
	ctrl.setTriggerInert(false)
	if !it.KeepOpen {
		ctrl.armHoverSuppress()
		ctrl.dismiss(false)
		opening = ctrl.st.openGen
	}
	if ctrl.onSelect != nil {
		ctrl.onSelect(it.ID)
	}
	if it.OnAction != nil {
		it.OnAction()
	}
	if it.KeepOpen && ctrl.alive && !ctrl.open.Peek() {
		ctrl.setHoverOwner(false)
		ctrl.st.leaveGrace.Reset()
		ctrl.armHoverSuppress()
	}
	if ctrl.alive && ctrl.open.Peek() && (!ctrl.anchor.trigger.Valid() || !ui.Untrack(ctrl.anchor.trigger.Focused)) {
		ctrl.setTriggerInert(true)
	}
	focusCleared := ctrl.st.focusedItemBlur || (focusedBefore.Valid() && !ui.Untrack(focusedBefore.Focused))
	// Let a selection change retire the old trigger before focusing it.
	if owned && !focusCleared && ctrl.alive && !ctrl.open.Peek() {
		// Leave the overlay before native dismissal can refocus an
		// unrelated return target. The trigger may still unmount.
		if ctrl.focusedButton().Valid() {
			ctrl.setTriggerInert(false)
			ctrl.anchor.focusProbe.Focus(ui.FocusOptions{PreventScroll: true})
		}
		overlay.AfterLayout(ui.Current(), func() {
			if ctrl.st.openGen == opening {
				ctrl.restoreFocus(owned)
			}
		})
	}
}
