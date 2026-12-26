package clustercore

import (
	"cmp"
	"container/heap"
	"math"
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

func compareGridReadingOrder(kind Layout, a, b gridSlot) int {
	switch kind {
	case LayoutLineUp, LayoutFanUp:
		return cmp.Or(cmp.Compare(b.row, a.row), cmp.Compare(a.col, b.col))
	case LayoutLineDown, LayoutFanDown:
		return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col))
	case LayoutLineLeft, LayoutFanLeft:
		return cmp.Or(cmp.Compare(b.col, a.col), cmp.Compare(a.row, b.row))
	case LayoutLineRight, LayoutFanRight:
		return cmp.Or(cmp.Compare(a.col, b.col), cmp.Compare(a.row, b.row))
	default:
		return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col))
	}
}

func siftDownSlots(slots []gridSlot, root, end int, less func(a, b gridSlot) bool) {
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

func heapSortSlots(slots []gridSlot, less func(a, b gridSlot) bool) {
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
		if len(best) < n && float64(len(best)) < totalCells && totalCells <= 64 {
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

	placed := len(best)
	if placed > 0 {
		if bestX.step > 1+1e-6 && bestY.step > 1+1e-6 {
			heapSortSlots(best, func(a, b gridSlot) bool {
				return compareGridReadingOrder(kind, a, b) < 0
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
