package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const workspaceVirtualFallbackViewport float32 = 600

var workspaceMidSpacerKeys = [12]string{
	"virtual-mid-0", "virtual-mid-1", "virtual-mid-2", "virtual-mid-3",
	"virtual-mid-4", "virtual-mid-5", "virtual-mid-6", "virtual-mid-7",
	"virtual-mid-8", "virtual-mid-9", "virtual-mid-10", "virtual-mid-11",
}

func renderWorkspaceVirtualTree(
	c *ui.Context,
	treeRoot ui.Element,
	animation *workspaceMotionState,
	focus *workspaceFocusState,
	dragFrame *workspaceDragFrame,
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	reduced, shouldReveal bool,
	scrollState *ui.ScrollState,
	padTop, padBottom float32,
	treeFocusWithin bool,
	wantFocusKey sidebarcore.NodeID,
	wantFocusReveal bool,
	navMove sidebarcore.NavMove,
	prevFocusKey sidebarcore.NodeID,
	hadFocusWithin bool,
	pendingRowFocused *bool,
	recordProjectToggle func(projectID string, expanded bool),
	recordWorktreeToggle func(projectID, worktreeID string, expanded bool),
) {
	revealLookup := ""
	if shouldReveal && o.RevealID != "" {
		revealLookup = o.RevealID
	}
	var focusLookup sidebarcore.NodeID
	switch {
	case wantFocusKey.Valid():
		focusLookup = wantFocusKey
	case focus.pendingKey.Valid():
		focusLookup = focus.pendingKey
	case treeFocusWithin && focus.key.Valid():
		focusLookup = focus.key
	}
	var dragLookup sidebarcore.NodeID
	if dragFrame != nil && dragFrame.state != nil && dragFrame.state.pressID.Valid() {
		dragLookup = dragFrame.state.pressID
	}

	tree := workspaceTreeAdapter(projects)
	plan := sidebarcore.InspectVirtualTree(
		tree, treeDisabled, o.ShowWorktrees, workspaceLayoutMetrics,
		animation.nextOpen, revealLookup, focusLookup, dragLookup,
	)
	if plan.TotalRows == 0 {
		return
	}
	spotlight.jumpCount = plan.JumpCount
	spotlight.jumpTargets = plan.JumpTargets

	viewH := scrollState.Bounds(c).H
	if viewH <= 0 {
		viewH = workspaceVirtualFallbackViewport
	}
	maxScroll := max(float32(0), padTop+plan.TotalH+padBottom-viewH)
	curScrollY := max(float32(0), min(scrollState.Y, maxScroll))

	predictFocusScroll := wantFocusReveal || (focus.pendingKey.Valid() && focus.pendingReveal)
	if shouldReveal && plan.RevealFound {
		curScrollY = sidebarcore.PredictScrollNearest(curScrollY, padTop+plan.RevealY, padTop+plan.RevealBottom, viewH, maxScroll)
	} else if predictFocusScroll && plan.FocusFound {
		curScrollY = sidebarcore.PredictScrollNearest(curScrollY, padTop+plan.FocusY, padTop+plan.FocusBottom, viewH, maxScroll)
	}

	viewTop := curScrollY - padTop
	viewBottom := curScrollY + viewH - padTop
	startRow, endRow := sidebarcore.VirtualWindowRange(tree, o.ShowWorktrees, plan.TotalRows, workspaceLayoutMetrics, viewTop, viewBottom)

	var rangeBuf [16]sidebarcore.RowRange
	ranges := sidebarcore.AddRowRange(rangeBuf[:0], startRow, endRow, plan.TotalRows)
	if focusLookup.Valid() && plan.FocusFound {
		ranges = sidebarcore.AddRowRange(ranges, plan.FocusRowIdx, plan.FocusRowIdx+1, plan.TotalRows)
	}
	if shouldReveal && plan.RevealFound {
		ranges = sidebarcore.AddRowRange(ranges, plan.RevealRowIdx, plan.RevealRowIdx+1, plan.TotalRows)
	}
	if dragLookup.Valid() && plan.DragFound {
		ranges = sidebarcore.AddRowRange(ranges, plan.DragRowIdx, plan.DragRowIdx+1, plan.TotalRows)
	}
	ranges = workspaceAppendVirtualDragRanges(ranges, dragFrame, treeRoot, projects, treeDisabled, o, plan.TotalRows, viewTop, viewBottom, reduced)

	var mountedBuf [96]sidebarcore.VirtualRowRef
	mounted := sidebarcore.CollectVirtualRows(
		mountedBuf[:0], tree, treeDisabled, o.ShowWorktrees, o.HideWorktreeNodes, o.HideWorktreeGuides,
		workspaceLayoutMetrics, &plan, ranges,
	)
	if len(mounted) == 0 {
		return
	}

	// Leading spacer before first mounted row.
	if first := mounted[0]; first.RowIdx > 0 {
		leadH := first.Y - first.TopMargin - theme.SpaceHairline
		if leadH > 0 {
			ui.Box(c.Key("virtual-lead")).FillWidth().Height(leadH).Shrink(0).AccessHidden(true)
		}
	}

	midSpacerCount := 0
	for i := range mounted {
		r := mounted[i]
		if i > 0 {
			prev := mounted[i-1]
			if r.RowIdx > prev.RowIdx+1 {
				midH := r.Y - r.TopMargin - prev.Bottom - 2*theme.SpaceHairline
				if midH > 0 {
					var key string
					if midSpacerCount < len(workspaceMidSpacerKeys) {
						key = workspaceMidSpacerKeys[midSpacerCount]
					} else {
						key = "virtual-mid-" + strconv.Itoa(midSpacerCount)
					}
					midSpacerCount++
					ui.Box(c.Key(key)).FillWidth().Height(midH).Shrink(0).AccessHidden(true)
				}
			}
		}

		proj := &projects[r.PI]
		var wt *WorkspaceWorktree
		if r.WI >= 0 {
			wt = &proj.Worktrees[r.WI]
		}
		var parentKey sidebarcore.NodeID
		switch r.Kind {
		case sidebarcore.NodeWorktree:
			parentKey = sidebarcore.ProjectNodeID(proj.ID)
		case sidebarcore.NodeSession:
			if o.ShowWorktrees && wt != nil {
				parentKey = sidebarcore.WorktreeNodeID(proj.ID, wt.ID)
			} else {
				parentKey = sidebarcore.ProjectNodeID(proj.ID)
			}
		}

		rb := workspaceRowBuild{
			virtual:              true,
			navPos:               r.NavPos,
			totalNavigable:       plan.TotalNavigable,
			rowIdx:               r.RowIdx,
			projectIdx:           r.PI,
			worktreeIdx:          r.WI,
			sessionIdx:           r.SI,
			staticY:              r.Y,
			parentKey:            parentKey,
			wantFocusKey:         wantFocusKey,
			wantFocusReveal:      wantFocusReveal,
			focus:                focus,
			navMove:              navMove,
			prevFocusKey:         prevFocusKey,
			hadFocusWithin:       hadFocusWithin,
			pendingRowFocused:    pendingRowFocused,
			drag:                 dragFrame,
			recordProjectToggle:  recordProjectToggle,
			recordWorktreeToggle: recordWorktreeToggle,
		}
		var noTree ui.TreeParts
		switch r.Kind {
		case sidebarcore.NodeProject:
			_, row, projDisabled, _, _, projFocusVisible := renderWorkspaceProjectRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, r.HasTopGap, r.ParentDisabled, o, false)
			dragFrame.register(workspaceDragEntry{
				kind:         sidebarcore.NodeProject,
				nodeID:       sidebarcore.ProjectNodeID(proj.ID),
				projectID:    proj.ID,
				itemID:       proj.ID,
				projectIdx:   r.PI,
				worktreeIdx:  -1,
				sessionIdx:   -1,
				staticY:      r.Y,
				eligible:     !projDisabled && o.OnReorderProject != nil && len(projects) > 1 && proj.ID != "",
				focusVisible: projFocusVisible,
			}, row, row)
		case sidebarcore.NodeWorktree:
			_, row, wtDisabled, _, _, _, wtSelected, wtFocusVisible := renderWorkspaceWorktreeRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, r.HasTopGap, r.ShowNodeColumn, r.ParentDisabled, o, false, reduced, shouldReveal)
			dragFrame.register(workspaceDragEntry{
				kind:         sidebarcore.NodeWorktree,
				nodeID:       sidebarcore.WorktreeNodeID(proj.ID, wt.ID),
				projectID:    proj.ID,
				worktreeID:   wt.ID,
				hasWorktree:  true,
				itemID:       wt.ID,
				projectIdx:   r.PI,
				worktreeIdx:  r.WI,
				sessionIdx:   -1,
				staticY:      r.Y,
				eligible:     !wtDisabled && o.OnReorderWorktree != nil && len(proj.Worktrees) > 1 && proj.ID != "" && wt.ID != "",
				selected:     wtSelected,
				focusVisible: wtFocusVisible,
			}, row, row)
		case sidebarcore.NodeSession:
			var sess WorkspaceSession
			siblingCount := len(proj.Sessions)
			if wt != nil {
				sess = wt.Sessions[r.SI]
				siblingCount = len(wt.Sessions)
			} else {
				sess = proj.Sessions[r.SI]
			}
			renderWorkspaceSession(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, sess, siblingCount, r.ParentDisabled, r.Level, r.Indent, r.JumpSlot, r.Guide, o, false, reduced, shouldReveal)
		}
	}

	// Trailing spacer after last mounted row.
	if last := mounted[len(mounted)-1]; last.RowIdx < plan.TotalRows-1 {
		trailH := plan.TotalH - last.Bottom - theme.SpaceHairline
		if trailH > 0 {
			ui.Box(c.Key("virtual-trail")).FillWidth().Height(trailH).Shrink(0).AccessHidden(true)
		}
	}
}
