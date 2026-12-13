package sidebarcore

import (
	"cmp"
	"math"
	"slices"
	"sort"
)

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFiniteRect(r Rect) bool {
	return isFinite32(r.X) && isFinite32(r.Y) && isFinite32(r.W) && isFinite32(r.H)
}

// Rect is a plain scalar rectangle in logical DIP coordinates.
type Rect struct {
	X, Y, W, H float32
}

// DragSlot holds analytical or layout-calibrated coordinates and row ranges
// for one draggable sibling unit.
type DragSlot struct {
	ID       string
	X        float32
	Y        float32
	W        float32
	H        float32
	HeadH    float32
	PI       int
	WI       int
	RowStart int
	RowEnd   int
}

// SlotOverride records one mounted sibling whose measured bounds deviate from
// uniform analytical pitch.
type SlotOverride struct {
	Index int
	X     float32
	Y     float32
	W     float32
	H     float32
}

// SlotModel represents sibling geometry for one drag scope. Uniform-height
// session runs use O(1) pitch math plus mounted overrides so large virtualized
// containers avoid O(N) per-frame slot slices; project and worktree containers
// store variable-height slots in a caller-reused scratch slice.
type SlotModel struct {
	Scope           DragScope
	Uniform         bool
	Count           int
	PI              int
	WI              int
	RowStart        int
	BaseX           float32
	BaseY           float32
	Width           float32
	ItemH           float32
	Pitch           float32
	Slots           []DragSlot
	Overrides       []SlotOverride
	overridesSorted bool
}

// Len returns the number of sibling slots represented by m.
func (m *SlotModel) Len() int {
	if m == nil {
		return 0
	}
	return m.Count
}

// SlotAt returns slot i, or the zero DragSlot when i is out of range.
func (m *SlotModel) SlotAt(i int) DragSlot {
	if m == nil || i < 0 || i >= m.Count {
		return DragSlot{}
	}
	if !m.Uniform {
		if i >= len(m.Slots) {
			return DragSlot{}
		}
		return m.Slots[i]
	}
	s := DragSlot{
		X:        m.BaseX,
		Y:        m.BaseY + float32(i)*m.Pitch,
		W:        m.Width,
		H:        m.ItemH,
		HeadH:    m.ItemH,
		PI:       m.PI,
		WI:       m.WI,
		RowStart: m.RowStart + i,
		RowEnd:   m.RowStart + i + 1,
	}
	if ov, ok := m.findOverride(i); ok {
		s.X = ov.X
		s.Y = ov.Y
		s.W = ov.W
		s.H = ov.H
		s.HeadH = ov.H
	}
	return s
}

func (m *SlotModel) findOverride(i int) (SlotOverride, bool) {
	if len(m.Overrides) == 0 {
		return SlotOverride{}, false
	}
	if m.overridesSorted {
		pos := sort.Search(len(m.Overrides), func(j int) bool {
			return m.Overrides[j].Index >= i
		})
		if pos < len(m.Overrides) && m.Overrides[pos].Index == i {
			return m.Overrides[pos], true
		}
		return SlotOverride{}, false
	}
	for _, ov := range m.Overrides {
		if ov.Index == i {
			return ov, true
		}
	}
	return SlotOverride{}, false
}

// Span returns the minimum top Y and maximum bottom Y across all slots in m.
func (m *SlotModel) Span() (minY, maxBottom float32) {
	if m == nil || m.Count <= 0 {
		return 0, 0
	}
	if !m.Uniform {
		return SlotsSpan(m.Slots)
	}
	minY = m.BaseY
	maxBottom = m.BaseY + float32(m.Count-1)*m.Pitch + m.ItemH
	for _, ov := range m.Overrides {
		minY = min(minY, ov.Y)
		maxBottom = max(maxBottom, ov.Y+ov.H)
	}
	return minY, maxBottom
}

// LandingY returns the moving unit's top coordinate when moved from index from
// to index to.
func (m *SlotModel) LandingY(from, to int) float32 {
	if m == nil || from < 0 || from >= m.Count || to < 0 || to >= m.Count {
		return 0
	}
	if !m.Uniform {
		return SlotLandingY(m.Slots, from, to)
	}
	toSlot := m.SlotAt(to)
	if to > from {
		fromSlot := m.SlotAt(from)
		return toSlot.Y + toSlot.H - fromSlot.H
	}
	return toSlot.Y
}

// ClampDragVisualY bounds the dragged item's visual top Y to the container
// span with a 4-DIP rubber-band allowance.
func (m *SlotModel) ClampDragVisualY(from int, pointerY, grabOffsetY float32) float32 {
	if m == nil || from < 0 || from >= m.Count {
		return 0
	}
	minY, maxBottom := m.Span()
	h := m.SlotAt(from).H
	return max(minY-4, min(pointerY-grabOffsetY, maxBottom-h+4))
}

// NearestLanding returns the closest target slot index for a lifted item at
// dragTop, applying slight hysteresis around currentTo to prevent chatter.
func (m *SlotModel) NearestLanding(from, currentTo int, dragTop float32) int {
	if m == nil || m.Count <= 0 || from < 0 || from >= m.Count {
		return from
	}
	if !m.Uniform {
		return NearestLandingSlotY(m.Slots, from, currentTo, dragTop)
	}
	fromSlot := m.SlotAt(from)
	landingY := func(to int) float32 {
		if to == from {
			return fromSlot.Y
		}
		toSlot := m.SlotAt(to)
		if to > from {
			return toSlot.Y + toSlot.H - fromSlot.H
		}
		return toSlot.Y
	}
	nearest := from
	nearestDist := abs32(dragTop - fromSlot.Y)
	consider := func(cand int) {
		if cand < 0 || cand >= m.Count {
			return
		}
		dist := abs32(dragTop - landingY(cand))
		if dist < nearestDist || (dist == nearestDist && cand != from && nearest != from && cand < nearest) {
			nearest, nearestDist = cand, dist
		}
	}
	if m.Pitch > 0 && isFinite32(dragTop) && isFinite32(m.BaseY) {
		k := int(math.Floor(float64((dragTop-m.BaseY)/m.Pitch + 0.5)))
		lo := max(0, min(m.Count-1, k-1))
		hi := min(m.Count-1, max(0, k+1))
		for cand := lo; cand <= hi; cand++ {
			consider(cand)
		}
	} else {
		for cand := range m.Count {
			consider(cand)
		}
	}
	lastCand := -2
	for _, ov := range m.Overrides {
		for cand := ov.Index - 1; cand <= ov.Index+1; cand++ {
			if m.overridesSorted && cand <= lastCand {
				continue
			}
			consider(cand)
			if m.overridesSorted && cand > lastCand {
				lastCand = cand
			}
		}
	}
	if currentTo >= 0 && currentTo < m.Count && currentTo != nearest {
		curDist := abs32(dragTop - landingY(currentTo))
		hysteresis := min(float32(5), m.SlotAt(currentTo).H*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

// CloneForCommit returns a detached copy of m suitable for post-release commit
// reconciliation, normalizing empty slices to nil.
func (m *SlotModel) CloneForCommit() SlotModel {
	if m == nil {
		return SlotModel{}
	}
	out := *m
	if m.Uniform {
		out.Slots = nil
		if len(m.Overrides) > 0 {
			out.Overrides = slices.Clone(m.Overrides)
		} else {
			out.Overrides = nil
		}
		return out
	}
	out.Overrides = nil
	if len(m.Slots) > 0 {
		out.Slots = slices.Clone(m.Slots)
	} else {
		out.Slots = nil
	}
	return out
}

// SlotLandingY computes the leading Y coordinate for moving slot from to to in
// a variable-height slice.
func SlotLandingY(slots []DragSlot, from, to int) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	if to > from {
		return slots[to].Y + slots[to].H - slots[from].H
	}
	return slots[to].Y
}

// NearestLandingSlotY picks the closest landing index in slots for dragTop
// with hysteresis around currentTo.
func NearestLandingSlotY(slots []DragSlot, from, currentTo int, dragTop float32) int {
	if len(slots) == 0 || from < 0 || from >= len(slots) {
		return from
	}
	nearest := from
	nearestDist := abs32(dragTop - SlotLandingY(slots, from, from))
	for cand := range slots {
		if d := abs32(dragTop - SlotLandingY(slots, from, cand)); d < nearestDist {
			nearest, nearestDist = cand, d
		}
	}
	if currentTo >= 0 && currentTo < len(slots) && currentTo != nearest {
		curDist := abs32(dragTop - SlotLandingY(slots, from, currentTo))
		hysteresis := min(float32(5), slots[currentTo].H*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

// SlotsSpan returns the minimum Y and maximum bottom across slots.
func SlotsSpan(slots []DragSlot) (minY, maxBottom float32) {
	if len(slots) == 0 {
		return 0, 0
	}
	minY = slots[0].Y
	maxBottom = slots[0].Y + slots[0].H
	for _, s := range slots[1:] {
		minY = min(minY, s.Y)
		maxBottom = max(maxBottom, s.Y+s.H)
	}
	return minY, maxBottom
}

// NeighborShift returns the displacement for sibling i when an item moves from
// from to to with stride step.
func NeighborShift(i, from, to int, step float32) float32 {
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}

// RectVisualTop returns unitBounds.Y relative to treeBounds.Y, or fallback when
// either rectangle is unmeasured.
func RectVisualTop(treeBounds, unitBounds Rect, fallback float32) float32 {
	if !isFiniteRect(treeBounds) || !isFiniteRect(unitBounds) || treeBounds.W <= 0 || unitBounds.H <= 0 {
		return fallback
	}
	top := unitBounds.Y - treeBounds.Y
	if !isFinite32(top) {
		return fallback
	}
	return top
}

// SlotMeasureEntry carries measured layout bounds for one mounted row supplied
// via index callback during slot model calibration.
type SlotMeasureEntry struct {
	Kind        NodeKind
	ProjectID   string
	WorktreeID  string
	HasWorktree bool
	ItemID      string
	ProjectIdx  int
	WorktreeIdx int
	SessionIdx  int
	RowBounds   Rect
	UnitBounds  Rect
}

// ComputeAnalyticalSlots computes pure analytical sibling slot geometry for
// scope without touching any UI elements. When scope.Kind is not NodeSession,
// slotScratch is reused to avoid allocations.
func ComputeAnalyticalSlots[T Tree](
	slotScratch *[]DragSlot,
	tree T,
	showWorktrees bool,
	scope DragScope,
	metrics LayoutMetrics,
	treeWidth float32,
) SlotModel {
	model := SlotModel{Scope: scope}
	var slots []DragSlot
	oldScratchLen := 0
	if scope.Kind != NodeSession && slotScratch != nil {
		oldScratchLen = len(*slotScratch)
		slots = (*slotScratch)[:0]
	}
	pitch := metrics.SessionPitch()
	rowIdx := 0
	y := float32(0)

	stepRow := func(topMargin, height float32) (top, bottom float32, idx int) {
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		y += topMargin
		top = y
		bottom = y + height
		y = bottom
		idx = rowIdx
		rowIdx++
		return top, bottom, idx
	}

	stepSessionRun := func(pi, wi, n int, collect bool) bool {
		if n <= 0 {
			return false
		}
		if rowIdx > 0 {
			y += metrics.RowGap
		}
		firstY := y
		runStart := rowIdx
		y = firstY + float32(n-1)*pitch + metrics.SessionHeight
		rowIdx += n
		if !collect {
			return false
		}
		model.Uniform = true
		model.Count = n
		model.PI = pi
		model.WI = wi
		model.RowStart = runStart
		model.BaseX = 0
		model.BaseY = firstY
		model.Width = treeWidth
		model.ItemH = metrics.SessionHeight
		model.Pitch = pitch
		return true
	}

	pCount := tree.ProjectCount()
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		projTop := float32(0)
		if pi > 0 {
			projTop = metrics.ProjectTopGap
		}
		pt, pb, pRowIdx := stepRow(projTop, metrics.ProjectHeight)
		projSlotIdx := -1
		if scope.Kind == NodeProject {
			projSlotIdx = len(slots)
			slots = append(slots, DragSlot{
				ID:       proj.ID,
				X:        0,
				Y:        pt,
				W:        treeWidth,
				H:        pb - pt,
				HeadH:    pb - pt,
				PI:       pi,
				WI:       -1,
				RowStart: pRowIdx,
				RowEnd:   rowIdx,
			})
		}

		if proj.Open {
			if showWorktrees && proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					wtTop := float32(0)
					if wi > 0 {
						wtTop = metrics.WorktreeTopGap
					}
					wtT, wtB, wRowIdx := stepRow(wtTop, metrics.WorktreeHeight)
					wtSlotIdx := -1
					if scope.Kind == NodeWorktree && proj.ID == scope.ProjectID {
						wtSlotIdx = len(slots)
						slots = append(slots, DragSlot{
							ID:       wt.ID,
							X:        0,
							Y:        wtT,
							W:        treeWidth,
							H:        wtB - wtT,
							HeadH:    wtB - wtT,
							PI:       pi,
							WI:       wi,
							RowStart: wRowIdx,
							RowEnd:   rowIdx,
						})
					}
					if wt.SessionCount > 0 && wt.Open {
						collect := scope.Kind == NodeSession && scope.HasWorktree &&
							proj.ID == scope.ProjectID && wt.ID == scope.WorktreeID
						if stepSessionRun(pi, wi, wt.SessionCount, collect) {
							return model
						}
					}
					if wtSlotIdx >= 0 {
						slots[wtSlotIdx].H = y - slots[wtSlotIdx].Y
						slots[wtSlotIdx].RowEnd = rowIdx
					}
				}
				if scope.Kind == NodeWorktree && proj.ID == scope.ProjectID {
					break
				}
			} else if proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					collect := scope.Kind == NodeSession && scope.HasWorktree &&
						proj.ID == scope.ProjectID && wt.ID == scope.WorktreeID
					if stepSessionRun(pi, wi, wt.SessionCount, collect) {
						return model
					}
				}
			} else {
				collect := scope.Kind == NodeSession && !scope.HasWorktree && proj.ID == scope.ProjectID
				if stepSessionRun(pi, -1, proj.SessionCount, collect) {
					return model
				}
			}
		}

		if projSlotIdx >= 0 {
			slots[projSlotIdx].H = y - slots[projSlotIdx].Y
			slots[projSlotIdx].RowEnd = rowIdx
		}
	}

	if scope.Kind != NodeSession {
		if slotScratch != nil {
			if len(slots) < oldScratchLen {
				clear((*slotScratch)[len(slots):oldScratchLen])
			}
			*slotScratch = slots
		}
		model.Slots = slots
		model.Count = len(slots)
	}
	return model
}

// CalibrateSlotModel refines an analytical SlotModel using measured bounds
// supplied via index callback (zero slice cloning).
func CalibrateSlotModel(
	model SlotModel,
	overrideScratch *[]SlotOverride,
	treeBounds Rect,
	virtual bool,
	entryCount int,
	entryAt func(int) SlotMeasureEntry,
) SlotModel {
	if model.Count == 0 || !isFiniteRect(treeBounds) || treeBounds.H <= 0 || entryCount <= 0 || entryAt == nil {
		return model
	}

	if model.Uniform {
		calibrated := false
		var overrides []SlotOverride
		if overrideScratch != nil {
			overrides = (*overrideScratch)[:0]
		}
		strictlyIncreasing := true
		for i := range entryCount {
			e := entryAt(i)
			if !model.Scope.MatchesSibling(e.Kind, e.ProjectID, e.WorktreeID, e.HasWorktree) {
				continue
			}
			idx := e.SessionIdx
			if idx < 0 || idx >= model.Count {
				continue
			}
			b := e.RowBounds
			if !virtual && isFiniteRect(e.UnitBounds) && e.UnitBounds.W > 0 && e.UnitBounds.H > 0 {
				b = e.UnitBounds
			}
			if !isFiniteRect(b) || b.W <= 0 || b.H <= 0 {
				continue
			}
			relX := b.X - treeBounds.X
			relY := b.Y - treeBounds.Y
			if !isFinite32(relX) || !isFinite32(relY) {
				continue
			}
			if !calibrated {
				baseY := relY - float32(idx)*model.Pitch
				if !isFinite32(baseY) {
					continue
				}
				model.BaseX = relX
				model.Width = b.W
				model.BaseY = baseY
				calibrated = true
			}
			expectedY := model.BaseY + float32(idx)*model.Pitch
			if abs32(relY-expectedY) > 0.5 || abs32(b.H-model.ItemH) > 0.5 || abs32(relX-model.BaseX) > 0.5 || abs32(b.W-model.Width) > 0.5 {
				if len(overrides) > 0 && idx <= overrides[len(overrides)-1].Index {
					strictlyIncreasing = false
				}
				overrides = append(overrides, SlotOverride{
					Index: idx,
					X:     relX,
					Y:     relY,
					W:     b.W,
					H:     b.H,
				})
			}
		}
		if len(overrides) > 1 && !strictlyIncreasing {
			sort.SliceStable(overrides, func(_i, _j int) bool {
				return func(a, b SlotOverride) int {
					return cmp.Compare(a.Index, b.Index)
				}(overrides[_i], overrides[_j]) < 0
			},
			)
			// Keep the first override per index to preserve scan order semantics.
			n := 1
			for i := 1; i < len(overrides); i++ {
				if overrides[i].Index != overrides[n-1].Index {
					overrides[n] = overrides[i]
					n++
				}
			}
			overrides = overrides[:n]
		}
		if overrideScratch != nil {
			*overrideScratch = overrides
		}
		model.Overrides = overrides
		model.overridesSorted = true
		return model
	}

	for i := range entryCount {
		e := entryAt(i)
		if !model.Scope.MatchesSibling(e.Kind, e.ProjectID, e.WorktreeID, e.HasWorktree) {
			continue
		}
		idx := model.Scope.SlotIndex(e.Kind, e.ProjectID, e.WorktreeID, e.HasWorktree, e.ProjectIdx, e.WorktreeIdx, e.SessionIdx)
		if idx < 0 || idx >= len(model.Slots) || model.Slots[idx].ID != e.ItemID {
			continue
		}
		s := &model.Slots[idx]
		if !virtual {
			if ub := e.UnitBounds; isFiniteRect(ub) && ub.W > 0 && ub.H > 0 {
				relX := ub.X - treeBounds.X
				relY := ub.Y - treeBounds.Y
				if isFinite32(relX) && isFinite32(relY) {
					s.X = relX
					s.Y = relY
					s.W = ub.W
					s.H = ub.H
				}
			}
			if isFiniteRect(e.RowBounds) && e.RowBounds.H > 0 {
				s.HeadH = e.RowBounds.H
			}
			continue
		}
		if rb := e.RowBounds; isFiniteRect(rb) && rb.W > 0 && rb.H > 0 {
			relX := rb.X - treeBounds.X
			relY := rb.Y - treeBounds.Y
			if isFinite32(relX) && isFinite32(relY) {
				analyticalSpan := s.H
				s.X = relX
				s.Y = relY
				s.W = rb.W
				s.HeadH = rb.H
				s.H = max(rb.H, analyticalSpan)
			}
		}
	}
	return model
}

// FindSlotIndex finds the slot index matching non-empty itemID inside model,
// returning -1 when absent or empty.
func FindSlotIndex[T Tree](tree T, model *SlotModel, itemID string) int {
	if model == nil || itemID == "" {
		return -1
	}
	if model.Uniform {
		pCount := tree.ProjectCount()
		if model.PI < 0 || model.PI >= pCount {
			return -1
		}
		if model.WI >= 0 {
			if model.WI >= tree.WorktreeCount(model.PI) {
				return -1
			}
		}
		sCount := tree.SessionCount(model.PI, model.WI)
		for i := range sCount {
			if tree.SessionMeta(model.PI, model.WI, i).ID == itemID {
				return i
			}
		}
		return -1
	}
	for i := range model.Slots {
		if model.Slots[i].ID == itemID {
			return i
		}
	}
	return -1
}

// RowRange represents a half-open interval [Start, End) of flat visible rows.
type RowRange struct {
	Start int
	End   int
}

// AddRowRange clamps [start, end) to [0, totalRows), inserts it into sorted
// ranges, and merges overlapping or adjacent intervals in place.
func AddRowRange(ranges []RowRange, start, end, totalRows int) []RowRange {
	if totalRows <= 0 {
		return ranges
	}
	if start < 0 {
		start = 0
	}
	if end > totalRows {
		end = totalRows
	}
	if start >= end {
		return ranges
	}
	ranges = append(ranges, RowRange{Start: start, End: end})
	for i := len(ranges) - 1; i > 0 && ranges[i].Start < ranges[i-1].Start; i-- {
		ranges[i], ranges[i-1] = ranges[i-1], ranges[i]
	}
	w := 0
	for i := 1; i < len(ranges); i++ {
		if ranges[i].Start <= ranges[w].End {
			if ranges[i].End > ranges[w].End {
				ranges[w].End = ranges[i].End
			}
		} else {
			w++
			ranges[w] = ranges[i]
		}
	}
	return ranges[:w+1]
}

// RowInRanges reports whether idx belongs to any interval in sorted ranges.
func RowInRanges(idx int, ranges []RowRange) bool {
	for _, r := range ranges {
		if idx < r.Start {
			return false
		}
		if idx < r.End {
			return true
		}
	}
	return false
}

// RunVisibleIndices returns the half-open slice [lo, hi) of indices in a
// uniform run of n items (height itemH, stride pitch) starting at firstY whose
// bounds intersect [qTop, qBottom].
func RunVisibleIndices(firstY float32, n int, itemH, pitch, qTop, qBottom float32) (lo, hi int) {
	if n <= 0 || pitch <= 0 || qTop > qBottom ||
		math.IsNaN(float64(firstY)) || math.IsNaN(float64(qTop)) || math.IsNaN(float64(qBottom)) {
		return 0, 0
	}
	runBottom := firstY + float32(n-1)*pitch + itemH
	if runBottom < qTop || firstY > qBottom {
		return 0, 0
	}
	lo = 0
	if firstY+itemH < qTop {
		lo = int((qTop-firstY-itemH)/pitch) + 1
		if lo < 0 {
			lo = 0
		} else if lo >= n {
			lo = n - 1
		}
		for lo > 0 && firstY+float32(lo-1)*pitch+itemH >= qTop {
			lo--
		}
		for lo < n && firstY+float32(lo)*pitch+itemH < qTop {
			lo++
		}
	}
	hi = n
	if firstY+float32(n-1)*pitch > qBottom {
		hi = int((qBottom-firstY)/pitch) + 1
		if hi < 0 {
			hi = 0
		} else if hi > n {
			hi = n
		}
		for hi > 0 && firstY+float32(hi-1)*pitch > qBottom {
			hi--
		}
		for hi < n && firstY+float32(hi)*pitch <= qBottom {
			hi++
		}
	}
	if lo >= hi {
		return 0, 0
	}
	return lo, hi
}

// SlotVisibleRowRange inverse-maps static-space [qTop, qBottom] into the
// half-open row-index interval [startRow, endRow) belonging to slot.
func SlotVisibleRowRange[T Tree](
	tree T,
	showWorktrees bool,
	kind NodeKind,
	slot DragSlot,
	metrics LayoutMetrics,
	qTop, qBottom float32,
) (startRow, endRow int, ok bool) {
	if slot.RowStart >= slot.RowEnd || slot.Y+slot.H < qTop || slot.Y > qBottom {
		return 0, 0, false
	}
	if kind == NodeSession || slot.RowEnd == slot.RowStart+1 {
		return slot.RowStart, slot.RowEnd, true
	}

	pitch := metrics.SessionPitch()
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
		lo, hi := RunVisibleIndices(firstY, n, metrics.SessionHeight, pitch, qTop, qBottom)
		if lo < hi {
			recordRange(runStart+lo, runStart+hi)
		}
		return firstY + float32(n-1)*pitch + metrics.SessionHeight
	}

	pCount := tree.ProjectCount()
	switch kind {
	case NodeWorktree:
		if slot.PI < 0 || slot.PI >= pCount {
			return 0, 0, false
		}
		if slot.WI < 0 || slot.WI >= tree.WorktreeCount(slot.PI) {
			return 0, 0, false
		}
		wt := tree.WorktreeMeta(slot.PI, slot.WI)
		checkRow(slot.RowStart, slot.Y, slot.Y+metrics.WorktreeHeight)
		if wt.SessionCount > 0 && wt.Open {
			firstY := slot.Y + metrics.WorktreeHeight + metrics.RowGap
			checkRun(slot.RowStart+1, firstY, wt.SessionCount)
		}

	case NodeProject:
		if slot.PI < 0 || slot.PI >= pCount {
			return 0, 0, false
		}
		proj := tree.ProjectMeta(slot.PI)
		rowIdx := slot.RowStart
		y := slot.Y
		checkRow(rowIdx, y, y+metrics.ProjectHeight)
		y += metrics.ProjectHeight
		rowIdx++
		if proj.Open {
			if showWorktrees && proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(slot.PI, wi)
					y += metrics.RowGap
					if wi > 0 {
						y += metrics.WorktreeTopGap
					}
					checkRow(rowIdx, y, y+metrics.WorktreeHeight)
					y += metrics.WorktreeHeight
					rowIdx++
					if wt.SessionCount > 0 && wt.Open {
						y += metrics.RowGap
						y = checkRun(rowIdx, y, wt.SessionCount)
						rowIdx += wt.SessionCount
					}
					if y > qBottom {
						break
					}
				}
			} else if proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					n := tree.SessionCount(slot.PI, wi)
					if n == 0 {
						continue
					}
					y += metrics.RowGap
					y = checkRun(rowIdx, y, n)
					rowIdx += n
					if y > qBottom {
						break
					}
				}
			} else if proj.SessionCount > 0 {
				y += metrics.RowGap
				checkRun(rowIdx, y, proj.SessionCount)
			}
		}
	}

	if firstVis < 0 || lastVis <= firstVis {
		return 0, 0, false
	}
	return max(slot.RowStart, firstVis), min(slot.RowEnd, lastVis), true
}

// AppendActiveVirtualRanges adds the visible slices of the lifted unit and any
// displaced sibling units during a virtualized drag into ranges.
func AppendActiveVirtualRanges[T Tree](
	ranges []RowRange,
	tree T,
	showWorktrees bool,
	totalRows int,
	model *SlotModel,
	metrics LayoutMetrics,
	activeIdx, targetIdx int,
	visY, viewTop, viewBottom float32,
) []RowRange {
	if model == nil || activeIdx < 0 || activeIdx >= model.Len() {
		return ranges
	}
	overscanPx := 2 * metrics.SessionPitch()

	// 1. Inverse-map the visible viewport into the lifted dragged unit.
	activeSlot := model.SlotAt(activeIdx)
	ranges = AddRowRange(ranges, activeSlot.RowStart, activeSlot.RowStart+1, totalRows)
	dragOffsetY := visY - activeSlot.Y
	if s, e, ok := SlotVisibleRowRange(
		tree, showWorktrees, model.Scope.Kind, activeSlot, metrics,
		viewTop-dragOffsetY-overscanPx, viewBottom-dragOffsetY+overscanPx,
	); ok {
		ranges = AddRowRange(ranges, s, e, totalRows)
	}

	// 2. Inverse-map the visible viewport into displaced sibling units.
	if targetIdx < 0 || targetIdx >= model.Len() || targetIdx == activeIdx {
		return ranges
	}
	step := activeSlot.H + metrics.SlotGap(model.Scope.Kind)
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

	if model.Uniform {
		lo, hi := RunVisibleIndices(model.BaseY, model.Count, metrics.SessionHeight, metrics.SessionPitch(), qTop, qBottom)
		lo = max(lo, loIdx)
		hi = min(hi, hiIdx)
		if lo < hi {
			ranges = AddRowRange(ranges, model.RowStart+lo, model.RowStart+hi, totalRows)
		}
		return ranges
	}

	shifted := model.Slots[loIdx:hiIdx]
	first := sort.Search(len(shifted), func(i int) bool {
		return shifted[i].Y+shifted[i].H >= qTop
	})
	for i := first; i < len(shifted); i++ {
		if shifted[i].Y > qBottom {
			break
		}
		if s, e, ok := SlotVisibleRowRange(tree, showWorktrees, model.Scope.Kind, shifted[i], metrics, qTop, qBottom); ok {
			ranges = AddRowRange(ranges, s, e, totalRows)
		}
	}
	return ranges
}

// PredictScrollNearest returns the minimal scroll Y adjustment needed to bring
// [itemTop, itemBottom] inside [cur, cur+viewH], clamped to [0, maxScroll].
func PredictScrollNearest(cur, itemTop, itemBottom, viewH, maxScroll float32) float32 {
	if maxScroll < 0 {
		maxScroll = 0
	}
	if itemTop < cur {
		return max(float32(0), min(itemTop, maxScroll))
	}
	if itemBottom > cur+viewH {
		return max(float32(0), min(itemBottom-viewH, maxScroll))
	}
	return cur
}

// RevealTargetY computes a vertical scroll offset that brings row comfortably
// into viewport while leaving already-visible rows untouched.
func RevealTargetY(viewport, row Rect, scrollY, maxY, edgeGuardLimit, comfortMargin float32) (float32, bool) {
	if viewport.H <= 0 || row.H <= 0 || maxY <= 0 {
		return scrollY, false
	}
	var delta float32
	if row.H >= viewport.H {
		delta = row.Y - viewport.Y
	} else {
		edgeGuard := min(edgeGuardLimit, max(0, (viewport.H-row.H)/4))
		topSafe := viewport.Y + edgeGuard
		bottomSafe := viewport.Y + viewport.H - edgeGuard
		atTop := scrollY <= 0.5 && row.Y >= viewport.Y-0.5
		atBottom := scrollY >= maxY-0.5 && row.Y+row.H <= viewport.Y+viewport.H+0.5
		if (row.Y >= topSafe || atTop) && (row.Y+row.H <= bottomSafe || atBottom) {
			return scrollY, false
		}
		if row.Y+row.H <= viewport.Y || row.Y >= viewport.Y+viewport.H {
			// Far off-screen jump: center the row to preserve surrounding context.
			delta = (row.Y + row.H/2) - (viewport.Y + viewport.H/2)
		} else {
			// Partially clipped or near an edge: pull in with breathing room.
			comfort := min(comfortMargin, max(0, (viewport.H-row.H)/3))
			if row.Y < topSafe {
				delta = row.Y - (viewport.Y + comfort)
			} else {
				delta = (row.Y + row.H) - (viewport.Y + viewport.H - comfort)
			}
		}
	}
	next := max(0, min(maxY, scrollY+delta))
	if math.Abs(float64(next-scrollY)) < 0.5 {
		return scrollY, false
	}
	return next, true
}
