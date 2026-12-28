package sidebarcore

import "math/bits"

// VirtualGuide encodes vertical guide line flags for virtualized session rows
// rendered beneath an expanded worktree.
type VirtualGuide uint8

// VirtualGuide bitmask flags.
const (
	GuideNone VirtualGuide = 0
	GuideLine VirtualGuide = 1 << iota
	GuideFirst
	GuideLast
)

// JumpLoc identifies the tree position assigned to a 1..9 quick-jump slot.
type JumpLoc struct {
	PI   int
	WI   int
	SI   int
	Slot int
}

// JumpTarget identifies the host IDs for one 1..9 quick-jump shortcut slot.
type JumpTarget struct {
	ProjectID  string
	WorktreeID string
	SessionID  string
}

// VirtualPlan summarizes full-tree metrics and pinned row coordinates computed
// in a single pass before virtualized viewport windowing.
type VirtualPlan struct {
	TotalRows      int
	TotalNavigable int
	TotalH         float32
	JumpCount      int
	JumpLocs       [9]JumpLoc
	JumpTargets    [9]JumpTarget
	RevealFound    bool
	RevealRowIdx   int
	RevealY        float32
	RevealBottom   float32
	FocusFound     bool
	FocusRowIdx    int
	FocusY         float32
	FocusBottom    float32
	DragFound      bool
	DragRowIdx     int

	// Until the first gap, NavPos is just the one-based row number.
	// Keep short irregular tails inline and index longer ones by block.
	navStart int
	navFirst navBlock
	navMore  []navBlock
}

type navBlock struct {
	before int
	mask   uint64
}

// addNavigable records rows in traversal order. Blocks contain only rows
// after the contiguous prefix, including project and worktree headers.
func (p *VirtualPlan) addNavigable(row, runEnd int) {
	if row == p.navStart {
		p.navStart++
	} else {
		offset := row - p.navStart
		block := &p.navFirst
		if i := offset / 64; i > 0 {
			// Reserve through this run on the first spill.
			if i > len(p.navMore) {
				last := (runEnd - 1 - p.navStart) / 64
				p.navMore = append(p.navMore, make([]navBlock, last-len(p.navMore))...)
			}
			block = &p.navMore[i-1]
		}
		if block.mask == 0 {
			block.before = p.TotalNavigable
		}
		block.mask |= uint64(1) << (offset % 64)
	}
	p.TotalNavigable++
}

func (p *VirtualPlan) navPosition(row int) int {
	if row < p.navStart {
		return row + 1
	}
	offset := row - p.navStart
	block := p.navFirst
	if i := offset / 64; i > 0 {
		if i > len(p.navMore) {
			return 0
		}
		block = p.navMore[i-1]
	}
	bit := uint64(1) << (offset % 64)
	if block.mask&bit == 0 {
		return 0
	}
	return block.before + bits.OnesCount64(block.mask&(bit-1)) + 1
}

// JumpSlotFor returns the 1..9 quick-jump slot assigned to (pi, wi, si), or 0
// when that session is not in the first nine interactive sessions.
func (p *VirtualPlan) JumpSlotFor(pi, wi, si int) int {
	if p == nil {
		return 0
	}
	for i := range p.JumpCount {
		loc := p.JumpLocs[i]
		if loc.PI == pi && loc.WI == wi && loc.SI == si {
			return loc.Slot
		}
	}
	return 0
}

// InspectVirtualTree walks tree once to compute total row count, total height,
// navigable count, 1..9 quick-jump slots, open group membership (when
// openGroups is non-nil), and the coordinates of reveal, focus, and active
// drag targets. Fully navigable trees need no additional storage. Mixed
// trees may allocate a navigation index shared by all windows of this plan.
func InspectVirtualTree(
	tree Tree,
	treeDisabled, showWorktrees bool,
	metrics LayoutMetrics,
	openGroups map[NodeID]bool,
	reveal NodeID,
	wantFocusKey, wantDragID NodeID,
) VirtualPlan {
	var plan VirtualPlan
	if tree == nil {
		return plan
	}
	pitch := metrics.SessionPitch()
	rowIdx := 0
	y := float32(0)

	stepSingle := func(topMargin, height float32) (ry, rb float32, idx int) {
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		y += topMargin
		ry = y
		rb = y + height
		y = rb
		idx = rowIdx
		rowIdx++
		return ry, rb, idx
	}

	inspectSessionRun := func(pi, wi int, projID, wtID string, hasWorktree bool, n int, parentDisabled bool) {
		if n <= 0 {
			return
		}
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		firstY := y
		runStart := rowIdx
		y = firstY + float32(n-1)*pitch + metrics.SessionHeight
		rowIdx += n

		needJump := !parentDisabled && plan.JumpCount < len(plan.JumpLocs)
		needReveal := reveal.Kind == NodeSession && !plan.RevealFound &&
			reveal.ProjectID == projID && reveal.HasWorktree == hasWorktree && reveal.WorktreeID == wtID
		needFocus := wantFocusKey.Kind == NodeSession && !plan.FocusFound &&
			wantFocusKey.ProjectID == projID && wantFocusKey.HasWorktree == hasWorktree && wantFocusKey.WorktreeID == wtID
		needDrag := wantDragID.Kind == NodeSession && !plan.DragFound &&
			wantDragID.ProjectID == projID && wantDragID.HasWorktree == hasWorktree && wantDragID.WorktreeID == wtID

		if parentDisabled {
			if needReveal || needDrag {
				for si := range n {
					s := tree.SessionMeta(pi, wi, si)
					if needReveal && !s.Exiting && s.ID == reveal.ItemID {
						plan.RevealFound = true
						plan.RevealRowIdx = runStart + si
						plan.RevealY = firstY + float32(si)*pitch
						plan.RevealBottom = plan.RevealY + metrics.SessionHeight
						needReveal = false
					}
					if needDrag && s.ID == wantDragID.ItemID {
						plan.DragFound = true
						plan.DragRowIdx = runStart + si
						needDrag = false
					}
					if !needReveal && !needDrag {
						break
					}
				}
			}
			return
		}

		for si := range n {
			s := tree.SessionMeta(pi, wi, si)
			if s.Interactive(false) {
				plan.addNavigable(runStart+si, rowIdx)
				if needJump {
					slot := plan.JumpCount + 1
					plan.JumpLocs[plan.JumpCount] = JumpLoc{PI: pi, WI: wi, SI: si, Slot: slot}
					plan.JumpTargets[plan.JumpCount] = JumpTarget{
						ProjectID:  projID,
						WorktreeID: wtID,
						SessionID:  s.ID,
					}
					plan.JumpCount++
					needJump = plan.JumpCount < len(plan.JumpLocs)
				}
				if needFocus && s.ID == wantFocusKey.ItemID {
					plan.FocusFound = true
					plan.FocusRowIdx = runStart + si
					plan.FocusY = firstY + float32(si)*pitch
					plan.FocusBottom = plan.FocusY + metrics.SessionHeight
					needFocus = false
				}
			}
			if needReveal && !s.Exiting && s.ID == reveal.ItemID {
				plan.RevealFound = true
				plan.RevealRowIdx = runStart + si
				plan.RevealY = firstY + float32(si)*pitch
				plan.RevealBottom = plan.RevealY + metrics.SessionHeight
				needReveal = false
			}
			if needDrag && s.ID == wantDragID.ItemID {
				plan.DragFound = true
				plan.DragRowIdx = runStart + si
				needDrag = false
			}
		}
	}

	pCount := tree.ProjectCount()
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		projDisabled := treeDisabled || proj.Disabled
		pNodeID := ProjectNodeID(proj.ID)
		if proj.Open && openGroups != nil {
			openGroups[pNodeID] = true
		}
		projTop := float32(0)
		if pi > 0 {
			projTop = metrics.ProjectTopGap
		}
		py, pb, pIdx := stepSingle(projTop, metrics.ProjectHeight)
		if reveal == pNodeID {
			plan.RevealFound = true
			plan.RevealRowIdx = pIdx
			plan.RevealY = py
			plan.RevealBottom = pb
		}
		if !projDisabled {
			plan.addNavigable(pIdx, rowIdx)
			if wantFocusKey.Valid() && !plan.FocusFound && wantFocusKey == pNodeID {
				plan.FocusFound = true
				plan.FocusRowIdx = pIdx
				plan.FocusY = py
				plan.FocusBottom = pb
			}
		}
		if wantDragID.Valid() && !plan.DragFound && wantDragID == pNodeID {
			plan.DragFound = true
			plan.DragRowIdx = pIdx
		}
		if !proj.Open {
			continue
		}

		if showWorktrees && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				wtDisabled := projDisabled || wt.Disabled
				wtOpen := wt.SessionCount > 0 && wt.Open
				wNodeID := WorktreeNodeID(proj.ID, wt.ID)
				if wtOpen && openGroups != nil {
					openGroups[wNodeID] = true
				}
				wtTop := float32(0)
				if wi > 0 {
					wtTop = metrics.WorktreeTopGap
				}
				wy, wb, wIdx := stepSingle(wtTop, metrics.WorktreeHeight)
				if !wtDisabled {
					plan.addNavigable(wIdx, rowIdx)
					if wantFocusKey.Valid() && !plan.FocusFound && wantFocusKey == wNodeID {
						plan.FocusFound = true
						plan.FocusRowIdx = wIdx
						plan.FocusY = wy
						plan.FocusBottom = wb
					}
				}
				if wantDragID.Valid() && !plan.DragFound && wantDragID == wNodeID {
					plan.DragFound = true
					plan.DragRowIdx = wIdx
				}
				if reveal == wNodeID {
					plan.RevealFound = true
					plan.RevealRowIdx = wIdx
					plan.RevealY = wy
					plan.RevealBottom = wb
				}
				if wtOpen {
					inspectSessionRun(pi, wi, proj.ID, wt.ID, true, wt.SessionCount, wtDisabled)
				}
			}
			continue
		}

		if proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				inspectSessionRun(pi, wi, proj.ID, wt.ID, true, wt.SessionCount, projDisabled || wt.Disabled)
			}
			continue
		}
		inspectSessionRun(pi, -1, proj.ID, "", false, proj.SessionCount, projDisabled)
	}

	plan.TotalRows = rowIdx
	plan.TotalH = y
	return plan
}

// VirtualWindowRange returns the overscanned half-open flat row interval
// [startRow, endRow) intersecting [viewTop, viewBottom] in O(projects +
// worktrees) time with zero allocations.
func VirtualWindowRange(
	tree Tree,
	showWorktrees bool,
	totalRows int,
	metrics LayoutMetrics,
	viewTop, viewBottom float32,
) (startRow, endRow int) {
	if tree == nil || totalRows <= 0 {
		return 0, 0
	}
	pitch := metrics.SessionPitch()
	overscan := max(0, metrics.VirtualOverscan)
	firstVis, lastVis := -1, -1
	rowIdx := 0
	y := float32(0)

	checkSingle := func(topMargin, height float32) {
		if rowIdx > 0 {
			y += metrics.RowGap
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
			y += metrics.RowGap
		}
		firstY := y
		runStart := rowIdx
		lastY := firstY + float32(n-1)*pitch
		runBottom := lastY + metrics.SessionHeight
		y = runBottom
		rowIdx += n

		if firstVis < 0 && runBottom >= viewTop {
			k := 0
			if pitch > 0 && firstY+metrics.SessionHeight < viewTop {
				k = int((viewTop-firstY-metrics.SessionHeight)/pitch) + 1
				if k < 0 {
					k = 0
				} else if k >= n {
					k = n - 1
				}
				for k > 0 && firstY+float32(k-1)*pitch+metrics.SessionHeight >= viewTop {
					k--
				}
				for k < n-1 && firstY+float32(k)*pitch+metrics.SessionHeight < viewTop {
					k++
				}
			}
			firstVis = runStart + k
		}
		if lastVis < 0 && lastY > viewBottom {
			k := 0
			if pitch > 0 && firstY <= viewBottom {
				k = int((viewBottom-firstY)/pitch) + 1
				if k < 0 {
					k = 0
				} else if k > n {
					k = n
				}
				for k > 0 && firstY+float32(k-1)*pitch > viewBottom {
					k--
				}
				for k < n && firstY+float32(k)*pitch <= viewBottom {
					k++
				}
			}
			lastVis = runStart + k
		}
	}

	pCount := tree.ProjectCount()
	for pi := range pCount {
		if firstVis >= 0 && lastVis >= 0 {
			break
		}
		proj := tree.ProjectMeta(pi)
		projTop := float32(0)
		if pi > 0 {
			projTop = metrics.ProjectTopGap
		}
		checkSingle(projTop, metrics.ProjectHeight)
		if !proj.Open {
			continue
		}
		if showWorktrees && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				if firstVis >= 0 && lastVis >= 0 {
					break
				}
				wt := tree.WorktreeMeta(pi, wi)
				wtTop := float32(0)
				if wi > 0 {
					wtTop = metrics.WorktreeTopGap
				}
				checkSingle(wtTop, metrics.WorktreeHeight)
				if wt.SessionCount > 0 && wt.Open {
					checkRun(wt.SessionCount)
				}
			}
			continue
		}
		if proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				if firstVis >= 0 && lastVis >= 0 {
					break
				}
				checkRun(tree.SessionCount(pi, wi))
			}
			continue
		}
		checkRun(proj.SessionCount)
	}

	if firstVis < 0 {
		firstVis = totalRows
	}
	if lastVis < 0 {
		lastVis = totalRows
	}
	startRow = max(0, firstVis-overscan)
	endRow = min(totalRows, lastVis+overscan)
	if startRow >= totalRows {
		startRow = totalRows - 1
	}
	if endRow <= startRow {
		endRow = min(totalRows, startRow+1)
	}
	return startRow, endRow
}

// VirtualRowRef describes one materialized row to mount inside a virtualized
// workspace tree viewport.
type VirtualRowRef struct {
	Kind           NodeKind
	PI             int
	WI             int
	SI             int
	RowIdx         int
	NavPos         int
	ParentDisabled bool
	HasTopGap      bool
	TopMargin      float32
	ShowNodeColumn bool
	Level          int
	Indent         float32
	JumpSlot       int
	Guide          VirtualGuide
	Y              float32
	Bottom         float32
}

// CollectVirtualRows appends VirtualRowRefs for every flat row index covered
// by sorted, disjoint ranges into dst, reusing dst's backing array with zero allocations
// when capacity suffices and plan is the inspection of this tree snapshot.
func CollectVirtualRows(
	dst []VirtualRowRef,
	tree Tree,
	treeDisabled, showWorktrees, hideWorktreeNodes, hideWorktreeGuides bool,
	metrics LayoutMetrics,
	plan *VirtualPlan,
	ranges []RowRange,
) []VirtualRowRef {
	if tree == nil || len(ranges) == 0 {
		return dst
	}
	maxWanted := ranges[len(ranges)-1].End - 1
	if maxWanted < 0 {
		return dst
	}

	if plan == nil {
		snapshot := InspectVirtualTree(tree, treeDisabled, showWorktrees, metrics, nil, NodeID{}, NodeID{}, NodeID{})
		snapshot.JumpCount = 0
		plan = &snapshot
	}

	pitch := metrics.SessionPitch()
	flatSessionIndent := metrics.FlatIndent
	if showWorktrees {
		flatSessionIndent = metrics.SessionIndent
	}

	rowIdx := 0
	y := float32(0)

	collectRun := func(pi, wi, n int, parentDisabled bool, level int, indent float32, drawGuide bool) {
		if n <= 0 {
			return
		}
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		firstY := y
		runStart := rowIdx
		runEnd := runStart + n
		y = firstY + float32(n-1)*pitch + metrics.SessionHeight
		rowIdx = runEnd

		for _, r := range ranges {
			if r.Start >= runEnd {
				break
			}
			lo := max(0, r.Start-runStart)
			hi := min(n, r.End-runStart)
			for si := lo; si < hi; si++ {
				sy := firstY + float32(si)*pitch
				guide := GuideNone
				if drawGuide {
					guide = GuideLine
					if si == 0 {
						guide |= GuideFirst
					}
					if si == n-1 {
						guide |= GuideLast
					}
				}
				idx := runStart + si
				dst = append(dst, VirtualRowRef{
					Kind:           NodeSession,
					PI:             pi,
					WI:             wi,
					SI:             si,
					RowIdx:         idx,
					NavPos:         plan.navPosition(idx),
					ParentDisabled: parentDisabled,
					Level:          level,
					Indent:         indent,
					JumpSlot:       plan.JumpSlotFor(pi, wi, si),
					Guide:          guide,
					Y:              sy,
					Bottom:         sy + metrics.SessionHeight,
				})
			}
		}
	}

	pCount := tree.ProjectCount()
	for pi := range pCount {
		if rowIdx > maxWanted {
			break
		}
		proj := tree.ProjectMeta(pi)
		projDisabled := treeDisabled || proj.Disabled
		projTop := float32(0)
		if pi > 0 {
			projTop = metrics.ProjectTopGap
		}
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		y += projTop
		py, pb := y, y+metrics.ProjectHeight
		y = pb
		if RowInRanges(rowIdx, ranges) {
			dst = append(dst, VirtualRowRef{
				Kind:           NodeProject,
				PI:             pi,
				WI:             -1,
				SI:             -1,
				RowIdx:         rowIdx,
				NavPos:         plan.navPosition(rowIdx),
				ParentDisabled: treeDisabled,
				HasTopGap:      pi > 0,
				TopMargin:      projTop,
				Y:              py,
				Bottom:         pb,
			})
		}
		rowIdx++
		if !proj.Open || rowIdx > maxWanted {
			continue
		}

		if showWorktrees && proj.WorktreeCount > 0 {
			nodeColumnChecked := false
			showNodeColumn := false
			for wi := range proj.WorktreeCount {
				if rowIdx > maxWanted {
					break
				}
				wt := tree.WorktreeMeta(pi, wi)
				wtDisabled := projDisabled || wt.Disabled
				wtTop := float32(0)
				if wi > 0 {
					wtTop = metrics.WorktreeTopGap
				}
				if rowIdx > 0 {
					y += metrics.RowGap
				}
				y += wtTop
				wy, wb := y, y+metrics.WorktreeHeight
				y = wb
				if RowInRanges(rowIdx, ranges) {
					if !nodeColumnChecked {
						showNodeColumn = ProjectHasWorktreeNodes(tree, pi, showWorktrees, hideWorktreeNodes)
						nodeColumnChecked = true
					}
					dst = append(dst, VirtualRowRef{
						Kind:           NodeWorktree,
						PI:             pi,
						WI:             wi,
						SI:             -1,
						RowIdx:         rowIdx,
						NavPos:         plan.navPosition(rowIdx),
						ParentDisabled: projDisabled,
						HasTopGap:      wi > 0,
						TopMargin:      wtTop,
						ShowNodeColumn: showNodeColumn,
						Y:              wy,
						Bottom:         wb,
					})
				}
				rowIdx++
				if wt.SessionCount > 0 && wt.Open && rowIdx <= maxWanted {
					collectRun(pi, wi, wt.SessionCount, wtDisabled, 3, metrics.SessionIndent, !hideWorktreeGuides)
				}
			}
			continue
		}

		if proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				if rowIdx > maxWanted {
					break
				}
				wt := tree.WorktreeMeta(pi, wi)
				collectRun(pi, wi, wt.SessionCount, projDisabled || wt.Disabled, 2, flatSessionIndent, false)
			}
			continue
		}
		collectRun(pi, -1, proj.SessionCount, projDisabled, 2, flatSessionIndent, false)
	}
	return dst
}
