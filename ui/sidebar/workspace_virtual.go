package sidebar

import (
	"strings"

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
	wantFocusKey string,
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

	inspectSessionRun := func(pi, wi int, projID, wtID string, sessions []WorkspaceSession, parentDisabled bool) {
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
		needFocus := wantFocusKey != "" && !plan.focusFound && strings.HasPrefix(wantFocusKey, "s:")
		focusSessID := ""
		if needFocus {
			focusSessID = wantFocusKey[2:]
		}

		if parentDisabled {
			if needReveal {
				for si := range sessions {
					if sessions[si].ID == wantRevealID {
						plan.revealFound = true
						plan.revealRowIdx = runStart + si
						plan.revealY = firstY + float32(si)*workspaceSessionPitch
						plan.revealBottom = plan.revealY + workspaceSessionHeight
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
				if needFocus && s.ID == focusSessID {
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
		}
	}

	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		projOpen := *workspaceProjectOpen(proj)
		if projOpen {
			animation.nextOpen[workspaceProjectKey(proj.ID)] = true
		}
		projTop := float32(0)
		if pi > 0 {
			projTop = theme.SpaceTight
		}
		py, pb, pIdx := stepSingle(projTop, workspaceProjectHeight)
		if !projDisabled {
			plan.totalNavigable++
			if wantFocusKey != "" && !plan.focusFound && wantFocusKey == workspaceProjectKey(proj.ID) {
				plan.focusFound = true
				plan.focusRowIdx = pIdx
				plan.focusY = py
				plan.focusBottom = pb
			}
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
				if wtOpen {
					animation.nextOpen[workspaceWorktreeKey(wt.ID)] = true
				}
				wtTop := float32(0)
				if wi > 0 {
					wtTop = workspaceWorktreeTopGap
				}
				wy, wb, wIdx := stepSingle(wtTop, workspaceWorktreeHeight)
				if !wtDisabled {
					plan.totalNavigable++
					if wantFocusKey != "" && !plan.focusFound && wantFocusKey == workspaceWorktreeKey(wt.ID) {
						plan.focusFound = true
						plan.focusRowIdx = wIdx
						plan.focusY = wy
						plan.focusBottom = wb
					}
				}
				if wantRevealID != "" && !plan.revealFound && wt.ID == wantRevealID {
					plan.revealFound = true
					plan.revealRowIdx = wIdx
					plan.revealY = wy
					plan.revealBottom = wb
				}
				if wtOpen {
					inspectSessionRun(pi, wi, proj.ID, wt.ID, wt.Sessions, wtDisabled)
				}
			}
			continue
		}

		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				inspectSessionRun(pi, wi, proj.ID, wt.ID, wt.Sessions, projDisabled || wt.Disabled)
			}
			continue
		}
		inspectSessionRun(pi, -1, proj.ID, "", proj.Sessions, projDisabled)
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

func workspaceRowWanted(idx, startRow, endRow, pinA, pinB int) bool {
	return (idx >= startRow && idx < endRow) || idx == pinA || idx == pinB
}

func workspaceCollectVirtualRows(
	dst []workspaceVirtualRowRef,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	plan *workspaceVirtualPlan,
	startRow, endRow, pinA, pinB int,
) []workspaceVirtualRowRef {
	maxWanted := endRow - 1
	if pinA > maxWanted {
		maxWanted = pinA
	}
	if pinB > maxWanted {
		maxWanted = pinB
	}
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

		// Check whether any wanted row falls inside [runStart, runEnd).
		hasWin := startRow < runEnd && endRow > runStart
		hasPinA := pinA >= runStart && pinA < runEnd
		hasPinB := pinB >= runStart && pinB < runEnd
		if !hasWin && !hasPinA && !hasPinB {
			if !parentDisabled && runEnd <= maxWanted {
				for si := range sessions {
					if !sessions[si].Disabled && !sessions[si].Exiting {
						navRunning++
					}
				}
			}
			return
		}

		// Compute the highest local session index needed in this run.
		lastLocal := -1
		if hasWin {
			lastLocal = min(n-1, endRow-1-runStart)
		}
		if hasPinA && pinA-runStart > lastLocal {
			lastLocal = pinA - runStart
		}
		if hasPinB && pinB-runStart > lastLocal {
			lastLocal = pinB - runStart
		}

		if parentDisabled {
			emitOne := func(si int) {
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
			if hasPinA && pinA < startRow {
				emitOne(pinA - runStart)
			}
			if hasPinB && pinB < startRow {
				emitOne(pinB - runStart)
			}
			if hasWin {
				lo := max(0, startRow-runStart)
				hi := min(n, endRow-runStart)
				for si := lo; si < hi; si++ {
					emitOne(si)
				}
			}
			if hasPinA && pinA >= endRow {
				emitOne(pinA - runStart)
			}
			if hasPinB && pinB >= endRow {
				emitOne(pinB - runStart)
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
			if !workspaceRowWanted(idx, startRow, endRow, pinA, pinB) {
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
		if workspaceRowWanted(rowIdx, startRow, endRow, pinA, pinB) {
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
				if workspaceRowWanted(rowIdx, startRow, endRow, pinA, pinB) {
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

func renderWorkspaceVirtualTree(
	c *ui.Context,
	animation *workspaceMotionState,
	focus *workspaceFocusState,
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
	wantFocusKey string,
	wantFocusReveal bool,
	navMove workspaceNavMove,
	prevFocusKey string,
	hadFocusWithin bool,
	pendingRowFocused *bool,
) {
	revealLookup := ""
	if shouldReveal && o.RevealID != "" {
		revealLookup = o.RevealID
	}
	focusLookup := ""
	switch {
	case wantFocusKey != "":
		focusLookup = wantFocusKey
	case focus.pendingKey != "":
		focusLookup = focus.pendingKey
	case treeFocusWithin && focus.key != "":
		focusLookup = focus.key
	}

	plan := workspaceInspectVirtualTree(projects, treeDisabled, o, animation, spotlight, revealLookup, focusLookup)
	if plan.totalRows == 0 {
		return
	}

	viewH := scrollState.Bounds(c).H
	if viewH <= 0 {
		viewH = workspaceVirtualFallbackViewport
	}
	maxScroll := max(float32(0), padTop+plan.totalH+padBottom-viewH)
	curScrollY := max(float32(0), min(scrollState.Y, maxScroll))

	predictFocusScroll := wantFocusReveal || (focus.pendingKey != "" && focus.pendingReveal)
	if shouldReveal && plan.revealFound {
		curScrollY = workspacePredictScrollNearest(curScrollY, padTop+plan.revealY, padTop+plan.revealBottom, viewH, maxScroll)
	} else if predictFocusScroll && plan.focusFound {
		curScrollY = workspacePredictScrollNearest(curScrollY, padTop+plan.focusY, padTop+plan.focusBottom, viewH, maxScroll)
	}

	viewTop := curScrollY - padTop
	viewBottom := curScrollY + viewH - padTop
	startRow, endRow := workspaceVirtualWindowRange(projects, o.ShowWorktrees, plan.totalRows, viewTop, viewBottom)

	pinA, pinB := -1, -1
	if focusLookup != "" && plan.focusFound && (plan.focusRowIdx < startRow || plan.focusRowIdx >= endRow) {
		pinA = plan.focusRowIdx
	}
	if shouldReveal && plan.revealFound && (plan.revealRowIdx < startRow || plan.revealRowIdx >= endRow) {
		if pinA < 0 {
			pinA = plan.revealRowIdx
		} else if plan.revealRowIdx != pinA {
			pinB = plan.revealRowIdx
			if pinB < pinA {
				pinA, pinB = pinB, pinA
			}
		}
	}

	var mountedBuf [64]workspaceVirtualRowRef
	mounted := workspaceCollectVirtualRows(mountedBuf[:0], projects, treeDisabled, o, &plan, startRow, endRow, pinA, pinB)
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
					key := "virtual-mid-0"
					if midSpacerCount > 0 {
						key = "virtual-mid-1"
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
		parentKey := ""
		switch r.kind {
		case workspaceRowWorktree:
			parentKey = workspaceProjectKey(proj.ID)
		case workspaceRowSession:
			if o.ShowWorktrees && wt != nil {
				parentKey = workspaceWorktreeKey(wt.ID)
			} else {
				parentKey = workspaceProjectKey(proj.ID)
			}
		}

		rb := workspaceRowBuild{
			virtual:           true,
			navPos:            r.navPos,
			totalNavigable:    plan.totalNavigable,
			rowIdx:            r.rowIdx,
			parentKey:         parentKey,
			wantFocusKey:      wantFocusKey,
			wantFocusReveal:   wantFocusReveal,
			focus:             focus,
			navMove:           navMove,
			prevFocusKey:      prevFocusKey,
			hadFocusWithin:    hadFocusWithin,
			pendingRowFocused: pendingRowFocused,
		}
		var noTree ui.TreeParts
		switch r.kind {
		case workspaceRowProject:
			renderWorkspaceProjectRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, r.hasTopGap, r.parentDisabled, o, false)
		case workspaceRowWorktree:
			renderWorkspaceWorktreeRow(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, r.hasTopGap, r.showNodeColumn, r.parentDisabled, o, false, reduced, shouldReveal)
		case workspaceRowSession:
			var sess WorkspaceSession
			if wt != nil {
				sess = wt.Sessions[r.si]
			} else {
				sess = proj.Sessions[r.si]
			}
			renderWorkspaceSession(c, noTree, &rb, animation, spotlight, tok, black, rtl, proj, wt, sess, r.parentDisabled, r.level, r.indent, r.jumpSlot, r.guide, o, false, reduced, shouldReveal)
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
