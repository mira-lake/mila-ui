package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func workspaceLiftedChrome(tok theme.Tokens, fullLift bool) (fill, border ui.Color, shadow theme.ShadowSpec) {
	fill, border, shadow = tok.Surface.Raised, tok.Selection.Border, tok.Shadow.Card
	if fullLift {
		fill, border, shadow = tok.Surface.Overlay, tok.Selection.Mark, tok.Shadow.Floating
	}
	if tok.Traits.FlatRestingSurfaces {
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

func workspaceClearDescendantSurfaces(frame *workspaceDragFrame, rows []ui.Element, scope sidebarcore.DragScope, liftedID sidebarcore.NodeID) {
	if frame.virtual || scope.Kind == sidebarcore.NodeSession || len(rows) != len(frame.entries) {
		return
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		if e.nodeID == liftedID || e.selected {
			continue
		}
		if scope.ContainsNode(liftedID, e.nodeID) && rows[i].Valid() {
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
	slots *sidebarcore.SlotModel,
	activeIdx, targetIdx int,
	isBlock, rtl bool,
) {
	activeSlot := slots.SlotAt(activeIdx)
	landX := activeSlot.X
	landY := slots.LandingY(activeIdx, targetIdx)
	landW := activeSlot.W
	landH := activeSlot.H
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

func elevateWorkspaceAncestors(frame *workspaceDragFrame, units []ui.Element, scope sidebarcore.DragScope, z int) {
	if frame.virtual || scope.Kind == sidebarcore.NodeProject || len(units) != len(frame.entries) {
		return
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		if e.kind == sidebarcore.NodeProject && e.projectID == scope.ProjectID {
			units[i].ZIndex(z)
		} else if scope.Kind == sidebarcore.NodeSession && scope.HasWorktree && scope.WorktreeID != "" &&
			e.kind == sidebarcore.NodeWorktree && e.projectID == scope.ProjectID && e.worktreeID == scope.WorktreeID {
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
	activeScope sidebarcore.DragScope,
	activeID sidebarcore.NodeID,
	activeIdx, targetIdx int,
	slots *sidebarcore.SlotModel,
	visY float32,
) {
	if visualActive && activeIdx >= 0 && activeIdx < slots.Len() {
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
	activeScope sidebarcore.DragScope,
	activeID sidebarcore.NodeID,
	activeIdx, targetIdx int,
	slots *sidebarcore.SlotModel,
	visY float32,
) {
	d := frame.state
	activeSlot := slots.SlotAt(activeIdx)
	dragOffsetY := visY - activeSlot.Y
	isBlock := activeScope.Kind != sidebarcore.NodeSession
	step := activeSlot.H + workspaceLayoutMetrics.SlotGap(activeScope.Kind)

	elevateWorkspaceAncestors(frame, units, activeScope, 15)
	seedNeighborsNow := !reduced && !d.neighborPoseSeeded
	if seedNeighborsNow {
		d.neighborPoseSeeded = true
		c.Invalidate()
	}

	if !frame.virtual {
		for i := range frame.entries {
			e := &frame.entries[i]
			if !activeScope.MatchesSibling(e.kind, e.projectID, e.worktreeID, e.hasWorktree) {
				continue
			}
			idx := activeScope.SlotIndex(e.kind, e.projectID, e.worktreeID, e.hasWorktree, e.projectIdx, e.worktreeIdx, e.sessionIdx)
			if idx < 0 || idx >= slots.Len() {
				continue
			}
			if idx == activeIdx {
				units[i].Translate(0, dragOffsetY).ZIndex(20).Cursor(ui.CursorGrabbing)
				rows[i].Cursor(ui.CursorGrabbing)
				workspaceStyleLiftedUnit(tok, units[i], rows[i], isBlock, e.selected, true)
				if isBlock && tok.Traits.FlatRestingSurfaces {
					workspaceClearDescendantSurfaces(frame, rows, activeScope, activeID)
				}
				continue
			}
			shift := sidebarcore.NeighborShift(idx, activeIdx, targetIdx, step)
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
		multiRowDragged := isBlock && activeSlot.H > activeSlot.HeadH+1
		liftedFill, liftedBorder, _ := workspaceLiftedChrome(tok, true)
		for i := range frame.entries {
			e := &frame.entries[i]
			if _, ok := activeScope.VirtualUnitID(e.kind, e.nodeID, e.projectID, e.worktreeID, e.hasWorktree); !ok {
				continue
			}
			idx := activeScope.SlotIndex(e.kind, e.projectID, e.worktreeID, e.hasWorktree, e.projectIdx, e.worktreeIdx, e.sessionIdx)
			if idx < 0 || idx >= slots.Len() {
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
			shift := sidebarcore.NeighborShift(idx, activeIdx, targetIdx, step)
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
			frameX := activeSlot.X
			frameW := activeSlot.W
			frameY := visY
			frameH := activeSlot.H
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

	var preLiftID sidebarcore.NodeID
	if d.pressID.Valid() && d.preLifted && !d.canceled && !d.lifted {
		preLiftID = d.pressID
	}

	var dropGlowID sidebarcore.NodeID
	if d.dropGlowID.Valid() {
		now := c.Now()
		if !reduced && now.Before(d.dropGlowUntil) {
			dropGlowID = d.dropGlowID
			c.After(d.dropGlowUntil.Sub(now) + workspaceDragTickPad)
		} else {
			d.dropGlowID = sidebarcore.NodeID{}
			d.dropGlowUntil = time.Time{}
		}
	}

	if reduced {
		if preLiftID.Valid() {
			applyWorkspacePreLift(frame, rows, units, tok, d.scope, preLiftID)
		}
		d.clearSettles()
		return
	}

	if preLiftID.Valid() {
		applyWorkspacePreLift(frame, rows, units, tok, d.scope, preLiftID)
	}

	// While a draggable row is pressed prior to lift, seed its siblings' poses
	// at zero so the very first drag frame springs smoothly from 0 -> shift.
	if d.pressID.Valid() && !d.canceled && !d.lifted && frame.collectAll {
		if !d.returningActive || d.returningScope != d.scope {
			seedWorkspaceNeighborPoses(frame, rows, units, d.scope, d.pressID, d.settles)
		}
		d.neighborPoseSeeded = true
	}

	if !d.returningActive && len(d.settles) == 0 && !dropGlowID.Valid() {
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

	if d.settlingPrimaryID.Valid() || len(d.settles) > 0 {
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
	var actions map[sidebarcore.NodeID]settleAction
	if len(d.settles) > 0 {
		actions = make(map[sidebarcore.NodeID]settleAction, len(d.settles))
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
			inScope = retScope.MatchesSibling(e.kind, e.projectID, e.worktreeID, e.hasWorktree)
		} else {
			unitID, inScope = retScope.VirtualUnitID(e.kind, e.nodeID, e.projectID, e.worktreeID, e.hasWorktree)
		}

		if preLiftID.Valid() && e.nodeID == preLiftID {
			if sp, ok := d.settles[unitID]; ok {
				units[i].Translate(0, sp.residual)
			}
			continue
		}

		if dropGlowID.Valid() && e.nodeID == dropGlowID {
			workspaceStyleDropGlow(tok, units[i], e.kind != sidebarcore.NodeSession, e.focusVisible)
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
		d.settlingPrimaryID = sidebarcore.NodeID{}
		d.settleDeclined = false
		clear(d.returningOffsets)
	}
}

func seedWorkspaceNeighborPoses(frame *workspaceDragFrame, rows, units []ui.Element, scope sidebarcore.DragScope, pressID sidebarcore.NodeID, settles map[sidebarcore.NodeID]workspaceSettlePose) {
	for i := range frame.entries {
		e := &frame.entries[i]
		if !frame.virtual {
			if !scope.MatchesSibling(e.kind, e.projectID, e.worktreeID, e.hasWorktree) || e.nodeID == pressID {
				continue
			}
			if _, settling := settles[e.nodeID]; settling {
				continue
			}
			units[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
			continue
		}
		unitID, ok := scope.VirtualUnitID(e.kind, e.nodeID, e.projectID, e.worktreeID, e.hasWorktree)
		if !ok || unitID == pressID {
			continue
		}
		if _, settling := settles[unitID]; settling {
			continue
		}
		rows[i].AnimatePose(ui.Pose{}, workspaceNeighborSpring)
	}
}

func applyWorkspacePreLift(frame *workspaceDragFrame, rows, units []ui.Element, tok theme.Tokens, scope sidebarcore.DragScope, preLiftID sidebarcore.NodeID) {
	elevateWorkspaceAncestors(frame, units, scope, 15)
	isBlock := scope.Kind != sidebarcore.NodeSession
	for i := range frame.entries {
		e := &frame.entries[i]
		if !frame.virtual {
			if e.nodeID != preLiftID {
				continue
			}
			units[i].ZIndex(10).Cursor(ui.CursorGrabbing)
			rows[i].Cursor(ui.CursorGrabbing)
			workspaceStyleLiftedUnit(tok, units[i], rows[i], isBlock, e.selected, false)
			if isBlock && tok.Traits.FlatRestingSurfaces {
				workspaceClearDescendantSurfaces(frame, rows, scope, preLiftID)
			}
			return
		}
		unitID, ok := scope.VirtualUnitID(e.kind, e.nodeID, e.projectID, e.worktreeID, e.hasWorktree)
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
