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

// pointerInputState tracks the currently captured pointer press for one active
// grip or row-body drag surface, translating MyGo 1.0 OnPointer events into
// pure reordercore.SourceSample values in list-local unscaled DIP coordinates.
type pointerInputState struct {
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
	if !ctrl.listEl.Valid() || i < 0 || i >= len(ctrl.snap.items) {
		return reordercore.Rect{}
	}
	rec := ctrl.rowAt(i)
	if rec == nil || !rec.rowEl.Valid() {
		return reordercore.Rect{}
	}
	lb := ctrl.listEl.LayoutBounds()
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
		// Flush latest reactive state/availability before starting a press.
		ui.Flush()
		if !ctrl.checkAvailableSync() || !ctrl.canReorder {
			return
		}
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), itemID)
		if idx < 0 || ctrl.snap.items[idx].Disabled || !ctrl.snap.config.movableAt(idx) {
			return
		}
		if fromSurface && ctrl.opts.DragHandle != HandleRow {
			return
		}
		if st.drag.Commit != nil {
			return
		}
		ctrl.stopSettleLoop()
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
		dx := lx - ctrl.ptr.lastLocalX
		dy := ly - ctrl.ptr.lastLocalY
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
			st.bump()
			return
		}
		if !ctrl.checkAvailableSync() {
			ctrl.ptr.reset()
			st.drag.Cancel()
			st.drag.ResetActive()
			st.pressScroll = nil
			ctrl.clearDragVisualAndPoses(false)
			st.bump()
			return
		}
		sample := reordercore.SourceSample{
			EndVelY: endVelY,
			Ended:   true,
			Clicked: insideSource,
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
	st.bump()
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

	res := reordercore.StepDrag(&st.drag, itemSlice(items), reordercore.DragEnv{
		CanReorder:    ctrl.canReorder,
		RootDisabled:  ctrl.curDisabled,
		Reduced:       ctrl.curReduced,
		AllowSurface:  ctrl.opts.DragHandle == HandleRow,
		ScrollChanged: scrollChanged,
		HasScroll:     scrollTarget != nil,
		TopPad:        topPad,
		Gap:           gap,
		ListBounds:    ctrl.listLocalBounds(),
		GestureIDs:    cfg.gestureIDs(st),
		MovableAt:     func(i int) bool { return cfg.movableAt(i) },
		PollRow: func(i int, _, _ bool) reordercore.RowSample {
			if i != activeRowIdx {
				return reordercore.RowSample{}
			}
			if fromSurface {
				return reordercore.RowSample{Surface: sample}
			}
			return reordercore.RowSample{Grip: sample}
		},
		PollActiveOnly: func(i int, _ bool) reordercore.SourceSample {
			if i == activeRowIdx {
				return sample
			}
			return reordercore.SourceSample{}
		},
		RowBounds: func(i int) reordercore.Rect { return ctrl.rowLocalBounds(i) },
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
			if ctrl.landingWell.Visible {
				ctrl.landingWell = reordercore.LandingWell{}
				if ctrl.listEl.Valid() {
					ctrl.listEl.Repaint()
				}
			}
			ctrl.launchSettleAnimations()
		} else {
			ctrl.applyRowPoses(res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, gap)
		}
	} else {
		ctrl.clearDragVisualAndPoses(true)
	}
	ctrl.syncVisualState()
	st.bump()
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
			ui.Flush()
			ctrl.refreshSnapshot(false)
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
			st.drag.UpdateLanding(idx, ctrl.ptr.lastLocalY, ctrl.snap.config.normalizeTarget, ctrl.snap.config.allowMove)
			_, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
			ctrl.applyRowPoses(true, st.drag.FromIndex, st.drag.ToIndex, st.drag.Slots, gap)
			ctrl.syncVisualState()
			st.bump()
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
	// External Options.Scroll: derive unscaled viewport span from list height and MaxY.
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
	ui.Flush()
	ctrl.refreshSnapshot(false)
	if !ctrl.checkAvailableSync() || !ctrl.canReorder {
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
		snap.config.ordinal,
	)
	if created {
		ctrl.scheduleCommitDelivery()
		st.bump()
	}
	return true
}
