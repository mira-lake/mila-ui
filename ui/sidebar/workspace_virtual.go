package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workspaceRowKind uint8

const (
	workspaceRowProject workspaceRowKind = iota
	workspaceRowWorktree
	workspaceRowSession
)

const (
	workspaceVirtualFallbackViewport float32 = 600
	workspaceSessionPitch            float32 = workspaceSessionHeight + theme.SpaceHairline
)

func workspaceCountVisibleRows(projects []WorkspaceProject, showWorktrees bool) int {
	count := 0
	for pi := range projects {
		proj := &projects[pi]
		count++
		if !*workspaceProjectOpen(proj) {
			continue
		}
		if showWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				count++
				if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
					count += len(wt.Sessions)
				}
			}
			continue
		}
		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				count += len(proj.Worktrees[wi].Sessions)
			}
			continue
		}
		count += len(proj.Sessions)
	}
	return count
}

type workspaceJumpLoc struct {
	pi   int
	wi   int
	si   int
	slot int
}

type workspaceVirtualPlan struct {
	totalRows      int
	totalNavigable int
	totalH         float32
	jumpCount      int
	jumpLocs       [9]workspaceJumpLoc
	revealFound    bool
	revealRowIdx   int
	revealY        float32
	revealBottom   float32
	focusFound     bool
	focusRowIdx    int
	focusY         float32
	focusBottom    float32
	dragFound      bool
	dragRowIdx     int
}

func (p *workspaceVirtualPlan) jumpSlotFor(pi, wi, si int) int {
	for i := 0; i < p.jumpCount; i++ {
		loc := p.jumpLocs[i]
		if loc.pi == pi && loc.wi == wi && loc.si == si {
			return loc.slot
		}
	}
	return 0
}

func workspaceInspectVirtualTree(
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	animation *workspaceMotionState,
	spotlight *workspaceSpotlightFrame,
	wantRevealID string,
	wantFocusKey workspaceNodeID,
	wantDragID workspaceNodeID,
) workspaceVirtualPlan {
	var plan workspaceVirtualPlan
	rowIdx := 0
	y := float32(0)

	stepSingle := func(topMargin, height float32) (ry, rb float32, idx int) {
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		y += topMargin
		ry = y
		rb = y + height
		y = rb
		idx = rowIdx
		rowIdx++
		return ry, rb, idx
	}

	inspectSessionRun := func(pi, wi int, projID, wtID string, hasWorktree bool, sessions []WorkspaceSession, parentDisabled bool) {
		n := len(sessions)
		if n == 0 {
			return
		}
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		firstY := y
		runStart := rowIdx
		y = firstY + float32(n-1)*workspaceSessionPitch + workspaceSessionHeight
		rowIdx += n

		needJump := !parentDisabled && plan.jumpCount < len(plan.jumpLocs)
		needReveal := wantRevealID != "" && !plan.revealFound
		needFocus := wantFocusKey.kind == workspaceDragSession && !plan.focusFound &&
			wantFocusKey.projectID == projID && wantFocusKey.hasWorktree == hasWorktree && wantFocusKey.worktreeID == wtID
		needDrag := wantDragID.kind == workspaceDragSession && !plan.dragFound &&
			wantDragID.projectID == projID && wantDragID.hasWorktree == hasWorktree && wantDragID.worktreeID == wtID

		if parentDisabled {
			if needReveal || needDrag {
				for si := range sessions {
					if needReveal && sessions[si].ID == wantRevealID {
						plan.revealFound = true
						plan.revealRowIdx = runStart + si
						plan.revealY = firstY + float32(si)*workspaceSessionPitch
						plan.revealBottom = plan.revealY + workspaceSessionHeight
						needReveal = false
					}
					if needDrag && sessions[si].ID == wantDragID.itemID {
						plan.dragFound = true
						plan.dragRowIdx = runStart + si
						needDrag = false
					}
					if !needReveal && !needDrag {
						break
					}
				}
			}
			return
		}

		for si := range sessions {
			s := &sessions[si]
			interactive := !s.Disabled && !s.Exiting
			if interactive {
				plan.totalNavigable++
				if needJump {
					slot := spotlight.nextJumpSlot(projID, wtID, s.ID)
					if slot > 0 {
						plan.jumpLocs[plan.jumpCount] = workspaceJumpLoc{pi: pi, wi: wi, si: si, slot: slot}
						plan.jumpCount++
						needJump = plan.jumpCount < len(plan.jumpLocs)
					}
				}
				if needFocus && s.ID == wantFocusKey.itemID {
					plan.focusFound = true
					plan.focusRowIdx = runStart + si
					plan.focusY = firstY + float32(si)*workspaceSessionPitch
					plan.focusBottom = plan.focusY + workspaceSessionHeight
					needFocus = false
				}
			}
			if needReveal && s.ID == wantRevealID {
				plan.revealFound = true
				plan.revealRowIdx = runStart + si
				plan.revealY = firstY + float32(si)*workspaceSessionPitch
				plan.revealBottom = plan.revealY + workspaceSessionHeight
				needReveal = false
			}
			if needDrag && s.ID == wantDragID.itemID {
				plan.dragFound = true
				plan.dragRowIdx = runStart + si
				needDrag = false
			}
		}
	}

	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		projOpen := *workspaceProjectOpen(proj)
		pNodeID := workspaceProjectNodeID(proj.ID)
		if projOpen {
			animation.nextOpen[pNodeID] = true
		}
		projTop := float32(0)
		if pi > 0 {
			projTop = theme.SpaceTight
		}
		py, pb, pIdx := stepSingle(projTop, workspaceProjectHeight)
		if !projDisabled {
			plan.totalNavigable++
			if wantFocusKey.valid() && !plan.focusFound && wantFocusKey == pNodeID {
				plan.focusFound = true
				plan.focusRowIdx = pIdx
				plan.focusY = py
				plan.focusBottom = pb
			}
		}
		if wantDragID.valid() && !plan.dragFound && wantDragID == pNodeID {
			plan.dragFound = true
			plan.dragRowIdx = pIdx
		}
		if !projOpen {
			continue
		}

		if o.ShowWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				hasSessions := len(wt.Sessions) > 0
				wtOpen := hasSessions && *workspaceWorktreeOpen(wt)
				wNodeID := workspaceWorktreeNodeID(proj.ID, wt.ID)
				if wtOpen {
					animation.nextOpen[wNodeID] = true
				}
				wtTop := float32(0)
				if wi > 0 {
					wtTop = workspaceWorktreeTopGap
				}
				wy, wb, wIdx := stepSingle(wtTop, workspaceWorktreeHeight)
				if !wtDisabled {
					plan.totalNavigable++
					if wantFocusKey.valid() && !plan.focusFound && wantFocusKey == wNodeID {
						plan.focusFound = true
						plan.focusRowIdx = wIdx
						plan.focusY = wy
						plan.focusBottom = wb
					}
				}
				if wantDragID.valid() && !plan.dragFound && wantDragID == wNodeID {
					plan.dragFound = true
					plan.dragRowIdx = wIdx
				}
				if wantRevealID != "" && !plan.revealFound && wt.ID == wantRevealID {
					plan.revealFound = true
					plan.revealRowIdx = wIdx
					plan.revealY = wy
					plan.revealBottom = wb
				}
				if wtOpen {
					inspectSessionRun(pi, wi, proj.ID, wt.ID, true, wt.Sessions, wtDisabled)
				}
			}
			continue
		}

		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				inspectSessionRun(pi, wi, proj.ID, wt.ID, true, wt.Sessions, projDisabled || wt.Disabled)
			}
			continue
		}
		inspectSessionRun(pi, -1, proj.ID, "", false, proj.Sessions, projDisabled)
	}

	plan.totalRows = rowIdx
	plan.totalH = y
	return plan
}

func workspaceVirtualWindowRange(
	projects []WorkspaceProject,
	showWorktrees bool,
	totalRows int,
	viewTop, viewBottom float32,
) (startRow, endRow int) {
	if totalRows <= 0 {
		return 0, 0
	}
	firstVis, lastVis := -1, -1
	rowIdx := 0
	y := float32(0)

	checkSingle := func(topMargin, height float32) {
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		y += topMargin
		ry, rb := y, y+height
		y = rb
		if firstVis < 0 && rb >= viewTop {
			firstVis = rowIdx
		}
		if lastVis < 0 && ry > viewBottom {
			lastVis = rowIdx
		}
		rowIdx++
	}

	checkRun := func(n int) {
		if n <= 0 {
			return
		}
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		firstY := y
		runStart := rowIdx
		lastY := firstY + float32(n-1)*workspaceSessionPitch
		runBottom := lastY + workspaceSessionHeight
		y = runBottom
		rowIdx += n

		if firstVis < 0 && runBottom >= viewTop {
			k := 0
			if firstY+workspaceSessionHeight < viewTop {
				k = int((viewTop-firstY-workspaceSessionHeight)/workspaceSessionPitch) + 1
				if k < 0 {
					k = 0
				} else if k >= n {
					k = n - 1
				}
				for k > 0 && firstY+float32(k-1)*workspaceSessionPitch+workspaceSessionHeight >= viewTop {
					k--
				}
				for k < n-1 && firstY+float32(k)*workspaceSessionPitch+workspaceSessionHeight < viewTop {
					k++
				}
			}
			firstVis = runStart + k
		}
		if lastVis < 0 && lastY > viewBottom {
			k := 0
			if firstY <= viewBottom {
				k = int((viewBottom-firstY)/workspaceSessionPitch) + 1
				if k < 0 {
					k = 0
				} else if k > n {
					k = n
				}
				for k > 0 && firstY+float32(k-1)*workspaceSessionPitch > viewBottom {
					k--
				}
				for k < n && firstY+float32(k)*workspaceSessionPitch <= viewBottom {
					k++
				}
			}
			lastVis = runStart + k
		}
	}

	for pi := range projects {
		if firstVis >= 0 && lastVis >= 0 {
			break
		}
		proj := &projects[pi]
		projTop := float32(0)
		if pi > 0 {
			projTop = theme.SpaceTight
		}
		checkSingle(projTop, workspaceProjectHeight)
		if !*workspaceProjectOpen(proj) {
			continue
		}
		if showWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				if firstVis >= 0 && lastVis >= 0 {
					break
				}
				wt := &proj.Worktrees[wi]
				wtTop := float32(0)
				if wi > 0 {
					wtTop = workspaceWorktreeTopGap
				}
				checkSingle(wtTop, workspaceWorktreeHeight)
				if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
					checkRun(len(wt.Sessions))
				}
			}
			continue
		}
		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				if firstVis >= 0 && lastVis >= 0 {
					break
				}
				checkRun(len(proj.Worktrees[wi].Sessions))
			}
			continue
		}
		checkRun(len(proj.Sessions))
	}

	if firstVis < 0 {
		firstVis = totalRows
	}
	if lastVis < 0 {
		lastVis = totalRows
	}
	startRow = max(0, firstVis-workspaceVirtualOverscan)
	endRow = min(totalRows, lastVis+workspaceVirtualOverscan)
	if startRow >= totalRows {
		startRow = totalRows - 1
	}
	if endRow <= startRow {
		endRow = min(totalRows, startRow+1)
	}
	return startRow, endRow
}

type workspaceVirtualRowRef struct {
	kind           workspaceRowKind
	pi             int
	wi             int
	si             int
	rowIdx         int
	navPos         int
	parentDisabled bool
	hasTopGap      bool
	topMargin      float32
	showNodeColumn bool
	level          int
	indent         float32
	jumpSlot       int
	guide          workspaceVirtualGuide
	y              float32
	bottom         float32
}

func workspaceCollectVirtualRows(
	dst []workspaceVirtualRowRef,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	plan *workspaceVirtualPlan,
	ranges []workspaceRowRange,
) []workspaceVirtualRowRef {
	if len(ranges) == 0 {
		return dst
	}
	maxWanted := ranges[len(ranges)-1].end - 1
	if maxWanted < 0 {
		return dst
	}

	flatSessionIndent := workspaceFlatIndent
	if o.ShowWorktrees {
		flatSessionIndent = workspaceSessionIndent
	}

	rowIdx := 0
	navRunning := 0
	y := float32(0)

	collectRun := func(pi, wi int, sessions []WorkspaceSession, parentDisabled bool, level int, indent float32, drawGuide bool) {
		n := len(sessions)
		if n == 0 {
			return
		}
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		firstY := y
		runStart := rowIdx
		runEnd := runStart + n
		y = firstY + float32(n-1)*workspaceSessionPitch + workspaceSessionHeight
		rowIdx = runEnd

		// Check whether any wanted range overlaps [runStart, runEnd).
		hasWanted := false
		lastLocal := -1
		for _, r := range ranges {
			if r.start >= runEnd {
				break
			}
			if r.end <= runStart {
				continue
			}
			hasWanted = true
			hi := min(n-1, r.end-1-runStart)
			if hi > lastLocal {
				lastLocal = hi
			}
		}
		if !hasWanted {
			if !parentDisabled && runEnd <= maxWanted {
				for si := range sessions {
					if !sessions[si].Disabled && !sessions[si].Exiting {
						navRunning++
					}
				}
			}
			return
		}

		if parentDisabled {
			for _, r := range ranges {
				if r.start >= runEnd {
					break
				}
				if r.end <= runStart {
					continue
				}
				lo := max(0, r.start-runStart)
				hi := min(n, r.end-runStart)
				for si := lo; si < hi; si++ {
					sy := firstY + float32(si)*workspaceSessionPitch
					guide := workspaceGuideNone
					if drawGuide {
						guide = workspaceGuideLine
						if si == 0 {
							guide |= workspaceGuideFirst
						}
						if si == n-1 {
							guide |= workspaceGuideLast
						}
					}
					dst = append(dst, workspaceVirtualRowRef{
						kind:           workspaceRowSession,
						pi:             pi,
						wi:             wi,
						si:             si,
						rowIdx:         runStart + si,
						navPos:         0,
						parentDisabled: true,
						level:          level,
						indent:         indent,
						guide:          guide,
						y:              sy,
						bottom:         sy + workspaceSessionHeight,
					})
				}
			}
			return
		}

		limit := n
		if runEnd > maxWanted {
			limit = lastLocal + 1
		}
		for si := 0; si < limit; si++ {
			s := &sessions[si]
			interactive := !s.Disabled && !s.Exiting
			navPos := 0
			if interactive {
				navRunning++
				navPos = navRunning
			}
			idx := runStart + si
			if !workspaceRowInRanges(idx, ranges) {
				continue
			}
			sy := firstY + float32(si)*workspaceSessionPitch
			guide := workspaceGuideNone
			if drawGuide {
				guide = workspaceGuideLine
				if si == 0 {
					guide |= workspaceGuideFirst
				}
				if si == n-1 {
					guide |= workspaceGuideLast
				}
			}
			dst = append(dst, workspaceVirtualRowRef{
				kind:           workspaceRowSession,
				pi:             pi,
				wi:             wi,
				si:             si,
				rowIdx:         idx,
				navPos:         navPos,
				parentDisabled: false,
				level:          level,
				indent:         indent,
				jumpSlot:       plan.jumpSlotFor(pi, wi, si),
				guide:          guide,
				y:              sy,
				bottom:         sy + workspaceSessionHeight,
			})
		}
	}

	for pi := range projects {
		if rowIdx > maxWanted {
			break
		}
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		projTop := float32(0)
		if pi > 0 {
			projTop = theme.SpaceTight
		}
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		y += projTop
		py, pb := y, y+workspaceProjectHeight
		y = pb
		pNav := 0
		if !projDisabled {
			navRunning++
			pNav = navRunning
		}
		if workspaceRowInRanges(rowIdx, ranges) {
			dst = append(dst, workspaceVirtualRowRef{
				kind:           workspaceRowProject,
				pi:             pi,
				wi:             -1,
				si:             -1,
				rowIdx:         rowIdx,
				navPos:         pNav,
				parentDisabled: treeDisabled,
				hasTopGap:      pi > 0,
				topMargin:      projTop,
				y:              py,
				bottom:         pb,
			})
		}
		rowIdx++
		if !*workspaceProjectOpen(proj) || rowIdx > maxWanted {
			continue
		}

		if o.ShowWorktrees && len(proj.Worktrees) > 0 {
			showNodeColumn := projectHasWorktreeNodes(proj, o)
			for wi := range proj.Worktrees {
				if rowIdx > maxWanted {
					break
				}
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				wtTop := float32(0)
				if wi > 0 {
					wtTop = workspaceWorktreeTopGap
				}
				if rowIdx > 0 {
					y += theme.SpaceHairline
				}
				y += wtTop
				wy, wb := y, y+workspaceWorktreeHeight
				y = wb
				wNav := 0
				if !wtDisabled {
					navRunning++
					wNav = navRunning
				}
				if workspaceRowInRanges(rowIdx, ranges) {
					dst = append(dst, workspaceVirtualRowRef{
						kind:           workspaceRowWorktree,
						pi:             pi,
						wi:             wi,
						si:             -1,
						rowIdx:         rowIdx,
						navPos:         wNav,
						parentDisabled: projDisabled,
						hasTopGap:      wi > 0,
						topMargin:      wtTop,
						showNodeColumn: showNodeColumn,
						y:              wy,
						bottom:         wb,
					})
				}
				rowIdx++
				if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) && rowIdx <= maxWanted {
					collectRun(pi, wi, wt.Sessions, wtDisabled, 3, workspaceSessionIndent, !o.HideWorktreeGuides)
				}
			}
			continue
		}

		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				if rowIdx > maxWanted {
					break
				}
				wt := &proj.Worktrees[wi]
				collectRun(pi, wi, wt.Sessions, projDisabled || wt.Disabled, 2, flatSessionIndent, false)
			}
			continue
		}
		collectRun(pi, -1, proj.Sessions, projDisabled, 2, flatSessionIndent, false)
	}
	return dst
}

func workspacePredictScrollNearest(cur, itemTop, itemBottom, viewH, maxScroll float32) float32 {
	if itemTop < cur {
		return max(float32(0), min(itemTop, maxScroll))
	}
	if itemBottom > cur+viewH {
		return max(float32(0), min(itemBottom-viewH, maxScroll))
	}
	return cur
}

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
	wantFocusKey workspaceNodeID,
	wantFocusReveal bool,
	navMove workspaceNavMove,
	prevFocusKey workspaceNodeID,
	hadFocusWithin bool,
	pendingRowFocused *bool,
	recordProjectToggle func(projectID string, expanded bool),
	recordWorktreeToggle func(projectID, worktreeID string, expanded bool),
) {
	revealLookup := ""
	if shouldReveal && o.RevealID != "" {
		revealLookup = o.RevealID
	}
	var focusLookup workspaceNodeID
	switch {
	case wantFocusKey.valid():
		focusLookup = wantFocusKey
	case focus.pendingKey.valid():
		focusLookup = focus.pendingKey
	case treeFocusWithin && focus.key.valid():
		focusLookup = focus.key
	}
	var dragLookup workspaceNodeID
	if dragFrame != nil && dragFrame.state != nil && dragFrame.state.pressID.valid() {
		dragLookup = dragFrame.state.pressID
	}

	plan := workspaceInspectVirtualTree(projects, treeDisabled, o, animation, spotlight, revealLookup, focusLookup, dragLookup)
	if plan.totalRows == 0 {
		return
	}

	viewH := scrollState.Bounds(c).H
	if viewH <= 0 {
		viewH = workspaceVirtualFallbackViewport
	}
	maxScroll := max(float32(0), padTop+plan.totalH+padBottom-viewH)
	curScrollY := max(float32(0), min(scrollState.Y, maxScroll))

	predictFocusScroll := wantFocusReveal || (focus.pendingKey.valid() && focus.pendingReveal)
	if shouldReveal && plan.revealFound {
		curScrollY = workspacePredictScrollNearest(curScrollY, padTop+plan.revealY, padTop+plan.revealBottom, viewH, maxScroll)
	} else if predictFocusScroll && plan.focusFound {
		curScrollY = workspacePredictScrollNearest(curScrollY, padTop+plan.focusY, padTop+plan.focusBottom, viewH, maxScroll)
	}

	viewTop := curScrollY - padTop
	viewBottom := curScrollY + viewH - padTop
	startRow, endRow := workspaceVirtualWindowRange(projects, o.ShowWorktrees, plan.totalRows, viewTop, viewBottom)

	var rangeBuf [16]workspaceRowRange
	ranges := workspaceAddRowRange(rangeBuf[:0], startRow, endRow, plan.totalRows)
	if focusLookup.valid() && plan.focusFound {
		ranges = workspaceAddRowRange(ranges, plan.focusRowIdx, plan.focusRowIdx+1, plan.totalRows)
	}
	if shouldReveal && plan.revealFound {
		ranges = workspaceAddRowRange(ranges, plan.revealRowIdx, plan.revealRowIdx+1, plan.totalRows)
	}
	if dragLookup.valid() && plan.dragFound {
		ranges = workspaceAddRowRange(ranges, plan.dragRowIdx, plan.dragRowIdx+1, plan.totalRows)
	}
	ranges = workspaceAppendVirtualDragRanges(ranges, dragFrame, treeRoot, projects, treeDisabled, o, plan.totalRows, viewTop, viewBottom, reduced)

	var mountedBuf [96]workspaceVirtualRowRef
	mounted := workspaceCollectVirtualRows(mountedBuf[:0], projects, treeDisabled, o, &plan, ranges)
	if len(mounted) == 0 {
		return
	}

	// Leading spacer before first mounted row.
	if first := mounted[0]; first.rowIdx > 0 {
		leadH := first.y - first.topMargin - theme.SpaceHairline
		if leadH > 0 {
			ui.Box(c.Key("virtual-lead")).FillWidth().Height(leadH).Shrink(0).AccessHidden(true)
		}
	}

	midSpacerCount := 0
	for i := range mounted {
		r := mounted[i]
		if i > 0 {
			prev := mounted[i-1]
			if r.rowIdx > prev.rowIdx+1 {
				midH := r.y - r.topMargin - prev.bottom - 2*theme.SpaceHairline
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

		proj := &projects[r.pi]
		var wt *WorkspaceWorktree
		if r.wi >= 0 {
			wt = &proj.Worktrees[r.wi]
		}
		var parentKey workspaceNodeID
		switch r.kind {
		case workspaceRowWorktree:
			parentKey = workspaceProjectNodeID(proj.ID)
		case workspaceRowSession:
			if o.ShowWorktrees && wt != nil {
				parentKey = workspaceWorktreeNodeID(proj.ID, wt.ID)
			} else {
				parentKey = workspaceProjectNodeID(proj.ID)
			}
		}

		rb := workspaceRowBuild{
			virtual:              true,
			navPos:               r.navPos,
			totalNavigable:       plan.totalNavigable,
			rowIdx:               r.rowIdx,
			projectIdx:           r.pi,
			worktreeIdx:          r.wi,
			sessionIdx:           r.si,
			staticY:              r.y,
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
		switch r.kind {
		case workspaceRowProject:
			_, row, projDisabled, _, _, projFocusVisible := renderWorkspaceProjectRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, r.hasTopGap, r.parentDisabled, o, false)
			dragFrame.register(workspaceDragEntry{
				kind:         workspaceDragProject,
				nodeID:       workspaceProjectNodeID(proj.ID),
				projectID:    proj.ID,
				itemID:       proj.ID,
				projectIdx:   r.pi,
				worktreeIdx:  -1,
				sessionIdx:   -1,
				staticY:      r.y,
				eligible:     !projDisabled && o.OnReorderProject != nil && len(projects) > 1 && proj.ID != "",
				focusVisible: projFocusVisible,
			}, row, row)
		case workspaceRowWorktree:
			_, row, wtDisabled, _, _, _, wtSelected, wtFocusVisible := renderWorkspaceWorktreeRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, r.hasTopGap, r.showNodeColumn, r.parentDisabled, o, false, reduced, shouldReveal)
			dragFrame.register(workspaceDragEntry{
				kind:         workspaceDragWorktree,
				nodeID:       workspaceWorktreeNodeID(proj.ID, wt.ID),
				projectID:    proj.ID,
				worktreeID:   wt.ID,
				hasWorktree:  true,
				itemID:       wt.ID,
				projectIdx:   r.pi,
				worktreeIdx:  r.wi,
				sessionIdx:   -1,
				staticY:      r.y,
				eligible:     !wtDisabled && o.OnReorderWorktree != nil && len(proj.Worktrees) > 1 && proj.ID != "" && wt.ID != "",
				selected:     wtSelected,
				focusVisible: wtFocusVisible,
			}, row, row)
		case workspaceRowSession:
			var sess WorkspaceSession
			siblingCount := len(proj.Sessions)
			if wt != nil {
				sess = wt.Sessions[r.si]
				siblingCount = len(wt.Sessions)
			} else {
				sess = proj.Sessions[r.si]
			}
			renderWorkspaceSession(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, sess, siblingCount, r.parentDisabled, r.level, r.indent, r.jumpSlot, r.guide, o, false, reduced, shouldReveal)
		}
	}

	// Trailing spacer after last mounted row.
	if last := mounted[len(mounted)-1]; last.rowIdx < plan.totalRows-1 {
		trailH := plan.totalH - last.bottom - theme.SpaceHairline
		if trailH > 0 {
			ui.Box(c.Key("virtual-trail")).FillWidth().Height(trailH).Shrink(0).AccessHidden(true)
		}
	}
}
