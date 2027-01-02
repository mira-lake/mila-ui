package chartcore

import (
	"math"
	"sort"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// PlotNoticePlacement describes the local coordinates and obstacle clearance of
// a notice overlay placed inside a chart plot area.
type PlotNoticePlacement struct {
	X, Y, W, H float32
	Clear      bool
}

// PlacePlotNotice places an unclipped box of size (boxW, boxH) inside a plot of
// size (plotW, plotH) while keeping pad clearance from plot edges and avoiding
// obstacles such as target lines, threshold rules, data marks, or readouts.
// When the box exceeds the available inset bounds or no obstacle-free position
// exists, Clear is false.
func PlacePlotNotice(plotW, plotH, boxW, boxH, pad float32, obstacles []Rect, preferBottom bool) PlotNoticePlacement {
	if !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) ||
		!kernelbase.PosFinite32(boxW) || !kernelbase.PosFinite32(boxH) {
		return PlotNoticePlacement{}
	}
	if !kernelbase.PosFinite32(pad) {
		pad = 0
	}
	effPadX := min(pad, plotW/6)
	effPadY := min(pad, plotH/6)
	availW := plotW - 2*effPadX
	availH := plotH - 2*effPadY
	if boxW > availW || boxH > availH {
		return PlotNoticePlacement{}
	}
	w, h := boxW, boxH
	minX := effPadX
	maxX := plotW - effPadX - w
	minY := effPadY
	maxY := plotH - effPadY - h

	clampX := func(x float32) float32 { return max(minX, min(maxX, x)) }
	clampY := func(y float32) float32 { return max(minY, min(maxY, y)) }

	prefX := clampX((plotW - w) / 2)
	prefY := clampY((plotH - h) / 2)
	if preferBottom {
		prefY = maxY
	}
	if len(obstacles) == 0 {
		return PlotNoticePlacement{X: prefX, Y: prefY, W: w, H: h, Clear: true}
	}

	eval := func(x, y float32) (overlap, minDist float32) {
		box := Rect{X: x, Y: y, W: w, H: h}
		minDist = float32(math.MaxFloat32)
		for _, ob := range obstacles {
			if ob.W <= 0 || ob.H <= 0 {
				continue
			}
			area := RectOverlapArea(box, ob)
			overlap += area
			if area > 0 {
				minDist = 0
				continue
			}
			dx := max(float32(0), max(ob.X-(box.X+box.W), box.X-(ob.X+ob.W)))
			dy := max(float32(0), max(ob.Y-(box.Y+box.H), box.Y-(ob.Y+ob.H)))
			d := float32(math.Hypot(float64(dx), float64(dy)))
			if d < minDist {
				minDist = d
			}
		}
		if minDist == float32(math.MaxFloat32) {
			minDist = 0
		}
		return overlap, minDist
	}

	bestX, bestY := prefX, prefY
	bestOverlap, bestDist := eval(prefX, prefY)
	if bestOverlap == 0 {
		return PlotNoticePlacement{X: bestX, Y: bestY, W: w, H: h, Clear: true}
	}

	prefDist := func(x, y float32) float32 {
		return float32(math.Hypot(float64(x-prefX), float64(y-prefY)))
	}
	bestPref := prefDist(bestX, bestY)

	consider := func(x, y float32) {
		x, y = clampX(x), clampY(y)
		ov, dist := eval(x, y)
		pd := prefDist(x, y)
		better := false
		switch {
		case ov == 0 && bestOverlap > 0:
			better = true
		case ov > 0 && bestOverlap == 0:
			better = false
		case ov == 0 && bestOverlap == 0:
			// Prefer generous breathing room from obstacles; once comfortably
			// clear, favor proximity to the preferred anchor.
			const comfortableClearance = 16
			a := min(dist, comfortableClearance)
			b := min(bestDist, comfortableClearance)
			if a > b+0.5 {
				better = true
			} else if math.Abs(float64(a-b)) <= 0.5 && pd < bestPref-0.5 {
				better = true
			}
		default:
			if ov < bestOverlap-0.5 {
				better = true
			} else if math.Abs(float64(ov-bestOverlap)) <= 0.5 && pd < bestPref-0.5 {
				better = true
			}
		}
		if better {
			bestX, bestY = x, y
			bestOverlap, bestDist, bestPref = ov, dist, pd
		}
	}

	// Test edge and corner anchors first.
	consider(prefX, minY)
	consider(prefX, maxY)
	consider(minX, prefY)
	consider(maxX, prefY)
	consider(minX, minY)
	consider(maxX, minY)
	consider(minX, maxY)
	consider(maxX, maxY)

	// Test vertical gap midpoints along center, left, and right columns so
	// notices can clear right-aligned threshold badges or side-anchored readouts.
	var ySpans []Span
	testCols := [3]float32{prefX, minX, maxX}
	for ci, cx := range testCols {
		if ci > 0 && math.Abs(float64(cx-prefX)) < 1 {
			continue
		}
		ySpans = ySpans[:0]
		for _, ob := range obstacles {
			if ob.W <= 0 || ob.H <= 0 {
				continue
			}
			if ob.X < cx+w && ob.X+ob.W > cx {
				ySpans = append(ySpans, Span{Lo: ob.Y, Hi: ob.Y + ob.H})
			}
		}
		if len(ySpans) == 0 {
			consider(cx, prefY)
			continue
		}
		sort.Slice(ySpans, func(i, j int) bool { return ySpans[i].Lo < ySpans[j].Lo })
		cursor := effPadY
		for _, sp := range ySpans {
			if sp.Lo-cursor >= h {
				consider(cx, (cursor+sp.Lo-h)/2)
				consider(cx, cursor)
				consider(cx, sp.Lo-h)
			}
			cursor = max(cursor, sp.Hi)
		}
		if plotH-effPadY-cursor >= h {
			consider(cx, (cursor+plotH-effPadY-h)/2)
			consider(cx, cursor)
			consider(cx, plotH-effPadY-h)
		}
	}

	// Test horizontal gap midpoints along center, top, and bottom rows (helps
	// horizontal bar charts with vertical target marks or side readouts).
	var xSpans []Span
	testRows := [3]float32{prefY, minY, maxY}
	for ri, ry := range testRows {
		if ri > 0 && math.Abs(float64(ry-prefY)) < 1 {
			continue
		}
		xSpans = xSpans[:0]
		for _, ob := range obstacles {
			if ob.W <= 0 || ob.H <= 0 {
				continue
			}
			if ob.Y < ry+h && ob.Y+ob.H > ry {
				xSpans = append(xSpans, Span{Lo: ob.X, Hi: ob.X + ob.W})
			}
		}
		if len(xSpans) == 0 {
			consider(prefX, ry)
			continue
		}
		sort.Slice(xSpans, func(i, j int) bool { return xSpans[i].Lo < xSpans[j].Lo })
		cursor := effPadX
		for _, sp := range xSpans {
			if sp.Lo-cursor >= w {
				consider((cursor+sp.Lo-w)/2, ry)
				consider(cursor, ry)
				consider(sp.Lo-w, ry)
			}
			cursor = max(cursor, sp.Hi)
		}
		if plotW-effPadX-cursor >= w {
			consider((cursor+plotW-effPadX-w)/2, ry)
			consider(cursor, ry)
			consider(plotW-effPadX-w, ry)
		}
	}

	return PlotNoticePlacement{
		X:     bestX,
		Y:     bestY,
		W:     w,
		H:     h,
		Clear: bestOverlap == 0,
	}
}

// BarFloatingReadoutRect converts a normalized bottom-up floating bar readout
// anchor into local top-down plot coordinates.
func BarFloatingReadoutRect(plotW, plotH float32, a BarFloatingPlacement, panelH float32) Rect {
	if !a.Fits || !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) ||
		!kernelbase.PosFinite32(a.Width) || !kernelbase.PosFinite32(panelH) {
		return Rect{}
	}
	anchorX := a.X * plotW
	anchorY := (1 - a.Y) * plotH
	x := anchorX
	switch a.HAlign {
	case AlignCenter:
		x = anchorX - a.Width/2
	case AlignEnd:
		x = anchorX - a.Width
	}
	y := anchorY
	switch a.VAlign {
	case AlignCenter:
		y = anchorY - panelH/2
	case AlignEnd:
		y = anchorY - panelH
	}
	return Rect{X: x, Y: y, W: a.Width, H: panelH}
}

const maxTrendObstacleBuckets = 16

// AppendTrendMarkObstacles appends bounded column-bucketed obstacle rectangles
// covering visible trend points, curve segments, or filled area bands so optional
// focus overlays avoid obscuring plotted data. For nonlinear curves (such as step
// or monotone curves), each crossed bucket conservatively spans both endpoint bounds.
func AppendTrendMarkObstacles(dst []Rect, s *TrendState, g *AreaGeometry, y Linear, curve Curve, plotW, plotH, margin float32) []Rect {
	if s == nil || !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) {
		return dst
	}
	points := s.Points()
	seriesList := s.Series()
	if len(points) == 0 || len(seriesList) == 0 {
		return dst
	}
	xs, _ := s.XPositions()
	if len(xs) < len(points) {
		return dst
	}

	type bucket struct {
		has                    bool
		minX, maxX, minY, maxY float32
	}
	nBuckets := min(max(len(points), 1), maxTrendObstacleBuckets)
	var buckets [maxTrendObstacleBuckets]bucket
	bucketW := plotW / float32(nBuckets)

	addBox := func(b int, x0, x1, y0, y1 float32) {
		if b < 0 || b >= nBuckets {
			return
		}
		loX, hiX := min(x0, x1), max(x0, x1)
		loY, hiY := min(y0, y1), max(y0, y1)
		bk := &buckets[b]
		if !bk.has {
			bk.has = true
			bk.minX, bk.maxX, bk.minY, bk.maxY = loX, hiX, loY, hiY
			return
		}
		bk.minX = min(bk.minX, loX)
		bk.maxX = max(bk.maxX, hiX)
		bk.minY = min(bk.minY, loY)
		bk.maxY = max(bk.maxY, hiY)
	}

	bucketIndex := func(x float32) int {
		b := int(x / bucketW)
		return max(0, min(nBuckets-1, b))
	}

	addSegment := func(x0, y0Lo, y0Hi, x1, y1Lo, y1Hi float32) {
		b0, b1 := bucketIndex(x0), bucketIndex(x1)
		if b0 > b1 {
			b0, b1 = b1, b0
			x0, x1 = x1, x0
			y0Lo, y1Lo = y1Lo, y0Lo
			y0Hi, y1Hi = y1Hi, y0Hi
		}
		span := x1 - x0
		segLo, segHi := min(y0Lo, y1Lo), max(y0Hi, y1Hi)
		for b := b0; b <= b1; b++ {
			bx0 := max(x0, float32(b)*bucketW)
			bx1 := min(x1, float32(b+1)*bucketW)
			if curve != CurveLinear {
				addBox(b, bx0, bx1, segLo, segHi)
				continue
			}
			var t0, t1 float32
			if span > 0 {
				t0 = max(0, min(1, (bx0-x0)/span))
				t1 = max(0, min(1, (bx1-x0)/span))
			}
			ly0 := y0Lo + (y1Lo-y0Lo)*t0
			hy0 := y0Hi + (y1Hi-y0Hi)*t0
			ly1 := y0Lo + (y1Lo-y0Lo)*t1
			hy1 := y0Hi + (y1Hi-y0Hi)*t1
			addBox(b, bx0, bx1, min(ly0, ly1), max(hy0, hy1))
		}
	}

	for k, series := range seriesList {
		if s.SeriesHidden(series.ID) {
			continue
		}
		prevValid := false
		var prevX, prevYLo, prevYHi float32
		for i := range points {
			px := xs[i] * plotW
			var yLo, yHi float32
			valid := false
			if g != nil {
				if g.Mode == AreaOverlay || (i < len(g.Complete) && g.Complete[i]) {
					loV, hiV := g.Low[k][i], g.High[k][i]
					if kernelbase.IsFinite64(loV) && kernelbase.IsFinite64(hiV) {
						ya := (1 - y.At(loV)) * plotH
						yb := (1 - y.At(hiV)) * plotH
						yLo, yHi = min(ya, yb), max(ya, yb)
						valid = true
					}
				}
			} else {
				v := series.Values[i]
				if kernelbase.IsFinite64(v) {
					py := (1 - y.At(v)) * plotH
					yLo, yHi = py, py
					valid = true
				}
			}
			if !valid {
				prevValid = false
				continue
			}
			addBox(bucketIndex(px), px, px, yLo, yHi)
			if prevValid {
				addSegment(prevX, prevYLo, prevYHi, px, yLo, yHi)
			}
			prevValid = true
			prevX, prevYLo, prevYHi = px, yLo, yHi
		}
	}

	for b := range nBuckets {
		bk := buckets[b]
		if !bk.has {
			continue
		}
		dst = append(dst, Rect{
			X: bk.minX - margin,
			Y: bk.minY - margin,
			W: (bk.maxX - bk.minX) + 2*margin,
			H: (bk.maxY - bk.minY) + 2*margin,
		})
	}
	return dst
}
