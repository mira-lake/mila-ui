package reorderlist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func springForPose(kind reordercore.SpringKind, velocity float32) ui.Animation {
	switch kind {
	case reordercore.SpringSettle:
		anim := settleSpring
		if velocity != 0 {
			anim.Spring.Velocity = velocity
		}
		return anim
	case reordercore.SpringDecline:
		return declineSpring
	default:
		return neighborSpring
	}
}

// applyRowPoses translates reordercore.PlanRowPoses into pure-paint LivePose
// updates on each row's persistent *ui.Animated and updates the landing well.
func (ctrl *listController) applyRowPoses(
	visualActive bool,
	activeIdx, targetIdx int,
	slots []reordercore.RowSlot,
	gap float32,
) {
	st := ctrl.curState
	if st == nil {
		return
	}
	items := ctrl.snap.items
	canAnim := ctrl.canAnimateNow()
	effectiveReduced := ctrl.curReduced || !canAnim

	ctrl.itemsView = items
	frame := reordercore.PlanRowPoses(
		&st.drag,
		st.poseScratch,
		&ctrl.itemsView,
		visualActive,
		activeIdx,
		targetIdx,
		slots,
		gap,
		effectiveReduced,
		ctrl.c.Now(),
	)
	ctrl.itemsView = nil
	st.poseScratch = frame.Poses

	prevWell := ctrl.landingWell
	ctrl.landingWell = frame.LandingWell
	if ctrl.landingWell != prevWell && ctrl.listEl.Valid() {
		ctrl.listEl.Repaint()
	}

	if frame.VisualActive {
		for i, pose := range frame.Poses {
			rec := ctrl.rowAt(i)
			if rec == nil || rec.poseY == nil {
				continue
			}
			if pose.Lifted {
				rec.poseY.Jump(pose.OffsetY)
				continue
			}
			switch pose.Kind {
			case reordercore.PoseTranslate:
				paintutil.Snap(rec.poseY, pose.OffsetY)
			case reordercore.PoseAnimate:
				if effectiveReduced {
					paintutil.Snap(rec.poseY, pose.OffsetY)
				} else if rec.poseY.Target() != pose.OffsetY || ui.Untrack(rec.poseY.Settled) && rec.poseY.Peek() != pose.OffsetY {
					rec.poseY.Animate(pose.OffsetY, springForPose(pose.Spring, pose.Velocity))
				}
			default:
				paintutil.Snap(rec.poseY, 0)
			}
		}
		return
	}

	if frame.ReducedShortCircuit {
		for i := range items {
			rec := ctrl.rowAt(i)
			if rec != nil && rec.poseY != nil {
				paintutil.Snap(rec.poseY, 0)
			}
		}
		return
	}

	// Non-visual settle / return-home poses.
	for i, pose := range frame.Poses {
		rec := ctrl.rowAt(i)
		if rec == nil || rec.poseY == nil {
			continue
		}
		switch pose.Kind {
		case reordercore.PoseTranslate:
			rec.poseY.Jump(pose.OffsetY)
		case reordercore.PoseAnimate:
			if effectiveReduced {
				paintutil.Snap(rec.poseY, pose.OffsetY)
			} else if rec.poseY.Target() != pose.OffsetY || (ui.Untrack(rec.poseY.Settled) && rec.poseY.Peek() != pose.OffsetY) {
				rec.poseY.Animate(pose.OffsetY, springForPose(pose.Spring, pose.Velocity))
			}
		}
	}
}

type pendingSettle struct {
	rec         *rowRecord
	spring      ui.Animation
	residual    float32
	hasResidual bool
}

// launchSettleAnimations reads st.drag.Settles seeded by ReconcileCommit or
// DetectHostPermutationFLIP, jumps each settling row's LivePose Y to its
// residual at t=0, and starts its spring toward 0 on the launch frame's
// ui.OnFrame tick so Frame 1 renders cleanly at the residual (0 DIP pre-spring
// jump) while t=16ms begins gliding in lockstep with DisplayOrdinal.
func (ctrl *listController) launchSettleAnimations() {
	ctrl.launchSettleAnimationsDeferred(false)
}

func (ctrl *listController) launchSettleAnimationsDeferred(deferJump bool) {
	st := ctrl.curState
	if st == nil {
		return
	}
	ctrl.stopSettleLoop()
	if !ctrl.canAnimateNow() || ctrl.curReduced {
		st.drag.ClearSettles()
		ctrl.snapAllPosesToZero()
		return
	}

	var pending []pendingSettle
	needOrdHold := false
	for i, it := range ctrl.snap.items {
		rec := ctrl.rowAt(i)
		if rec == nil || rec.poseY == nil {
			continue
		}
		sp, ok := st.drag.Settles[it.ID]
		if !ok {
			if rec.poseY.Peek() != 0 || !ui.Untrack(rec.poseY.Settled) {
				spring := neighborSpring
				if st.drag.SettleDeclined {
					spring = declineSpring
				}
				pending = append(pending, pendingSettle{rec: rec, spring: spring})
			}
			continue
		}
		springKind := reordercore.SpringNeighbor
		vel := float32(0)
		if sp.Primary {
			springKind = reordercore.SpringSettle
			vel = sp.Velocity
		}
		if sp.Declined {
			springKind = reordercore.SpringDecline
			vel = 0
		}
		if deferJump {
			// Delivery ran after this frame's layout, so rows still hold their
			// pre-move LayoutBounds. Freeze the current pose until stepSettleLoop
			// runs right before the next frame's layout, pairing the FLIP residual
			// with the newly laid-out destination bounds without any 1-frame snap.
			rec.poseY.Stop()
			pending = append(pending, pendingSettle{
				rec:         rec,
				spring:      springForPose(springKind, vel),
				residual:    sp.Residual,
				hasResidual: true,
			})
		} else {
			// Clear any prior Jump velocity tracker before jumping to the FLIP
			// residual so only sp.Velocity (if any) seeds the spring.
			rec.poseY.Stop()
			rec.poseY.Jump(sp.Residual)
			pending = append(pending, pendingSettle{rec: rec, spring: springForPose(springKind, vel)})
		}

		if sp.FromOrd > 0 {
			needOrdHold = true
		} else {
			delete(st.drag.Settles, it.ID)
		}
	}
	if len(st.drag.Settles) == 0 {
		st.drag.SettleDeclined = false
	}

	if len(pending) == 0 && !needOrdHold {
		return
	}

	ctrl.pendingSettles = pending
	ctrl.settleNeedOrdHold = needOrdHold
	ctrl.settleStarted = false
	ctrl.settleGen = ctrl.stateGen
	ctrl.settleState = st
	if ctrl.settleLoop != nil {
		ctrl.settleLoop.Start()
	}
}

func (ctrl *listController) stepSettleLoop(_ ui.Frame) bool {
	st := ctrl.settleState
	if !ctrl.alive || ctrl.stateGen != ctrl.settleGen || ctrl.curState != st || st == nil {
		ctrl.clearSettlePending()
		return false
	}
	if !ctrl.canAnimateNow() || ctrl.curReduced {
		ctrl.clearSettlePending()
		st.drag.ClearSettles()
		ctrl.snapAllPosesToZero()
		return false
	}
	if !ctrl.settleStarted {
		ctrl.settleStarted = true
		pending := ctrl.pendingSettles
		ctrl.pendingSettles = nil
		for _, ps := range pending {
			if ps.rec != nil && ps.rec.poseY != nil {
				if ps.hasResidual {
					ps.rec.poseY.Stop()
					ps.rec.poseY.Jump(ps.residual)
				}
				ps.rec.poseY.Animate(0, ps.spring)
			}
		}
		if !ctrl.settleNeedOrdHold {
			ctrl.clearSettlePending()
			return false
		}
		return true
	}
	ctrl.clearSettlePending()
	st.drag.ClearSettles()
	ctrl.ordHoldRevSig.Set(ctrl.ordHoldRevSig.Peek() + 1)
	ctrl.syncVisualState()
	return false
}

func (ctrl *listController) clearSettlePending() {
	ctrl.pendingSettles = nil
	ctrl.settleNeedOrdHold = false
	ctrl.settleStarted = false
	ctrl.settleState = nil
}

func (ctrl *listController) stopSettleLoop() {
	ctrl.clearSettlePending()
	if ctrl.settleLoop != nil {
		ctrl.settleLoop.Stop()
	}
}

func (ctrl *listController) snapAllPosesToZero() {
	for _, rec := range ctrl.rows {
		if rec != nil && rec.poseY != nil {
			paintutil.Snap(rec.poseY, 0)
		}
	}
}

func (ctrl *listController) clearDragVisualAndPoses(snap bool) {
	ctrl.stopAutoScroll()
	ctrl.stopSettleLoop()
	if ctrl.landingWell.Visible {
		ctrl.landingWell = reordercore.LandingWell{}
		if ctrl.listEl.Valid() {
			ctrl.listEl.Repaint()
		}
	}
	st := ctrl.curState
	effectiveReduced := ctrl.curReduced || !ctrl.canAnimateNow() || snap
	for i := range ctrl.snap.items {
		rec := ctrl.rowAt(i)
		if rec == nil || rec.poseY == nil {
			continue
		}
		if effectiveReduced {
			paintutil.Snap(rec.poseY, 0)
			continue
		}
		if rec.poseY.Peek() != 0 || !ui.Untrack(rec.poseY.Settled) {
			spring := neighborSpring
			if st != nil && st.drag.SettleDeclined {
				spring = declineSpring
			}
			rec.poseY.Animate(0, spring)
		}
	}
	if snap && st != nil {
		st.drag.ClearSettles()
	}
}

func paintLandingWell(p *ui.Painter, r ui.Rect, wellSpec reordercore.LandingWell, tok *theme.Tokens, accent s.Color, flatSurface, rtl bool) {
	if !wellSpec.Visible {
		return
	}
	landX, landY, landW, landH := wellSpec.Rect.X, wellSpec.Rect.Y, wellSpec.Rect.W, wellSpec.Rect.H
	if landW <= 12 || landH <= 12 {
		return
	}
	selection := reorderSelection(tok, accent)
	fill := paintutil.Color(p.Theme(), tok.Surface.Inset)
	rim := paintutil.Color(p.Theme(), selection.Border)
	if wellSpec.Disallowed {
		rim = paintutil.Color(p.Theme(), tok.Status.Danger.Border)
	}
	const inset = float32(1)
	radius := theme.NestedRadius(tok.Radius.Panel, inset)
	if flatSurface {
		radius = tok.Radius.Control
	}
	well := ui.Rect{
		X: r.X + landX + inset,
		Y: r.Y + landY + inset,
		W: landW - inset*2,
		H: landH - inset*2,
	}
	p.Fill(well, fill, radius)
	p.Border(well, rim, 1, radius)
	if flatSurface && !wellSpec.Disallowed {
		rail := ui.Rect{
			X: well.X + 4,
			Y: well.Y + 6,
			W: 2.5,
			H: max(6, well.H-12),
		}
		if rtl {
			rail.X = well.X + well.W - 4 - rail.W
		}
		p.Fill(rail, paintutil.Color(p.Theme(), selection.Mark), 1.25)
	}
}
