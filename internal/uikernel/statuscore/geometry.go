package statuscore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Rect is a rectangle in display-independent units.
type Rect = kernelbase.Rect

// BarLayout specifies segment dimensions and ordering at a device scale.
type BarLayout struct {
	Count                                      int
	Scale, VisualHeight, MicroRadius, GapWidth float32
	RTL                                        bool
}

// BarGeometry holds the paint and hit-test geometry for one strip.
type BarGeometry struct {
	layout            BarLayout
	raw               Rect
	x, width, originX float32
	barY, barH        float32
	barW, gap, step   float32
	minPaintW, Radius float32
}

// Geometry aligns a segment strip to device pixels inside r.
func (l BarLayout) Geometry(r Rect) BarGeometry {
	count, scale := l.Count, l.Scale
	if count <= 0 || !kernelbase.IsFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return BarGeometry{}
	}
	if !kernelbase.PosFinite32(scale) {
		scale = 1
		l.Scale = 1
	}
	l.VisualHeight = kernelbase.NonNegFinite32(l.VisualHeight)
	l.MicroRadius = kernelbase.NonNegFinite32(l.MicroRadius)
	l.GapWidth = kernelbase.NonNegFinite32(l.GapWidth)

	left := float32(math.Ceil(float64(r.X * scale)))
	right := float32(math.Floor(float64((r.X + r.W) * scale)))
	totalPx := right - left
	if !kernelbase.PosFinite32(totalPx) {
		return BarGeometry{}
	}

	totalW := totalPx / scale
	minPaintW := 1 / scale
	x := left / scale
	originX := kernelbase.FiniteSub32(x, r.X)
	if !kernelbase.PosFinite32(totalW) || !kernelbase.PosFinite32(minPaintW) || !kernelbase.IsFinite32(x) {
		return BarGeometry{}
	}
	gapPx := barGapPx(totalPx, scale, l.GapWidth, count)

	var barW, gap, step float32
	if totalPx < float32(count) {
		// Ultra-dense strip (more segments than device pixels): preserve logical
		// pitch across the full plot width so every segment stays hit-testable
		// and painted rects remain strictly clamped inside [x, x+w].
		gap = 0
		step = totalW / float32(count)
		barW = step
	} else {
		totalGaps := float32(max(0, count-1)) * gapPx
		barWPx := (totalPx - totalGaps) / float32(count)
		barW = barWPx / scale
		gap = gapPx / scale
		step = barW + gap
	}
	if !kernelbase.IsFinite32(barW) || !kernelbase.IsFinite32(gap) || !kernelbase.IsFinite32(step) {
		return BarGeometry{}
	}

	effH := min(l.VisualHeight, r.H)
	barY := kernelbase.FiniteAdd32(r.Y, (r.H-effH)/2)
	paintW := max(barW, minPaintW)
	var radius float32
	if totalPx >= float32(count) {
		radius = min(l.MicroRadius, min(paintW/2, effH/2))
	}
	return BarGeometry{
		layout: l, raw: r,
		x: x, width: totalW, originX: originX,
		barY: barY, barH: effH, barW: barW, gap: gap, step: step,
		Radius: radius, minPaintW: minPaintW,
	}
}

func barGapPx(totalPx, scale, gapWidth float32, count int) float32 {
	if count <= 1 {
		return 0
	}
	gapPx := float32(math.Round(float64(gapWidth * scale)))
	if gapPx < 1 {
		gapPx = 1
	}
	if totalPx < float32(count)*2+float32(count-1)*gapPx {
		gapPx = 1
	}
	if totalPx < float32(count)+float32(count-1)*gapPx {
		gapPx = 0
	}
	return gapPx
}

// Count returns the number of segments that fit a nonempty plot.
func (g BarGeometry) Count() int { return g.layout.Count }

func (g BarGeometry) visualSlot(i int) int {
	if g.layout.RTL {
		return g.layout.Count - 1 - i
	}
	return i
}

// Rect returns the segment bounds in paint coordinates.
func (g BarGeometry) Rect(i int) Rect {
	if g.layout.Count <= 0 || i < 0 || i >= g.layout.Count {
		return Rect{}
	}
	slot := g.visualSlot(i)
	x := kernelbase.FiniteAdd32(g.x, float32(slot)*g.step)
	w := max(g.barW, g.minPaintW)
	rightEdge := kernelbase.FiniteAdd32(g.x, g.width)
	if x+w > rightEdge {
		x = max(g.x, kernelbase.FiniteSub32(rightEdge, w))
		w = min(w, kernelbase.NonNegFinite32(kernelbase.FiniteSub32(rightEdge, x)))
		if (x+w > rightEdge || float64(x)+float64(w) > float64(rightEdge)) && w > 0 {
			w = math.Nextafter32(w, 0)
		}
	}
	return Rect{
		X: x,
		Y: g.barY,
		W: w,
		H: g.barH,
	}
}

// CenterX returns the plot-local center of the segment.
func (g BarGeometry) CenterX(i int) float32 {
	if g.layout.Count <= 0 || i < 0 || i >= g.layout.Count {
		return 0
	}
	slot := g.visualSlot(i)
	cx := kernelbase.FiniteAdd32(kernelbase.FiniteAdd32(g.originX, float32(slot)*g.step), g.barW/2)
	return max(g.originX, min(kernelbase.FiniteAdd32(g.originX, g.width), cx))
}

// At maps a plot-local pointer position to the nearest segment index.
// Gaps between bars snap to the closer neighbor so horizontal sweeps stay
// continuous without flickering.
func (g BarGeometry) At(localX, localY float32) int {
	if g.layout.Count <= 0 || !kernelbase.PosFinite32(g.step) ||
		!kernelbase.IsFinite32(localX) || !kernelbase.IsFinite32(localY) ||
		localY < 0 || localY > g.raw.H {
		return -1
	}
	relX := localX - g.originX
	if !kernelbase.IsFinite32(relX) || relX < 0 || relX > g.width {
		return -1
	}
	if rightEdge := g.originX + g.width; kernelbase.IsFinite32(rightEdge) && rightEdge > g.originX && localX >= rightEdge {
		return g.visualSlot(g.layout.Count - 1)
	}
	raw := (relX + g.gap/2) / g.step
	q := float64(raw)
	if !kernelbase.IsFinite32(raw) {
		q = (float64(relX) + float64(g.gap)/2) / float64(g.step)
	}
	var slot int
	switch {
	case !(q > 0):
		slot = 0
	case q >= float64(math.MaxInt):
		slot = g.layout.Count - 1
	default:
		slot = min(g.layout.Count-1, int(q))
	}
	return g.visualSlot(slot)
}

// BarHeight resolves the visual height of a strip or block strip in DIPs.
func BarHeight(height float32, compact, block bool) float32 {
	if !kernelbase.PosFinite32(height) {
		if block {
			if compact {
				return 10
			}
			return 13
		}
		if compact {
			return 16
		}
		return 20
	}
	return max(float32(8), min(float32(64), height))
}

// AnchorX returns the tooltip position, using equal slots until geometry is available.
func (g BarGeometry) AnchorX(plotW float32, active, count int, rtl bool) float32 {
	if g.layout.Count == count {
		return g.CenterX(active)
	}
	slot := active
	if rtl {
		slot = count - 1 - active
	}
	if !kernelbase.IsFinite32(plotW) {
		return 0
	}
	n := max(1, count)
	if x := plotW * (float32(slot) + .5) / float32(n); kernelbase.IsFinite32(x) {
		return x
	}
	return kernelbase.Saturate32(float64(plotW) * ((float64(slot) + .5) / float64(n)))
}

// BarTooltipPlacement holds the resolved window-space coordinates and width
// budget for a status bar tooltip overlay.
type BarTooltipPlacement struct {
	Left, Top, MaxWidth float32
	AbovePlot           bool
}

// PlaceBarTooltip positions a bar tooltip anchored to plotR inside a viewport
// of size (winW, winH). It keeps a consistent clear side across the strip when
// one side fits without hitting avoidRects, falls back to actual bubble
// horizontal overlap when both sides are crowded, and clamps to viewport edges
// when vertical room is tight.
func PlaceBarTooltip(
	plotR Rect, winW, winH, anchorX, panelW, panelH, edge, gap float32,
	avoidRects []Rect,
) BarTooltipPlacement {
	plotR = Rect{
		X: kernelbase.FiniteOrZero32(plotR.X),
		Y: kernelbase.FiniteOrZero32(plotR.Y),
		W: kernelbase.NonNegFinite32(plotR.W),
		H: kernelbase.NonNegFinite32(plotR.H),
	}
	winW = kernelbase.NonNegFinite32(winW)
	winH = kernelbase.NonNegFinite32(winH)
	anchorX = kernelbase.FiniteOrZero32(anchorX)
	panelW = kernelbase.NonNegFinite32(panelW)
	panelH = kernelbase.NonNegFinite32(panelH)
	edge = kernelbase.NonNegFinite32(edge)
	gap = kernelbase.NonNegFinite32(gap)

	maxW := float32(260)
	if plotR.W > 0 {
		maxW = min(maxW, plotR.W)
	}
	w := min(maxW, panelW)
	if panelW <= 0 {
		w = maxW
	}
	left := kernelbase.FiniteSub32(kernelbase.FiniteAdd32(plotR.X, anchorX), w/2)
	if plotR.W > 0 {
		if plotR.W <= w {
			left = kernelbase.FiniteAdd32(plotR.X, kernelbase.FiniteSub32(plotR.W, w)/2)
		} else {
			maxLeft := kernelbase.FiniteSub32(kernelbase.FiniteAdd32(plotR.X, plotR.W), w)
			left = max(plotR.X, min(maxLeft, left))
		}
	}
	if winW > 0 {
		maxLeft := max(edge, kernelbase.FiniteSub32(kernelbase.FiniteSub32(winW, edge), w))
		left = max(edge, min(maxLeft, left))
	}

	belowTop := kernelbase.FiniteAdd32(kernelbase.FiniteAdd32(plotR.Y, plotR.H), gap)
	if panelH <= 0 {
		return BarTooltipPlacement{Left: left, Top: belowTop, MaxWidth: maxW}
	}
	aboveTop := kernelbase.FiniteSub32(kernelbase.FiniteSub32(plotR.Y, gap), panelH)

	// Prefer the side without a linked legend, even when a spacer currently
	// separates it from the plot. A moving legend can close that gap without
	// resizing either view or delivering another pointer event.
	plotRight := kernelbase.FiniteAdd32(plotR.X, plotR.W)
	plotBottom := kernelbase.FiniteAdd32(plotR.Y, plotR.H)
	leftRight := kernelbase.FiniteAdd32(left, w)
	var hasAbove, hasBelow bool
	var aboveOverlap, belowOverlap float32
	for _, r := range avoidRects {
		if !kernelbase.IsFiniteRect(r) || r.W <= 0 || r.H <= 0 {
			continue
		}
		rRight := kernelbase.FiniteAdd32(r.X, r.W)
		if r.X >= plotRight || rRight <= plotR.X {
			continue
		}
		rBottom := kernelbase.FiniteAdd32(r.Y, r.H)
		hasAbove = hasAbove || r.Y < plotR.Y
		hasBelow = hasBelow || rBottom > plotBottom
		if r.X >= leftRight || rRight <= left {
			continue
		}
		overlap := func(top float32) float32 {
			hi := min(kernelbase.FiniteAdd32(top, panelH), kernelbase.FiniteAdd32(rBottom, gap))
			lo := max(top, kernelbase.FiniteSub32(r.Y, gap))
			return max(0, kernelbase.FiniteSub32(hi, lo))
		}
		aboveOverlap = kernelbase.FiniteAdd32(aboveOverlap, overlap(aboveTop))
		belowOverlap = kernelbase.FiniteAdd32(belowOverlap, overlap(belowTop))
	}
	above := hasBelow && !hasAbove
	if hasBelow && hasAbove {
		above = aboveOverlap < belowOverlap
	}
	if winH > 0 {
		belowRoom := kernelbase.FiniteSub32(kernelbase.FiniteSub32(winH, edge), belowTop)
		aboveRoom := kernelbase.FiniteSub32(kernelbase.FiniteSub32(plotR.Y, gap), edge)
		if min(belowRoom, aboveRoom) < panelH && belowRoom != aboveRoom {
			above = aboveRoom > belowRoom
		}
	}

	top := belowTop
	if above {
		top = aboveTop
	}
	if winH > 0 {
		maxTop := max(edge, kernelbase.FiniteSub32(kernelbase.FiniteSub32(winH, edge), panelH))
		top = max(edge, min(maxTop, top))
	}
	return BarTooltipPlacement{Left: left, Top: top, MaxWidth: maxW, AbovePlot: above}
}
