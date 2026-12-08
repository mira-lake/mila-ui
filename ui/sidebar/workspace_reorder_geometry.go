package sidebar

import (
	"math"
	"slices"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workspaceDragSlot struct {
	id       string
	x        float32
	y        float32
	w        float32
	h        float32
	headH    float32
	pi       int
	wi       int
	rowStart int
	rowEnd   int
}

type workspaceSlotOverride struct {
	index int
	x     float32
	y     float32
	w     float32
	h     float32
}

// workspaceSlotModel represents sibling geometry for one drag scope.
// Uniform-height session runs use direct O(1) pitch math plus a small slice of
// mounted overrides so large virtualized containers avoid O(N) per-pass slot
// allocations and scans; project and worktree containers use a reused slice of
// variable-height slots.
type workspaceSlotModel struct {
	scope     workspaceDragScope
	uniform   bool
	count     int
	pi        int
	wi        int
	rowStart  int
	baseX     float32
	baseY     float32
	width     float32
	itemH     float32
	pitch     float32
	slots     []workspaceDragSlot
	overrides []workspaceSlotOverride
}

func (m *workspaceSlotModel) len() int {
	if m == nil {
		return 0
	}
	return m.count
}

func (m *workspaceSlotModel) slotAt(i int) workspaceDragSlot {
	if m == nil || i < 0 || i >= m.count {
		return workspaceDragSlot{}
	}
	if !m.uniform {
		return m.slots[i]
	}
	s := workspaceDragSlot{
		x:        m.baseX,
		y:        m.baseY + float32(i)*m.pitch,
		w:        m.width,
		h:        m.itemH,
		headH:    m.itemH,
		pi:       m.pi,
		wi:       m.wi,
		rowStart: m.rowStart + i,
		rowEnd:   m.rowStart + i + 1,
	}
	for _, ov := range m.overrides {
		if ov.index == i {
			s.x = ov.x
			s.y = ov.y
			s.w = ov.w
			s.h = ov.h
			s.headH = ov.h
			break
		}
	}
	return s
}

func (m *workspaceSlotModel) span() (minY, maxBottom float32) {
	if m == nil || m.count <= 0 {
		return 0, 0
	}
	if !m.uniform {
		return workspaceSlotsSpan(m.slots)
	}
	minY = m.baseY
	maxBottom = m.baseY + float32(m.count-1)*m.pitch + m.itemH
	for _, ov := range m.overrides {
		minY = min(minY, ov.y)
		maxBottom = max(maxBottom, ov.y+ov.h)
	}
	return minY, maxBottom
}

func (m *workspaceSlotModel) landingY(from, to int) float32 {
	if m == nil || from < 0 || from >= m.count || to < 0 || to >= m.count {
		return 0
	}
	if !m.uniform {
		return workspaceSlotLandingY(m.slots, from, to)
	}
	toSlot := m.slotAt(to)
	if to > from {
		fromSlot := m.slotAt(from)
		return toSlot.y + toSlot.h - fromSlot.h
	}
	return toSlot.y
}

func (m *workspaceSlotModel) nearestLanding(from, currentTo int, dragTop float32) int {
	if m == nil || m.count <= 0 || from < 0 || from >= m.count {
		return from
	}
	if !m.uniform {
		return workspaceNearestLandingSlotY(m.slots, from, currentTo, dragTop)
	}
	nearest := from
	nearestDist := abs32(dragTop - m.landingY(from, from))
	consider := func(cand int) {
		if cand < 0 || cand >= m.count {
			return
		}
		dist := abs32(dragTop - m.landingY(from, cand))
		if dist < nearestDist || (dist == nearestDist && cand != from && nearest != from && cand < nearest) {
			nearest, nearestDist = cand, dist
		}
	}
	k := int(math.Floor(float64((dragTop-m.baseY)/m.pitch + 0.5)))
	lo := max(0, min(m.count-1, k-1))
	hi := min(m.count-1, max(0, k+1))
	for cand := lo; cand <= hi; cand++ {
		consider(cand)
	}
	for _, ov := range m.overrides {
		consider(ov.index - 1)
		consider(ov.index)
		consider(ov.index + 1)
	}
	if currentTo >= 0 && currentTo < m.count && currentTo != nearest {
		curDist := abs32(dragTop - m.landingY(from, currentTo))
		hysteresis := min(float32(5), m.slotAt(currentTo).h*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

func (m *workspaceSlotModel) cloneForCommit() workspaceSlotModel {
	out := *m
	if m.uniform {
		out.slots = nil
		if len(m.overrides) > 0 {
			out.overrides = slices.Clone(m.overrides)
		} else {
			out.overrides = nil
		}
		return out
	}
	out.overrides = nil
	out.slots = slices.Clone(m.slots)
	return out
}

func workspaceSlotGap(kind workspaceDragKind) float32 {
	switch kind {
	case workspaceDragProject:
		return theme.SpaceHairline + theme.SpaceTight
	case workspaceDragWorktree:
		return theme.SpaceHairline + workspaceWorktreeTopGap
	default:
		return theme.SpaceHairline
	}
}

func workspaceSlotAxis(slot workspaceDragSlot) (start, extent float32) {
	return slot.y, slot.h
}

func workspaceSlotLandingY(slots []workspaceDragSlot, from, to int) float32 {
	return draggeom.Landing(slots, from, to, false, workspaceSlotAxis)
}

func workspaceNearestLandingSlotY(slots []workspaceDragSlot, from, currentTo int, dragTop float32) int {
	nearest, nearestDist := draggeom.Nearest(slots, from, dragTop, false, workspaceSlotAxis)
	if currentTo >= 0 && currentTo < len(slots) && currentTo != nearest {
		curDist := abs32(dragTop - workspaceSlotLandingY(slots, from, currentTo))
		hysteresis := min(float32(5), slots[currentTo].h*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

func workspaceSlotsSpan(slots []workspaceDragSlot) (minY, maxBottom float32) {
	if len(slots) == 0 {
		return 0, 0
	}
	minY = slots[0].y
	maxBottom = slots[0].y + slots[0].h
	for _, s := range slots[1:] {
		minY = min(minY, s.y)
		maxBottom = max(maxBottom, s.y+s.h)
	}
	return minY, maxBottom
}

func workspaceClampVelocity(vy float32) float32 {
	return max(-workspaceDragMaxVelocity, min(workspaceDragMaxVelocity, vy))
}

func workspaceRectVisualTop(tb, ub ui.Rect, fallback float32) float32 {
	if tb.W <= 0 || ub.H <= 0 {
		return fallback
	}
	return ub.Y - tb.Y
}

func workspaceUnitVisualTop(treeRoot, unit ui.Element, fallback float32) float32 {
	return workspaceRectVisualTop(treeRoot.Bounds(), unit.Bounds(), fallback)
}

func workspaceComputeAnalyticalSlots(
	slotScratch *[]workspaceDragSlot,
	projects []WorkspaceProject,
	showWorktrees bool,
	scope workspaceDragScope,
	treeWidth float32,
) workspaceSlotModel {
	model := workspaceSlotModel{scope: scope}
	var slots []workspaceDragSlot
	if scope.kind != workspaceDragSession && slotScratch != nil {
		slots = (*slotScratch)[:0]
	}
	rowIdx := 0
	y := float32(0)

	stepRow := func(topMargin, height float32) (top, bottom float32, idx int) {
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		y += topMargin
		top = y
		bottom = y + height
		y = bottom
		idx = rowIdx
		rowIdx++
		return top, bottom, idx
	}

	stepSessionRun := func(pi, wi int, sessions []WorkspaceSession, collect bool) bool {
		n := len(sessions)
		if n == 0 {
			return false
		}
		if rowIdx > 0 {
			y += theme.SpaceHairline
		}
		firstY := y
		runStart := rowIdx
		y = firstY + float32(n-1)*workspaceSessionPitch + workspaceSessionHeight
		rowIdx += n
		if !collect {
			return false
		}
		model.uniform = true
		model.count = n
		model.pi = pi
		model.wi = wi
		model.rowStart = runStart
		model.baseX = 0
		model.baseY = firstY
		model.width = treeWidth
		model.itemH = workspaceSessionHeight
		model.pitch = workspaceSessionPitch
		return true
	}

	for pi := range projects {
		proj := &projects[pi]
		projTop := float32(0)
		if pi > 0 {
			projTop = theme.SpaceTight
		}
		pt, pb, pRowIdx := stepRow(projTop, workspaceProjectHeight)
		projSlotIdx := -1
		if scope.kind == workspaceDragProject {
			projSlotIdx = len(slots)
			slots = append(slots, workspaceDragSlot{
				id:       proj.ID,
				x:        0,
				y:        pt,
				w:        treeWidth,
				h:        pb - pt,
				headH:    pb - pt,
				pi:       pi,
				wi:       -1,
				rowStart: pRowIdx,
				rowEnd:   rowIdx,
			})
		}

		if *workspaceProjectOpen(proj) {
			if showWorktrees && len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					wtTop := float32(0)
					if wi > 0 {
						wtTop = workspaceWorktreeTopGap
					}
					wtT, wtB, wRowIdx := stepRow(wtTop, workspaceWorktreeHeight)
					wtSlotIdx := -1
					if scope.kind == workspaceDragWorktree && proj.ID == scope.projectID {
						wtSlotIdx = len(slots)
						slots = append(slots, workspaceDragSlot{
							id:       wt.ID,
							x:        0,
							y:        wtT,
							w:        treeWidth,
							h:        wtB - wtT,
							headH:    wtB - wtT,
							pi:       pi,
							wi:       wi,
							rowStart: wRowIdx,
							rowEnd:   rowIdx,
						})
					}
					if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
						collect := scope.kind == workspaceDragSession && scope.hasWorktree &&
							proj.ID == scope.projectID && wt.ID == scope.worktreeID
						if stepSessionRun(pi, wi, wt.Sessions, collect) {
							return model
						}
					}
					if wtSlotIdx >= 0 {
						slots[wtSlotIdx].h = y - slots[wtSlotIdx].y
						slots[wtSlotIdx].rowEnd = rowIdx
					}
				}
				if scope.kind == workspaceDragWorktree && proj.ID == scope.projectID {
					break
				}
			} else if len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					collect := scope.kind == workspaceDragSession && scope.hasWorktree &&
						proj.ID == scope.projectID && wt.ID == scope.worktreeID
					if stepSessionRun(pi, wi, wt.Sessions, collect) {
						return model
					}
				}
			} else {
				collect := scope.kind == workspaceDragSession && !scope.hasWorktree && proj.ID == scope.projectID
				if stepSessionRun(pi, -1, proj.Sessions, collect) {
					return model
				}
			}
		}

		if projSlotIdx >= 0 {
			slots[projSlotIdx].h = y - slots[projSlotIdx].y
			slots[projSlotIdx].rowEnd = rowIdx
		}
	}

	if scope.kind != workspaceDragSession {
		if slotScratch != nil {
			*slotScratch = slots
		}
		model.slots = slots
		model.count = len(slots)
	}
	return model
}

func workspaceComputeSlotModel(
	slotScratch *[]workspaceDragSlot,
	overrideScratch *[]workspaceSlotOverride,
	projects []WorkspaceProject,
	showWorktrees bool,
	scope workspaceDragScope,
	treeRoot ui.Element,
	entries []workspaceDragEntry,
	virtual bool,
) workspaceSlotModel {
	tb := treeRoot.LayoutBounds()
	model := workspaceComputeAnalyticalSlots(slotScratch, projects, showWorktrees, scope, tb.W)
	if model.count == 0 || tb.H <= 0 || len(entries) == 0 {
		return model
	}

	if model.uniform {
		calibrated := false
		var overrides []workspaceSlotOverride
		if overrideScratch != nil {
			overrides = (*overrideScratch)[:0]
		}
		for i := range entries {
			e := &entries[i]
			if !scope.matchesSibling(e) {
				continue
			}
			idx := e.sessionIdx
			if idx < 0 || idx >= model.count {
				continue
			}
			b := e.rowBounds
			if !virtual && e.unitBounds.W > 0 && e.unitBounds.H > 0 {
				b = e.unitBounds
			}
			if b.W <= 0 || b.H <= 0 {
				continue
			}
			relX := b.X - tb.X
			relY := b.Y - tb.Y
			if !calibrated {
				model.baseX = relX
				model.width = b.W
				model.baseY = relY - float32(idx)*model.pitch
				calibrated = true
			}
			expectedY := model.baseY + float32(idx)*model.pitch
			if abs32(relY-expectedY) > 0.5 || abs32(b.H-model.itemH) > 0.5 || abs32(relX-model.baseX) > 0.5 || abs32(b.W-model.width) > 0.5 {
				overrides = append(overrides, workspaceSlotOverride{
					index: idx,
					x:     relX,
					y:     relY,
					w:     b.W,
					h:     b.H,
				})
			}
		}
		if overrideScratch != nil {
			*overrideScratch = overrides
		}
		model.overrides = overrides
		return model
	}

	// Refine variable-height project/worktree slots from mounted LayoutBounds
	// using direct sibling index lookup (zero map allocation).
	for i := range entries {
		e := &entries[i]
		if !scope.matchesSibling(e) {
			continue
		}
		idx := scope.slotIndexOf(e)
		if idx < 0 || idx >= len(model.slots) || model.slots[idx].id != e.itemID {
			continue
		}
		s := &model.slots[idx]
		if !virtual {
			if ub := e.unitBounds; ub.W > 0 && ub.H > 0 {
				s.x = ub.X - tb.X
				s.y = ub.Y - tb.Y
				s.w = ub.W
				s.h = ub.H
			}
			if e.rowBounds.H > 0 {
				s.headH = e.rowBounds.H
			}
			continue
		}
		if rb := e.rowBounds; rb.W > 0 && rb.H > 0 {
			analyticalSpan := s.h
			s.x = rb.X - tb.X
			s.y = rb.Y - tb.Y
			s.w = rb.W
			s.headH = rb.H
			s.h = max(rb.H, analyticalSpan)
		}
	}
	return model
}

func workspaceCaptureSiblingVisualYs(
	treeRoot ui.Element,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	scope workspaceDragScope,
	slots *workspaceSlotModel,
) map[workspaceNodeID]workspaceCapturedVisualY {
	tb := treeRoot.Bounds()
	if tb.W <= 0 || len(units) != len(frame.entries) || len(rows) != len(frame.entries) {
		return nil
	}
	out := make(map[workspaceNodeID]workspaceCapturedVisualY, 8)
	if !frame.virtual {
		for i := range frame.entries {
			e := &frame.entries[i]
			if !scope.matchesSibling(e) || !units[i].Valid() {
				continue
			}
			ub := units[i].Bounds()
			if ub.H <= 0 {
				continue
			}
			idx := scope.slotIndexOf(e)
			if idx < 0 || idx >= slots.len() {
				continue
			}
			out[e.nodeID] = workspaceCapturedVisualY{index: idx, y: ub.Y - tb.Y}
		}
		return out
	}
	for i := range frame.entries {
		e := &frame.entries[i]
		unitID, ok := scope.virtualUnitID(e)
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
		idx := scope.slotIndexOf(e)
		if idx < 0 || idx >= slots.len() {
			continue
		}
		slot := slots.slotAt(idx)
		rowOffset := e.staticY - slot.y
		out[unitID] = workspaceCapturedVisualY{index: idx, y: (rb.Y - tb.Y) - rowOffset}
	}
	return out
}

type workspaceRowRange struct {
	start int
	end   int
}

func workspaceAddRowRange(ranges []workspaceRowRange, start, end, totalRows int) []workspaceRowRange {
	if start < 0 {
		start = 0
	}
	if end > totalRows {
		end = totalRows
	}
	if start >= end {
		return ranges
	}
	ranges = append(ranges, workspaceRowRange{start: start, end: end})
	// Insertion sort the newly appended range into position and merge overlaps.
	for i := len(ranges) - 1; i > 0 && ranges[i].start < ranges[i-1].start; i-- {
		ranges[i], ranges[i-1] = ranges[i-1], ranges[i]
	}
	w := 0
	for i := 1; i < len(ranges); i++ {
		if ranges[i].start <= ranges[w].end {
			if ranges[i].end > ranges[w].end {
				ranges[w].end = ranges[i].end
			}
		} else {
			w++
			ranges[w] = ranges[i]
		}
	}
	return ranges[:w+1]
}

func workspaceRowInRanges(idx int, ranges []workspaceRowRange) bool {
	for _, r := range ranges {
		if idx < r.start {
			return false
		}
		if idx < r.end {
			return true
		}
	}
	return false
}

// workspaceRunVisibleIndices returns the half-open slice [lo, hi) of indices in
// a uniform session run starting at firstY whose bounds intersect [qTop, qBottom].
func workspaceRunVisibleIndices(firstY float32, n int, qTop, qBottom float32) (lo, hi int) {
	if n <= 0 {
		return 0, 0
	}
	runBottom := firstY + float32(n-1)*workspaceSessionPitch + workspaceSessionHeight
	if runBottom < qTop || firstY > qBottom {
		return 0, 0
	}
	lo = 0
	if firstY+workspaceSessionHeight < qTop {
		lo = int((qTop-firstY-workspaceSessionHeight)/workspaceSessionPitch) + 1
		if lo < 0 {
			lo = 0
		} else if lo >= n {
			lo = n - 1
		}
		for lo > 0 && firstY+float32(lo-1)*workspaceSessionPitch+workspaceSessionHeight >= qTop {
			lo--
		}
		for lo < n && firstY+float32(lo)*workspaceSessionPitch+workspaceSessionHeight < qTop {
			lo++
		}
	}
	hi = n
	if firstY+float32(n-1)*workspaceSessionPitch > qBottom {
		hi = int((qBottom-firstY)/workspaceSessionPitch) + 1
		if hi < 0 {
			hi = 0
		} else if hi > n {
			hi = n
		}
		for hi > 0 && firstY+float32(hi-1)*workspaceSessionPitch > qBottom {
			hi--
		}
		for hi < n && firstY+float32(hi)*workspaceSessionPitch <= qBottom {
			hi++
		}
	}
	if lo >= hi {
		return 0, 0
	}
	return lo, hi
}

// workspaceSlotVisibleRowRange inverse-maps static-space [qTop, qBottom] into
// the half-open row-index interval [startRow, endRow) belonging to slot.
func workspaceSlotVisibleRowRange(
	projects []WorkspaceProject,
	showWorktrees bool,
	kind workspaceDragKind,
	slot workspaceDragSlot,
	qTop, qBottom float32,
) (startRow, endRow int, ok bool) {
	if slot.rowStart >= slot.rowEnd || slot.y+slot.h < qTop || slot.y > qBottom {
		return 0, 0, false
	}
	if kind == workspaceDragSession || slot.rowEnd == slot.rowStart+1 {
		return slot.rowStart, slot.rowEnd, true
	}

	firstVis, lastVis := -1, -1
	recordRange := func(s, e int) {
		if s >= e {
			return
		}
		if firstVis < 0 || s < firstVis {
			firstVis = s
		}
		if e > lastVis {
			lastVis = e
		}
	}
	checkRow := func(idx int, top, bottom float32) {
		if bottom >= qTop && top <= qBottom {
			recordRange(idx, idx+1)
		}
	}
	checkRun := func(runStart int, firstY float32, n int) float32 {
		if n <= 0 {
			return firstY
		}
		lo, hi := workspaceRunVisibleIndices(firstY, n, qTop, qBottom)
		if lo < hi {
			recordRange(runStart+lo, runStart+hi)
		}
		return firstY + float32(n-1)*workspaceSessionPitch + workspaceSessionHeight
	}

	switch kind {
	case workspaceDragWorktree:
		if slot.pi < 0 || slot.pi >= len(projects) {
			return 0, 0, false
		}
		proj := &projects[slot.pi]
		if slot.wi < 0 || slot.wi >= len(proj.Worktrees) {
			return 0, 0, false
		}
		wt := &proj.Worktrees[slot.wi]
		checkRow(slot.rowStart, slot.y, slot.y+workspaceWorktreeHeight)
		if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
			firstY := slot.y + workspaceWorktreeHeight + theme.SpaceHairline
			checkRun(slot.rowStart+1, firstY, len(wt.Sessions))
		}

	case workspaceDragProject:
		if slot.pi < 0 || slot.pi >= len(projects) {
			return 0, 0, false
		}
		proj := &projects[slot.pi]
		rowIdx := slot.rowStart
		y := slot.y
		checkRow(rowIdx, y, y+workspaceProjectHeight)
		y += workspaceProjectHeight
		rowIdx++
		if *workspaceProjectOpen(proj) {
			if showWorktrees && len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					y += theme.SpaceHairline
					if wi > 0 {
						y += workspaceWorktreeTopGap
					}
					checkRow(rowIdx, y, y+workspaceWorktreeHeight)
					y += workspaceWorktreeHeight
					rowIdx++
					if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
						y += theme.SpaceHairline
						y = checkRun(rowIdx, y, len(wt.Sessions))
						rowIdx += len(wt.Sessions)
					}
					if y > qBottom {
						break
					}
				}
			} else if len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					n := len(proj.Worktrees[wi].Sessions)
					if n == 0 {
						continue
					}
					y += theme.SpaceHairline
					y = checkRun(rowIdx, y, n)
					rowIdx += n
					if y > qBottom {
						break
					}
				}
			} else if len(proj.Sessions) > 0 {
				y += theme.SpaceHairline
				checkRun(rowIdx, y, len(proj.Sessions))
			}
		}
	}

	if firstVis < 0 || lastVis <= firstVis {
		return 0, 0, false
	}
	return max(slot.rowStart, firstVis), min(slot.rowEnd, lastVis), true
}

func workspaceAppendActiveVirtualRanges(
	ranges []workspaceRowRange,
	projects []WorkspaceProject,
	showWorktrees bool,
	totalRows int,
	model *workspaceSlotModel,
	activeIdx, targetIdx int,
	visY, viewTop, viewBottom float32,
) []workspaceRowRange {
	if model == nil || activeIdx < 0 || activeIdx >= model.len() {
		return ranges
	}
	const overscanPx = 2 * workspaceSessionPitch

	// 1. Inverse-map the visible viewport into the lifted dragged unit.
	activeSlot := model.slotAt(activeIdx)
	ranges = workspaceAddRowRange(ranges, activeSlot.rowStart, activeSlot.rowStart+1, totalRows)
	dragOffsetY := visY - activeSlot.y
	if s, e, ok := workspaceSlotVisibleRowRange(
		projects, showWorktrees, model.scope.kind, activeSlot,
		viewTop-dragOffsetY-overscanPx, viewBottom-dragOffsetY+overscanPx,
	); ok {
		ranges = workspaceAddRowRange(ranges, s, e, totalRows)
	}

	// 2. Inverse-map the visible viewport into displaced sibling units.
	if targetIdx < 0 || targetIdx >= model.len() || targetIdx == activeIdx {
		return ranges
	}
	step := activeSlot.h + workspaceSlotGap(model.scope.kind)
	var loIdx, hiIdx int
	var shift float32
	if targetIdx > activeIdx {
		loIdx, hiIdx = activeIdx+1, targetIdx+1
		shift = -step
	} else {
		loIdx, hiIdx = targetIdx, activeIdx
		shift = step
	}
	qTop := viewTop - shift - overscanPx
	qBottom := viewBottom - shift + overscanPx

	if model.uniform {
		lo, hi := workspaceRunVisibleIndices(model.baseY, model.count, qTop, qBottom)
		lo = max(lo, loIdx)
		hi = min(hi, hiIdx)
		if lo < hi {
			ranges = workspaceAddRowRange(ranges, model.rowStart+lo, model.rowStart+hi, totalRows)
		}
		return ranges
	}

	shifted := model.slots[loIdx:hiIdx]
	first := sort.Search(len(shifted), func(i int) bool {
		return shifted[i].y+shifted[i].h >= qTop
	})
	for i := first; i < len(shifted); i++ {
		if shifted[i].y > qBottom {
			break
		}
		if s, e, ok := workspaceSlotVisibleRowRange(projects, showWorktrees, model.scope.kind, shifted[i], qTop, qBottom); ok {
			ranges = workspaceAddRowRange(ranges, s, e, totalRows)
		}
	}
	return ranges
}

func workspaceAppendVirtualDragRanges(
	ranges []workspaceRowRange,
	dragFrame *workspaceDragFrame,
	treeRoot ui.Element,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	totalRows int,
	viewTop, viewBottom float32,
	reduced bool,
) []workspaceRowRange {
	if dragFrame == nil || dragFrame.state == nil {
		return ranges
	}
	d := dragFrame.state
	tb := treeRoot.LayoutBounds()

	// Active lifted drag: predict current frame visY and targetIdx from pointer
	// position so mounted rows match stepWorkspaceDrag on the exact same frame.
	if dragFrame.enabled && d.lifted && !d.canceled && d.showWorktrees == o.ShowWorktrees &&
		d.virtual && workspaceDragCallbackActive(o, d.scope.kind) {
		curIdx, eligible := workspaceVerifySiblings(projects, treeDisabled, o.ShowWorktrees, d.scope, d.pressID.itemID, d.siblingSnapshot)
		if eligible && curIdx >= 0 {
			model := workspaceComputeAnalyticalSlots(&d.slotScratch, projects, o.ShowWorktrees, d.scope, tb.W)
			if model.len() == len(d.siblingSnapshot) {
				visY := d.dragVisualY
				targetIdx := d.toIndex
				if tb.H > 0 {
					_, ptrY, _ := treeRoot.PointerPosition()
					minY, maxBottom := model.span()
					h := model.slotAt(curIdx).h
					visY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-h+4))
					targetIdx = model.nearestLanding(curIdx, targetIdx, visY)
				}
				return workspaceAppendActiveVirtualRanges(ranges, projects, o.ShowWorktrees, totalRows, &model, curIdx, targetIdx, visY, viewTop, viewBottom)
			}
		}
	}

	// Pending commit awaiting committed-layout delivery still paints lifted pose.
	if p := d.pendingCommit; p != nil && p.phase != workspaceCommitDelivered && p.showWorktrees == o.ShowWorktrees {
		return workspaceAppendActiveVirtualRanges(ranges, projects, o.ShowWorktrees, totalRows, &p.slots, p.fromIndex, p.toIndex, p.visualY, viewTop, viewBottom)
	}

	// Settling or returning units keep their displaced visible slices mounted.
	if !reduced && d.returningScope.kind != workspaceDragNone && (len(d.settles) > 0 || (d.returningActive && len(d.returningOffsets) > 0)) {
		model := workspaceComputeAnalyticalSlots(&d.slotScratch, projects, o.ShowWorktrees, d.returningScope, tb.W)
		if model.len() > 0 {
			const overscanPx = 2 * workspaceSessionPitch
			findSlotIdx := func(id workspaceNodeID) int {
				if model.uniform {
					if model.pi < 0 || model.pi >= len(projects) {
						return -1
					}
					var sessions []WorkspaceSession
					if model.wi >= 0 {
						if model.wi >= len(projects[model.pi].Worktrees) {
							return -1
						}
						sessions = projects[model.pi].Worktrees[model.wi].Sessions
					} else {
						sessions = projects[model.pi].Sessions
					}
					for i := range sessions {
						if sessions[i].ID == id.itemID {
							return i
						}
					}
					return -1
				}
				for i := range model.slots {
					if model.slots[i].id == id.itemID {
						return i
					}
				}
				return -1
			}
			appendOffset := func(id workspaceNodeID, offset float32) {
				if abs32(offset) <= 1 {
					return
				}
				idx := findSlotIdx(id)
				if idx < 0 || idx >= model.len() {
					return
				}
				slot := model.slotAt(idx)
				if s, e, ok := workspaceSlotVisibleRowRange(
					projects, o.ShowWorktrees, d.returningScope.kind, slot,
					viewTop-offset-overscanPx, viewBottom-offset+overscanPx,
				); ok {
					ranges = workspaceAddRowRange(ranges, s, e, totalRows)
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

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
