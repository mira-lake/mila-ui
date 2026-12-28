package tabs

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const tabAutoScrollStep = 12 * time.Millisecond

var (
	tabNeighborSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: .03},
	}
	tabSettleSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 140 * time.Millisecond, Bounce: .02},
	}
)

type tabDragHost struct {
	core tabscore.DragState

	activeIDSig *ui.Signal[string]
	activeIdx   int
	targetIdx   int
	activeSlots []tabscore.Slot

	lastWinX          float32
	lastWinY          float32
	hasLastWin        bool
	pressTicket       uint64
	activeTick        uint64
	scrollRefreshTick uint64
	needsLayout       bool

	autoScrollCancel func()
	settleCancel     func()
	clearSupQueued   bool
}

func newTabDragHost(reorderable bool) tabDragHost {
	d := tabDragHost{
		activeIdx: -1,
		targetIdx: -1,
	}
	if reorderable {
		d.activeIDSig = ui.NewSignal("").OwnedWrite()
	}
	return d
}

func (d *tabDragHost) hasActiveWork(st *tabsState) bool {
	return d.core.PressID() != "" ||
		d.core.IsLifted() ||
		(d.activeIDSig != nil && d.activeIDSig.Peek() != "") ||
		(st != nil && st.zIndexIDSig != nil && st.zIndexIDSig.Peek() != "") ||
		d.autoScrollCancel != nil ||
		d.settleCancel != nil
}

func (d *tabDragHost) cancelTimers() {
	if d.autoScrollCancel != nil {
		d.autoScrollCancel()
		d.autoScrollCancel = nil
	}
	if d.settleCancel != nil {
		d.settleCancel()
		d.settleCancel = nil
	}
}

func (d *tabDragHost) dispose(st *tabsState) {
	d.cancelTimers()
	d.core.ResetAll()
	d.activeIdx = -1
	d.targetIdx = -1
	d.activeSlots = nil
	d.hasLastWin = false
	d.activeTick = 0
	d.scrollRefreshTick = 0
	d.needsLayout = false
	if st != nil && st.alive {
		d.setActiveDragID("")
		d.snapAllPoses(st)
	}
}

func (d *tabDragHost) setActiveDragID(id string) {
	if d.activeIDSig != nil && d.activeIDSig.Peek() != id {
		d.activeIDSig.Set(id)
	}
}

func (d *tabDragHost) isMotionAllowed(st *tabsState) bool {
	if st == nil || !st.alive {
		return false
	}
	if st.reduced.Peek() || st.isDisabledPeek() {
		return false
	}
	if st.c.WindowHidden().Peek() || !st.c.WindowActive().Peek() {
		return false
	}
	if st.stripInView != nil && !st.stripInView.Peek() {
		return false
	}
	return true
}

func (d *tabDragHost) snapAllPoses(st *tabsState) {
	if st == nil || st.onReorder == nil {
		return
	}
	for _, row := range st.tabRows {
		if row == nil {
			continue
		}
		if row.animX != nil {
			row.animX.Jump(0)
			row.animX.Stop()
		}
		if row.animY != nil {
			row.animY.Jump(0)
			row.animY.Stop()
		}
	}
	if st.zIndexIDSig != nil && st.zIndexIDSig.Peek() != "" {
		st.zIndexIDSig.Set("")
	}
}

func (d *tabDragHost) handleCutoff(st *tabsState) {
	if st == nil || !st.alive || st.onReorder == nil {
		return
	}
	d.cancelTimers()
	if d.core.PressID() != "" {
		d.core.CancelPress()
		d.needsLayout = false
		d.setActiveDragID("")
		d.activeIdx = -1
		d.targetIdx = -1
		d.activeSlots = nil
		d.hasLastWin = false
		if st.listEl.Valid() {
			st.listEl.Repaint()
		}
		st.plucked.markDirty(st)
	}
	d.snapAllPoses(st)
}

func (d *tabDragHost) cancelByHostOrBlur(st *tabsState, settle bool) {
	if st == nil || !st.alive {
		return
	}
	if d.autoScrollCancel != nil {
		d.autoScrollCancel()
		d.autoScrollCancel = nil
	}
	wasLifted := d.core.IsLifted()
	pressID := d.core.PressID()
	if pressID == "" {
		return
	}
	reduced := !d.isMotionAllowed(st)
	if settle && wasLifted {
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), pressID)
		d.core.CancelByEscape(cur, reduced)
	} else {
		d.core.CancelPress()
	}
	d.setActiveDragID("")
	d.needsLayout = false
	d.activeIdx = -1
	d.targetIdx = -1
	d.activeSlots = nil
	d.hasLastWin = false
	d.applyIdleSettle(st, st.peekSnapshot().list, reduced)
	if st.listEl.Valid() {
		st.listEl.Repaint()
	}
	st.plucked.markDirty(st)
}

func (d *tabDragHost) cancelByCaptureSteal(st *tabsState) {
	if st == nil || !st.alive {
		return
	}
	if d.autoScrollCancel != nil {
		d.autoScrollCancel()
		d.autoScrollCancel = nil
	}
	pressID := d.core.PressID()
	if pressID == "" {
		return
	}
	reduced := !d.isMotionAllowed(st)
	if d.core.IsLifted() {
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), pressID)
		if cur >= 0 {
			d.core.CancelByEscape(cur, reduced)
		}
	}
	d.core.CancelPress()
	d.core.ResetActive()
	d.activeTick = 0
	d.needsLayout = false
	d.setActiveDragID("")
	d.activeIdx = -1
	d.targetIdx = -1
	d.activeSlots = nil
	d.hasLastWin = false
	d.scheduleClearSuppression(st)
	d.applyIdleSettle(st, st.peekSnapshot().list, reduced)
	if st.listEl.Valid() {
		st.listEl.Repaint()
	}
	st.plucked.markDirty(st)
}

func (d *tabDragHost) clearSuppressionIfIdle() {
	if !d.core.IsLifted() && d.core.PressID() == "" {
		_, _ = tabscore.ApplyDragSelectionSuppression(&d.core, nil, 0, 0)
	}
}

func (d *tabDragHost) canReorderNow(st *tabsState) bool {
	if st == nil || st.onReorder == nil || !st.inputEnabled() || st.c.WindowHidden().Peek() {
		return false
	}
	return len(st.peekSnapshot().list) > 1
}

func (d *tabDragHost) observeViewportInput(st *tabsState, ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			st.onCaptureStolen()
			return
		}
		d.core.ObservePointerDown(ev.Button)
	case ui.InputPointerUp:
		d.core.ObservePointerUp(ev.Button, ev.Canceled, ev.X, ev.Y)
	}
}

func (d *tabDragHost) consumeClickSuppressed(id string) bool {
	if id == "" {
		return false
	}
	_, suppressed := tabscore.ApplyDragSelectionSuppression(&d.core, nil, 0, 0)
	return suppressed == id
}

func (d *tabDragHost) scheduleClearSuppression(st *tabsState) {
	if d.clearSupQueued || st == nil || !st.alive {
		return
	}
	d.clearSupQueued = true
	st.c.Post(func() {
		d.clearSupQueued = false
		if !st.alive {
			return
		}
		if !d.core.IsLifted() && d.core.PressID() == "" {
			_, _ = tabscore.ApplyDragSelectionSuppression(&d.core, nil, 0, 0)
		}
	})
}

func (d *tabDragHost) refreshSlots(st *tabsState, items []Item) bool {
	if !st.listEl.Valid() {
		return false
	}
	lb := toCoreRect(st.listEl.LayoutBounds())
	for i, it := range items {
		row := st.rowByID(it.ID)
		if row == nil || !row.shell.Valid() {
			d.core.AbortUnmeasuredTrack()
			return false
		}
		if !d.core.UpdateSlotBounds(i, toCoreRect(row.shell.LayoutBounds()), lb) {
			d.core.AbortUnmeasuredTrack()
			return false
		}
	}
	return true
}

func (d *tabDragHost) onTabPointer(st *tabsState, id string, ev ui.PointerEvent) {
	if st == nil || !st.alive {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			st.onCaptureStolen()
			return
		}
		// Cancel any stale drag on a different tab (sibling capture transfer).
		if prev := d.core.PressID(); prev != "" && prev != id {
			if prevRow := st.rowByID(prev); prevRow != nil && prevRow.resetPress != nil {
				prevRow.resetPress()
			}
			d.cancelByCaptureSteal(st)
		}
		if !d.canReorderNow(st) {
			return
		}
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), id)
		if len(items) < 2 || cur < 0 || items[cur].Disabled {
			return
		}
		row := st.rowByID(id)
		if row == nil || !row.shell.Valid() || !st.listEl.Valid() {
			return
		}
		// Cancel any in-flight settle timer so a rapid consecutive drag starts cleanly
		// from current resting layout bounds instead of stale residual animations.
		if d.settleCancel != nil {
			d.settleCancel()
			d.settleCancel = nil
		}
		d.snapAllPoses(st)

		ptrX, _, ok := st.listEl.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !ok {
			return
		}
		box := row.shell.LayoutBounds()
		listBox := st.listEl.LayoutBounds()
		d.pressTicket++
		d.activeTick = d.pressTicket
		d.lastWinX, d.lastWinY, d.hasLastWin = ev.Window.X, ev.Window.Y, true
		tabscore.BeginDragPress(&d.core, tabItemList(items), cur, ptrX, 0, box.X, box.W, listBox.X)

	case ui.PointerMove:
		if ev.Button != 0 || d.core.PressID() != id || d.activeTick == 0 {
			return
		}
		if !d.canReorderNow(st) {
			d.cancelByHostOrBlur(st, false)
			return
		}
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), id)
		if len(items) < 2 || cur < 0 || items[cur].Disabled || !st.listEl.Valid() {
			d.cancelByHostOrBlur(st, false)
			return
		}
		ptrX, _, ok := st.listEl.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !ok {
			return
		}
		dx := float32(0)
		if d.hasLastWin {
			// Transform both consecutive window points through the current list transform so
			// horizontal container scrolling between events does not inflate drag travel.
			if prevX, _, okPrev := st.listEl.WindowToLocal(d.lastWinX, d.lastWinY); okPrev {
				dx = ptrX - prevX
			}
		}
		d.lastWinX, d.lastWinY, d.hasLastWin = ev.Window.X, ev.Window.Y, true

		lb := toCoreRect(st.listEl.LayoutBounds())
		if tabscore.BeginDragTrack(&d.core, tabItemList(items), cur, lb, dx, true) {
			if d.refreshSlots(st, items) {
				wasLifted := d.core.IsLifted()
				d.core.MarkLifted()
				if !wasLifted && d.core.IsLifted() {
					d.setActiveDragID(id)
					st.plucked.markDirty(st)
				}
			}
		}
		if d.core.IsLifted() {
			rtl := st.dirReader.Peek() == ui.RightToLeft
			d.core.UpdatePosition(ptrX, cur, rtl)
			d.applyActiveDragPoses(st, items, cur, rtl)
			d.stepAutoScroll(st)
		}

	case ui.PointerRelease:
		if ev.Button != 0 {
			return
		}
		if d.core.PressID() != id {
			return
		}
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		ui.Flush()
		if !st.alive || d.core.PressID() != id {
			return
		}
		d.activeTick = 0
		d.needsLayout = false
		d.hasLastWin = false
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), id)
		rtl := st.dirReader.Peek() == ui.RightToLeft
		reduced := !d.isMotionAllowed(st)

		if d.core.IsLifted() && cur >= 0 && st.listEl.Valid() {
			// Refresh slot bounds before evaluating drop position in case a neighbor
			// resized while the pointer was stationary before release.
			lb := toCoreRect(st.listEl.LayoutBounds())
			if tabscore.BeginDragTrack(&d.core, tabItemList(items), cur, lb, 0, false) {
				_ = d.refreshSlots(st, items)
			}
		}

		ptrX, releasedInside := d.releasePointerX(st, ev.Window)
		if st.isDisabledPeek() || st.c.WindowHidden().Peek() || len(items) < 2 {
			releasedInside = false
		}
		commitID, shouldCommit := d.core.FinishRelease(cur, true, releasedInside, false, ptrX, rtl, reduced)
		d.setActiveDragID("")
		d.activeIdx = -1
		d.targetIdx = -1
		d.activeSlots = nil
		d.scheduleClearSuppression(st)

		if shouldCommit {
			to, valid := tabscore.ValidateCommitDrag(&d.core, tabItemList(items), commitID, st.isDisabledPeek(), st.onReorder != nil)
			if valid {
				st.stripState.SuppressRevealOnce = commitID != st.activeIDPeek()
				st.onReorder(commitID, to)
				ui.Flush()
				if !st.alive {
					return
				}
				st.stripState.SuppressRevealOnce = false
				items = st.liveItemsPeek()
			}
			tabscore.ResolvePostCommitDrag(&d.core, tabItemList(items), rtl, reduced)
		}
		d.applyIdleSettle(st, items, reduced)
		if st.listEl.Valid() {
			st.listEl.Repaint()
		}
		st.plucked.markDirty(st)

	case ui.PointerCancel:
		if d.core.PressID() != id {
			return
		}
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		d.activeTick = 0
		d.needsLayout = false
		d.hasLastWin = false
		items := st.liveItemsPeek()
		cur := tabscore.IndexByID(tabItemList(items), id)
		rtl := st.dirReader.Peek() == ui.RightToLeft
		reduced := !d.isMotionAllowed(st)
		_, _ = d.core.FinishRelease(cur, false, false, true, 0, rtl, reduced)
		d.setActiveDragID("")
		d.activeIdx = -1
		d.targetIdx = -1
		d.activeSlots = nil
		d.scheduleClearSuppression(st)
		d.applyIdleSettle(st, items, reduced)
		if st.listEl.Valid() {
			st.listEl.Repaint()
		}
		st.plucked.markDirty(st)
	}
}

func (d *tabDragHost) releasePointerX(st *tabsState, winPt ui.Point) (float32, bool) {
	if rx, ry, inside := d.core.ReleasePoint(); inside && st.scrollEl.Valid() && st.listEl.Valid() {
		vpBox := st.scrollEl.LayoutBounds()
		if vpBox.W > 0 && vpBox.H > 0 && rx >= 0 && rx <= vpBox.W && ry >= 0 && ry <= vpBox.H {
			wx, wy := st.scrollEl.LocalToWindow(rx, ry)
			x, _, ok := st.listEl.WindowToLocal(wx, wy)
			return x, ok
		}
	}
	if st.scrollEl.Valid() && st.listEl.Valid() {
		vx, vy, okVP := st.scrollEl.WindowToLocal(winPt.X, winPt.Y)
		vpBox := st.scrollEl.LayoutBounds()
		inside := okVP && vpBox.W > 0 && vpBox.H > 0 && vx >= 0 && vx <= vpBox.W && vy >= 0 && vy <= vpBox.H
		lx, _, okList := st.listEl.WindowToLocal(winPt.X, winPt.Y)
		return lx, inside && okList
	}
	return 0, false
}

func (d *tabDragHost) onEscape(st *tabsState) bool {
	if !d.core.IsLifted() {
		return false
	}
	d.cancelByHostOrBlur(st, true)
	return true
}

func (d *tabDragHost) onItemsChanged(st *tabsState, items []Item) {
	pressID := d.core.PressID()
	if pressID == "" {
		return
	}
	cur := tabscore.IndexByID(tabItemList(items), pressID)
	if cur < 0 {
		// A removed row cannot deliver the release that normally ends a canceled press.
		d.dispose(st)
		return
	}
	if items[cur].Disabled || len(items) < 2 || st.isDisabledPeek() {
		d.cancelByHostOrBlur(st, false)
		return
	}
	if !st.listEl.Valid() {
		return
	}
	lb := toCoreRect(st.listEl.LayoutBounds())
	d.needsLayout = d.core.IsLifted()
	// Check whether host changed the ID sequence (reordered/replaced/inserted/removed).
	// Label/subtitle/attention edits keep identical IDs and stay valid.
	if !tabscore.BeginDragTrack(&d.core, tabItemList(items), cur, lb, 0, true) && d.core.PressID() != "" {
		if !d.core.IsLifted() && d.activeIDSig != nil && d.activeIDSig.Peek() != "" {
			d.needsLayout = false
			d.setActiveDragID("")
			d.activeIdx = -1
			d.targetIdx = -1
			d.activeSlots = nil
			d.snapAllPoses(st)
			if st.listEl.Valid() {
				st.listEl.Repaint()
			}
			st.plucked.markDirty(st)
		}
	}
}

func (d *tabDragHost) applyActiveDragPoses(st *tabsState, items []Item, cur int, rtl bool) {
	activeIdx, targetIdx, dragOffsetX, slots := d.core.ActiveDragPose(cur)
	d.activeIdx = activeIdx
	d.targetIdx = targetIdx
	d.activeSlots = slots
	if activeIdx < 0 || activeIdx >= len(items) || activeIdx >= len(slots) {
		return
	}
	liftY := float32(0)
	if st.variant == Deck {
		liftY = -1.5
	}
	activeRow := st.rowByID(items[activeIdx].ID)
	if activeRow != nil {
		if activeRow.animX != nil {
			activeRow.animX.Jump(dragOffsetX)
			activeRow.animX.Stop()
		}
		if activeRow.animY != nil {
			activeRow.animY.Jump(liftY)
			activeRow.animY.Stop()
		}
	}
	if st.zIndexIDSig != nil && st.zIndexIDSig.Peek() != items[activeIdx].ID {
		st.zIndexIDSig.Set(items[activeIdx].ID)
	}

	step := slots[activeIdx].W + theme.SpaceMicro
	reduced := !d.isMotionAllowed(st)
	for i, it := range items {
		if i == activeIdx {
			continue
		}
		row := st.rowByID(it.ID)
		if row == nil || row.animX == nil {
			continue
		}
		shift := tabscore.NeighborShiftX(i, activeIdx, targetIdx, step, rtl)
		if reduced {
			row.animX.Jump(shift)
			row.animX.Stop()
		} else if row.animX.Target() != shift {
			row.animX.Animate(shift, tabNeighborSpring)
		}
		if row.animY != nil && row.animY.Peek() != 0 {
			row.animY.Jump(0)
			row.animY.Stop()
		}
	}
	if st.listEl.Valid() {
		st.listEl.Repaint()
	}
	st.plucked.markDirty(st)
}

func (d *tabDragHost) applyIdleSettle(st *tabsState, items []Item, reduced bool) {
	if !st.alive {
		return
	}
	if d.settleCancel != nil {
		d.settleCancel()
		d.settleCancel = nil
	}
	if !d.core.BeginIdleSettle(reduced) {
		d.snapAllPoses(st)
		return
	}
	var seededRow *tabRowRuntime
	seededID := ""
	for _, it := range items {
		row := st.rowByID(it.ID)
		action, residual := d.core.StepSettleItem(it.ID)
		if row == nil || row.animX == nil {
			continue
		}
		switch action {
		case tabscore.SettleSeed:
			row.animX.Jump(residual)
			row.animX.Stop()
			if row.animY != nil && row.animY.Peek() != 0 {
				row.animY.Animate(0, tabSettleSpring)
			}
			seededRow = row
			seededID = it.ID
		case tabscore.SettleFinish:
			row.animX.Animate(0, tabSettleSpring)
			if row.animY != nil && row.animY.Peek() != 0 {
				row.animY.Animate(0, tabSettleSpring)
			}
		case tabscore.SettleNeighborReset:
			if row.animX.Peek() != 0 || row.animX.Target() != 0 {
				row.animX.Animate(0, tabNeighborSpring)
			}
			if row.animY != nil && row.animY.Peek() != 0 {
				row.animY.Jump(0)
				row.animY.Stop()
			}
		case tabscore.SettleNone:
			// Neighbors already shifted by the new layout order snap immediately
			// to 0 so they do not double-shift during the dropped tab's settle.
			row.animX.Jump(0)
			row.animX.Stop()
			if row.animY != nil {
				row.animY.Jump(0)
				row.animY.Stop()
			}
		}
	}
	d.core.EndIdleSettle()

	if seededRow != nil {
		if st.zIndexIDSig != nil {
			st.zIndexIDSig.Set(seededID)
		}
		targetRow := seededRow
		d.settleCancel = st.c.After(0, func() {
			d.settleCancel = nil
			if !st.alive || !d.isMotionAllowed(st) {
				d.snapAllPoses(st)
				return
			}
			// Clear kernel settle state and animate smoothly from the seeded
			// residual back to 0 at this frame's timestamp so release frame
			// holds the exact drop X and subsequent frames spring smoothly.
			_, _ = d.core.StepSettleItem(seededID)
			if targetRow.animX != nil {
				targetRow.animX.Animate(0, tabSettleSpring)
			}
			if st.zIndexIDSig != nil && st.zIndexIDSig.Peek() == seededID {
				st.zIndexIDSig.Set("")
			}
		})
	} else {
		if st.zIndexIDSig != nil && st.zIndexIDSig.Peek() != "" {
			st.zIndexIDSig.Set("")
		}
	}
}

func (d *tabDragHost) stepAutoScroll(st *tabsState) {
	if !st.alive || !d.core.IsLifted() || !d.hasLastWin || !st.scrollEl.Valid() || !st.listEl.Valid() {
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		return
	}
	if st.isDisabledPeek() || st.c.WindowHidden().Peek() || !st.c.WindowActive().Peek() {
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		return
	}
	maxX := ui.Untrack(st.scrollState.MaxX)
	if maxX <= 0 {
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		return
	}
	vpBox := st.scrollEl.LayoutBounds()
	vx, vy, okVP := st.scrollEl.WindowToLocal(d.lastWinX, d.lastWinY)
	inside := okVP && vpBox.W > 0 && vpBox.H > 0 && vx >= 0 && vx <= vpBox.W && vy >= 0 && vy <= vpBox.H
	scrollX := ui.Untrack(st.scrollState.X)
	rtl := st.dirReader.Peek() == ui.RightToLeft

	next, scrolled, schedule := d.core.StepAutoScroll(vx, inside, vpBox.W, scrollX, maxX, rtl, st.c.Now(), tabAutoScrollStep)
	if scrolled {
		st.scrollState.ScrollTo(next, 0)
	}
	if !schedule {
		if d.autoScrollCancel != nil {
			d.autoScrollCancel()
			d.autoScrollCancel = nil
		}
		return
	}
	if d.autoScrollCancel == nil {
		d.autoScrollCancel = st.c.After(16*time.Millisecond, func() {
			d.autoScrollCancel = nil
			if !st.alive || !d.core.IsLifted() {
				return
			}
			d.refreshHeldDrag(st)
		})
	}
}

// Coalesce held-drag reprojection on horizontal scroll changes without stepping edge auto-scroll.
func (d *tabDragHost) scheduleScrollRefresh(st *tabsState) {
	if st == nil || !st.alive || !d.core.IsLifted() || d.activeTick == 0 || d.scrollRefreshTick == d.activeTick {
		return
	}
	ticket := d.activeTick
	d.scrollRefreshTick = ticket
	st.c.Post(func() {
		if d.scrollRefreshTick == ticket {
			d.scrollRefreshTick = 0
		}
		if !st.alive || ticket != d.activeTick || !d.core.IsLifted() {
			return
		}
		d.reprojectHeldDrag(st)
	})
}

func (d *tabDragHost) reprojectHeldDrag(st *tabsState) bool {
	if !d.core.IsLifted() || !d.hasLastWin || !st.listEl.Valid() || !d.canReorderNow(st) {
		return false
	}
	items := st.liveItemsPeek()
	cur := tabscore.IndexByID(tabItemList(items), d.core.PressID())
	if !tabscore.BeginDragTrack(&d.core, tabItemList(items), cur, toCoreRect(st.listEl.LayoutBounds()), 0, true) || !d.refreshSlots(st, items) {
		d.cancelByHostOrBlur(st, false)
		return false
	}
	if x, _, ok := st.listEl.WindowToLocal(d.lastWinX, d.lastWinY); ok {
		rtl := st.dirReader.Peek() == ui.RightToLeft
		d.core.UpdatePosition(x, cur, rtl)
		d.applyActiveDragPoses(st, items, cur, rtl)
	}
	return true
}

// Reproject the held pointer after a layout or scroll change.
func (d *tabDragHost) refreshHeldDrag(st *tabsState) {
	if d.reprojectHeldDrag(st) {
		d.stepAutoScroll(st)
	}
}

func attachDragWellPaint(st *tabsState, list ui.Element) {
	if st.onReorder == nil {
		return
	}
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		if !st.alive {
			return
		}
		d := &st.drag
		if d.activeIdx < 0 || len(d.activeSlots) == 0 {
			return
		}
		rtl := st.dirReader.Peek() == ui.RightToLeft
		isDeck := st.variant == Deck
		spec := tabscore.DragWellGeometry(toCoreRect(r), d.activeSlots, d.activeIdx, d.targetIdx, rtl, isDeck)
		if !spec.Show {
			return
		}
		tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
		accent := paintutil.Color(p.Theme(), st.accent)
		mark := paintutil.Color(p.Theme(), tabMark(*tok, accent))
		fill := paintutil.Color(p.Theme(), tok.Surface.Inset)
		rim := paintutil.Color(p.Theme(), tok.Border.Subtle)
		wellRadius := theme.NestedRadius(tok.Radius.Control, 1)
		well := fromCoreRect(spec.Well)
		p.Fill(well, fill, wellRadius)
		p.Border(well, rim, 1, wellRadius)
		p.Fill(fromCoreRect(spec.Bar), mark, 1)
	})
}

func styleDraggedTabAttr(v Variant, tok theme.Tokens, accent, mark s.Color) s.Attr {
	radius := tok.Radius.Control
	face, edge := tok.Surface.Raised, selectedTabEdge(tok, accent)
	switch v {
	case Card:
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.Background(face),
			s.BorderColor(mark),
			s.BorderWidth(1, 1, 2, 1),
			tok.Shadow.Card.Attr(),
		)
	case Line, Plucked:
		return s.Of(
			s.Radius(radius),
			s.Background(face),
			s.BorderColor(edge),
			s.BorderWidth(1, 1, 2, 1),
			tok.Shadow.Card.Attr(),
		)
	default:
		return s.Of(
			s.Radius(radius),
			s.Background(face),
			s.BorderColor(edge),
			s.BorderWidth(1),
			tok.Shadow.Card.Attr(),
		)
	}
}
