package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

func sidebarRect(r ui.Rect) sidebarcore.Rect {
	return sidebarcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func workspaceUnitVisualTop(treeRoot, unit ui.Element, fallback float32) float32 {
	return sidebarcore.RectVisualTop(sidebarRect(treeRoot.Bounds()), sidebarRect(unit.Bounds()), fallback)
}

func workspaceComputeSlotModel(
	slotScratch *[]sidebarcore.DragSlot,
	overrideScratch *[]sidebarcore.SlotOverride,
	projects []WorkspaceProject,
	showWorktrees bool,
	scope sidebarcore.DragScope,
	treeRoot ui.Element,
	entries []workspaceDragEntry,
	virtual bool,
) sidebarcore.SlotModel {
	tb := sidebarRect(treeRoot.LayoutBounds())
	model := sidebarcore.ComputeAnalyticalSlots(
		slotScratch, workspaceTreeAdapter(projects), showWorktrees, scope, workspaceLayoutMetrics, tb.W,
	)
	return sidebarcore.CalibrateSlotModel(model, overrideScratch, tb, virtual, len(entries), func(i int) sidebarcore.SlotMeasureEntry {
		e := &entries[i]
		return sidebarcore.SlotMeasureEntry{
			Kind:        e.kind,
			ProjectID:   e.projectID,
			WorktreeID:  e.worktreeID,
			HasWorktree: e.hasWorktree,
			ItemID:      e.itemID,
			ProjectIdx:  e.projectIdx,
			WorktreeIdx: e.worktreeIdx,
			SessionIdx:  e.sessionIdx,
			RowBounds:   sidebarRect(e.rowBounds),
			UnitBounds:  sidebarRect(e.unitBounds),
		}
	})
}

func workspaceCaptureSiblingVisualYs(
	treeRoot ui.Element,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	scope sidebarcore.DragScope,
	slots *sidebarcore.SlotModel,
) map[sidebarcore.NodeID]workspaceCapturedVisualY {
	tb := treeRoot.Bounds()
	if tb.W <= 0 || len(units) != len(frame.entries) || len(rows) != len(frame.entries) {
		return nil
	}
	out := make(map[sidebarcore.NodeID]workspaceCapturedVisualY, 8)
	if !frame.virtual {
		for i := range frame.entries {
			e := &frame.entries[i]
			if !scope.MatchesSibling(e.kind, e.projectID, e.worktreeID, e.hasWorktree) || !units[i].Valid() {
				continue
			}
			ub := units[i].Bounds()
			if ub.H <= 0 {
				continue
			}
			idx := scope.SlotIndex(e.kind, e.projectID, e.worktreeID, e.hasWorktree, e.projectIdx, e.worktreeIdx, e.sessionIdx)
			if idx < 0 || idx >= slots.Len() {
				continue
			}
			out[e.nodeID] = workspaceCapturedVisualY{index: idx, y: ub.Y - tb.Y}
		}
		return out
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		unitID, ok := scope.VirtualUnitID(e.kind, e.nodeID, e.projectID, e.worktreeID, e.hasWorktree)
		if !ok || !rows[i].Valid() {
			continue
		}
		if _, exists := out[unitID]; exists {
			continue
		}
		rb := rows[i].Bounds()
		if rb.H <= 0 {
			continue
		}
		idx := scope.SlotIndex(e.kind, e.projectID, e.worktreeID, e.hasWorktree, e.projectIdx, e.worktreeIdx, e.sessionIdx)
		if idx < 0 || idx >= slots.Len() {
			continue
		}
		slot := slots.SlotAt(idx)
		rowOffset := e.staticY - slot.Y
		out[unitID] = workspaceCapturedVisualY{index: idx, y: (rb.Y - tb.Y) - rowOffset}
	}
	return out
}

func workspaceAppendVirtualDragRanges(
	ranges []sidebarcore.RowRange,
	dragFrame *workspaceDragFrame,
	treeRoot ui.Element,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	totalRows int,
	viewTop, viewBottom float32,
	reduced bool,
) []sidebarcore.RowRange {
	if dragFrame == nil || dragFrame.state == nil {
		return ranges
	}
	d := dragFrame.state
	tb := treeRoot.LayoutBounds()
	tree := workspaceTreeAdapter(projects)

	// Active lifted drag: predict current frame visY and targetIdx from pointer
	// position so mounted rows match stepWorkspaceDrag on the exact same frame.
	if dragFrame.enabled && d.lifted && !d.canceled && d.showWorktrees == o.ShowWorktrees &&
		d.virtual && workspaceDragCallbackActive(o, d.scope.Kind) {
		curIdx, eligible := sidebarcore.VerifySiblings(tree, treeDisabled, o.ShowWorktrees, d.scope, d.pressID.ItemID, d.siblingSnapshot)
		if eligible && curIdx >= 0 {
			model := sidebarcore.ComputeAnalyticalSlots(&d.slotScratch, tree, o.ShowWorktrees, d.scope, workspaceLayoutMetrics, tb.W)
			if model.Len() == len(d.siblingSnapshot) {
				visY := d.dragVisualY
				targetIdx := d.toIndex
				if tb.H > 0 {
					_, ptrY, _ := treeRoot.PointerPosition()
					visY = model.ClampDragVisualY(curIdx, ptrY, d.grabOffsetY)
					targetIdx = model.NearestLanding(curIdx, targetIdx, visY)
				}
				return sidebarcore.AppendActiveVirtualRanges(ranges, tree, o.ShowWorktrees, totalRows, &model, workspaceLayoutMetrics, curIdx, targetIdx, visY, viewTop, viewBottom)
			}
		}
	}

	// Pending commit awaiting committed-layout delivery or post-commit reconciliation still paints lifted pose.
	if p := d.pendingCommit; p != nil && p.showWorktrees == o.ShowWorktrees {
		return sidebarcore.AppendActiveVirtualRanges(ranges, tree, o.ShowWorktrees, totalRows, &p.slots, workspaceLayoutMetrics, p.fromIndex, p.toIndex, p.visualY, viewTop, viewBottom)
	}

	// Settling or returning units keep their displaced visible slices mounted.
	if !reduced && d.returningScope.Kind != sidebarcore.NodeNone && (len(d.settles) > 0 || (d.returningActive && len(d.returningOffsets) > 0)) {
		model := sidebarcore.ComputeAnalyticalSlots(&d.slotScratch, tree, o.ShowWorktrees, d.returningScope, workspaceLayoutMetrics, tb.W)
		if model.Len() > 0 {
			overscanPx := 2 * workspaceLayoutMetrics.SessionPitch()
			appendOffset := func(id sidebarcore.NodeID, offset float32) {
				if uimath.Abs32(offset) <= 1 {
					return
				}
				idx := sidebarcore.FindSlotIndex(tree, &model, id.ItemID)
				if idx < 0 || idx >= model.Len() {
					return
				}
				slot := model.SlotAt(idx)
				if s, e, ok := sidebarcore.SlotVisibleRowRange(
					tree, o.ShowWorktrees, d.returningScope.Kind, slot, workspaceLayoutMetrics,
					viewTop-offset-overscanPx, viewBottom-offset+overscanPx,
				); ok {
					ranges = sidebarcore.AddRowRange(ranges, s, e, totalRows)
				}
			}
			for id, sp := range d.settles {
				appendOffset(id, sp.residual)
			}
			if d.returningActive {
				for id, offset := range d.returningOffsets {
					if _, inSettles := d.settles[id]; !inSettles {
						appendOffset(id, offset)
					}
				}
			}
		}
	}
	return ranges
}
