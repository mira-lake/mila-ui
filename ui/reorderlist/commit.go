package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func hideDeliveryProbes(probes *[2]ui.Element) {
	for i := range probes {
		if probes[i].Valid() {
			probes[i].Hidden(true)
		}
	}
}

func pickDeliveryProbe(probes *[2]ui.Element, inView *[2]ui.Reader[bool]) (idx, valid int) {
	hideDeliveryProbes(probes)
	idx = -1
	for i := range probes {
		if !probes[i].Valid() {
			continue
		}
		valid++
		if idx < 0 && !inView[i].Peek() {
			idx = i
		}
	}
	return idx, valid
}

func (ctrl *listController) hideDeliveryProbes() {
	hideDeliveryProbes(&ctrl.deliveryProbes)
}

func (ctrl *listController) clearPendingDelivery() {
	ctrl.pendingCommit = nil
	ctrl.pendingCommitIdx = -1
	ctrl.hideDeliveryProbes()
}

func (ctrl *listController) scheduleCommitDelivery() {
	c := ctrl.ctx()
	if !ctrl.alive || c == nil {
		return
	}
	st := ctrl.curState
	if st == nil || st.drag.Commit == nil {
		return
	}
	commit := st.drag.Commit
	if ctrl.pendingCommit == commit {
		return
	}
	idx, validProbes := pickDeliveryProbe(&ctrl.deliveryProbes, &ctrl.deliveryInView)
	if !ctrl.rootEl.Valid() || validProbes == 0 {
		ctrl.clearPendingDelivery()
		st.drag.Commit = nil
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
		ctrl.notifyDragState()
		return
	}
	if idx < 0 {
		// Both ping-pong probes are still marked in-view from a same-frame
		// hide; retry after the frame clears their visibility state.
		if ctrl.deliverRetryQueued {
			return
		}
		ctrl.deliverRetryQueued = true
		c.Post(func() {
			ctrl.deliverRetryQueued = false
			if !ctrl.alive || st.drag.Commit != commit {
				return
			}
			ctrl.scheduleCommitDelivery()
		})
		return
	}
	ctrl.pendingCommit = commit
	ctrl.pendingCommitIdx = idx
	ctrl.deliveryProbes[idx].Hidden(false)
}

func (ctrl *listController) onDeliveryProbeVisible(idx int) {
	if !ctrl.alive || ctrl.pendingCommit == nil || ctrl.pendingCommitIdx != idx {
		return
	}
	commit := ctrl.pendingCommit
	ctrl.pendingCommit = nil
	ctrl.pendingCommitIdx = -1
	ctrl.tryDeliverPendingCommit(commit)
}

func (ctrl *listController) tryDeliverPendingCommit(p *reordercore.MoveCommit) {
	st := ctrl.curState
	if st == nil || p == nil || st.drag.Commit != p || p.Phase == reordercore.PhaseDelivered {
		return
	}
	// Delivery runs inside the commit watch, where ui.Flush has no effect.
	// Host writes made here settle with the surrounding reactive batch.
	ctrl.refreshSnapshot()
	if !ctrl.alive || st.drag.Commit != p {
		return
	}

	available := ctrl.checkAvailableSync()
	snap := ctrl.snap
	movableAt := func(i int) bool { return snap.config.movableAt(i) }
	valid := available && ctrl.canReorder && reordercore.CommitValidFor(p, itemSlice(snap.items), movableAt, snap.config.matchSnapshot)
	if !available || !valid || snap.onReorder == nil {
		st.drag.Commit = nil
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
		ctrl.notifyDragState()
		return
	}

	// Advance commit through layout-verified ready state for TryDeliverCommit.
	p.Phase = reordercore.PhaseReady
	var canMove func(reordercore.Move) bool
	if ctrl.opts.CanMove != nil && !ctrl.grouped {
		canMove = func(m reordercore.Move) bool {
			return ctrl.opts.CanMove(fromCoreMove(m))
		}
	}
	needsRefresh := st.drag.TryDeliverCommit(p, available, valid, canMove, func(m reordercore.Move) {
		// Reveal with an empty ID explicitly cancels scrolling.
		ctrl.deliveryRevealSeq = st.revealSeq
		snap.onReorder(fromCoreMove(m))
	})
	if !needsRefresh {
		st.drag.Commit = nil
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
		ctrl.notifyDragState()
		return
	}
	// If the host policy canceled inside CanMove / DeliverGroupMove, clear cleanly.
	if st.drag.Commit == nil {
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
		ctrl.notifyDragState()
		return
	}
	ctrl.refreshSnapshot()
}

func (ctrl *listController) reconcileAfterDelivery() {
	c := ctrl.ctx()
	st := ctrl.curState
	if c == nil || st == nil || st.drag.Commit == nil || st.drag.Commit.Phase != reordercore.PhaseDelivered {
		return
	}
	snap := ctrl.snap
	var isHeader func(int) bool
	if snap.config.grouped && snap.config.layout != nil {
		layout := snap.config.layout
		isHeader = func(i int) bool { return layout.IsHeader(i) }
	}
	movableAt := func(i int) bool { return snap.config.movableAt(i) }
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(ctrl.opts.Surface))
	res := reordercore.ReconcileCommit(
		&st.drag,
		&st.identity,
		itemSlice(snap.items),
		ctrl.canReorder,
		ctrl.curReduced,
		movableAt,
		snap.config.matchSnapshot,
		topPad,
		gap,
		ctrl.opts.Compact,
		isHeader,
		c.Now(),
		dropGlowHold,
	)

	switch res.Outcome {
	case reordercore.ReconcileDeclined, reordercore.ReconcileAccepted:
		ctrl.clearLandingWell()
		// The host may have requested a different grip or scroll target
		// while accepting the move.
		if res.FocusID != "" && st.focus.PendingFocusID == "" {
			st.focus.PendingFocusID = res.FocusID
			ctrl.pendingFocusIsRestore = true
		}
		if res.Reveal && st.focus.RevealID == "" && ctrl.deliveryRevealSeq == st.revealSeq {
			st.focus.RevealID = st.focus.PendingFocusID
		}
		if res.Outcome == reordercore.ReconcileAccepted {
			position, total := res.MovedTo+1, len(snap.items)
			if snap.config.position != nil {
				position, total = snap.config.position(res.MovedTo, false, -1, -1)
			}
			title := snap.items[res.MovedTo].Title
			if title == "" {
				title = i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListUntitled", map[string]any{"position": position})
			}
			c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListMoved", map[string]any{
				"title": title, "position": position, "total": total,
			}))
		}
		ctrl.launchSettleAnimationsDeferred(res.Outcome == reordercore.ReconcileAccepted)
		ctrl.scheduleDropGlowTimer()
	case reordercore.ReconcileDone, reordercore.ReconcileCleared:
		ctrl.clearDragVisualAndPoses(false)
	}
	ctrl.syncVisualState()
	ctrl.consumePendingFocusAndReveal()
	ctrl.notifyDragState()
}

func (ctrl *listController) scheduleDropGlowTimer() {
	ctrl.stopDropGlowTimer()
	c := ctrl.ctx()
	st := ctrl.curState
	if c == nil || st == nil || st.drag.DropGlowID == "" {
		return
	}
	if !ctrl.canAnimateNow() {
		st.drag.DropGlowID = ""
		st.drag.DropGlowUntil = c.Now()
		return
	}
	wait := st.drag.DropGlowUntil.Sub(c.Now())
	if wait <= 0 {
		st.drag.DropGlowID = ""
		return
	}
	ctrl.dropGlowCancel = c.After(wait+dragmotion.TimerTickPad, func() {
		ctrl.dropGlowCancel = nil
		if !ctrl.alive {
			return
		}
		if st.drag.DropGlowID != "" {
			st.drag.DropGlowID = ""
			ctrl.syncVisualState()
			ctrl.repaintAllRows()
		}
	})
}

func (ctrl *listController) stopDropGlowTimer() {
	if ctrl.dropGlowCancel != nil {
		ctrl.dropGlowCancel()
		ctrl.dropGlowCancel = nil
	}
}
