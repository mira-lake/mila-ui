package reorderlist

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	autoScrollInitDT = 16 * time.Millisecond
	autoScrollMaxDT  = dragmotion.AutoScrollMaxDelta
	dropGlowHold     = dragmotion.DropGlowHold
)

var (
	neighborSpring   = dragmotion.NeighborSpring()
	settleSpring     = dragmotion.SettleSpring()
	declineSpring    = dragmotion.DeclineSpring()
	autoScrollConfig = reordercore.DefaultAutoScrollConfig(autoScrollInitDT, autoScrollMaxDT)
	ordinalSpring    = ui.Animation{
		Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0},
	}
)

func (cfg listConfig) gestureIDs(state *State) []string {
	if cfg.layout != nil {
		return cfg.layout.FullSnapshot
	}
	return state.identity.ItemIDs
}

// A release can flush policy changes or synthesize a final move before
// another frame is shown. Only a different slot can escape a displayed veto.
type dropPreview struct {
	slot    int
	blocked bool
}

func (p dropPreview) allows(slot int) bool {
	return !p.blocked || p.slot != slot
}

// pointerInputState tracks the currently captured pointer press for one active
// grip or row-body drag surface, translating MyGo 1.0 OnPointer events into
// pure reordercore.SourceSample values in list-local unscaled DIP coordinates.
type pointerInputState struct {
	presented      dropPreview
	active         bool
	canceled       bool
	itemID         string
	fromSurface    bool
	sourceEl       ui.Element
	lastWinPt      ui.Point
	lastLocalX     float32
	lastLocalY     float32
	lastMoveTime   time.Time
	velY           float32
	rootHasPointer bool
}

func (p *pointerInputState) reset() {
	*p = pointerInputState{}
}

func (ctrl *listController) listLocalBounds() reordercore.Rect {
	if !ctrl.listEl.Valid() {
		return reordercore.Rect{}
	}
	lb := ctrl.listEl.LayoutBounds()
	return reordercore.Rect{X: 0, Y: 0, W: lb.W, H: lb.H}
}

func (ctrl *listController) rowLocalBounds(i int) reordercore.Rect {
	if !ctrl.listEl.Valid() {
		return reordercore.Rect{}
	}
	return ctrl.rowLocalBoundsWithList(i, ctrl.listEl.LayoutBounds())
}

func (ctrl *listController) rowLocalBoundsWithList(i int, lb ui.Rect) reordercore.Rect {
	if i < 0 || i >= len(ctrl.snap.items) {
		return reordercore.Rect{}
	}
	rec := ctrl.rowAt(i)
	if rec == nil || !rec.rowEl.Valid() {
		return reordercore.Rect{}
	}
	rb := rec.rowEl.LayoutBounds()
	if rb.W <= 0 || rb.H <= 0 {
		return reordercore.Rect{}
	}
	poseY := float32(0)
	if rec.poseY != nil {
		poseY = rec.poseY.Peek()
	}
	return reordercore.Rect{
		X: rb.X - lb.X,
		Y: (rb.Y - lb.Y) + poseY,
		W: rb.W,
		H: rb.H,
	}
}

func (ctrl *listController) projectWindowPoint(pt ui.Point) (lx, ly float32, inWin bool) {
	winSz := ctrl.winSize.Peek()
	inWin = pt.X >= 0 && pt.Y >= 0 && pt.X <= winSz.Width && pt.Y <= winSz.Height
	if ctrl.listEl.Valid() {
		if x, y, ok := ctrl.listEl.WindowToLocal(pt.X, pt.Y); ok {
			return x, y, inWin
		}
		lb := ctrl.listEl.LayoutBounds()
		return pt.X - lb.X, pt.Y - lb.Y, inWin
	}
	return pt.X, pt.Y, inWin
}

func (ctrl *listController) handleSourcePointer(itemID string, fromSurface bool, sourceEl ui.Element, ev ui.PointerEvent) {
	c := ctrl.ctx()
	if !ctrl.alive || c == nil {
		return
	}
	st := ctrl.curState
	if st == nil {
		return
	}

	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			// Secondary/middle press on a row cancels any in-flight drag cleanly.
			if ctrl.ptr.active || st.drag.PressID != "" {
				ctrl.cancelPointerGesture(true)
			}
			return
		}
		// Synchronously verify latest availability before starting a press.
		if !ctrl.checkAvailableSync() || !ctrl.canReorder {
			return
		}
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), itemID)
		if idx < 0 || ctrl.snap.items[idx].Disabled || !ctrl.snap.config.movableAt(idx) {
			return
		}
		if fromSurface && !ctrl.opts.DragHandle.usesSurface() {
			return
		}
		if st.drag.Commit != nil {
			return
		}
		ctrl.stopSettleLoop()
		st.drag.ClearSettles()
		lx, ly, inWin := ctrl.projectWindowPoint(ev.Window)
		ctrl.ptr = pointerInputState{
			active:         true,
			itemID:         itemID,
			fromSurface:    fromSurface,
			sourceEl:       sourceEl,
			lastWinPt:      ev.Window,
			lastLocalX:     lx,
			lastLocalY:     ly,
			lastMoveTime:   c.Now(),
			rootHasPointer: inWin,
		}
		sample := reordercore.SourceSample{Pressed: true}
		ctrl.runPointerStep(idx, fromSurface, sample, false)

	case ui.PointerMove:
		if !ctrl.ptr.active || ctrl.ptr.itemID != itemID || ctrl.ptr.fromSurface != fromSurface {
			return
		}
		if ctrl.ptr.canceled {
			return
		}
		ui.Flush()
		if !ctrl.ptr.active || ctrl.ptr.canceled {
			return
		}
		lx, ly, inWin := ctrl.projectWindowPoint(ev.Window)
		// Compare both samples in the current transform so layout motion
		// cannot lift a stationary press.
		prevX, prevY, _ := ctrl.projectWindowPoint(ctrl.ptr.lastWinPt)
		dx := lx - prevX
		dy := ly - prevY
		now := c.Now()
		dt := now.Sub(ctrl.ptr.lastMoveTime)
		if dt > 0 && dt <= motion.DragVelocityWindow {
			inst := float32(float64(dy) / dt.Seconds())
			if !math.IsNaN(float64(inst)) && !math.IsInf(float64(inst), 0) {
				ctrl.ptr.velY = inst
			}
		} else if dt > motion.DragVelocityWindow {
			ctrl.ptr.velY = 0
		}
		ctrl.ptr.lastWinPt = ev.Window
		ctrl.ptr.lastLocalX = lx
		ctrl.ptr.lastLocalY = ly
		ctrl.ptr.lastMoveTime = now
		ctrl.ptr.rootHasPointer = inWin

		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), itemID)
		sample := reordercore.SourceSample{
			DX:       dx,
			DY:       dy,
			Dragging: true,
			Pressed:  true,
		}
		ctrl.runPointerStep(idx, fromSurface, sample, false)

	case ui.PointerRelease:
		if ev.Button != 0 {
			return
		}
		if !ctrl.ptr.active || ctrl.ptr.itemID != itemID || ctrl.ptr.fromSurface != fromSurface {
			return
		}
		preview := ctrl.ptr.presented
		wasCanceled := ctrl.ptr.canceled
		ui.Flush()
		if !ctrl.ptr.active {
			return
		}
		wasCanceled = wasCanceled || ctrl.ptr.canceled
		lx, ly, inWin := ctrl.projectWindowPoint(ev.Window)
		ctrl.ptr.lastWinPt = ev.Window
		ctrl.ptr.lastLocalX = lx
		ctrl.ptr.lastLocalY = ly
		ctrl.ptr.rootHasPointer = inWin

		endVelY := float32(0)
		if c.Now().Sub(ctrl.ptr.lastMoveTime) <= motion.DragVelocityWindow {
			endVelY = ctrl.ptr.velY
		}
		insideSource := false
		if inWin && sourceEl.Valid() {
			if sx, sy, ok := sourceEl.WindowToLocal(ev.Window.X, ev.Window.Y); ok {
				sb := sourceEl.LayoutBounds()
				insideSource = sx >= 0 && sy >= 0 && sx <= sb.W && sy <= sb.H
			}
		}
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), itemID)
		ctrl.stopAutoScroll()

		if wasCanceled {
			ctrl.ptr.reset()
			st.drag.ResetActive()
			st.pressScroll = nil
			ctrl.syncVisualState()
			ctrl.notifyDragState()
			return
		}
		if !ctrl.checkAvailableSync() {
			ctrl.ptr.reset()
			st.drag.Cancel()
			st.drag.ResetActive()
			st.pressScroll = nil
			ctrl.clearDragVisualAndPoses(false)
			ctrl.syncVisualState()
			ctrl.notifyDragState()
			return
		}
		sample := reordercore.SourceSample{
			EndVelY:     endVelY,
			Ended:       true,
			SysCanceled: !preview.allows(st.drag.ToIndex),
			Clicked:     insideSource,
		}
		ctrl.runPointerStep(idx, fromSurface, sample, false)
		ctrl.ptr.reset()
		ctrl.syncEscapeActive()

	case ui.PointerCancel:
		if !ctrl.ptr.active || ctrl.ptr.itemID != itemID || ctrl.ptr.fromSurface != fromSurface {
			return
		}
		ctrl.cancelPointerGesture(true)
	}
}

// abortDetachedPointerGesture fully terminates a pointer gesture whose
// capturing source element has permanently unmounted or whose item was removed,
// ensuring no stale PressID remains to block keyboard reordering.
func (ctrl *listController) abortDetachedPointerGesture() {
	st := ctrl.curState
	if st == nil {
		return
	}
	ctrl.stopAutoScroll()
	ctrl.clearPendingDelivery()
	ctrl.ptr.reset()
	st.drag.ResetActive()
	st.drag.Commit = nil
	st.pressScroll = nil
	ctrl.clearDragVisualAndPoses(false)
	ctrl.syncVisualState()
	ctrl.notifyDragState()
}

func (ctrl *listController) cancelPointerGesture(sysCancel bool) {
	st := ctrl.curState
	if st == nil {
		return
	}
	ctrl.stopAutoScroll()
	if !ctrl.ptr.active && st.drag.PressID == "" {
		return
	}
	idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.drag.PressID)
	fromSurface := st.drag.FromSurface
	if sysCancel {
		ctrl.ptr.reset()
		sample := reordercore.SourceSample{SysCanceled: true}
		ctrl.runPointerStep(idx, fromSurface, sample, false)
		return
	}
	// Preserve PressID in Canceled state while pointer remains held so a
	// mid-press re-enable or restore cannot resurrect the canceled gesture.
	ctrl.ptr.canceled = true
	if st.drag.PressID != "" {
		st.drag.CancelActive()
	}
	ctrl.clearPendingDelivery()
	st.drag.Commit = nil
	st.pressScroll = nil
	ctrl.clearDragVisualAndPoses(false)
	ctrl.syncVisualState()
	ctrl.notifyDragState()
}

func (ctrl *listController) handleEscapeCancel() {
	st := ctrl.curState
	if st == nil || !ctrl.ptr.active || ctrl.ptr.canceled || st.drag.PressID == "" || st.drag.Canceled {
		return
	}
	ctrl.stopAutoScroll()
	idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.drag.PressID)
	fromSurface := st.drag.FromSurface
	sample := reordercore.SourceSample{Pressed: true, Dragging: st.drag.Lifted}
	ctrl.ptr.canceled = true
	ctrl.runPointerStep(idx, fromSurface, sample, true)
}

func (ctrl *listController) runPointerStep(activeRowIdx int, fromSurface bool, sample reordercore.SourceSample, escapePressed bool) {
	st := ctrl.curState
	if st == nil {
		return
	}
	snap := ctrl.snap
	items := snap.items
	cfg := snap.config
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
	scrollTarget := ctrl.activeScrollTarget()
	scrollChanged := st.drag.PressID != "" && st.pressScroll != scrollTarget

	var onSelect func(string)
	if ctrl.opts.OnSelect != nil {
		onSelect = func(id string) {
			if ctrl.checkAvailableSync() {
				ctrl.opts.OnSelect(id)
			}
		}
	}

	var listLB ui.Rect
	hasListEl := ctrl.listEl.Valid()
	if hasListEl {
		listLB = ctrl.listEl.LayoutBounds()
	}
	listLocal := reordercore.Rect{}
	if hasListEl {
		listLocal = reordercore.Rect{X: 0, Y: 0, W: listLB.W, H: listLB.H}
	}

	prevVis := ctrl.dragVisualSnap(st)

	res := reordercore.StepDrag(&st.drag, itemSlice(items), reordercore.DragEnv{
		CanReorder:        ctrl.canReorder,
		RootDisabled:      ctrl.curDisabled,
		Reduced:           ctrl.curReduced,
		AllowSurface:      ctrl.opts.DragHandle.usesSurface(),
		ScrollChanged:     scrollChanged,
		HasScroll:         scrollTarget != nil,
		DirectSource:      true,
		SourceIndex:       activeRowIdx,
		SourceFromSurface: fromSurface,
		SourceSample:      sample,
		TopPad:            topPad,
		Gap:               gap,
		ListBounds:        listLocal,
		GestureIDs:        cfg.gestureIDs(st),
		MovableAt:         func(i int) bool { return cfg.movableAt(i) },
		RowBounds: func(i int) reordercore.Rect {
			if !hasListEl {
				return reordercore.Rect{}
			}
			return ctrl.rowLocalBoundsWithList(i, listLB)
		},
		EscapePressed: func() bool {
			return escapePressed
		},
		PointerY: func() float32 {
			return ctrl.ptr.lastLocalY
		},
		RootHasPointer: func() bool {
			return ctrl.ptr.rootHasPointer
		},
		AutoScroll: func() {
			ctrl.stepAutoScroll(scrollTarget)
		},
		NormalizeTarget: cfg.normalizeTarget,
		AllowMove:       cfg.allowMove,
		OnSelect:        onSelect,
	})

	if res.PressStarted {
		st.pressScroll = scrollTarget
	} else if res.ClearTrackedScroll || st.drag.PressID == "" || st.drag.Canceled {
		st.pressScroll = nil
		ctrl.stopAutoScroll()
	}

	// If a drop commit was created, freeze in-flight preview poses at their
	// release-frame positions until post-frame delivery confirms availability
	// and launches the settle springs.
	if st.drag.Commit != nil && st.drag.Commit.Phase == reordercore.PhaseWaitForLayout {
		for _, rec := range ctrl.rows {
			if rec != nil && rec.poseY != nil {
				rec.poseY.Stop()
			}
		}
		ctrl.scheduleCommitDelivery()
	}

	if !res.SkipRowPoses {
		if !res.VisualActive && len(st.drag.Settles) > 0 {
			ctrl.clearLandingWell()
			ctrl.launchSettleAnimations()
		} else {
			if res.VisualActive {
				ctrl.stopSettleLoop()
			}
			ctrl.applyRowPoses(res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, gap)
		}
	} else {
		ctrl.clearDragVisualAndPoses(true)
	}
	if res.SkipRowPoses || !st.drag.Dragging() || ctrl.dragVisualSnap(st) != prevVis {
		ctrl.syncVisualState()
	} else {
		ctrl.syncEscapeActive()
	}
	ctrl.notifyDragState()
}

func (ctrl *listController) checkActiveDragGeometry() {
	st := ctrl.curState
	if !ctrl.alive || st == nil || !st.drag.Dragging() || !ctrl.ptr.active || ctrl.ptr.canceled || !ctrl.listEl.Valid() {
		return
	}
	ctrl.ptr.presented = dropPreview{slot: st.drag.DisallowedSlot, blocked: st.drag.DisallowedTarget}
	lx, ly, inWin := ctrl.projectWindowPoint(ctrl.ptr.lastWinPt)
	if lx != ctrl.ptr.lastLocalX || ly != ctrl.ptr.lastLocalY || inWin != ctrl.ptr.rootHasPointer {
		ctrl.reprojectActiveDrag()
		return
	}
	items := ctrl.snap.items
	slots := st.drag.Slots
	if len(slots) != len(items) {
		ctrl.reprojectActiveDrag()
		return
	}
	listLB := ctrl.listEl.LayoutBounds()
	for i := range items {
		rec := ctrl.rowAt(i)
		if rec == nil || !rec.rowEl.Valid() {
			continue
		}
		rb := rec.rowEl.LayoutBounds()
		if rb.W <= 0 || rb.H <= 0 {
			continue
		}
		if (rb.X-listLB.X) != slots[i].X || rb.W != slots[i].W || rb.H != slots[i].H {
			ctrl.reprojectActiveDrag()
			return
		}
	}
}

func (ctrl *listController) reprojectActiveDrag() {
	st := ctrl.curState
	if !ctrl.alive || st == nil || !st.drag.Dragging() || !ctrl.ptr.active || ctrl.ptr.canceled || !ctrl.listEl.Valid() {
		return
	}
	lx, ly, inWin := ctrl.projectWindowPoint(ctrl.ptr.lastWinPt)
	ctrl.ptr.lastLocalX = lx
	ctrl.ptr.lastLocalY = ly
	ctrl.ptr.rootHasPointer = inWin

	items := ctrl.snap.items
	idx := reordercore.ItemIndexByID(itemSlice(items), st.drag.PressID)
	if idx < 0 {
		return
	}
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
	listLB := ctrl.listEl.LayoutBounds()
	listLocal := reordercore.Rect{X: 0, Y: 0, W: listLB.W, H: listLB.H}
	st.drag.Slots = reordercore.CaptureRowSlots(
		st.drag.Slots, true, listLocal, len(items),
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return ctrl.rowLocalBoundsWithList(i, listLB) },
		topPad, gap,
	)
	if len(st.drag.Slots) != len(items) {
		return
	}
	prevVis := ctrl.dragVisualSnap(st)
	st.drag.UpdateLanding(idx, ctrl.ptr.lastLocalY, ctrl.snap.config.normalizeTarget, ctrl.snap.config.allowMove)
	ctrl.applyRowPoses(true, st.drag.FromIndex, st.drag.ToIndex, st.drag.Slots, gap)
	if ctrl.dragVisualSnap(st) != prevVis {
		ctrl.syncVisualState()
	} else {
		ctrl.syncEscapeActive()
	}
	ctrl.notifyDragState()
}

func (ctrl *listController) stepAutoScroll(scroll *ui.ScrollState) {
	c := ctrl.ctx()
	st := ctrl.curState
	if c == nil || st == nil || scroll == nil || !ctrl.listEl.Valid() || !st.drag.Dragging() {
		ctrl.stopAutoScroll()
		return
	}
	if !ctrl.checkAvailableBase() || !ctrl.winActive.Peek() || st.pressScroll != scroll {
		ctrl.stopAutoScroll()
		return
	}

	viewport, listBounds := ctrl.scrollGeometry(scroll)
	sy := ui.Untrack(scroll.Y)
	maxY := ui.Untrack(scroll.MaxY)
	if maxY <= 0 {
		ctrl.stopAutoScroll()
		return
	}
	res := reordercore.StepAutoScroll(&st.drag.LastAutoScroll, reordercore.AutoScrollInput{
		Viewport:      viewport,
		ListBounds:    listBounds,
		ScrollY:       sy,
		MaxScrollY:    maxY,
		PointerLocalX: ctrl.ptr.lastLocalX,
		PointerLocalY: ctrl.ptr.lastLocalY,
		Now:           c.Now(),
	}, autoScrollConfig)

	if res.Scrolled {
		scroll.ScrollTo(ui.Untrack(scroll.X), res.NextScrollY)
	}
	ctrl.stopAutoScroll()
	if res.Schedule {
		wait := res.Wait
		if wait <= 0 {
			wait = autoScrollInitDT
		}
		ctrl.autoScrollCancel = c.After(wait, func() {
			ctrl.autoScrollCancel = nil
			if !ctrl.alive || !ctrl.ptr.active || ctrl.ptr.canceled {
				return
			}
			if !ctrl.checkAvailableBase() || !ctrl.winActive.Peek() || !st.drag.Dragging() || ctrl.activeScrollTarget() != scroll {
				ctrl.stopAutoScroll()
				return
			}
			// Re-project the stationary window pointer after scrolling shifted listEl.
			lx, ly, inWin := ctrl.projectWindowPoint(ctrl.ptr.lastWinPt)
			ctrl.ptr.lastLocalX = lx
			ctrl.ptr.lastLocalY = ly
			ctrl.ptr.rootHasPointer = inWin

			idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.drag.PressID)
			if idx < 0 {
				return
			}
			ctrl.stepAutoScroll(scroll)
			ctrl.reprojectActiveDrag()
		})
	}
}

func (ctrl *listController) scrollGeometry(scroll *ui.ScrollState) (viewport, listBounds reordercore.Rect) {
	listLB := ctrl.listEl.LayoutBounds()
	if ctrl.scrollEl.Valid() {
		scrollLB := ctrl.scrollEl.LayoutBounds()
		viewport = reordercore.Rect{X: 0, Y: 0, W: scrollLB.W, H: scrollLB.H}
		listBounds = reordercore.Rect{
			X: listLB.X - scrollLB.X,
			Y: listLB.Y - scrollLB.Y,
			W: listLB.W,
			H: listLB.H,
		}
		return viewport, listBounds
	}
	// External Options.Scroll: use listEl.Shown() which reports the exact clipped
	// viewport rectangle in list-local coordinates regardless of sibling content.
	if shown := ctrl.listEl.Shown(); shown.W > 0 && shown.H > 0 {
		viewport = reordercore.Rect{X: shown.X, Y: shown.Y, W: shown.W, H: shown.H}
		listBounds = reordercore.Rect{X: 0, Y: 0, W: listLB.W, H: listLB.H}
		return viewport, listBounds
	}
	sy := ui.Untrack(scroll.Y)
	maxY := ui.Untrack(scroll.MaxY)
	winSz := ctrl.winSize.Peek()
	vpH := listLB.H - maxY
	if vpH <= 0 || vpH > winSz.Height {
		vpH = max(float32(0), min(winSz.Height, listLB.H))
	}
	viewport = reordercore.Rect{X: 0, Y: 0, W: listLB.W, H: vpH}
	listBounds = reordercore.Rect{X: 0, Y: -sy, W: listLB.W, H: listLB.H}
	return viewport, listBounds
}

func (ctrl *listController) stopAutoScroll() {
	if ctrl.autoScrollCancel != nil {
		ctrl.autoScrollCancel()
		ctrl.autoScrollCancel = nil
	}
}

func (ctrl *listController) detectHostPermutationFLIP() {
	st := ctrl.curState
	if st == nil || !ctrl.listEl.Valid() {
		return
	}
	snap := ctrl.snap
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
	var isHeader func(int) bool
	if snap.config.grouped && snap.config.layout != nil {
		layout := snap.config.layout
		isHeader = func(i int) bool { return layout.IsHeader(i) }
	}
	seeded := reordercore.DetectHostPermutationFLIP(
		&st.drag,
		&st.identity,
		itemSlice(snap.items),
		ctrl.listLocalBounds(),
		func(i int) reordercore.Rect { return ctrl.rowLocalBounds(i) },
		ctrl.idsValid,
		ctrl.curReduced || !ctrl.canAnimateNow(),
		ctrl.curDisabled,
		topPad,
		gap,
		ctrl.opts.Compact,
		isHeader,
	)
	if seeded {
		ctrl.launchSettleAnimations()
	}
}

func (ctrl *listController) handleKeyboardMove(itemID string, dir reordercore.KeyMoveDir) bool {
	if !ctrl.alive {
		return false
	}
	st := ctrl.curState
	if st == nil {
		return false
	}
	if !ctrl.checkAvailableSync() {
		return false
	}
	ctrl.refreshSnapshot()
	if !ctrl.canReorder {
		return false
	}
	snap := ctrl.snap
	keyFrom := reordercore.ItemIndexByID(itemSlice(snap.items), itemID)
	if keyFrom < 0 || snap.items[keyFrom].Disabled || !snap.config.movableAt(keyFrom) {
		return false
	}
	if st.focus.KeyboardFocusID != itemID {
		st.focus.KeyboardFocusID = itemID
		ctrl.syncVisualState()
		ctrl.repaintAllRows()
	}
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
	var isHeader func(int) bool
	if snap.config.grouped && snap.config.layout != nil {
		layout := snap.config.layout
		isHeader = func(i int) bool { return layout.IsHeader(i) }
	}
	var ordinalFn func(int) int
	if snap.config.ordinal != nil {
		ord := snap.config.ordinal
		ordinalFn = func(i int) int { return ord(i, false, -1, -1) }
	}
	created := reordercore.BeginKeyboardMove(
		&st.drag,
		itemSlice(snap.items),
		keyFrom,
		dir,
		snap.config.allowMove,
		snap.config.gestureIDs(st),
		ctrl.listLocalBounds(),
		func(i int) reordercore.Rect { return ctrl.rowLocalBounds(i) },
		topPad,
		gap,
		ctrl.curReduced || !ctrl.canAnimateNow(),
		ctrl.opts.HideNumbers,
		isHeader,
		ordinalFn,
	)
	if created {
		ctrl.scheduleCommitDelivery()
		ctrl.notifyDragState()
	}
	return true
}
