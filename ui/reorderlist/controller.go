package reorderlist

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func (ctrl *listController) hookStateCancel(st *State) {
	if st == nil {
		return
	}
	if st.owner != nil && st.owner != ctrl {
		st.Cancel()
	}
	st.owner = ctrl
	st.onCancel = func() {
		if !ctrl.alive {
			return
		}
		ctrl.clearPendingDelivery()
		ctrl.stopAutoScroll()
		ctrl.stopDropGlowTimer()
		st.drag.DropGlowID = ""
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		ctrl.invalidatePendingFocusRetry()
		if ctrl.ptr.active {
			ctrl.ptr.canceled = true
		}
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
	}
}

func (ctrl *listController) activeScrollTarget() *ui.ScrollState {
	if ctrl.bounded {
		if ctrl.curState != nil {
			return ctrl.curState.ensureScroll()
		}
	}
	return ctrl.opts.Scroll
}

func (ctrl *listController) effectiveInView() bool {
	if !ctrl.seenInView {
		return true
	}
	return ctrl.rootInView.Peek() || ctrl.inViewOverride
}

func (ctrl *listController) canAnimateNow() bool {
	if !ctrl.alive || ctrl.curReduced || ctrl.curDisabled {
		return false
	}
	if ctrl.winHidden.Peek() || !ctrl.winActive.Peek() {
		return false
	}
	if !ctrl.effectiveInView() {
		return false
	}
	return true
}

func (ctrl *listController) checkAvailableBase() bool {
	if !ctrl.alive || !ctrl.rootEl.Valid() {
		return false
	}
	if isHostDisabledSync(ctrl.rootEl, ctrl.disProbe, ctrl.effDis) || ctrl.winHidden.Peek() {
		return false
	}
	if !ctrl.effectiveInView() {
		return false
	}
	return true
}

// checkAvailableSync synchronously verifies enablement, window visibility, and
// clipped/offscreen bounds without moving keyboard focus.
func (ctrl *listController) checkAvailableSync() bool {
	if !ctrl.checkAvailableBase() {
		return false
	}
	if ctrl.seenInView {
		rb := ctrl.rootEl.Bounds()
		ws := ctrl.winSize.Peek()
		if rb.W > 0 && rb.H > 0 && (rb.X+rb.W <= 0 || rb.Y+rb.H <= 0 || rb.X >= ws.Width || rb.Y >= ws.Height) {
			return false
		}
	}
	return true
}

func (ctrl *listController) usesRowSurface() bool {
	return (ctrl.opts.DragHandle == HandleRow && ctrl.hasReorderHandler) ||
		(ctrl.opts.DragHandle != HandleHeader && ctrl.opts.OnSelect != nil)
}

func (ctrl *listController) notifyDragState() {
	st := ctrl.curState
	if st == nil {
		return
	}
	next := dragPubSnap{
		dragging:   st.drag.Dragging(),
		activeID:   st.drag.ActiveID(),
		targetIdx:  st.drag.TargetIndex(),
		disallowed: st.drag.TargetDisallowed(),
	}
	if next != ctrl.lastDragPub {
		ctrl.lastDragPub = next
		st.bumpDrag()
	}
}

func (ctrl *listController) refreshSnapshot() {
	ctrl.refreshSnapshotWith(nil)
}

func (ctrl *listController) refreshSnapshotWith(prebuilt *listSnapshot) {
	if !ctrl.alive || ctrl.refreshing {
		return
	}
	ctrl.refreshing = true
	defer func() { ctrl.refreshing = false }()

	st := ctrl.curState
	rawInView := ctrl.rootInView.Peek()
	if rawInView != ctrl.lastRawInView {
		ctrl.lastRawInView = rawInView
		ctrl.inViewOverride = false
	}
	if rawInView {
		ctrl.seenInView = true
	}
	inView := rawInView || ctrl.inViewOverride
	winHidden := ctrl.winHidden.Peek()
	prevReduced := ctrl.curReduced
	ctrl.curDisabled = isHostDisabledSync(ctrl.rootEl, ctrl.disProbe, ctrl.effDis)
	ctrl.available = !ctrl.curDisabled && !winHidden && (!ctrl.seenInView || inView)
	ctrl.curReduced = ctrl.baseReduced.Peek() || !ctrl.available
	ctrl.curSelectedID = readers.PeekText(ctrl.opts.SelectedID)

	// Update unscaled container narrow-layout hysteresis.
	prevNarrow := ctrl.curNarrow
	rootW := ctrl.rootSize.Peek().Width
	if rootW <= 0 && ctrl.rootEl.Valid() {
		rootW = ctrl.rootEl.LayoutBounds().W
	}
	narrow, _ := ctrl.narrowGuard.Update(rootW, ctrl.winSize.Peek().Width)
	ctrl.curNarrow = narrow

	var snap listSnapshot
	if prebuilt != nil {
		snap = *prebuilt
	} else {
		readers.Untrack(func() { snap = ctrl.buildSource(st) })
	}
	ctrl.onToggleCollapse = snap.config.onToggleCollapse
	ctrl.idsValid = st.syncItems(snap.items) && (!ctrl.grouped || snap.validGroupIDs)
	hasReorder := snap.onReorder != nil
	baseReorder := ctrl.available && hasReorder && len(snap.items) > 1 && ctrl.idsValid
	stRev := uint64(0)
	if st != nil && st.rev != nil {
		stRev = st.rev.Peek()
	}
	if baseReorder {
		needMovable := !ctrl.movableCached ||
			ctrl.lastMovableGen != snap.sourceGen ||
			ctrl.lastMovableAvail != ctrl.available ||
			ctrl.lastMovableIDsValid != ctrl.idsValid ||
			ctrl.lastMovableHasReorder != hasReorder ||
			ctrl.lastMovableRev != stRev ||
			ctrl.lastMovableSelectedID != ctrl.curSelectedID ||
			(snap.config.canStart != nil && len(st.movableScratch) != len(snap.items))
		if needMovable {
			ctrl.cachedAnyMovable = snap.config.prepareMovable(st, snap.items)
			ctrl.movableCached = true
			ctrl.lastMovableGen = snap.sourceGen
			ctrl.lastMovableAvail = ctrl.available
			ctrl.lastMovableIDsValid = ctrl.idsValid
			ctrl.lastMovableHasReorder = hasReorder
			ctrl.lastMovableRev = stRev
			ctrl.lastMovableSelectedID = ctrl.curSelectedID
		} else if snap.config.canStart != nil || snap.config.movable != nil {
			if len(st.movableScratch) == len(snap.items) {
				snap.config.movable = st.movableScratch
			}
		}
		ctrl.canReorder = ctrl.cachedAnyMovable
	} else {
		ctrl.canReorder = false
		ctrl.movableCached = false
	}
	ctrl.snap = snap

	ctrl.reconcileRowSlots(snap)

	// Cancel in-flight gestures when unavailable, source disappeared, or host mutated item/group IDs mid-drag.
	if st.drag.PressID != "" {
		curIdx := reordercore.ItemIndexByID(itemSlice(snap.items), st.drag.PressID)
		if curIdx < 0 {
			// Source item disappeared from the list: abort cleanly so stale
			// PressID never blocks subsequent keyboard reordering.
			ctrl.abortDetachedPointerGesture()
		} else if !st.drag.Canceled {
			scrollTarget := ctrl.activeScrollTarget()
			scrollChanged := st.pressScroll != scrollTarget
			itemLocked := snap.items[curIdx].Disabled || !snap.config.movableAt(curIdx)
			snapshotChanged := !slices.Equal(st.drag.StartSnapshot, snap.config.gestureIDs(st))
			widthSwitch := narrow != prevNarrow && st.drag.FromSurface
			if !ctrl.available || !ctrl.canReorder || scrollChanged || itemLocked || snapshotChanged || widthSwitch {
				ctrl.cancelPointerGesture(false)
			}
		}
	}

	if !ctrl.available || !ctrl.idsValid {
		ctrl.clearPendingDelivery()
		st.drag.Commit = nil
		ctrl.clearLandingWell()
		st.focus.KeyboardFocusID = ""
		st.identity.ClearIdleGeometry()
		ctrl.stopDropGlowTimer()
		st.drag.DropGlowID = ""
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		ctrl.invalidatePendingFocusRetry()
		if ctrl.curDisabled || ctrl.curReduced {
			st.drag.ClearSettles()
			ctrl.clearDragVisualAndPoses(true)
		}
	}

	if !ctrl.winActive.Peek() {
		ctrl.stopAutoScroll()
	}

	// If ReduceMotion / window-inactive toggled mid-flight, stop timers and snap poses.
	if !ctrl.canAnimateNow() && !st.drag.Dragging() {
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		st.drag.ClearSettles()
		st.drag.DropGlowID = ""
		ctrl.snapAllPosesToZero()
	} else if !prevReduced && ctrl.curReduced && st.drag.Dragging() && len(st.drag.Slots) == len(snap.items) {
		_, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
		ctrl.applyRowPoses(true, st.drag.FromIndex, st.drag.ToIndex, st.drag.Slots, gap)
	}

	// Empty state resets drag, focus, reveal, and idle geometry.
	empty := len(snap.items) == 0
	if empty {
		ctrl.clearPendingDelivery()
		st.drag.ResetAll()
		ctrl.clearLandingWell()
		st.pressScroll = nil
		st.identity.ClearIdleGeometry()
		st.focus.KeyboardFocusID = ""
		st.focus.RevealID = ""
		ctrl.ptr.reset()
		ctrl.stopAutoScroll()
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		ctrl.invalidatePendingFocusRetry()
		ctrl.rowKeys = nil
		ctrl.rowKeysValid = false
		if ctrl.isEmptySig.Peek() != true {
			ctrl.isEmptySig.Set(true)
		}
		if len(ctrl.rowKeysSig.Peek()) != 0 {
			ctrl.rowKeysSig.Set(nil)
		}
		ctrl.syncVisualState()
		ctrl.notifyDragState()
		return
	}
	if ctrl.isEmptySig.Peek() != false {
		ctrl.isEmptySig.Set(false)
	}

	// Reconcile delivered commits BEFORE computing new row keys / FLIP so
	// SettleCommitRows captures the prior visual positions cleanly.
	if ctrl.available && ctrl.idsValid && st.drag.Commit != nil && st.drag.Commit.Phase == reordercore.PhaseDelivered {
		ctrl.reconcileAfterDelivery()
	} else if st.drag.PressID == "" && st.drag.Commit == nil {
		// Host-driven permutation FLIP when idle (including read-only lists).
		ctrl.detectHostPermutationFLIP()
	}

	ctrl.buildAndPushRowStates()
	ctrl.recordIdleIfReady()
	ctrl.consumePendingFocusAndReveal()
	ctrl.notifyDragState()
}

func (ctrl *listController) reconcileRowSlots(snap listSnapshot) {
	if ctrl.slotsInitialized && snap.sourceGen == ctrl.lastSrcGen && ctrl.idsValid == ctrl.lastSlotsValid {
		return
	}
	ctrl.slotsInitialized = true
	ctrl.lastSrcGen = snap.sourceGen
	ctrl.lastSlotsValid = ctrl.idsValid
	if len(snap.items) == 0 {
		clear(ctrl.rowSlots)
		return
	}
	seen := make(map[string]struct{}, len(snap.items))
	for i, it := range snap.items {
		k := ctrl.rowKeyAt(i)
		seen[k] = struct{}{}
		hasLead := it.Leading != nil
		hasBody := it.Body != nil || (ctrl.opts.DragHandle == HandleHeader && ctrl.opts.Header != nil)
		hasTrail := it.Trailing != nil
		hasAct := it.Actions != nil
		hasHdrAct := snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil && snap.config.headers[i].headerActions != nil
		prev, ok := ctrl.rowSlots[k]
		if !ok {
			ctrl.rowSlots[k] = rowSlotState{
				idsValid:  ctrl.idsValid,
				rawID:     it.ID,
				revision:  it.Revision,
				hasLead:   hasLead,
				leadVer:   1,
				hasBody:   hasBody,
				bodyVer:   1,
				hasTrail:  hasTrail,
				trailVer:  1,
				hasAct:    hasAct,
				actVer:    1,
				hasHdrAct: hasHdrAct,
				hdrActVer: 1,
			}
			continue
		}
		preserve := ctrl.idsValid && prev.idsValid && prev.rawID == it.ID && it.Revision != 0 && prev.revision == it.Revision
		prev.idsValid = ctrl.idsValid
		prev.rawID = it.ID
		prev.revision = it.Revision
		if hasLead != prev.hasLead || (hasLead && !preserve) {
			prev.hasLead = hasLead
			prev.leadVer++
		}
		if hasBody != prev.hasBody || (hasBody && !preserve) {
			prev.hasBody = hasBody
			prev.bodyVer++
		}
		if hasTrail != prev.hasTrail || (hasTrail && !preserve) {
			prev.hasTrail = hasTrail
			prev.trailVer++
		}
		if hasAct != prev.hasAct || (hasAct && !preserve) {
			prev.hasAct = hasAct
			prev.actVer++
		}
		if hasHdrAct != prev.hasHdrAct || (hasHdrAct && !preserve) {
			prev.hasHdrAct = hasHdrAct
			prev.hdrActVer++
		}
		ctrl.rowSlots[k] = prev
	}
	for k := range ctrl.rowSlots {
		if _, ok := seen[k]; !ok {
			delete(ctrl.rowSlots, k)
		}
	}
}

func (ctrl *listController) rowKeyAt(i int) string {
	snap := ctrl.snap
	if snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil {
		if ctrl.idsValid {
			return "group:" + reordercore.SanitizeRowKey(snap.config.headers[i].id)
		}
		return "group-idx:" + strconv.Itoa(i)
	}
	if ctrl.idsValid {
		return "item:" + reordercore.SanitizeRowKey(snap.items[i].ID)
	}
	return "idx:" + strconv.Itoa(i)
}

func (ctrl *listController) buildAndPushRowStates() {
	st := ctrl.curState
	snap := ctrl.snap
	items := snap.items
	n := len(items)
	flatSurface := ctrl.opts.Surface == SurfaceInset || ctrl.opts.Surface == SurfaceFlush

	visActive, visFrom, visTo := st.drag.PreviewVisualOrder(n)
	groupVisActive, groupVisFrom, groupVisTo := visActive, visFrom, visTo
	sourceGroupID, targetGroupID, disallowedGroupID := "", "", ""
	if snap.config.grouped && snap.config.layout != nil {
		if visActive {
			groupVisActive, groupVisFrom, groupVisTo = st.drag.PreviewVisualOrderMatching(n, snap.config.layout.FullSnapshot)
		}
		sourceGroupID, targetGroupID, disallowedGroupID = snap.config.layout.ActiveGroupHighlights(
			visActive, visFrom, visTo, st.drag.DisallowedTarget, st.drag.DisallowedSlot,
		)
	}

	pressIdx := -1
	if st.drag.PressID != "" && !st.drag.Canceled && !st.drag.Lifted {
		pressIdx = reordercore.ItemIndexByID(itemSlice(items), st.drag.PressID)
	}
	dropGlowIdx := -1
	if st.drag.DropGlowID != "" && !ctrl.curReduced {
		dropGlowIdx = reordercore.ItemIndexByID(itemSlice(items), st.drag.DropGlowID)
	}

	rebuildKeys := !ctrl.rowKeysValid || len(ctrl.rowKeys) != n ||
		ctrl.lastRowKeysGen != snap.sourceGen || ctrl.lastRowKeysValid != ctrl.idsValid
	keys := ctrl.rowKeys
	if rebuildKeys {
		keys = make([]string, n)
		for i := range n {
			keys[i] = ctrl.rowKeyAt(i)
		}
		clear(ctrl.rowViewByKey)
	}

	for i := range n {
		k := keys[i]
		it := items[i]
		var hdr groupHeaderMeta
		isHdr := snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil
		if isHdr {
			hdr = *snap.config.headers[i]
		}
		prevIsHdr := i > 0 && snap.config.grouped && i-1 < len(snap.config.headers) && snap.config.headers[i-1] != nil

		ordPos := reordercore.PreviewOrdinal(i, visActive, visFrom, visTo)
		if snap.config.ordinal != nil {
			ordPos = snap.config.ordinal(i, groupVisActive, groupVisFrom, groupVisTo)
		}
		displayOrd := st.drag.DisplayOrdinal(it.ID, ordPos, ctrl.curReduced, visActive)

		handlePos, handleTotal := ordPos, n
		if snap.config.position != nil {
			handlePos, handleTotal = snap.config.position(i, groupVisActive, groupVisFrom, groupVisTo)
		}
		groupTitle := ""
		if snap.config.grouped && snap.config.groupTitle != nil {
			groupTitle = snap.config.groupTitle(i)
		}

		isLifted := visActive && i == visFrom
		isPressed := !visActive && i == pressIdx
		isDisallowed := isLifted && st.drag.DisallowedTarget
		isDropGlow := !visActive && i == dropGlowIdx
		selectedRow := !isHdr && ctrl.curSelectedID != "" && it.ID == ctrl.curSelectedID
		showTopDivider := flatSurface && !isHdr && reordercore.ShowFlatTopDivider(i, prevIsHdr, selectedRow, visActive, visFrom, visTo)
		zIndex := 0
		if isLifted {
			zIndex = 20
		} else if isPressed {
			zIndex = 10
		} else if sp, ok := st.drag.Settles[it.ID]; ok && sp.Primary {
			zIndex = 8
		}

		slotSt := ctrl.rowSlots[k]
		rvs := rowViewState{
			index:               i,
			item:                it,
			isHeader:            isHdr,
			header:              hdr,
			prevIsHeader:        prevIsHdr,
			displayOrd:          displayOrd,
			handlePos:           handlePos,
			handleTotal:         handleTotal,
			groupTitle:          groupTitle,
			rowReorderable:      !isHdr && ctrl.canReorder && !it.Disabled && snap.config.movableAt(i),
			pinnedRow:           !isHdr && it.Disabled && !ctrl.curDisabled,
			selectedRow:         selectedRow,
			disabled:            ctrl.curDisabled,
			available:           ctrl.available,
			reduced:             ctrl.curReduced,
			narrow:              ctrl.curNarrow,
			visActive:           visActive,
			showTopDivider:      showTopDivider,
			isLifted:            isLifted,
			isPressed:           isPressed,
			isDisallowed:        isDisallowed,
			isDropGlow:          isDropGlow,
			zIndex:              zIndex,
			keyboardFocusActive: !isHdr && st.focus.KeyboardFocusID != "" && st.focus.KeyboardFocusID == it.ID,
			isTargetGroup:       isHdr && targetGroupID != "" && targetGroupID == hdr.id && targetGroupID != sourceGroupID,
			isDisallowedGroup:   isHdr && disallowedGroupID != "" && disallowedGroupID == hdr.id,
			hasLead:             it.Leading != nil,
			leadVer:             slotSt.leadVer,
			hasBody:             it.Body != nil,
			bodyVer:             slotSt.bodyVer,
			hasTrail:            it.Trailing != nil,
			trailVer:            slotSt.trailVer,
			hasAct:              it.Actions != nil,
			actVer:              slotSt.actVer,
			hasHdrAct:           hdr.headerActions != nil,
			hdrActVer:           slotSt.hdrActVer,
		}
		ctrl.rowViewByKey[k] = rvs
		if rec := ctrl.rows[k]; rec != nil {
			rec.set(rvs)
		}
	}

	if rebuildKeys {
		ctrl.rowKeys = keys
		ctrl.rowKeysValid = true
		ctrl.lastRowKeysGen = snap.sourceGen
		ctrl.lastRowKeysValid = ctrl.idsValid
		ctrl.rowKeysSig.Set(keys)
	}
	ctrl.syncEscapeActive()
}

type dragVisualSnap struct {
	pressID         string
	lifted          bool
	canceled        bool
	fromIdx         int
	toIdx           int
	disallowed      bool
	disallowedSlot  int
	commit          *reordercore.MoveCommit
	commitPhase     reordercore.MovePhase
	settleCount     int
	dropGlowID      string
	keyboardFocusID string
}

func (ctrl *listController) dragVisualSnap(st *State) dragVisualSnap {
	if st == nil {
		return dragVisualSnap{}
	}
	var commitPhase reordercore.MovePhase
	if st.drag.Commit != nil {
		commitPhase = st.drag.Commit.Phase
	}
	return dragVisualSnap{
		pressID:         st.drag.PressID,
		lifted:          st.drag.Lifted,
		canceled:        st.drag.Canceled,
		fromIdx:         st.drag.FromIndex,
		toIdx:           st.drag.ToIndex,
		disallowed:      st.drag.DisallowedTarget,
		disallowedSlot:  st.drag.DisallowedSlot,
		commit:          st.drag.Commit,
		commitPhase:     commitPhase,
		settleCount:     len(st.drag.Settles),
		dropGlowID:      st.drag.DropGlowID,
		keyboardFocusID: st.focus.KeyboardFocusID,
	}
}

func (ctrl *listController) syncVisualState() {
	if !ctrl.alive {
		return
	}
	ctrl.buildAndPushRowStates()
}

func (ctrl *listController) syncEscapeActive() {
	c := ctrl.ctx()
	st := ctrl.curState
	dragActive := ctrl.available && ctrl.ptr.active && !ctrl.ptr.canceled && st != nil && st.drag.PressID != "" && !st.drag.Canceled
	if ctrl.dragWatchActiveSig.Peek() != dragActive {
		ctrl.dragWatchActiveSig.Set(dragActive)
	}
	wantEsc := dragActive && c != nil && !c.FocusTakesText()
	if ctrl.dragEscapeActiveSig.Peek() != wantEsc {
		ctrl.dragEscapeActiveSig.Set(wantEsc)
	}
}

func (ctrl *listController) initialRowViewState(key string) rowViewState {
	if rvs, ok := ctrl.rowViewByKey[key]; ok {
		return rvs
	}
	return rowViewState{
		disabled:  ctrl.curDisabled,
		available: ctrl.available,
		reduced:   ctrl.curReduced,
		narrow:    ctrl.curNarrow,
	}
}

func (ctrl *listController) rowAt(i int) *rowRecord {
	if i < 0 || i >= len(ctrl.snap.items) {
		return nil
	}
	if ctrl.rowKeysValid && ctrl.lastRowKeysGen == ctrl.snap.sourceGen && ctrl.lastRowKeysValid == ctrl.idsValid && i < len(ctrl.rowKeys) {
		return ctrl.rows[ctrl.rowKeys[i]]
	}
	return ctrl.rows[ctrl.rowKeyAt(i)]
}

func (ctrl *listController) repaintAllRows() {
	for _, rec := range ctrl.rows {
		if rec != nil {
			if rec.rowEl.Valid() {
				rec.rowEl.Repaint()
			}
			if rec.gripEl.Valid() {
				rec.gripEl.Repaint()
			}
		}
	}
}

func (ctrl *listController) recordIdleIfReady() {
	st := ctrl.curState
	if st == nil || !ctrl.available || !ctrl.idsValid || st.drag.PressID != "" || st.drag.Commit != nil {
		return
	}
	if !ctrl.listEl.Valid() || len(ctrl.rowKeys) != len(ctrl.snap.items) {
		return
	}
	st.recordIdleOrder(ctrl.listLocalBounds(), len(ctrl.snap.items), func(i int) reordercore.Rect {
		return ctrl.rowLocalBounds(i)
	})
}

func focusHeldAnywhere(c *ui.Context) bool {
	if c == nil {
		return true
	}
	return ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin)
}

func (ctrl *listController) canRestoreFocus(c *ui.Context, target, retiringSource ui.Element) bool {
	if !ctrl.alive || c == nil || !ctrl.winActive.Peek() {
		return false
	}
	if !ctrl.checkAvailableSync() || !ctrl.canReorder {
		return false
	}
	if target.Valid() && ui.Untrack(target.Focused) {
		return true
	}
	if retiringSource.Valid() && ui.Untrack(retiringSource.FocusWithin) {
		return true
	}
	return !focusHeldAnywhere(c)
}

func (ctrl *listController) clearPendingFocusRetry() {
	ctrl.pendingFocusRec = nil
	ctrl.pendingFocusID = ""
	ctrl.pendingFocusGen = 0
}

func (ctrl *listController) invalidatePendingFocusRetry() {
	ctrl.focusRetryGen++
	ctrl.pendingFocusIsRestore = false
	ctrl.clearPendingFocusRetry()
}

func (ctrl *listController) tryPendingFocusRetry(rec *rowRecord) {
	if !ctrl.alive || rec == nil || ctrl.pendingFocusRec != rec {
		return
	}
	gen := ctrl.pendingFocusGen
	id := ctrl.pendingFocusID
	ctrl.clearPendingFocusRetry()
	if gen != ctrl.focusRetryGen || !rec.gripEl.Valid() || !rec.peek().rowReorderable || rec.peek().item.ID != id {
		return
	}
	if !ctrl.canRestoreFocus(ctrl.ctx(), rec.gripEl, ui.Element{}) {
		return
	}
	rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
}

func (ctrl *listController) consumePendingFocusAndReveal() {
	c := ctrl.ctx()
	st := ctrl.curState
	if c == nil || st == nil || len(ctrl.snap.items) == 0 {
		return
	}
	justFocusedID := ""
	if st.focus.PendingFocusID != "" {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.focus.PendingFocusID)
		if rec := ctrl.rowAt(idx); rec != nil && rec.gripEl.Valid() {
			movableAt := func(i int) bool { return ctrl.snap.config.movableAt(i) }
			if focusID, ok := reordercore.ConsumePendingFocus(&st.focus, itemSlice(ctrl.snap.items), ctrl.canReorder, movableAt); ok {
				isRestore := ctrl.pendingFocusIsRestore
				ctrl.invalidatePendingFocusRetry()
				if !isRestore || ctrl.canRestoreFocus(c, rec.gripEl, ui.Element{}) {
					gen := ctrl.focusRetryGen
					justFocusedID = focusID
					if rec.peek().rowReorderable && !rec.gripEnabledApplied {
						// Synchronously apply the grip's new enabled state before
						// focusing so explicit FocusHandle calls complete within
						// this pass without a deferred cross-watcher retry.
						rec.gripEl.Disabled(false)
						rec.gripEl.TabStop(true)
						rec.gripEnabledApplied = true
					}
					rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
					if !ui.Untrack(rec.gripEl.Focused) && !rec.gripEnabledApplied && rec.peek().rowReorderable {
						ctrl.pendingFocusRec = rec
						ctrl.pendingFocusID = focusID
						ctrl.pendingFocusGen = gen
					}
				}
			}
		}
	}

	keyboardCommitID := ""
	if p := st.drag.Commit; p != nil && p.Keyboard {
		keyboardCommitID = p.Move.ID
	}
	st.focus.ReconcileKeyboardFocus(ctrl.available, ctrl.idsValid, ctrl.canReorder, justFocusedID, keyboardCommitID, func(id string) bool {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), id)
		if rec := ctrl.rowAt(idx); rec != nil && rec.gripEl.Valid() {
			return ui.Untrack(rec.gripEl.Focused)
		}
		return false
	})

	if ctrl.pendingRevealRec != nil && ctrl.pendingRevealSeq != st.revealSeq {
		ctrl.stopRevealLoop()
	}
	scrollTarget := ctrl.activeScrollTarget()
	if st.focus.RevealID != "" {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.focus.RevealID)
		if scrollTarget != nil && idx >= 0 {
			rec := ctrl.rowAt(idx)
			if rec == nil || !rec.rowEl.Valid() {
				// Row is still mounting via ui.For; mountRow will re-invoke.
				return
			}
		}
		if rIdx, ok := reordercore.ConsumeReveal(&st.focus, itemSlice(ctrl.snap.items), scrollTarget != nil); ok {
			if rec := ctrl.rowAt(rIdx); rec != nil && rec.rowEl.Valid() {
				ctrl.revealRow(rec, scrollTarget, st.revealSeq)
			}
		} else {
			ctrl.stopRevealLoop()
		}
	}
}

func (ctrl *listController) hasPendingSettle(rec *rowRecord) bool {
	if rec == nil {
		return false
	}
	for _, ps := range ctrl.pendingSettles {
		if ps.rec == rec && (ps.hasResidual && ps.residual != 0 || (rec.poseY != nil && (rec.poseY.Peek() != 0 || !ui.Untrack(rec.poseY.Settled)))) {
			return true
		}
	}
	return false
}

func (ctrl *listController) revealRow(rec *rowRecord, scrollTarget *ui.ScrollState, seq uint64) {
	if rec == nil || !rec.rowEl.Valid() || scrollTarget == nil {
		return
	}
	ctrl.stopRevealLoop()
	hasPose := rec.poseY != nil && (rec.poseY.Peek() != 0 || !ui.Untrack(rec.poseY.Settled) || ctrl.hasPendingSettle(rec))
	canComputeView := ctrl.scrollEl.Valid() || ctrl.listEl.Valid()
	if !hasPose || !canComputeView {
		options := ui.ScrollIntoViewOptions{}
		if !ctrl.curReduced && ctrl.canAnimateNow() {
			options.Animation = &settleSpring
		}
		rec.rowEl.ScrollIntoView(options)
		return
	}
	// When a row has an active or deferred FLIP pose, ScrollIntoView inspects
	// posed shownBox rather than destination layout bounds. Wait one layout pass
	// so rec.rowEl.LayoutBounds() reflects the settled destination slot, then
	// scroll the container directly to reveal that destination slot.
	ctrl.pendingRevealRec = rec
	ctrl.pendingRevealScroll = scrollTarget
	ctrl.pendingRevealSeq = seq
	ctrl.revealWaited = false
	if ctrl.revealLoop != nil {
		ctrl.revealLoop.Start()
	}
}

func (ctrl *listController) stepRevealLoop(_ ui.Frame) bool {
	st := ctrl.curState
	rec := ctrl.pendingRevealRec
	scrollTarget := ctrl.pendingRevealScroll
	if !ctrl.alive || st == nil || ctrl.pendingRevealSeq != st.revealSeq ||
		rec == nil || scrollTarget == nil || !rec.rowEl.Valid() || (!ctrl.scrollEl.Valid() && !ctrl.listEl.Valid()) {
		ctrl.clearRevealPending()
		return false
	}
	if !ctrl.revealWaited {
		ctrl.revealWaited = true
		return true
	}
	ctrl.clearRevealPending()
	rowRect := rec.rowEl.LayoutBounds()
	var viewRect ui.Rect
	if ctrl.scrollEl.Valid() {
		viewRect = ctrl.scrollEl.LayoutBounds()
	} else {
		listLB := ctrl.listEl.LayoutBounds()
		if shown := ctrl.listEl.Shown(); shown.W > 0 && shown.H > 0 {
			viewRect = ui.Rect{
				X: listLB.X + shown.X,
				Y: listLB.Y + shown.Y,
				W: shown.W,
				H: shown.H,
			}
		} else {
			sy := ui.Untrack(scrollTarget.Y)
			maxY := ui.Untrack(scrollTarget.MaxY)
			winSz := ctrl.winSize.Peek()
			vpH := listLB.H - maxY
			if vpH <= 0 || vpH > winSz.Height {
				vpH = max(float32(0), min(winSz.Height, listLB.H))
			}
			viewRect = ui.Rect{X: listLB.X, Y: listLB.Y + sy, W: listLB.W, H: vpH}
		}
	}
	if rowRect.H <= 0 || viewRect.H <= 0 {
		return false
	}
	var dy float32
	if rowRect.Y < viewRect.Y {
		dy = rowRect.Y - viewRect.Y
	} else if rowRect.Y+rowRect.H > viewRect.Y+viewRect.H {
		dy = min(rowRect.Y+rowRect.H-(viewRect.Y+viewRect.H), rowRect.Y-viewRect.Y)
	}
	if dy == 0 {
		return false
	}
	curX := ui.Untrack(scrollTarget.X)
	curY := ui.Untrack(scrollTarget.Y)
	maxY := ui.Untrack(scrollTarget.MaxY)
	targetY := min(max(curY+dy, 0), maxY)
	if !ctrl.curReduced && ctrl.canAnimateNow() {
		scrollTarget.ScrollTo(curX, targetY, settleSpring)
	} else {
		scrollTarget.ScrollTo(curX, targetY)
	}
	return false
}

func (ctrl *listController) clearRevealPending() {
	ctrl.pendingRevealRec = nil
	ctrl.pendingRevealScroll = nil
	ctrl.revealWaited = false
}

func (ctrl *listController) stopRevealLoop() {
	ctrl.clearRevealPending()
	if ctrl.revealLoop != nil {
		ctrl.revealLoop.Stop()
	}
}
