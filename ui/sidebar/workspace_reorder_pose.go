package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func workspaceLiftedChrome(tok theme.Tokens, fullLift bool) (fill, border ui.Color, shadow theme.ShadowSpec) {
	fill, border, shadow = tok.Surface.Raised, tok.Selection.Border, tok.Shadow.Card
	if fullLift {
		fill, border, shadow = tok.Surface.Overlay, tok.Selection.Mark, tok.Shadow.Floating
	}
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Hover
	}
	return fill, border, shadow
}

func workspaceStyleLiftedUnit(tok theme.Tokens, unit, headerRow ui.Element, isBlock, headerSelected, fullLift bool) {
	fill, border, shadow := workspaceLiftedChrome(tok, fullLift)
	radius := tok.Radius.Control
	if isBlock {
		radius = tok.Radius.Panel
	}
	shadow.Apply(unit.Radius(radius).Background(fill))
	dark := tok.Mode == theme.AppearanceDark
	topHighlight := tok.Border.Hairline
	strokeW := theme.BorderWidthBase
	unit.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if dark && r.W > radius*2 {
			p.Fill(ui.Rect{
				X: r.X + radius,
				Y: r.Y + strokeW,
				W: r.W - radius*2,
				H: strokeW,
			}, topHighlight, 0)
		}
		p.Stroke(r, border, radius, strokeW)
	})
	if isBlock && headerRow.Valid() && headerRow.ID() != unit.ID() && !headerSelected {
		headerRow.Background(ui.Transparent)
	}
}

func workspaceClearDescendantSurfaces(frame *workspaceDragFrame, rows []ui.Element, scope workspaceDragScope, liftedID workspaceNodeID) {
	if frame.virtual || scope.kind == workspaceDragSession || len(rows) != len(frame.entries) {
		return
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		if e.nodeID == liftedID || e.selected {
			continue
		}
		if scope.containsNode(liftedID, e.nodeID) && rows[i].Valid() {
			rows[i].Background(ui.Transparent)
		}
	}
}

func workspaceStyleDropGlow(tok theme.Tokens, unit ui.Element, isBlock, focusVisible bool) {
	if focusVisible || !unit.Valid() {
		return
	}
	border := tok.Selection.Mark
	radius := tok.Radius.Control
	if isBlock {
		radius = tok.Radius.Panel
	}
	strokeW := theme.BorderWidthBase
	unit.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, border, radius, strokeW)
	})
}

func paintWorkspaceLandingWell(
	treeRoot ui.Element,
	tok theme.Tokens,
	slots *workspaceSlotModel,
	activeIdx, targetIdx int,
	isBlock, rtl bool,
) {
	activeSlot := slots.slotAt(activeIdx)
	landX := activeSlot.x
	landY := slots.landingY(activeIdx, targetIdx)
	landW := activeSlot.w
	landH := activeSlot.h
	fill := tok.Surface.Inset
	rim := tok.Selection.Border
	mark := tok.Selection.Mark
	const inset = float32(1)
	radius := tok.Radius.Control
	if isBlock {
		radius = theme.NestedRadius(tok.Radius.Panel, inset)
	}
	strokeW := theme.BorderWidthBase
	treeRoot.Draw(func(p *ui.Painter, r ui.Rect) {
		w := landW
		if w <= 0 {
			w = r.W
		}
		if w <= 12 || landH <= 12 {
			return
		}
		well := ui.Rect{
			X: r.X + landX + inset,
			Y: r.Y + landY + inset,
			W: w - inset*2,
			H: landH - inset*2,
		}
		p.Fill(well, fill, radius)
		p.Stroke(well, rim, radius, strokeW)
		rail := ui.Rect{
			X: well.X + 4,
			Y: well.Y + 6,
			W: 2.5,
			H: max(float32(6), well.H-12),
		}
		if rtl {
			rail.X = well.X + well.W - 4 - rail.W
		}
		p.Fill(rail, mark, 1.25)
	})
}

func elevateWorkspaceAncestors(frame *workspaceDragFrame, units []ui.Element, scope workspaceDragScope, z int) {
	if frame.virtual || scope.kind == workspaceDragProject || len(units) != len(frame.entries) {
		return
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		if e.kind == workspaceDragProject && e.projectID == scope.projectID {
			units[i].ZIndex(z)
		} else if scope.kind == workspaceDragSession && scope.hasWorktree && scope.worktreeID != "" &&
			e.kind == workspaceDragWorktree && e.projectID == scope.projectID && e.worktreeID == scope.worktreeID {
			units[i].ZIndex(z)
		}
	}
}

func applyWorkspaceDragPoses(
	c *ui.Context,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	treeRoot ui.Element,
	tok theme.Tokens,
	rtl, reduced bool,
	visualActive bool,
	activeScope workspaceDragScope,
	activeID workspaceNodeID,
	activeIdx, targetIdx int,
	slots *workspaceSlotModel,
	visY float32,
) {
	if visualActive && activeIdx >= 0 && activeIdx < slots.len() {
		applyWorkspaceActiveDragPoses(c, frame, rows, units, treeRoot, tok, rtl, reduced, activeScope, activeID, activeIdx, targetIdx, slots, visY)
		return
	}
	applyWorkspaceSettleAndPreLiftPoses(c, frame, rows, units, tok, reduced)
}

func applyWorkspaceActiveDragPoses(
	c *ui.Context,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	treeRoot ui.Element,
	tok theme.Tokens,
	rtl, reduced bool,
	activeScope workspaceDragScope,
	activeID workspaceNodeID,
	activeIdx, targetIdx int,
	slots *workspaceSlotModel,
	visY float32,
) {
	d := frame.state
	activeSlot := slots.slotAt(activeIdx)
	dragOffsetY := visY - activeSlot.y
	isBlock := activeScope.kind != workspaceDragSession
	step := activeSlot.h + workspaceSlotGap(activeScope.kind)

	elevateWorkspaceAncestors(frame, units, activeScope, 15)
	seedNeighborsNow := !reduced && !d.neighborPoseSeeded
	if seedNeighborsNow {
		d.neighborPoseSeeded = true
		c.Invalidate()
	}

	if !frame.virtual {
		for i := range frame.entries {
			e := &frame.entries[i]
			if !activeScope.matchesSibling(e) {
				continue
			}
			idx := activeScope.slotIndexOf(e)
			if idx < 0 || idx >= slots.len() {
				continue
			}
			if idx == activeIdx {
				units[i].Translate(0, dragOffsetY).ZIndex(20).Cursor(ui.CursorGrabbing)
				rows[i].Cursor(ui.CursorGrabbing)
				workspaceStyleLiftedUnit(tok, units[i], rows[i], isBlock, e.selected, true)
				if isBlock && tok.Mode == theme.AppearanceBlack {
					workspaceClearDescendantSurfaces(frame, rows, activeScope, activeID)
				}
				continue
			}
			shift := draggeom.NeighborShift(idx, activeIdx, targetIdx, step)
			if reduced {
				if shift != 0 {
					units[i].Translate(0, shift)
				}
			} else if seedNeighborsNow {
				units[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
			} else {
				units[i].AnimatePose(ui.Pose{Y: shift}, workspaceNeighborSpring)
			}
		}
	} else {
		multiRowDragged := isBlock && activeSlot.h > activeSlot.headH+1
		liftedFill, liftedBorder, _ := workspaceLiftedChrome(tok, true)
		for i := range frame.entries {
			e := &frame.entries[i]
			if _, ok := activeScope.virtualUnitID(e); !ok {
				continue
			}
			idx := activeScope.slotIndexOf(e)
			if idx < 0 || idx >= slots.len() {
				continue
			}
			if idx == activeIdx {
				rows[i].Translate(0, dragOffsetY).ZIndex(20).Cursor(ui.CursorGrabbing)
				if !multiRowDragged {
					workspaceStyleLiftedUnit(tok, rows[i], rows[i], isBlock, e.selected, true)
				} else if !e.selected {
					rows[i].Background(liftedFill)
				}
				continue
			}
			shift := draggeom.NeighborShift(idx, activeIdx, targetIdx, step)
			if reduced {
				if shift != 0 {
					rows[i].Translate(0, shift)
				}
			} else if seedNeighborsNow {
				rows[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
			} else {
				rows[i].AnimatePose(ui.Pose{Y: shift}, workspaceNeighborSpring)
			}
		}
		if multiRowDragged {
			frameX := activeSlot.x
			frameW := activeSlot.w
			frameY := visY
			frameH := activeSlot.h
			radius := tok.Radius.Panel
			strokeW := theme.BorderWidthBase
			treeRoot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				w := frameW
				if w <= 0 {
					w = r.W
				}
				if w <= 8 || frameH <= 8 {
					return
				}
				p.Stroke(ui.Rect{X: r.X + frameX, Y: r.Y + frameY, W: w, H: frameH}, liftedBorder, radius, strokeW)
			})
		}
	}

	paintWorkspaceLandingWell(treeRoot, tok, slots, activeIdx, targetIdx, isBlock, rtl)
}

func applyWorkspaceSettleAndPreLiftPoses(
	c *ui.Context,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	tok theme.Tokens,
	reduced bool,
) {
	d := frame.state

	var preLiftID workspaceNodeID
	if d.pressID.valid() && d.preLifted && !d.canceled && !d.lifted {
		preLiftID = d.pressID
	}

	var dropGlowID workspaceNodeID
	if d.dropGlowID.valid() {
		now := c.Now()
		if !reduced && now.Before(d.dropGlowUntil) {
			dropGlowID = d.dropGlowID
			c.After(d.dropGlowUntil.Sub(now) + workspaceDragTickPad)
		} else {
			d.dropGlowID = workspaceNodeID{}
			d.dropGlowUntil = time.Time{}
		}
	}

	if reduced {
		if preLiftID.valid() {
			applyWorkspacePreLift(frame, rows, units, tok, d.scope, preLiftID)
		}
		d.clearSettles()
		return
	}

	if preLiftID.valid() {
		applyWorkspacePreLift(frame, rows, units, tok, d.scope, preLiftID)
	}

	// While a draggable row is pressed prior to lift, seed its siblings' poses
	// at zero so the very first drag frame springs smoothly from 0 -> shift.
	if d.pressID.valid() && !d.canceled && !d.lifted && frame.collectAll {
		if !d.returningActive || d.returningScope != d.scope {
			seedWorkspaceNeighborPoses(frame, rows, units, d.scope, d.pressID, d.settles)
		}
		d.neighborPoseSeeded = true
	}

	if !d.returningActive && len(d.settles) == 0 && !dropGlowID.valid() {
		d.skipNeighborPose = false
		return
	}

	returnSpring := workspaceNeighborSpring
	if d.settleDeclined {
		returnSpring = workspaceDeclineSpring
	}

	needInvalidate := false
	justLaunched := false
	anyTransitioning := false
	retScope := d.returningScope

	if d.settlingPrimaryID.valid() || len(d.settles) > 0 {
		elevateWorkspaceAncestors(frame, units, retScope, 12)
	}

	// Track which settle entries were consumed this frame so virtualized multi-row
	// units apply the same stage to every mounted row belonging to that unit.
	type settleAction struct {
		mode     uint8 // 0=none, 1=break, 2=seed, 3=launch
		residual float32
		anim     ui.Animation
		primary  bool
	}
	var actions map[workspaceNodeID]settleAction
	if len(d.settles) > 0 {
		actions = make(map[workspaceNodeID]settleAction, len(d.settles))
		for id, sp := range d.settles {
			if id == preLiftID {
				continue
			}
			anim := workspaceNeighborSpring
			if sp.primary {
				anim = workspaceSettleSpring
				if sp.velocity != 0 {
					anim.Spring.Velocity = sp.velocity
				}
			}
			if sp.declined {
				anim = workspaceDeclineSpring
			}
			switch {
			case sp.needBreak:
				actions[id] = settleAction{mode: 1, residual: sp.residual, anim: anim, primary: sp.primary}
				sp.needBreak = false
				d.settles[id] = sp
				needInvalidate = true
			case !sp.seeded:
				actions[id] = settleAction{mode: 2, residual: sp.residual, anim: anim, primary: sp.primary}
				sp.seeded = true
				d.settles[id] = sp
				needInvalidate = true
			default:
				actions[id] = settleAction{mode: 3, anim: anim, primary: sp.primary}
				delete(d.settles, id)
				justLaunched = true
			}
		}
		if len(d.settles) == 0 {
			d.settleDeclined = false
		}
	}

	for i := range frame.entries {
		e := &frame.entries[i]
		unitID := e.nodeID
		inScope := false
		if !frame.virtual {
			inScope = retScope.matchesSibling(e)
		} else {
			unitID, inScope = retScope.virtualUnitID(e)
		}

		if preLiftID.valid() && e.nodeID == preLiftID {
			if sp, ok := d.settles[unitID]; ok {
				units[i].Translate(0, sp.residual)
			}
			continue
		}

		if dropGlowID.valid() && e.nodeID == dropGlowID {
			workspaceStyleDropGlow(tok, units[i], e.kind != workspaceDragSession, e.focusVisible)
		}

		if !inScope {
			continue
		}

		target := units[i]
		if frame.virtual {
			target = rows[i]
		}
		if act, ok := actions[unitID]; ok {
			switch act.mode {
			case 1:
				if act.primary {
					target.ZIndex(8)
				}
				target.Translate(0, act.residual)
			case 2:
				if act.primary {
					target.ZIndex(8)
				}
				target.AnimatePose(ui.Pose{Y: act.residual}, act.anim)
			case 3:
				if act.primary {
					target.ZIndex(8)
				}
				target.AnimatePose(ui.Pose{}, act.anim)
			}
			continue
		}

		if d.skipNeighborPose {
			continue
		}
		if d.returningActive {
			if target.Transitioning() {
				anyTransitioning = true
				if unitID == d.settlingPrimaryID {
					target.ZIndex(8)
				}
			}
			target.AnimatePose(ui.Pose{}, returnSpring)
		}
	}

	if needInvalidate {
		c.Invalidate()
	}
	primed := d.returningPrimed
	d.returningPrimed = false
	d.skipNeighborPose = false
	if d.returningActive && len(d.settles) == 0 && !justLaunched && !primed && !anyTransitioning {
		d.returningActive = false
		d.settlingPrimaryID = workspaceNodeID{}
		d.settleDeclined = false
		clear(d.returningOffsets)
	}
}

func seedWorkspaceNeighborPoses(frame *workspaceDragFrame, rows, units []ui.Element, scope workspaceDragScope, pressID workspaceNodeID, settles map[workspaceNodeID]workspaceSettlePose) {
	for i := range frame.entries {
		e := &frame.entries[i]
		if !frame.virtual {
			if !scope.matchesSibling(e) || e.nodeID == pressID {
				continue
			}
			if _, settling := settles[e.nodeID]; settling {
				continue
			}
			units[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
			continue
		}
		unitID, ok := scope.virtualUnitID(e)
		if !ok || unitID == pressID {
			continue
		}
		if _, settling := settles[unitID]; settling {
			continue
		}
		rows[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
	}
}

func applyWorkspacePreLift(frame *workspaceDragFrame, rows, units []ui.Element, tok theme.Tokens, scope workspaceDragScope, preLiftID workspaceNodeID) {
	elevateWorkspaceAncestors(frame, units, scope, 15)
	isBlock := scope.kind != workspaceDragSession
	for i := range frame.entries {
		e := &frame.entries[i]
		if !frame.virtual {
			if e.nodeID != preLiftID {
				continue
			}
			units[i].ZIndex(10).Cursor(ui.CursorGrabbing)
			rows[i].Cursor(ui.CursorGrabbing)
			workspaceStyleLiftedUnit(tok, units[i], rows[i], isBlock, e.selected, false)
			if isBlock && tok.Mode == theme.AppearanceBlack {
				workspaceClearDescendantSurfaces(frame, rows, scope, preLiftID)
			}
			return
		}
		unitID, ok := scope.virtualUnitID(e)
		if !ok || unitID != preLiftID {
			continue
		}
		rows[i].ZIndex(10).Cursor(ui.CursorGrabbing)
		if e.nodeID == preLiftID {
			workspaceStyleLiftedUnit(tok, rows[i], rows[i], isBlock, e.selected, false)
		} else if !e.selected {
			fill, _, _ := workspaceLiftedChrome(tok, false)
			rows[i].Background(fill)
		}
	}
}
