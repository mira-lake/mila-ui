package clustercore

import (
	"cmp"
	"container/heap"
	"math"
	"sort"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Layout describes how secondary action circles arrange around the trigger.
type Layout uint8

const (
	// LayoutAuto chooses a safe fan or corner quadrant from the trigger position
	// within the viewport.
	LayoutAuto Layout = iota
	// LayoutFanUp fans items in a symmetric arc above the trigger.
	LayoutFanUp
	// LayoutFanDown fans items in a symmetric arc below the trigger.
	LayoutFanDown
	// LayoutFanLeft fans items in a symmetric arc to the left of the trigger.
	LayoutFanLeft
	// LayoutFanRight fans items in a symmetric arc to the right of the trigger.
	LayoutFanRight
	// LayoutCornerTopLeft opens items in a 90-degree quadrant up and left
	// (suited for bottom-right anchors).
	LayoutCornerTopLeft
	// LayoutCornerTopRight opens items in a 90-degree quadrant up and right
	// (suited for bottom-left anchors).
	LayoutCornerTopRight
	// LayoutCornerBottomLeft opens items in a 90-degree quadrant down and left
	// (suited for top-right anchors).
	LayoutCornerBottomLeft
	// LayoutCornerBottomRight opens items in a 90-degree quadrant down and right
	// (suited for top-left anchors).
	LayoutCornerBottomRight
	// LayoutLineUp stacks items vertically upward from the trigger.
	LayoutLineUp
	// LayoutLineDown stacks items vertically downward from the trigger.
	LayoutLineDown
	// LayoutLineLeft arranges items horizontally leftward from the trigger.
	LayoutLineLeft
	// LayoutLineRight arranges items horizontally rightward from the trigger.
	LayoutLineRight
)

var layoutNames = [...]string{
	LayoutAuto:              "auto",
	LayoutFanUp:             "fan-up",
	LayoutFanDown:           "fan-down",
	LayoutFanLeft:           "fan-left",
	LayoutFanRight:          "fan-right",
	LayoutCornerTopLeft:     "corner-top-left",
	LayoutCornerTopRight:    "corner-top-right",
	LayoutCornerBottomLeft:  "corner-bottom-left",
	LayoutCornerBottomRight: "corner-bottom-right",
	LayoutLineUp:            "line-up",
	LayoutLineDown:          "line-down",
	LayoutLineLeft:          "line-left",
	LayoutLineRight:         "line-right",
}

// Valid reports whether l is a recognized layout mode.
func (l Layout) Valid() bool {
	return int(l) < len(layoutNames)
}

// String returns the canonical lowercase identifier for l.
func (l Layout) String() string {
	if !l.Valid() {
		return ""
	}
	return layoutNames[l]
}

// IsLine reports whether l arranges items along a straight axis.
func (l Layout) IsLine() bool {
	switch l {
	case LayoutLineUp, LayoutLineDown, LayoutLineLeft, LayoutLineRight:
		return true
	default:
		return false
	}
}

// IsCorner reports whether l arranges items across a 90-degree corner quadrant.
func (l Layout) IsCorner() bool {
	switch l {
	case LayoutCornerTopLeft, LayoutCornerTopRight, LayoutCornerBottomLeft, LayoutCornerBottomRight:
		return true
	default:
		return false
	}
}

// IsFan reports whether l arranges items along a symmetric arc.
func (l Layout) IsFan() bool {
	switch l {
	case LayoutFanUp, LayoutFanDown, LayoutFanLeft, LayoutFanRight:
		return true
	default:
		return false
	}
}

// Point is a 2D coordinate in DIPs.
type Point struct {
	X, Y float64
}

// Rect is an axis-aligned rectangle in DIPs.
type Rect = kernelbase.Rect64

// LayoutSpec describes the geometry inputs for resolving an action cluster.
type LayoutSpec struct {
	Requested     Layout
	Count         int
	TriggerRadius float64
	ItemRadius    float64
	// Orbit overrides the radial distance for fan/corner layouts when positive.
	Orbit float64
	// Gap is the minimum edge-to-edge separation between neighboring items.
	Gap          float64
	AnchorCenter Point
	ViewportW    float64
	ViewportH    float64
	EdgeMargin   float64
}

// ResolvedLayout contains the concrete layout mode, target offsets from the
// trigger center, absolute window centers, and the bounding box needed to paint
// the full cluster with shadows and badges.
type ResolvedLayout struct {
	Kind        Layout
	Orbit       float64
	Offsets     []Point
	Centers     []Point
	OverlayRect Rect
}

const (
	defaultTriggerRadius = 22.0
	defaultItemRadius    = 20.0
	defaultMinGap        = 10.0
	defaultEdgeMargin    = 12.0
	overlayExtraPad      = 32.0
)

// ResolveLayout computes non-overlapping target coordinates for Count items
// around AnchorCenter, choosing a safe layout for LayoutAuto, flipping
// explicit layouts when the requested side lacks room, and wrapping into
// non-overlapping multi-lane rows/columns when a tight viewport cannot fit a
// single straight line without colliding.
func ResolveLayout(spec LayoutSpec) ResolvedLayout {
	n := spec.Count
	if n < 0 {
		n = 0
	}
	r0 := sanitizePositive(spec.TriggerRadius, defaultTriggerRadius)
	r1 := sanitizePositive(spec.ItemRadius, defaultItemRadius)
	gap := sanitizePositive(spec.Gap, defaultMinGap)
	margin := sanitizeNonNeg(spec.EdgeMargin, defaultEdgeMargin)
	anchor := sanitizePoint(spec.AnchorCenter)
	vw := sanitizeNonNeg(spec.ViewportW, 0)
	vh := sanitizeNonNeg(spec.ViewportH, 0)

	req := spec.Requested
	if !req.Valid() {
		req = LayoutAuto
	}

	baseOrbit := spec.Orbit
	if !isFinite(baseOrbit) || baseOrbit <= 0 {
		baseOrbit = r0 + r1 + gap + 14
	}
	minRadial := r0 + r1 + gap
	if baseOrbit < minRadial {
		baseOrbit = minRadial
	}

	kind := pickLayout(req, n, r0, r1, baseOrbit, gap, anchor, vw, vh, margin)
	orbit := effectiveOrbit(kind, n, r0, r1, baseOrbit, gap)
	offsets := computeOffsets(kind, n, r0, r1, orbit, gap)
	centers := offsetsToCenters(anchor, offsets)

	// When viewport clamping would push any circles into overlap (for example
	// a tall vertical stack in a short window), reflow into a non-overlapping
	// multi-lane grid anchored beside the trigger instead of stacking buttons
	// onto the same point.
	if n > 0 && vw > 0 && vh > 0 {
		clamped := clampCenters(centers, r1, vw, vh, margin)
		if centersOverlap(anchor, r0, clamped, r1, gap) {
			centers = reflowGridInViewport(kind, n, r0, r1, gap, anchor, vw, vh, margin)
		} else {
			centers = clamped
		}
		offsets = centersToOffsets(anchor, centers)
	}

	bounds := computeBounds(anchor, r0, centers, r1, overlayExtraPad)
	return ResolvedLayout{
		Kind:        kind,
		Orbit:       orbit,
		Offsets:     offsets,
		Centers:     centers,
		OverlayRect: bounds,
	}
}

func offsetsToCenters(anchor Point, offsets []Point) []Point {
	centers := make([]Point, len(offsets))
	for i, off := range offsets {
		centers[i] = Point{X: anchor.X + off.X, Y: anchor.Y + off.Y}
	}
	return centers
}

func centersToOffsets(anchor Point, centers []Point) []Point {
	offsets := make([]Point, len(centers))
	for i, c := range centers {
		offsets[i] = Point{X: c.X - anchor.X, Y: c.Y - anchor.Y}
	}
	return offsets
}

func clampCenters(centers []Point, r1, vw, vh, margin float64) []Point {
	out := make([]Point, len(centers))
	loX, hiX := margin+r1, vw-margin-r1
	loY, hiY := margin+r1, vh-margin-r1
	for i, c := range centers {
		cx, cy := c.X, c.Y
		if hiX >= loX {
			cx = clamp(cx, loX, hiX)
		}
		if hiY >= loY {
			cy = clamp(cy, loY, hiY)
		}
		out[i] = Point{X: cx, Y: cy}
	}
	return out
}

func centersOverlap(anchor Point, r0 float64, centers []Point, r1, gap float64) bool {
	minItemDist := 2*r1 + gap*0.5
	minTrigDist := r0 + r1 + gap*0.25
	for i := range centers {
		if math.Hypot(centers[i].X-anchor.X, centers[i].Y-anchor.Y) < minTrigDist-0.5 {
			return true
		}
		for j := i + 1; j < len(centers); j++ {
			if math.Hypot(centers[i].X-centers[j].X, centers[i].Y-centers[j].Y) < minItemDist-0.5 {
				return true
			}
		}
	}
	return false
}

type gridSlot struct {
	pt       Point
	score    float64
	fallback bool
}

func compareGridSlots(a, b gridSlot) int {
	if a.fallback != b.fallback {
		if a.fallback {
			return 1
		}
		return -1
	}
	return cmp.Or(cmp.Compare(a.score, b.score), cmp.Compare(a.pt.Y, b.pt.Y), cmp.Compare(a.pt.X, b.pt.X))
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

// reflowGridInViewport arranges n circles in non-overlapping rows/columns
// inside [margin+r1, view-margin-r1], preferring the requested direction and
// skipping any grid cell that would overlap the trigger circle.
func reflowGridInViewport(kind Layout, n int, r0, r1, gap float64, anchor Point, vw, vh, margin float64) []Point {
	out := make([]Point, 0, n)
	if n == 0 {
		return out
	}
	step := 2*r1 + gap
	loX, hiX := margin+r1, vw-margin-r1
	loY, hiY := margin+r1, vh-margin-r1
	if hiX < loX {
		mid := vw * 0.5
		loX, hiX = mid, mid
	}
	if hiY < loY {
		mid := vh * 0.5
		loY, hiY = mid, mid
	}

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
	originX := clamp(anchor.X-math.Round((anchor.X-loX)/step)*step, loX, math.Max(loX, hiX-gridW))
	originY := clamp(anchor.Y-math.Round((anchor.Y-loY)/step)*step, loY, math.Max(loY, hiY-gridH))

	prefX, prefY := layoutPreferredDir(kind)
	// Search near the anchor. A thin viewport needs more cells along
	// its long axis to hold the same number of items.
	radius := int(math.Ceil(math.Sqrt(float64(n))))
	window := func(anchor, origin float64, count, cross int) (int, int) {
		center := int(clamp(math.Round((anchor-origin)/step), 0, float64(count-1)))
		reach := 20 + 2*max(radius, 1+(n-1)/cross)
		return max(0, center-reach), min(count, center+reach+1)
	}
	left, right := window(anchor.X, originX, cols, rows)
	top, bottom := window(anchor.Y, originY, rows, cols)

	selected := make(slotHeap, 0, min(n, max(cols, rows)))
	for row := top; row < bottom; row++ {
		y := originY + float64(row)*step
		if y > hiY+0.5 {
			continue
		}
		y = clamp(y, loY, hiY)
		for col := left; col < right; col++ {
			x := originX + float64(col)*step
			if x > hiX+0.5 {
				continue
			}
			x = clamp(x, loX, hiX)
			dx, dy := x-anchor.X, y-anchor.Y
			dist := math.Hypot(dx, dy)
			// Favor cells along the preferred side of the trigger, then nearest.
			alignPenalty := 0.0
			if dist > 1e-3 {
				dot := (dx*prefX + dy*prefY) / dist
				alignPenalty = (1.0 - dot) * step * 0.85
			}
			clearTrigger := dist >= minTrig-0.5
			slot := gridSlot{pt: Point{X: x, Y: y}, score: dist + alignPenalty, fallback: !clearTrigger}
			if slot.fallback {
				slot.score += 1e4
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
	// The tolerance used for reading order makes its input order significant.
	sort.Slice(selected, func(i, j int) bool {
		return compareGridSlots(selected[i], selected[j]) < 0
	})
	for _, s := range selected {
		out = append(out, s.pt)
	}
	// If the viewport is physically too tiny for n non-overlapping circles,
	// distribute remaining items across the available width rather than stacking
	// them on the exact same pixel.
	for len(out) < n {
		idx := len(out)
		t := 0.5
		if n > 1 {
			t = float64(idx) / float64(n-1)
		}
		out = append(out, Point{
			X: loX + (hiX-loX)*t,
			Y: clamp(anchor.Y+prefY*(r0+r1), loY, hiY),
		})
	}

	// Order chosen points in clean reading/navigation order along the main axis.
	orderReflowedPoints(kind, out)
	return out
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

func pickLayout(req Layout, n int, r0, r1, orbit, gap float64, anchor Point, vw, vh, margin float64) Layout {
	if n == 0 || vw <= 0 || vh <= 0 {
		if req == LayoutAuto {
			return LayoutFanUp
		}
		return req
	}

	leftRoom := anchor.X - margin
	rightRoom := vw - anchor.X - margin
	topRoom := anchor.Y - margin
	bottomRoom := vh - anchor.Y - margin

	if req == LayoutAuto {
		needCorner := effectiveOrbit(LayoutCornerTopLeft, n, r0, r1, orbit, gap) + r1
		needFanSide := effectiveOrbit(LayoutFanUp, n, r0, r1, orbit, gap)*0.9 + r1
		nearLeft := leftRoom < needFanSide
		nearRight := rightRoom < needFanSide
		nearTop := topRoom < needCorner
		nearBottom := bottomRoom < needCorner

		switch {
		case nearRight && nearBottom:
			return LayoutCornerTopLeft
		case nearLeft && nearBottom:
			return LayoutCornerTopRight
		case nearRight && nearTop:
			return LayoutCornerBottomLeft
		case nearLeft && nearTop:
			return LayoutCornerBottomRight
		case nearTop && bottomRoom >= topRoom:
			return LayoutFanDown
		case nearBottom && topRoom >= bottomRoom:
			return LayoutFanUp
		case nearRight && leftRoom >= rightRoom:
			return LayoutFanLeft
		case nearLeft && rightRoom >= leftRoom:
			return LayoutFanRight
		default:
			return LayoutFanUp
		}
	}

	if req.IsLine() {
		reach := lineReach(n, r0, r1, gap) + r1
		switch req {
		case LayoutLineUp:
			if topRoom < reach && bottomRoom > topRoom {
				return LayoutLineDown
			}
		case LayoutLineDown:
			if bottomRoom < reach && topRoom > bottomRoom {
				return LayoutLineUp
			}
		case LayoutLineLeft:
			if leftRoom < reach && rightRoom > leftRoom {
				return LayoutLineRight
			}
		case LayoutLineRight:
			if rightRoom < reach && leftRoom > rightRoom {
				return LayoutLineLeft
			}
		}
		return req
	}

	if req.IsFan() {
		reach := effectiveOrbit(req, n, r0, r1, orbit, gap) + r1
		switch req {
		case LayoutFanUp:
			if topRoom < reach && bottomRoom > topRoom {
				return LayoutFanDown
			}
		case LayoutFanDown:
			if bottomRoom < reach && topRoom > bottomRoom {
				return LayoutFanUp
			}
		case LayoutFanLeft:
			if leftRoom < reach && rightRoom > leftRoom {
				return LayoutFanRight
			}
		case LayoutFanRight:
			if rightRoom < reach && leftRoom > rightRoom {
				return LayoutFanLeft
			}
		}
		return req
	}

	if req.IsCorner() {
		reach := effectiveOrbit(req, n, r0, r1, orbit, gap) + r1
		wantLeft := req == LayoutCornerTopLeft || req == LayoutCornerBottomLeft
		wantTop := req == LayoutCornerTopLeft || req == LayoutCornerTopRight
		if wantLeft && leftRoom < reach && rightRoom > leftRoom {
			wantLeft = false
		} else if !wantLeft && rightRoom < reach && leftRoom > rightRoom {
			wantLeft = true
		}
		if wantTop && topRoom < reach && bottomRoom > topRoom {
			wantTop = false
		} else if !wantTop && bottomRoom < reach && topRoom > bottomRoom {
			wantTop = true
		}
		switch {
		case wantTop && wantLeft:
			return LayoutCornerTopLeft
		case wantTop && !wantLeft:
			return LayoutCornerTopRight
		case !wantTop && wantLeft:
			return LayoutCornerBottomLeft
		default:
			return LayoutCornerBottomRight
		}
	}

	return req
}

func fanHalfSpan(n int) float64 {
	switch {
	case n <= 1:
		return 0
	case n == 2:
		return degToRad(38)
	case n == 3:
		return degToRad(64)
	case n == 4:
		return degToRad(76)
	default:
		return degToRad(84)
	}
}

func effectiveOrbit(kind Layout, n int, r0, r1, baseOrbit, gap float64) float64 {
	if n <= 1 || kind.IsLine() {
		return baseOrbit
	}
	minChord := 2*r1 + gap
	var step float64
	if kind.IsCorner() {
		step = (math.Pi / 2) / float64(n-1)
	} else {
		step = (2 * fanHalfSpan(n)) / float64(n-1)
	}
	sinHalf := math.Sin(step / 2)
	if sinHalf > 1e-4 {
		needed := minChord / (2 * sinHalf)
		if needed > baseOrbit {
			return needed
		}
	}
	return baseOrbit
}

func lineReach(n int, r0, r1, gap float64) float64 {
	if n <= 0 {
		return 0
	}
	first := r0 + r1 + gap
	step := 2*r1 + gap
	return first + float64(n-1)*step
}

func computeOffsets(kind Layout, n int, r0, r1, orbit, gap float64) []Point {
	if n <= 0 {
		return nil
	}
	out := make([]Point, n)

	if kind.IsLine() {
		var dx, dy float64
		switch kind {
		case LayoutLineUp:
			dy = -1
		case LayoutLineDown:
			dy = 1
		case LayoutLineLeft:
			dx = -1
		case LayoutLineRight:
			dx = 1
		}
		first := r0 + r1 + gap
		step := 2*r1 + gap
		for i := range n {
			dist := first + float64(i)*step
			out[i] = Point{X: dx * dist, Y: dy * dist}
		}
		return out
	}

	if kind.IsCorner() {
		var startDeg, endDeg float64
		switch kind {
		case LayoutCornerTopLeft:
			startDeg, endDeg = -90, -180
		case LayoutCornerTopRight:
			startDeg, endDeg = -90, 0
		case LayoutCornerBottomLeft:
			startDeg, endDeg = 180, 90
		case LayoutCornerBottomRight:
			startDeg, endDeg = 0, 90
		}
		for i := range n {
			var deg float64
			if n == 1 {
				deg = 0.5 * (startDeg + endDeg)
			} else {
				t := float64(i) / float64(n-1)
				deg = startDeg + (endDeg-startDeg)*t
			}
			rad := degToRad(deg)
			out[i] = Point{X: math.Cos(rad) * orbit, Y: math.Sin(rad) * orbit}
		}
		return out
	}

	var centerRad float64
	switch kind {
	case LayoutFanDown:
		centerRad = math.Pi / 2
	case LayoutFanLeft:
		centerRad = math.Pi
	case LayoutFanRight:
		centerRad = 0
	default: // LayoutFanUp
		centerRad = -math.Pi / 2
	}
	half := fanHalfSpan(n)
	for i := range n {
		var angle float64
		if n == 1 {
			angle = centerRad
		} else {
			t := float64(i)/float64(n-1)*2 - 1 // [-1, 1]
			switch kind {
			case LayoutFanDown, LayoutFanLeft:
				angle = centerRad - t*half
			default:
				angle = centerRad + t*half
			}
		}
		out[i] = Point{X: math.Cos(angle) * orbit, Y: math.Sin(angle) * orbit}
	}
	return out
}

func computeBounds(anchor Point, r0 float64, centers []Point, r1, pad float64) Rect {
	minX := anchor.X - r0 - pad
	minY := anchor.Y - r0 - pad
	maxX := anchor.X + r0 + pad
	maxY := anchor.Y + r0 + pad
	for _, c := range centers {
		minX = math.Min(minX, c.X-r1-pad)
		minY = math.Min(minY, c.Y-r1-pad)
		maxX = math.Max(maxX, c.X+r1+pad)
		maxY = math.Max(maxY, c.Y+r1+pad)
	}
	return Rect{
		X: minX,
		Y: minY,
		W: math.Max(0, maxX-minX),
		H: math.Max(0, maxY-minY),
	}
}

// PointNearCluster reports whether (px, py) lies inside any cluster circle or
// within a padded bridge corridor between the trigger and an item (or between
// adjacent items in a line layout). Used by hover-open dismissal to tolerate
// pointer travel across inter-circle gaps.
func PointNearCluster(px, py float64, trigger Circle, items []Circle, isLine bool, pad float64) bool {
	if !isFinite(px) || !isFinite(py) {
		return false
	}
	if !isFinite(pad) || pad < 0 {
		pad = 0
	}
	if pointInCircle(px, py, trigger, pad) {
		return true
	}
	for i, it := range items {
		if pointInCircle(px, py, it, pad) {
			return true
		}
		corridor := math.Min(trigger.R, it.R) + pad
		if isLine {
			prev := trigger
			if i > 0 {
				prev = items[i-1]
				corridor = it.R + pad
			}
			if distToSegment(px, py, prev.CX, prev.CY, it.CX, it.CY) <= corridor {
				return true
			}
		} else {
			if distToSegment(px, py, trigger.CX, trigger.CY, it.CX, it.CY) <= corridor {
				return true
			}
			if i > 0 && distToSegment(px, py, items[i-1].CX, items[i-1].CY, it.CX, it.CY) <= it.R+pad {
				return true
			}
		}
	}
	return false
}

func pointInCircle(px, py float64, c Circle, pad float64) bool {
	if c.R <= 0 {
		return false
	}
	dx := px - c.CX
	dy := py - c.CY
	r := c.R + pad
	return dx*dx+dy*dy <= r*r
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	wx, wy := px-ax, py-ay
	lenSq := vx*vx + vy*vy
	if lenSq <= 1e-9 {
		return math.Hypot(wx, wy)
	}
	t := clamp((wx*vx+wy*vy)/lenSq, 0, 1)
	projX := ax + t*vx
	projY := ay + t*vy
	return math.Hypot(px-projX, py-projY)
}

func degToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func isFinite(v float64) bool {
	return kernelbase.IsFinite64(v)
}

func sanitizePositive(v, fallback float64) float64 {
	if !isFinite(v) || v <= 0 {
		return fallback
	}
	return v
}

func sanitizeNonNeg(v, fallback float64) float64 {
	if !isFinite(v) || v < 0 {
		return fallback
	}
	return v
}

func sanitizePoint(p Point) Point {
	return Point{
		X: kernelbase.FiniteOrZero64(p.X),
		Y: kernelbase.FiniteOrZero64(p.Y),
	}
}

func clamp(v, lo, hi float64) float64 {
	return kernelbase.Clamp64(v, lo, hi)
}
