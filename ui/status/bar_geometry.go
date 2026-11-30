package status

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barGeometry struct {
	x, y, w, h   float32
	rawX         float32
	rawW, rawH   float32
	visualH      float32
	scale        float32
	originX      float32
	barY, barH   float32
	barW, gap    float32
	step, radius float32
	microRadius  float32
	minPaintW    float32
	count        int
	rtl          bool
}

func (g barGeometry) matches(x, w, h, scale float32, count int, visualH, microRadius float32, rtl bool) bool {
	return g.count == count && g.rtl == rtl &&
		g.rawX == x && g.rawW == w && g.rawH == h &&
		g.visualH == visualH && g.microRadius == microRadius && g.scale == scale
}

func computeBarGeometry(r ui.Rect, scale float32, count int, visualH, microRadius float32, rtl bool) barGeometry {
	if count <= 0 || r.W <= 0 || r.H <= 0 {
		return barGeometry{}
	}
	if scale <= 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		scale = 1
	}
	left := float32(math.Ceil(float64(r.X * scale)))
	right := float32(math.Floor(float64((r.X + r.W) * scale)))
	totalPx := right - left
	if totalPx <= 0 {
		return barGeometry{}
	}

	totalW := totalPx / scale
	minPaintW := 1 / scale
	gapPx := computeBarGapPx(totalPx, scale, count)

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

	effH := min(visualH, r.H)
	barY := r.Y + (r.H-effH)/2
	paintW := max(barW, minPaintW)
	var radius float32
	if totalPx >= float32(count) {
		radius = min(microRadius, min(paintW/2, effH/2))
	}
	return barGeometry{
		x:           left / scale,
		y:           r.Y,
		w:           totalW,
		h:           r.H,
		rawX:        r.X,
		rawW:        r.W,
		rawH:        r.H,
		visualH:     visualH,
		scale:       scale,
		originX:     left/scale - r.X,
		barY:        barY,
		barH:        effH,
		barW:        barW,
		gap:         gap,
		step:        step,
		radius:      radius,
		microRadius: microRadius,
		minPaintW:   minPaintW,
		count:       count,
		rtl:         rtl,
	}
}

func computeBarGapPx(totalPx, scale float32, count int) float32 {
	if count <= 1 {
		return 0
	}
	gapPx := float32(math.Round(float64(theme.SpaceHairline * scale)))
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

func (g barGeometry) visualSlot(i int) int {
	if g.rtl {
		return g.count - 1 - i
	}
	return i
}

func (g barGeometry) rect(i int) ui.Rect {
	if g.count <= 0 || i < 0 || i >= g.count {
		return ui.Rect{}
	}
	slot := g.visualSlot(i)
	x := g.x + float32(slot)*g.step
	w := max(g.barW, g.minPaintW)
	rightEdge := g.x + g.w
	if x+w > rightEdge {
		x = max(g.x, rightEdge-w)
		w = min(w, rightEdge-x)
	}
	return ui.Rect{
		X: x,
		Y: g.barY,
		W: w,
		H: g.barH,
	}
}

func (g barGeometry) centerX(i int) float32 {
	if g.count <= 0 || i < 0 || i >= g.count {
		return 0
	}
	slot := g.visualSlot(i)
	cx := g.originX + float32(slot)*g.step + g.barW/2
	return max(g.originX, min(g.originX+g.w, cx))
}

// at maps a plot-local pointer position to the nearest segment index.
// Gaps between bars snap to the closer neighbor so horizontal sweeps stay
// continuous without flickering.
func (g barGeometry) at(localX, localY float32) int {
	if g.count <= 0 || g.step <= 0 || localY < 0 || localY > g.h {
		return -1
	}
	relX := localX - g.originX
	if relX < 0 || relX > g.w {
		return -1
	}
	slot := int((relX + g.gap/2) / g.step)
	slot = max(0, min(g.count-1, slot))
	return g.visualSlot(slot)
}

func sanitizeBarHeight(height float32, compact bool, style BarStyle) float32 {
	if math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) || height <= 0 {
		if style == BarStyleBlock {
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
