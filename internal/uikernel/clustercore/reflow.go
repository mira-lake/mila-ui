package clustercore

import (
	"cmp"
	"container/heap"
	"math"
	"math/bits"
)

type gridSlot struct {
	pt       Point
	score    float64
	row, col int32
}

type gridAxis struct {
	origin, step float64
}

func compareGridSlots(a, b gridSlot) int {
	return cmp.Or(cmp.Compare(a.score, b.score), cmp.Compare(a.pt.Y, b.pt.Y), cmp.Compare(a.pt.X, b.pt.X))
}

func compareReadingOrder[T int32 | float64](kind Layout, ax, ay, bx, by T) int {
	switch kind {
	case LayoutLineUp, LayoutFanUp:
		return cmp.Or(cmp.Compare(by, ay), cmp.Compare(ax, bx))
	case LayoutLineLeft, LayoutFanLeft:
		return cmp.Or(cmp.Compare(bx, ax), cmp.Compare(ay, by))
	case LayoutLineRight, LayoutFanRight:
		return cmp.Or(cmp.Compare(ax, bx), cmp.Compare(ay, by))
	default:
		return cmp.Or(cmp.Compare(ay, by), cmp.Compare(ax, bx))
	}
}

func siftDownSlots[T gridSlot | Point](slots []T, root, end int, less func(a, b T) bool) {
	for {
		child := 2*root + 1
		if child >= end {
			return
		}
		if right := child + 1; right < end && less(slots[child], slots[right]) {
			child = right
		}
		if !less(slots[root], slots[child]) {
			return
		}
		slots[root], slots[child] = slots[child], slots[root]
		root = child
	}
}

func heapSortSlots[T gridSlot | Point](slots []T, less func(a, b T) bool) {
	n := len(slots)
	for i := n/2 - 1; i >= 0; i-- {
		siftDownSlots(slots, i, n, less)
	}
	for end := n - 1; end > 0; end-- {
		slots[0], slots[end] = slots[end], slots[0]
		siftDownSlots(slots, 0, end, less)
	}
}

// The worst retained slot sits at the root.
type slotHeap []gridSlot

func (h slotHeap) Len() int           { return len(h) }
func (h slotHeap) Less(i, j int) bool { return compareGridSlots(h[i], h[j]) > 0 }
func (h slotHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *slotHeap) Push(x any)        { *h = append(*h, x.(gridSlot)) }
func (h *slotHeap) Pop() any {
	last := len(*h) - 1
	s := (*h)[last]
	*h = (*h)[:last]
	return s
}

func gridSearchWindow(anchor, origin, st float64, count, cross, n, radius int) (int, int) {
	center := int(clamp(math.Round((anchor-origin)/st), 0, float64(count-1)))
	reach := 20 + 2*max(radius, 1+(n-1)/cross)
	return max(0, center-reach), min(count, center+reach+1)
}

func selectSafeGridSlots(
	n int,
	anchor Point,
	loX, hiX, loY, hiY float64,
	ax, ay gridAxis,
	cols, rows int,
	trigClear, prefX, prefY, alignScale float64,
) slotHeap {
	radius := int(math.Ceil(math.Sqrt(float64(n))))
	left, right := gridSearchWindow(anchor.X, ax.origin, ax.step, cols, rows, n, radius)
	top, bottom := gridSearchWindow(anchor.Y, ay.origin, ay.step, rows, cols, n, radius)

	capHint := n
	if w, h := int64(right-left), int64(bottom-top); w > 0 && h > 0 && w <= int64(n) && h <= int64(n) {
		if cells := w * h; cells < int64(capHint) {
			capHint = int(cells)
		}
	}
	yLim := hiY + max(1e-6, ay.step*1e-6)
	xLim := hiX + max(1e-6, ax.step*1e-6)
	selected := make(slotHeap, 0, capHint)
	for row := top; row < bottom; row++ {
		y := ay.origin + float64(row)*ay.step
		if y > yLim {
			continue
		}
		y = clamp(y, loY, hiY)
		for col := left; col < right; col++ {
			x := ax.origin + float64(col)*ax.step
			if x > xLim {
				continue
			}
			x = clamp(x, loX, hiX)
			dx, dy := x-anchor.X, y-anchor.Y
			dist := math.Hypot(dx, dy)
			if dist < trigClear {
				continue
			}
			// Favor cells along the preferred side of the trigger, then nearest.
			alignPenalty := 0.0
			if dist > 1e-3 {
				dot := (dx*prefX + dy*prefY) / dist
				alignPenalty = (1.0 - dot) * alignScale
			}
			slot := gridSlot{
				pt:    Point{X: x, Y: y},
				score: dist + alignPenalty,
				row:   int32(row),
				col:   int32(col),
			}
			if len(selected) < n {
				selected = append(selected, slot)
				if len(selected) == n {
					heap.Init(&selected)
				}
			} else if compareGridSlots(slot, selected[0]) < 0 {
				selected[0] = slot
				heap.Fix(&selected, 0)
			}
		}
	}
	return selected
}

func appendUniqueAxis(dst []gridAxis, cand gridAxis) []gridAxis {
	for _, existing := range dst {
		if math.Abs(existing.origin-cand.origin) <= 1e-9 && math.Abs(existing.step-cand.step) <= 1e-9 {
			return dst
		}
	}
	return append(dst, cand)
}

// reflowGridInViewport arranges n circles in non-overlapping rows/columns
// inside [margin+r1, view-margin-r1], preferring the requested direction and
// skipping any grid cell that would overlap the trigger circle. It returns the
// resolved center list and how many leading items fit without colliding.
func reflowGridInViewport(kind Layout, n int, r0, r1, gap float64, anchor Point, vw, vh, margin float64) ([]Point, int) {
	out := make([]Point, 0, n)
	if n == 0 {
		return out, 0
	}
	step := 2*r1 + gap
	loX, hiX := axisRange(vw, r1, margin)
	loY, hiY := axisRange(vh, r1, margin)

	// Keep index conversions safe even on 32-bit platforms. Limit the
	// exclusion radius in cells as well so the search can reach past it.
	span := max(hiX-loX, hiY-loY)
	minTrig := r0 + r1 + gap*0.5
	step = max(step, span/(1<<30), minTrig/16, math.SmallestNonzeroFloat64)
	if !isFinite(step) {
		step = math.MaxFloat64
	}
	cols := max(1, int(math.Floor((hiX-loX)/step))+1)
	rows := max(1, int(math.Floor((hiY-loY)/step))+1)

	// Align grid origin so one column/row passes smoothly near the anchor.
	gridW := float64(cols-1) * step
	gridH := float64(rows-1) * step
	primX := gridAxis{
		origin: clamp(anchor.X-math.Round((anchor.X-loX)/step)*step, loX, math.Max(loX, hiX-gridW)),
		step:   step,
	}
	primY := gridAxis{
		origin: clamp(anchor.Y-math.Round((anchor.Y-loY)/step)*step, loY, math.Max(loY, hiY-gridH)),
		step:   step,
	}

	prefX, prefY := layoutPreferredDir(kind)
	trigClear := minTrig * (1 - 1e-9)
	alignScale := step * 0.85

	best := selectSafeGridSlots(n, anchor, loX, hiX, loY, hiY, primX, primY, cols, rows, trigClear, prefX, prefY, alignScale)
	bestX, bestY := primX, primY

	// When the primary anchor-aligned grid lacks enough safe cells, distribute
	// grid slack across intervals so outer columns/rows sit on the legal
	// boundaries, and on small grids also try edge-pinned alignments away from
	// the trigger.
	totalCells := float64(cols) * float64(rows)
	smallGrid := totalCells <= 64
	if len(best) < n && float64(len(best)) < totalCells {
		distX := gridAxis{origin: loX, step: step}
		if cols > 1 {
			distX.step = (hiX - loX) / float64(cols-1)
		}
		distY := gridAxis{origin: loY, step: step}
		if rows > 1 {
			distY.step = (hiY - loY) / float64(rows-1)
		}
		tryGrid := func(ax, ay gridAxis) {
			if math.Abs(ax.origin-primX.origin) <= 1e-9 && math.Abs(ax.step-primX.step) <= 1e-9 &&
				math.Abs(ay.origin-primY.origin) <= 1e-9 && math.Abs(ay.step-primY.step) <= 1e-9 {
				return
			}
			cand := selectSafeGridSlots(n, anchor, loX, hiX, loY, hiY, ax, ay, cols, rows, trigClear, prefX, prefY, alignScale)
			if len(cand) > len(best) {
				best, bestX, bestY = cand, ax, ay
			}
		}

		tryGrid(distX, distY)
		if len(best) < n && float64(len(best)) < totalCells && smallGrid {
			var xBuf [3]gridAxis
			var yBuf [3]gridAxis
			xOpts := appendUniqueAxis(xBuf[:0], distX)
			xOpts = appendUniqueAxis(xOpts, gridAxis{origin: loX, step: step})
			xOpts = appendUniqueAxis(xOpts, gridAxis{origin: math.Max(loX, hiX-gridW), step: step})
			yOpts := appendUniqueAxis(yBuf[:0], distY)
			yOpts = appendUniqueAxis(yOpts, gridAxis{origin: loY, step: step})
			yOpts = appendUniqueAxis(yOpts, gridAxis{origin: math.Max(loY, hiY-gridH), step: step})

			for xi, ax := range xOpts {
				for yi, ay := range yOpts {
					if xi == 0 && yi == 0 {
						continue
					}
					tryGrid(ax, ay)
					if len(best) == n || float64(len(best)) >= totalCells {
						break
					}
				}
				if len(best) == n || float64(len(best)) >= totalCells {
					break
				}
			}
		}
	}

	var staggered []Point
	if len(best) < n && (smallGrid || cols == 1 || rows == 1) && (hiX-loX > 1e-6 || hiY-loY > 1e-6) {
		itemClear := step * (1 - 1e-9)
		bestAlt := len(best)
		if smallGrid {
			if cand := selectStaggeredSafePoints(n, anchor, loX, hiX, loY, hiY, step, minTrig, trigClear, itemClear, cols, rows, prefX, prefY, alignScale); len(cand) > bestAlt &&
				verifySafePlacement(cand, anchor, loX, hiX, loY, hiY, trigClear, itemClear) {
				staggered = cand
				bestAlt = len(cand)
			}
		}
		// On long single-row or single-column grids, try only monotone
		// sweeps. Each start direction visits at most n points.
		if bestAlt < n {
			if cand := packMonotoneSafePoints(n, bestAlt, smallGrid, anchor, Point{prefX, prefY}, loX, hiX, loY, hiY, step, minTrig, trigClear, itemClear); len(cand) > bestAlt {
				staggered = cand
			}
		}
	}

	var placed int
	if len(staggered) > 0 {
		placed = len(staggered)
		out = append(out, staggered...)
		if smallGrid {
			orderReflowedPoints(kind, out)
		} else {
			// Use exact coordinates for a transitive ordering on long strips.
			heapSortSlots(out, func(a, b Point) bool {
				return compareReadingOrder(kind, a.X, a.Y, b.X, b.Y) < 0
			})
		}
	} else {
		placed = len(best)
		if placed > 0 {
			if bestX.step > 1+1e-6 && bestY.step > 1+1e-6 {
				heapSortSlots(best, func(a, b gridSlot) bool {
					return compareReadingOrder(kind, a.col, a.row, b.col, b.row) < 0
				})
				for _, s := range best {
					out = append(out, s.pt)
				}
			} else {
				// Preserve the legacy subpixel reading-order tie-break when cell
				// spacing is at or below the 1 DIP tolerance.
				heapSortSlots(best, func(a, b gridSlot) bool {
					return compareGridSlots(a, b) < 0
				})
				for _, s := range best {
					out = append(out, s.pt)
				}
				orderReflowedPoints(kind, out[:placed])
			}
		}
	}

	// If the viewport is physically too small for n non-overlapping circles,
	// distribute unplaced overflow entries along the longer available axis.
	// Callers inspect Placed to avoid exposing overflow entries as colliding
	// hit targets.
	rem := n - placed
	for k := range rem {
		t := 0.5
		if rem > 1 {
			t = float64(k) / float64(rem-1)
		}
		if hiX-loX >= hiY-loY {
			out = append(out, Point{
				X: loX + (hiX-loX)*t,
				Y: clamp(anchor.Y+prefY*(r0+r1), loY, hiY),
			})
		} else {
			out = append(out, Point{
				X: clamp(anchor.X+prefX*(r0+r1), loX, hiX),
				Y: loY + (hiY-loY)*t,
			})
		}
	}

	return out, placed
}

func appendUniqueCoord(dst []float64, v, lo, hi, tol float64, limit int) []float64 {
	if len(dst) >= limit || !isFinite(v) || v < lo-tol || v > hi+tol {
		return dst
	}
	v = clamp(v, lo, hi)
	for _, existing := range dst {
		if math.Abs(existing-v) <= tol {
			return dst
		}
	}
	return append(dst, v)
}

func collectStaggeredAxis(lo, hi, anchor, step, minTrig float64, count int) []float64 {
	const maxCoords = 10
	tol := max(1e-3, step*1e-4)
	xs := make([]float64, 0, maxCoords)
	xs = appendUniqueCoord(xs, lo, lo, hi, tol, maxCoords)
	xs = appendUniqueCoord(xs, hi, lo, hi, tol, maxCoords)
	for k := 1; k < count; k++ {
		xs = appendUniqueCoord(xs, lo+float64(k)*step, lo, hi, tol, maxCoords)
		xs = appendUniqueCoord(xs, hi-float64(k)*step, lo, hi, tol, maxCoords)
	}
	xs = appendUniqueCoord(xs, anchor+step, lo, hi, tol, maxCoords)
	xs = appendUniqueCoord(xs, anchor-step, lo, hi, tol, maxCoords)
	xs = appendUniqueCoord(xs, anchor+minTrig, lo, hi, tol, maxCoords)
	xs = appendUniqueCoord(xs, anchor-minTrig, lo, hi, tol, maxCoords)
	if count > 2 {
		spanStep := (hi - lo) / float64(count-1)
		for k := 1; k < count-1; k++ {
			xs = appendUniqueCoord(xs, lo+float64(k)*spanStep, lo, hi, tol, maxCoords)
		}
	}
	xs = appendUniqueCoord(xs, (lo+hi)*0.5, lo, hi, tol, maxCoords)
	xs = appendUniqueCoord(xs, anchor, lo, hi, tol, maxCoords)
	return xs
}

// selectStaggeredSafePoints searches a bounded pool mixing boundary, grid, and
// trigger-tangent coordinates when rigid Cartesian grids fall short on a tight
// viewport, returning up to n mutually separated points that clear the trigger.
func selectStaggeredSafePoints(
	n int,
	anchor Point,
	loX, hiX, loY, hiY, step, minTrig, trigClear, itemClear float64,
	cols, rows int,
	prefX, prefY, alignScale float64,
) []Point {
	xs := collectStaggeredAxis(loX, hiX, anchor.X, step, minTrig, cols)
	ys := collectStaggeredAxis(loY, hiY, anchor.Y, step, minTrig, rows)

	const maxPool = 64
	tol := max(1e-3, step*1e-4)
	pool := make([]gridSlot, 0, min(maxPool*2, len(xs)*len(ys)+8))
	addPoint := func(x, y float64, onEdge bool) {
		if !isFinite(x) || !isFinite(y) || x < loX-tol || x > hiX+tol || y < loY-tol || y > hiY+tol {
			return
		}
		x = clamp(x, loX, hiX)
		y = clamp(y, loY, hiY)
		dx, dy := x-anchor.X, y-anchor.Y
		dist := math.Hypot(dx, dy)
		if dist < trigClear {
			return
		}
		for _, existing := range pool {
			if math.Abs(existing.pt.X-x) <= tol && math.Abs(existing.pt.Y-y) <= tol {
				return
			}
		}
		alignPenalty := 0.0
		if dist > 1e-3 {
			dot := (dx*prefX + dy*prefY) / dist
			alignPenalty = (1.0 - dot) * alignScale
		}
		edgeRank := int32(1)
		if onEdge {
			edgeRank = 0
		}
		pool = append(pool, gridSlot{
			pt:    Point{X: x, Y: y},
			score: dist + alignPenalty,
			row:   edgeRank,
		})
	}

	// Exact trigger-clearance tangent points along the four legal boundaries.
	for _, x := range [2]float64{loX, hiX} {
		if dx := math.Abs(x - anchor.X); dx < minTrig {
			dy := math.Sqrt(minTrig*minTrig - dx*dx)
			addPoint(x, anchor.Y-dy, true)
			addPoint(x, anchor.Y+dy, true)
		}
	}
	for _, y := range [2]float64{loY, hiY} {
		if dy := math.Abs(y - anchor.Y); dy < minTrig {
			dx := math.Sqrt(minTrig*minTrig - dy*dy)
			addPoint(anchor.X-dx, y, true)
			addPoint(anchor.X+dx, y, true)
		}
	}
	// Single-column or single-row strips can pack tighter by alternating along
	// opposite parallel boundaries at pitch sqrt(step^2 - shortSpan^2).
	addStripAlternating := func(vertical bool) {
		var shortLo, shortHi, longLo, longHi, anchorShort, anchorLong float64
		if vertical {
			shortLo, shortHi, longLo, longHi = loX, hiX, loY, hiY
			anchorShort, anchorLong = anchor.X, anchor.Y
		} else {
			shortLo, shortHi, longLo, longHi = loY, hiY, loX, hiX
			anchorShort, anchorLong = anchor.Y, anchor.X
		}
		shortSpan := shortHi - shortLo
		if shortSpan <= tol || shortSpan >= step-tol || longHi-longLo <= tol {
			return
		}
		longStep := math.Sqrt(step*step - shortSpan*shortSpan)
		if !isFinite(longStep) || longStep <= tol {
			return
		}
		rails := [2]float64{shortLo, shortHi}
		emit := func(shortVal, longVal float64) {
			if vertical {
				addPoint(shortVal, longVal, true)
			} else {
				addPoint(longVal, shortVal, true)
			}
		}
		walk := func(startLong, delta float64, startSide int) {
			side := startSide
			for k := range n + 2 {
				lv := startLong + float64(k)*delta
				if lv < longLo-tol || lv > longHi+tol {
					break
				}
				emit(rails[side], lv)
				side = 1 - side
			}
		}
		for side := range 2 {
			walk(longLo, longStep, side)
			walk(longHi, -longStep, side)
			if dShort := math.Abs(rails[side] - anchorShort); dShort < minTrig {
				dLong := math.Sqrt(minTrig*minTrig - dShort*dShort)
				eps := max(1e-6, minTrig*1e-6)
				walk(anchorLong+dLong+eps, longStep, side)
				walk(anchorLong-dLong-eps, -longStep, side)
			}
		}
	}
	if cols == 1 {
		addStripAlternating(true)
	}
	if rows == 1 {
		addStripAlternating(false)
	}
	for _, y := range ys {
		yEdge := math.Abs(y-loY) <= tol || math.Abs(y-hiY) <= tol
		for _, x := range xs {
			xEdge := math.Abs(x-loX) <= tol || math.Abs(x-hiX) <= tol
			addPoint(x, y, xEdge || yEdge)
		}
	}
	if len(pool) == 0 {
		return nil
	}

	if len(pool) > maxPool {
		// Prioritize boundary points before interior points when trimming to 64.
		heapSortSlots(pool, func(a, b gridSlot) bool {
			if a.row != b.row {
				return a.row < b.row
			}
			return compareGridSlots(a, b) < 0
		})
		pool = pool[:maxPool]
	}
	heapSortSlots(pool, func(a, b gridSlot) bool {
		return compareGridSlots(a, b) < 0
	})

	m := len(pool)
	var compat [maxPool]uint64
	for i := range m {
		pi := pool[i].pt
		for j := i + 1; j < m; j++ {
			if math.Hypot(pi.X-pool[j].pt.X, pi.Y-pool[j].pt.Y) >= itemClear {
				compat[i] |= uint64(1) << j
				compat[j] |= uint64(1) << i
			}
		}
	}

	var allMask uint64
	if m == 64 {
		allMask = ^uint64(0)
	} else {
		allMask = (uint64(1) << m) - 1
	}

	// Minimum-conflict greedy pass gives a strong initial lower bound.
	var bestMask uint64
	bestCount := 0
	{
		avail := allMask
		var mask uint64
		count := 0
		for avail != 0 && count < n {
			pick := -1
			bestDeg := -1
			for rem := avail; rem != 0; rem &= rem - 1 {
				idx := bits.TrailingZeros64(rem)
				deg := bits.OnesCount64(avail & compat[idx])
				if deg > bestDeg {
					bestDeg = deg
					pick = idx
				}
			}
			mask |= uint64(1) << pick
			avail &= compat[pick]
			count++
		}
		bestMask, bestCount = mask, count
	}

	// Bounded branch-and-bound when greedy did not yet reach n.
	if bestCount < n {
		const maxVisits = 4096
		visits := 0
		var search func(curMask, avail uint64, curCount int)
		search = func(curMask, avail uint64, curCount int) {
			if curCount > bestCount {
				bestCount = curCount
				bestMask = curMask
			}
			if bestCount >= n || avail == 0 || visits >= maxVisits {
				return
			}
			if curCount+bits.OnesCount64(avail) <= bestCount {
				return
			}
			visits++
			pick := -1
			bestDeg := -1
			for rem := avail; rem != 0; rem &= rem - 1 {
				idx := bits.TrailingZeros64(rem)
				deg := bits.OnesCount64(avail & compat[idx])
				if deg > bestDeg {
					bestDeg = deg
					pick = idx
				}
			}
			bit := uint64(1) << pick
			search(curMask|bit, avail&compat[pick], curCount+1)
			if bestCount >= n || visits >= maxVisits {
				return
			}
			search(curMask, avail&^bit, curCount)
		}
		search(0, allMask, 0)
	}

	if bestCount == 0 {
		return nil
	}
	res := make([]Point, 0, bestCount)
	for mask := bestMask; mask != 0; mask &= mask - 1 {
		res = append(res, pool[bits.TrailingZeros64(mask)].pt)
	}
	return res
}

func verifySafePlacement(pts []Point, anchor Point, loX, hiX, loY, hiY, trigClear, itemClear float64) bool {
	tol := 1e-6
	for _, c := range pts {
		if !isFinite(c.X) || !isFinite(c.Y) || c.X < loX-tol || c.X > hiX+tol || c.Y < loY-tol || c.Y > hiY+tol {
			return false
		}
	}
	return !centersOverlapAt(anchor, pts, trigClear, itemClear)
}

// packMonotoneSafePoints runs deterministic monotone strip and staggered-row
// sweeps as an independent fallback when bounded candidate search stops short
// of n, ensuring search limits are not mistaken for physical impossibility.
func packMonotoneSafePoints(
	n, minBeat int,
	smallGrid bool,
	anchor, preferred Point,
	loX, hiX, loY, hiY, step, minTrig, trigClear, itemClear float64,
) []Point {
	var best []Point
	bestCount := minBeat
	var stackBuf [64]Point
	pts := stackBuf[:0]
	consider := func(cand []Point) {
		if len(cand) > bestCount && verifySafePlacement(cand, anchor, loX, hiX, loY, hiY, trigClear, itemClear) {
			best = append(best[:0], cand...)
			bestCount = len(best)
		}
	}

	// Parallel-rail monotone zigzag sweeps along both orientations.
	sweepStrip := func(vertical bool) {
		var shortLo, shortHi, longLo, longHi, anchorShort, anchorLong float64
		if vertical {
			shortLo, shortHi, longLo, longHi = loX, hiX, loY, hiY
			anchorShort, anchorLong = anchor.X, anchor.Y
		} else {
			shortLo, shortHi, longLo, longHi = loY, hiY, loX, hiX
			anchorShort, anchorLong = anchor.Y, anchor.X
		}
		shortSpan := shortHi - shortLo
		longSpan := longHi - longLo
		if shortSpan <= 1e-6 && longSpan <= 1e-6 {
			return
		}
		longStep := step
		numSides := 2
		if shortSpan <= 1e-6 {
			numSides = 1
		} else if shortSpan < step {
			longStep = math.Sqrt(step*step - shortSpan*shortSpan)
		} else {
			longStep = 0
		}
		rails := [2]float64{shortLo, shortHi}
		var exclLo, exclHi [2]float64
		var hasExcl [2]bool
		eps := max(1e-6, minTrig*1e-6)
		for side := range numSides {
			if d := math.Abs(rails[side] - anchorShort); d < minTrig {
				dLong := math.Sqrt(minTrig*minTrig-d*d) + eps
				exclLo[side] = anchorLong - dLong
				exclHi[side] = anchorLong + dLong
				hasExcl[side] = true
			}
		}
		makePt := func(side int, lv float64) Point {
			if vertical {
				return Point{X: rails[side], Y: lv}
			}
			return Point{X: lv, Y: rails[side]}
		}

		// A long strip can fill from either edge before reaching the trigger.
		// Start at the nearer edge, breaking ties toward the expansion side.
		fromHigh := false
		if !smallGrid {
			direction := preferred.X
			if vertical {
				direction = preferred.Y
			}
			mid := longLo + longSpan/2
			fromHigh = anchorLong > mid || (anchorLong == mid && direction > 0)
		}
		for _, reverse := range [2]bool{fromHigh, !fromHigh} {
			for startSide := range numSides {
				pts = pts[:0]
				var hasLast [2]bool
				var lastLong [2]float64
				nextValid := func(side int) (float64, bool) {
					var cand float64
					if !reverse {
						cand = longLo
						if hasLast[side] {
							cand = math.Max(cand, lastLong[side]+step)
						}
						if hasLast[1-side] {
							cand = math.Max(cand, lastLong[1-side]+longStep)
						}
						if hasExcl[side] && cand > exclLo[side] && cand < exclHi[side] {
							cand = exclHi[side]
						}
						if cand > longHi+1e-6 {
							return 0, false
						}
					} else {
						cand = longHi
						if hasLast[side] {
							cand = math.Min(cand, lastLong[side]-step)
						}
						if hasLast[1-side] {
							cand = math.Min(cand, lastLong[1-side]-longStep)
						}
						if hasExcl[side] && cand > exclLo[side] && cand < exclHi[side] {
							cand = exclLo[side]
						}
						if cand < longLo-1e-6 {
							return 0, false
						}
					}
					cand = clamp(cand, longLo, longHi)
					p := makePt(side, cand)
					if math.Hypot(p.X-anchor.X, p.Y-anchor.Y) < trigClear {
						return 0, false
					}
					if hasLast[side] && math.Abs(cand-lastLong[side]) < itemClear {
						return 0, false
					}
					if hasLast[1-side] && math.Hypot(shortSpan, cand-lastLong[1-side]) < itemClear {
						return 0, false
					}
					return cand, true
				}

				for len(pts) < n {
					chosenSide := -1
					var chosenLong float64
					for k := range numSides {
						side := (startSide + k) & 1
						if len(pts) == 0 && k > 0 {
							break
						}
						lv, ok := nextValid(side)
						if !ok {
							continue
						}
						if chosenSide < 0 || (!reverse && lv < chosenLong) || (reverse && lv > chosenLong) {
							chosenSide = side
							chosenLong = lv
						}
					}
					if chosenSide < 0 {
						break
					}
					pts = append(pts, makePt(chosenSide, chosenLong))
					hasLast[chosenSide] = true
					lastLong[chosenSide] = chosenLong
				}
				consider(pts)
				if bestCount >= n {
					return
				}
			}
		}
	}

	sweepStrip(true)
	if bestCount >= n {
		return best
	}
	sweepStrip(false)
	if bestCount >= n {
		return best
	}

	// Hexagonal staggered sweep for tight 2D rectangles where alternating half-
	// step rows fit more circles than an axis-aligned grid.
	if smallGrid && hiX-loX >= step-1e-6 && hiY-loY >= step-1e-6 {
		hexPitch := step * math.Sqrt(3) * 0.5
		for _, transposed := range [2]bool{false, true} {
			for _, shiftOdd := range [2]bool{true, false} {
				pts = pts[:0]
				var majLo, majHi, minLo, minHi float64
				if !transposed {
					majLo, majHi, minLo, minHi = loY, hiY, loX, hiX
				} else {
					majLo, majHi, minLo, minHi = loX, hiX, loY, hiY
				}
				rowIdx := 0
				for maj := majLo; maj <= majHi+1e-6 && len(pts) < n; maj += hexPitch {
					mv := clamp(maj, majLo, majHi)
					offset := 0.0
					if (rowIdx%2 == 1) == shiftOdd {
						offset = step * 0.5
					}
					for mn := minLo + offset; mn <= minHi+1e-6 && len(pts) < n; mn += step {
						var p Point
						if !transposed {
							p = Point{X: clamp(mn, minLo, minHi), Y: mv}
						} else {
							p = Point{X: mv, Y: clamp(mn, minLo, minHi)}
						}
						if math.Hypot(p.X-anchor.X, p.Y-anchor.Y) < trigClear {
							continue
						}
						clear := true
						for _, prev := range pts {
							if math.Hypot(p.X-prev.X, p.Y-prev.Y) < itemClear {
								clear = false
								break
							}
						}
						if clear {
							pts = append(pts, p)
						}
					}
					rowIdx++
				}
				consider(pts)
				if bestCount >= n {
					return best
				}
			}
		}
	}

	return best
}

func layoutPreferredDir(kind Layout) (float64, float64) {
	switch kind {
	case LayoutFanDown, LayoutLineDown:
		return 0, 1
	case LayoutFanLeft, LayoutLineLeft:
		return -1, 0
	case LayoutFanRight, LayoutLineRight:
		return 1, 0
	case LayoutCornerTopLeft:
		return -0.7071, -0.7071
	case LayoutCornerTopRight:
		return 0.7071, -0.7071
	case LayoutCornerBottomLeft:
		return -0.7071, 0.7071
	case LayoutCornerBottomRight:
		return 0.7071, 0.7071
	default: // LayoutFanUp, LayoutLineUp
		return 0, -1
	}
}

func orderReflowedPoints(kind Layout, pts []Point) {
	less := func(a, b Point) bool {
		switch kind {
		case LayoutLineUp, LayoutFanUp:
			if math.Abs(a.Y-b.Y) > 1 {
				return a.Y > b.Y
			}
			return a.X < b.X
		case LayoutLineDown, LayoutFanDown:
			if math.Abs(a.Y-b.Y) > 1 {
				return a.Y < b.Y
			}
			return a.X < b.X
		case LayoutLineLeft, LayoutFanLeft:
			if math.Abs(a.X-b.X) > 1 {
				return a.X > b.X
			}
			return a.Y < b.Y
		case LayoutLineRight, LayoutFanRight:
			if math.Abs(a.X-b.X) > 1 {
				return a.X < b.X
			}
			return a.Y < b.Y
		default:
			if math.Abs(a.Y-b.Y) > 1 {
				return a.Y < b.Y
			}
			return a.X < b.X
		}
	}
	for i := 1; i < len(pts); i++ {
		cur := pts[i]
		j := i - 1
		for j >= 0 && less(cur, pts[j]) {
			pts[j+1] = pts[j]
			j--
		}
		pts[j+1] = cur
	}
}
