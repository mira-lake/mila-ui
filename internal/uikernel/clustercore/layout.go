package clustercore

import (
	"math"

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
// trigger center, absolute window centers, the count of leading items placed
// without colliding with the trigger or another placed item, and the bounding
// box needed to paint the full cluster with shadows and badges.
type ResolvedLayout struct {
	Kind    Layout
	Orbit   float64
	Offsets []Point
	Centers []Point
	// Placed is the number of leading items placed without colliding with the
	// trigger or another placed item. When viewport capacity is exhausted,
	// Placed is less than len(Centers).
	Placed      int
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
	if !isFinite(r0+r1+gap+14) || !isFinite(2*r1+gap) {
		r0 = defaultTriggerRadius
		r1 = defaultItemRadius
		gap = defaultMinGap
	}
	margin := sanitizeNonNeg(spec.EdgeMargin, defaultEdgeMargin)
	if !isFinite(margin + r1) {
		margin = defaultEdgeMargin
	}
	anchor := sanitizePoint(spec.AnchorCenter)
	vw := sanitizeNonNeg(spec.ViewportW, 0)
	vh := sanitizeNonNeg(spec.ViewportH, 0)

	req := spec.Requested
	if !req.Valid() {
		req = LayoutAuto
	}

	minRadial := r0 + r1 + gap
	baseOrbit := spec.Orbit
	if !isFinite(baseOrbit) || baseOrbit <= 0 {
		baseOrbit = minRadial + 14
	}
	if baseOrbit < minRadial {
		baseOrbit = minRadial
	}

	kind := pickLayout(req, n, r0, r1, baseOrbit, gap, anchor, vw, vh, margin)
	orbit, orbitExact := effectiveOrbit(kind, n, r0, r1, baseOrbit, gap)
	offsets, offsetValid := computeOffsets(kind, n, r0, r1, orbit, gap)
	centers, centerValid := offsetsToCenters(anchor, offsets)
	placed := min(offsetValid, centerValid)

	exactGeom := orbitExact
	if kind.IsLine() && n > 1 {
		exactGeom = offsetValid == n && isFinite(r0+r1+gap+float64(n-1)*(2*r1+gap))
	}
	wellResolved := coordsWellResolved(kind, n, anchor, r0, r1, gap, orbit, vw, vh)
	posTol := r1 * 1e-7

	// When viewport bounds are active, try a rigid whole-shape translation first
	// so minor edge clipping preserves circular arcs and lines; only clamp or
	// reflow into a multi-lane grid when rigid translation cannot fit without
	// colliding with the trigger or violating the declared minimum gap.
	if n > 0 && vw > 0 && vh > 0 {
		changed, ok := fitCentersInViewport(centers, anchor, r0, r1, gap, vw, vh, margin, exactGeom && placed == n && wellResolved)
		if !ok {
			centers, placed = reflowGridInViewport(kind, n, r0, r1, gap, anchor, vw, vh, margin)
			if placed > 0 && !wellResolved {
				placed = validNonOverlappingPrefix(kind, anchor, r0, centers[:placed], r1, gap, true)
			}
			changed = true
		}
		if changed {
			for i, c := range centers {
				dx := c.X - anchor.X
				dy := c.Y - anchor.Y
				sumX := anchor.X + dx
				sumY := anchor.Y + dy
				if !isFinite(dx) || !isFinite(dy) || !isFinite(sumX) || !isFinite(sumY) ||
					math.Abs(sumX-c.X) > posTol || math.Abs(sumY-c.Y) > posTol {
					if i < placed {
						placed = i
					}
					if !isFinite(dx) {
						dx = 0
					}
					if !isFinite(dy) {
						dy = 0
					}
				}
				offsets[i] = Point{X: dx, Y: dy}
			}
		}
	} else if placed > 0 && !(exactGeom && wellResolved) {
		placed = validNonOverlappingPrefix(kind, anchor, r0, centers[:placed], r1, gap, false)
	}

	placed, bounds := computeRepresentableBounds(anchor, r0, centers, offsets, placed, r1, overlayExtraPad, posTol)
	return ResolvedLayout{
		Kind:        kind,
		Orbit:       orbit,
		Offsets:     offsets,
		Centers:     centers,
		Placed:      placed,
		OverlayRect: bounds,
	}
}

func offsetsToCenters(anchor Point, offsets []Point) ([]Point, int) {
	centers := make([]Point, len(offsets))
	valid := len(offsets)
	for i, off := range offsets {
		cx := anchor.X + off.X
		cy := anchor.Y + off.Y
		if !isFinite(cx) || !isFinite(cy) {
			if i < valid {
				valid = i
			}
			centers[i] = anchor
			continue
		}
		centers[i] = Point{X: cx, Y: cy}
	}
	return centers, valid
}

func coordsWellResolved(kind Layout, n int, anchor Point, r0, r1, gap, orbit, vw, vh float64) bool {
	minSep := math.Min(r0+r1+gap, 2*r1+gap)
	if !isFinite(minSep) || minSep <= 0 {
		return false
	}
	reach := orbit
	if kind.IsLine() && n > 0 {
		reach = lineReach(n, r0, r1, gap)
	}
	if !isFinite(reach) {
		return false
	}
	anchorMax := math.Max(math.Abs(anchor.X), math.Abs(anchor.Y))
	scale := math.Max(1, math.Max(anchorMax+reach, math.Max(vw, vh)))
	if !isFinite(scale) {
		return false
	}
	return minSep > scale*1e-6
}

func lineDirection(kind Layout) (float64, float64) {
	switch kind {
	case LayoutLineUp:
		return 0, -1
	case LayoutLineDown:
		return 0, 1
	case LayoutLineLeft:
		return -1, 0
	default: // LayoutLineRight
		return 1, 0
	}
}

func validNonOverlappingPrefix(kind Layout, anchor Point, r0 float64, centers []Point, r1, gap float64, halfTriggerGap bool) int {
	trigGap := gap
	if halfTriggerGap {
		trigGap = gap * 0.5
	}
	trigThresh := (r0 + r1 + trigGap) * (1 - 1e-9)
	itemThresh := (2*r1 + gap) * (1 - 1e-9)
	if !halfTriggerGap && kind.IsLine() {
		dx, dy := lineDirection(kind)
		for i, c := range centers {
			if math.Hypot(c.X-anchor.X, c.Y-anchor.Y) < trigThresh {
				return i
			}
			if i > 0 {
				step := (c.X-centers[i-1].X)*dx + (c.Y-centers[i-1].Y)*dy
				if step < itemThresh {
					return i
				}
			}
		}
		return len(centers)
	}
	if idx := firstOverlapIndex(anchor, centers, trigThresh, itemThresh); idx >= 0 {
		return idx
	}
	return len(centers)
}

func axisRange(view, radius, margin float64) (float64, float64) {
	lo, hi := margin+radius, view-margin-radius
	if !isFinite(lo) || !isFinite(hi) || hi < lo {
		mid := view * 0.5
		return mid, mid
	}
	return lo, hi
}

func fitCentersInViewport(
	centers []Point,
	anchor Point,
	r0, r1, gap, vw, vh, margin float64,
	exactGeom bool,
) (changed bool, ok bool) {
	loX, hiX := axisRange(vw, r1, margin)
	loY, hiY := axisRange(vh, r1, margin)

	minX, maxX := centers[0].X, centers[0].X
	minY, maxY := centers[0].Y, centers[0].Y
	for _, c := range centers[1:] {
		minX = math.Min(minX, c.X)
		maxX = math.Max(maxX, c.X)
		minY = math.Min(minY, c.Y)
		maxY = math.Max(maxY, c.Y)
	}

	safeCoords := exactGeom &&
		math.Abs(anchor.X) < 1e9 && math.Abs(anchor.Y) < 1e9 &&
		r0 < 1e9 && r1 < 1e9 && gap < 1e9

	if minX >= loX && maxX <= hiX && minY >= loY && maxY <= hiY {
		if safeCoords {
			return false, true
		}
		return false, !centersOverlap(anchor, r0, centers, r1, gap)
	}

	// Try shifting the whole shape rigidly into [loX, hiX] x [loY, hiY] so
	// minor edge clipping preserves circular arcs and straight lines intact.
	shiftSlack := math.Min(r0+r1+gap, 2*r1+gap) * 1e-9
	if maxX-minX <= hiX-loX+shiftSlack && maxY-minY <= hiY-loY+shiftSlack {
		var shiftX, shiftY float64
		if minX < loX {
			shiftX = loX - minX
		} else if maxX > hiX {
			shiftX = hiX - maxX
		}
		if minY < loY {
			shiftY = loY - minY
		} else if maxY > hiY {
			shiftY = hiY - maxY
		}
		trigThresh := (r0 + r1 + gap) * (1 - 1e-9)
		shiftClear := true
		for _, c := range centers {
			cx := clamp(c.X+shiftX, loX, hiX)
			cy := clamp(c.Y+shiftY, loY, hiY)
			if math.Hypot(cx-anchor.X, cy-anchor.Y) < trigThresh {
				shiftClear = false
				break
			}
		}
		if shiftClear {
			compressed := false
			for i, c := range centers {
				rawX := c.X + shiftX
				rawY := c.Y + shiftY
				cx := clamp(rawX, loX, hiX)
				cy := clamp(rawY, loY, hiY)
				if cx != rawX || cy != rawY {
					compressed = true
				}
				centers[i] = Point{X: cx, Y: cy}
			}
			if safeCoords && !compressed {
				return true, true
			}
			return true, !centersOverlap(anchor, r0, centers, r1, gap)
		}
	}

	clampCentersInPlace(centers, r1, vw, vh, margin)
	return true, !centersOverlap(anchor, r0, centers, r1, gap)
}

func clampCentersInPlace(centers []Point, r1, vw, vh, margin float64) {
	loX, hiX := axisRange(vw, r1, margin)
	loY, hiY := axisRange(vh, r1, margin)
	for i, c := range centers {
		centers[i] = Point{
			X: clamp(c.X, loX, hiX),
			Y: clamp(c.Y, loY, hiY),
		}
	}
}

func centersOverlap(anchor Point, r0 float64, centers []Point, r1, gap float64) bool {
	minItemDist := 2*r1 + gap
	minTrigDist := r0 + r1 + gap
	itemThresh := minItemDist * (1 - 1e-9)
	trigThresh := minTrigDist * (1 - 1e-9)
	return centersOverlapAt(anchor, centers, trigThresh, itemThresh)
}

func centersOverlapAt(anchor Point, centers []Point, trigThresh, itemThresh float64) bool {
	for i, c := range centers {
		if math.Hypot(c.X-anchor.X, c.Y-anchor.Y) < trigThresh {
			return true
		}
		if i > 0 && math.Hypot(c.X-centers[i-1].X, c.Y-centers[i-1].Y) < itemThresh {
			return true
		}
	}
	n := len(centers)
	if n <= 2 {
		return false
	}
	if n <= 64 {
		return firstOverlapBrute(Point{}, centers, 0, 0, itemThresh) >= 0
	}
	return centersOverlapBucketed(centers, itemThresh)
}

type spatialCell struct {
	cx, cy int64
}

type spatialBucket struct {
	ids [4]int
	n   uint8
}

func centersOverlapBucketed(centers []Point, thresh float64) bool {
	return firstOverlapBucketed(Point{}, centers, 0, thresh) >= 0
}

// firstOverlapIndex returns the lowest index i in centers that collides with
// anchor or with an earlier center j < i, or -1 if all centers are mutually clear.
func firstOverlapIndex(anchor Point, centers []Point, trigThresh, itemThresh float64) int {
	n := len(centers)
	if n == 0 {
		return -1
	}
	if n <= 64 || itemThresh <= 0 || !isFinite(itemThresh) {
		return firstOverlapBrute(anchor, centers, 0, trigThresh, itemThresh)
	}
	return firstOverlapBucketed(anchor, centers, trigThresh, itemThresh)
}

func firstOverlapBucketed(anchor Point, centers []Point, trigThresh, itemThresh float64) int {
	n := len(centers)
	if n == 0 || itemThresh <= 0 || !isFinite(itemThresh) {
		return -1
	}
	// Check the first two items before allocating the spatial hash table so
	// immediate collisions reject in O(1) with zero heap allocations.
	if math.Hypot(centers[0].X-anchor.X, centers[0].Y-anchor.Y) < trigThresh {
		return 0
	}
	if n == 1 {
		return -1
	}
	if math.Hypot(centers[1].X-anchor.X, centers[1].Y-anchor.Y) < trigThresh ||
		math.Hypot(centers[1].X-centers[0].X, centers[1].Y-centers[0].Y) < itemThresh {
		return 1
	}
	inv := 1.0 / itemThresh
	if !isFinite(inv) {
		return firstOverlapBrute(anchor, centers, 2, trigThresh, itemThresh)
	}
	const maxGridCoord = 1e15
	buckets := make(map[spatialCell]spatialBucket, n)
	insertCell := func(idx int, c Point) bool {
		fx := math.Floor(c.X * inv)
		fy := math.Floor(c.Y * inv)
		if !isFinite(fx) || !isFinite(fy) || math.Abs(fx) > maxGridCoord || math.Abs(fy) > maxGridCoord {
			return false
		}
		cell := spatialCell{cx: int64(fx), cy: int64(fy)}
		b := buckets[cell]
		if int(b.n) < len(b.ids) {
			b.ids[b.n] = idx
			b.n++
			buckets[cell] = b
		}
		return true
	}
	if !insertCell(0, centers[0]) || !insertCell(1, centers[1]) {
		return firstOverlapBrute(anchor, centers, 2, trigThresh, itemThresh)
	}
	for i := 2; i < n; i++ {
		c := centers[i]
		if math.Hypot(c.X-anchor.X, c.Y-anchor.Y) < trigThresh ||
			math.Hypot(c.X-centers[i-1].X, c.Y-centers[i-1].Y) < itemThresh {
			return i
		}
		fx := math.Floor(c.X * inv)
		fy := math.Floor(c.Y * inv)
		if !isFinite(fx) || !isFinite(fy) || math.Abs(fx) > maxGridCoord || math.Abs(fy) > maxGridCoord {
			return firstOverlapBrute(anchor, centers, i, trigThresh, itemThresh)
		}
		cell := spatialCell{cx: int64(fx), cy: int64(fy)}
		for dy := int64(-1); dy <= 1; dy++ {
			for dx := int64(-1); dx <= 1; dx++ {
				b := buckets[spatialCell{cx: cell.cx + dx, cy: cell.cy + dy}]
				for k := range int(b.n) {
					j := b.ids[k]
					if math.Hypot(c.X-centers[j].X, c.Y-centers[j].Y) < itemThresh {
						return i
					}
				}
			}
		}
		b := buckets[cell]
		if int(b.n) < len(b.ids) {
			b.ids[b.n] = i
			b.n++
			buckets[cell] = b
		}
	}
	return -1
}

func firstOverlapBrute(anchor Point, centers []Point, start int, trigThresh, itemThresh float64) int {
	for i := start; i < len(centers); i++ {
		c := centers[i]
		if math.Hypot(c.X-anchor.X, c.Y-anchor.Y) < trigThresh {
			return i
		}
		if itemThresh > 0 {
			for j := range i {
				if math.Hypot(c.X-centers[j].X, c.Y-centers[j].Y) < itemThresh {
					return i
				}
			}
		}
	}
	return -1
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
		cornerOrbit, _ := effectiveOrbit(LayoutCornerTopLeft, n, r0, r1, orbit, gap)
		fanOrbit, _ := effectiveOrbit(LayoutFanUp, n, r0, r1, orbit, gap)
		needCorner := cornerOrbit + r1
		needFanSide := fanOrbit*0.9 + r1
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
		fanOrbit, _ := effectiveOrbit(req, n, r0, r1, orbit, gap)
		reach := fanOrbit + r1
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
		cornerOrbit, _ := effectiveOrbit(req, n, r0, r1, orbit, gap)
		reach := cornerOrbit + r1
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

func effectiveOrbit(kind Layout, n int, r0, r1, baseOrbit, gap float64) (float64, bool) {
	if n <= 1 || kind.IsLine() {
		return baseOrbit, true
	}
	minChord := 2*r1 + gap
	var step float64
	if kind.IsCorner() {
		step = (math.Pi / 2) / float64(n-1)
	} else {
		step = (2 * fanHalfSpan(n)) / float64(n-1)
	}
	sinHalf := math.Sin(step / 2)
	if sinHalf > 0 {
		needed := minChord / (2 * sinHalf)
		if isFinite(needed) {
			if needed > baseOrbit {
				return needed, true
			}
			return baseOrbit, true
		}
	}
	return baseOrbit, false
}

func lineReach(n int, r0, r1, gap float64) float64 {
	if n <= 0 {
		return 0
	}
	first := r0 + r1 + gap
	step := 2*r1 + gap
	return first + float64(n-1)*step
}

func computeOffsets(kind Layout, n int, r0, r1, orbit, gap float64) ([]Point, int) {
	if n <= 0 {
		return nil, 0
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
		valid := n
		for i := range n {
			dist := first + float64(i)*step
			if !isFinite(dist) {
				if i < valid {
					valid = i
				}
				dist = first
			}
			var px, py float64
			if dx != 0 {
				px = dx * dist
			}
			if dy != 0 {
				py = dy * dist
			}
			out[i] = Point{X: px, Y: py}
		}
		return out, valid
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
		return out, n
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
	return out, n
}

// computeRepresentableBounds builds the overlay bounding box over the anchor
// and the longest leading prefix of placed centers whose padded extents,
// combined span, and actual far edges remain accurately representable. If the
// anchor's own padded bounds overflow, Placed degrades to 0 and OverlayRect
// degrades to the finite zero-area anchor point.
func computeRepresentableBounds(anchor Point, r0 float64, centers, offsets []Point, placed int, r1, pad, posTol float64) (int, Rect) {
	minX := anchor.X - r0 - pad
	minY := anchor.Y - r0 - pad
	maxX := anchor.X + r0 + pad
	maxY := anchor.Y + r0 + pad
	if !isFinite(minX) || !isFinite(minY) || !isFinite(maxX) || !isFinite(maxY) ||
		!isFinite(maxX-minX) || !isFinite(maxY-minY) {
		return 0, Rect{X: anchor.X, Y: anchor.Y}
	}
	anchorTol := r0 * 1e-7
	padTol := math.Max(posTol, pad*1e-3)
	finalPlaced := placed
	for i := range placed {
		c := centers[i]
		dX, dY := anchor.X+offsets[i].X, anchor.Y+offsets[i].Y
		cMinX := c.X - r1 - pad
		cMinY := c.Y - r1 - pad
		cMaxX := c.X + r1 + pad
		cMaxY := c.Y + r1 + pad
		nextMinX := math.Min(minX, cMinX)
		nextMinY := math.Min(minY, cMinY)
		nextMaxX := math.Max(maxX, cMaxX)
		nextMaxY := math.Max(maxY, cMaxY)
		w := nextMaxX - nextMinX
		h := nextMaxY - nextMinY
		right := nextMinX + w
		bottom := nextMinY + h
		if !isFinite(cMinX) || !isFinite(cMinY) || !isFinite(cMaxX) || !isFinite(cMaxY) ||
			!isFinite(dX) || !isFinite(dY) ||
			!isFinite(w) || !isFinite(h) || !isFinite(right) || !isFinite(bottom) ||
			c.X-r1 < nextMinX-posTol || c.X+r1 > right+posTol ||
			c.Y-r1 < nextMinY-posTol || c.Y+r1 > bottom+posTol ||
			dX-r1 < nextMinX-posTol || dX+r1 > right+posTol ||
			dY-r1 < nextMinY-posTol || dY+r1 > bottom+posTol ||
			anchor.X-r0 < nextMinX-anchorTol || anchor.X+r0 > right+anchorTol ||
			anchor.Y-r0 < nextMinY-anchorTol || anchor.Y+r0 > bottom+anchorTol ||
			right < nextMaxX-padTol || bottom < nextMaxY-padTol {
			finalPlaced = i
			break
		}
		minX, minY, maxX, maxY = nextMinX, nextMinY, nextMaxX, nextMaxY
	}
	return finalPlaced, Rect{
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
