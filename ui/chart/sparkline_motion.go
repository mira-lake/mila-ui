package chart

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

const (
	sparklineMotionDuration = 240 * time.Millisecond
	sparklineCursorDuration = 120 * time.Millisecond
)

type sparklineMorphMode uint8

const (
	sparklineMorphPoints sparklineMorphMode = iota
	sparklineMorphResample
	sparklineMorphCrossfade
)

type sparklineGeomCache struct {
	valid       bool
	revision    uint64
	kind        SparklineKind
	includeZero bool
	hasRange    bool
	rangeMin    float64
	rangeMax    float64
	xs          []float32
	yScale      chart.Linear
	base        float32
	diverging   bool
}

type sparklinePathKey struct {
	revision uint64
	plot     ui.Rect
	curve    chart.Curve
	area     bool
}

type sparklinePaint struct {
	geom sparklineGeomCache

	revision  uint64
	kind      uint8
	curve     chart.Curve
	mode      sparklineMorphMode
	lo, hi    float64
	fromBase  float32
	base      float32
	started   time.Time
	paintedAt time.Time
	enter     bool

	ids      []string
	raw      []float64
	from, to []linePaintPoint
	toXs     []float32
	toYs     []float32
	toLows   []float32
	xs, ys   []float32
	lows     []float32

	oldMap      map[string]linePaintPoint
	prevXs      []float32
	prevYs      []float32
	prevLows    []float32
	slopes      []float32
	gridXs      []float32
	gridFromY   []float32
	gridToY     []float32
	gridFromLow []float32
	gridToLow   []float32

	fadeXs    []float32
	fadeYs    []float32
	fadeLows  []float32
	fadeCurve chart.Curve
	fadePath  ui.Path

	path       ui.Path
	cachedArea *ui.Path
	pathKey    sparklinePathKey
	pathValid  bool

	cursorIndex            int
	cursorFromX, cursorToX float32
	cursorFromY, cursorToY float32
	cursorMissing          bool
	cursorStarted          time.Time
}

func newSparklinePaint() sparklinePaint {
	return sparklinePaint{cursorIndex: -1}
}

func sparklineGrow[T any](s []T, n int) []T {
	return slices.Grow(s[:0], n)[:n]
}

func sparklineEaseOut(started time.Time, now time.Time, d time.Duration) float32 {
	if started.IsZero() || d <= 0 {
		return 1
	}
	p := min(1, max(0, float32(now.Sub(started))/float32(d)))
	return 1 - (1-p)*(1-p)*(1-p)
}

func sparklineHasNaN(vs []float32) bool {
	for _, v := range vs {
		if math.IsNaN(float64(v)) {
			return true
		}
	}
	return false
}

func sparklineSlope3(x0, y0, x1, y1, x2, y2 float32) float32 {
	h0, h1 := x1-x0, x2-x1
	if h0 == 0 || h1 == 0 {
		return 0
	}
	s0, s1 := (y1-y0)/h0, (y2-y1)/h1
	p := (s0*h1 + s1*h0) / (h0 + h1)
	if math.Signbit(float64(s0)) != math.Signbit(float64(s1)) || s0 == 0 || s1 == 0 {
		return 0
	}
	abs32 := func(v float32) float32 {
		if v < 0 {
			return -v
		}
		return v
	}
	m := min(abs32(s0), abs32(s1), 0.5*abs32(p))
	if s0 < 0 {
		return -2 * m
	}
	return 2 * m
}

func sparklineEndSlope(x0, y0, x1, y1, neighborSlope float32) float32 {
	h := x1 - x0
	if h == 0 {
		return neighborSlope
	}
	return (3*(y1-y0)/h - neighborSlope) / 2
}

func sparklineMonotoneSlopes(dst, xs, ys []float32) []float32 {
	n := len(xs)
	dst = sparklineGrow(dst, n)
	if n < 3 {
		clear(dst)
		return dst
	}
	for i := 1; i < n-1; i++ {
		dst[i] = sparklineSlope3(xs[i-1], ys[i-1], xs[i], ys[i], xs[i+1], ys[i+1])
	}
	dst[0] = sparklineEndSlope(xs[0], ys[0], xs[1], ys[1], dst[1])
	dst[n-1] = sparklineEndSlope(xs[n-2], ys[n-2], xs[n-1], ys[n-1], dst[n-2])
	return dst
}

func sparklineEvalCurve(xs, ys, slopes []float32, curve chart.Curve, x float32) float32 {
	n := len(xs)
	if n == 0 {
		return 0.5
	}
	if x <= xs[0] || n == 1 {
		return ys[0]
	}
	if x >= xs[n-1] {
		return ys[n-1]
	}
	lo, hi := 1, n-1
	for lo < hi {
		mid := (lo + hi) / 2
		if xs[mid] < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	i := lo
	x0, x1 := xs[i-1], xs[i]
	y0, y1 := ys[i-1], ys[i]
	dx := x1 - x0
	if dx <= 1e-6 {
		return y1
	}
	switch curve {
	case chart.CurveStepAfter:
		if x < x1-1e-5 {
			return y0
		}
		return y1
	case chart.CurveMonotone:
		if n >= 3 && len(slopes) == n {
			t := (x - x0) / dx
			u := 1 - t
			c1 := y0 + (dx/3)*slopes[i-1]
			c2 := y1 - (dx/3)*slopes[i]
			return u*u*u*y0 + 3*u*u*t*c1 + 3*u*t*t*c2 + t*t*t*y1
		}
	}
	t := (x - x0) / dx
	return y0 + (y1-y0)*t
}

func (m *sparklinePaint) snapshotLiveLine(dq float32) chart.Curve {
	if dq >= 1 {
		n := len(m.toXs)
		m.prevXs = append(m.prevXs[:0], m.toXs...)
		m.prevYs = append(m.prevYs[:0], m.toYs...)
		m.prevLows = append(m.prevLows[:0], m.toLows[:n]...)
		return m.curve
	}
	switch m.mode {
	case sparklineMorphResample:
		n := len(m.gridXs)
		m.prevXs = append(m.prevXs[:0], m.gridXs...)
		m.prevYs = sparklineGrow(m.prevYs, n)
		m.prevLows = sparklineGrow(m.prevLows, n)
		for i := range n {
			m.prevYs[i] = m.gridFromY[i] + (m.gridToY[i]-m.gridFromY[i])*dq
			m.prevLows[i] = m.gridFromLow[i] + (m.gridToLow[i]-m.gridFromLow[i])*dq
		}
		return chart.CurveLinear
	case sparklineMorphCrossfade:
		if dq < 0.5 {
			m.prevXs = append(m.prevXs[:0], m.fadeXs...)
			m.prevYs = append(m.prevYs[:0], m.fadeYs...)
			m.prevLows = append(m.prevLows[:0], m.fadeLows...)
			return m.fadeCurve
		}
		m.prevXs = append(m.prevXs[:0], m.toXs...)
		m.prevYs = append(m.prevYs[:0], m.toYs...)
		m.prevLows = append(m.prevLows[:0], m.toLows...)
		return m.curve
	default:
		n := len(m.to)
		m.prevXs = sparklineGrow(m.prevXs, n)
		m.prevYs = sparklineGrow(m.prevYs, n)
		m.prevLows = sparklineGrow(m.prevLows, n)
		for i := range n {
			pt := lineMix(m.from[i], m.to[i], dq)
			m.prevXs[i], m.prevYs[i], m.prevLows[i] = pt.x, pt.y, pt.base
		}
		return m.curve
	}
}

func (m *sparklinePaint) buildResampleGrid(prevCurve, nextCurve chart.Curve, nextBase float32) {
	const denseSamples = 49
	capHint := denseSamples + 2*len(m.prevXs) + 2*len(m.toXs)
	grid := slices.Grow(m.gridXs[:0], capHint)
	for i := range denseSamples {
		grid = append(grid, float32(i)/float32(denseSamples-1))
	}
	for i, x := range m.prevXs {
		cx := max(0, min(1, x))
		if prevCurve == chart.CurveStepAfter && i > 0 {
			grid = append(grid, max(0, cx-2e-4))
		}
		grid = append(grid, cx)
	}
	for i, x := range m.toXs {
		cx := max(0, min(1, x))
		if nextCurve == chart.CurveStepAfter && i > 0 {
			grid = append(grid, max(0, cx-2e-4))
		}
		grid = append(grid, cx)
	}
	slices.Sort(grid)
	out := grid[:0]
	for _, x := range grid {
		if len(out) == 0 || x-out[len(out)-1] > 5e-5 {
			out = append(out, x)
		}
	}
	m.gridXs = out

	gLen := len(m.gridXs)
	m.gridFromY = sparklineGrow(m.gridFromY, gLen)
	m.gridFromLow = sparklineGrow(m.gridFromLow, gLen)
	m.gridToY = sparklineGrow(m.gridToY, gLen)
	m.gridToLow = sparklineGrow(m.gridToLow, gLen)

	if prevCurve == chart.CurveMonotone {
		m.slopes = sparklineMonotoneSlopes(m.slopes, m.prevXs, m.prevYs)
	} else {
		m.slopes = m.slopes[:0]
	}
	for i, x := range m.gridXs {
		m.gridFromY[i] = sparklineEvalCurve(m.prevXs, m.prevYs, m.slopes, prevCurve, x)
		m.gridFromLow[i] = sparklineEvalCurve(m.prevXs, m.prevLows, nil, chart.CurveLinear, x)
	}

	if nextCurve == chart.CurveMonotone {
		m.slopes = sparklineMonotoneSlopes(m.slopes, m.toXs, m.toYs)
	} else {
		m.slopes = m.slopes[:0]
	}
	for i, x := range m.gridXs {
		m.gridToY[i] = sparklineEvalCurve(m.toXs, m.toYs, m.slopes, nextCurve, x)
		m.gridToLow[i] = nextBase
	}
}

func (m *sparklinePaint) prepare(now time.Time, s *SparklineState, xs []float32, y chart.Linear, base float32, kind SparklineKind, curve chart.Curve, reduced bool) {
	k := uint8(kind)
	if m.revision != s.revision || m.kind != k || m.curve != curve || m.lo != y.Lo || m.hi != y.Hi || m.base != base {
		sampleAt := now
		if !m.paintedAt.IsZero() && !m.started.IsZero() && !m.paintedAt.Before(m.started) && m.paintedAt.Before(now) {
			sampleAt = m.paintedAt
		}
		dqPrev := sparklineEaseOut(m.started, sampleAt, sparklineMotionDuration)

		isFirst := m.revision == 0
		prevKind := m.kind
		prevBase := base
		if !isFirst {
			prevBase = m.fromBase + (m.base-m.fromBase)*dqPrev
		}

		// Snapshot previous state completely before mutating retained slices.
		var prevCurve chart.Curve
		if !isFirst && prevKind == uint8(SparklineLine) {
			prevCurve = m.snapshotLiveLine(dqPrev)
		} else {
			m.prevXs = sparklineGrow(m.prevXs, len(m.to))
			m.prevYs = sparklineGrow(m.prevYs, len(m.to))
			m.prevLows = sparklineGrow(m.prevLows, len(m.to))
			for i := range m.to {
				pt := lineMix(m.from[i], m.to[i], dqPrev)
				m.prevXs[i], m.prevYs[i], m.prevLows[i] = pt.x, pt.y, pt.base
			}
		}

		if m.oldMap == nil {
			m.oldMap = make(map[string]linePaintPoint, max(8, len(s.points)))
		} else {
			clear(m.oldMap)
		}
		var lastFiniteOld linePaintPoint
		hasFiniteOld := false
		for i, id := range m.ids {
			pt := lineMix(m.from[i], m.to[i], dqPrev)
			m.oldMap[id] = pt
			if !math.IsNaN(float64(pt.y)) {
				lastFiniteOld = pt
				hasFiniteOld = true
			}
		}

		n := len(xs)
		samePointMask := !isFirst && prevKind == k && prevCurve == curve && len(m.ids) == n && (m.mode == sparklineMorphPoints || dqPrev >= 1)
		matched := 0
		for i, p := range s.points {
			prev, ok := m.oldMap[p.ID]
			if ok {
				matched++
			}
			if samePointMask {
				prevNaN := !ok || math.IsNaN(float64(prev.y))
				curNaN := math.IsNaN(p.Value)
				if m.ids[i] != p.ID || prevNaN != curNaN {
					samePointMask = false
				}
			}
		}

		wasEmpty := len(m.ids) == 0
		m.enter = isFirst || (wasEmpty && n > 0)
		m.revision, m.kind, m.curve = s.revision, k, curve
		m.lo, m.hi = y.Lo, y.Hi
		m.fromBase, m.base = prevBase, base
		m.started = now
		m.pathValid = false

		slotStep := float32(0)
		if n > 1 {
			slotStep = 1.0 / float32(n-1)
		}
		m.ids = sparklineGrow(m.ids, n)
		m.raw = sparklineGrow(m.raw, n)
		m.from = sparklineGrow(m.from, n)
		m.to = sparklineGrow(m.to, n)
		m.toXs = sparklineGrow(m.toXs, n)
		m.toYs = sparklineGrow(m.toYs, n)
		m.toLows = sparklineGrow(m.toLows, n)

		for i, p := range s.points {
			m.ids[i] = p.ID
			m.raw[i] = p.Value
			target := linePaintPoint{x: xs[i], y: float32(math.NaN()), base: base}
			if !math.IsNaN(p.Value) {
				target.y = max(-0.25, min(1.25, y.At(p.Value)))
			}
			m.to[i] = target
			m.toXs[i], m.toYs[i], m.toLows[i] = target.x, target.y, target.base

			switch {
			case m.enter:
				if kind == SparklineBar && !math.IsNaN(p.Value) {
					m.from[i] = linePaintPoint{x: target.x, y: base, base: base}
				} else {
					m.from[i] = target
				}
			case math.IsNaN(p.Value):
				m.from[i] = target
			default:
				if prev, ok := m.oldMap[p.ID]; ok && !math.IsNaN(float64(prev.y)) {
					m.from[i] = prev
				} else if kind == SparklineBar {
					if matched > 0 {
						entryX := min(1.06, target.x+slotStep*0.65)
						m.from[i] = linePaintPoint{x: entryX, y: base, base: base}
					} else if idx := chart.Nearest(m.prevXs, target.x); idx >= 0 && !math.IsNaN(float64(m.prevYs[idx])) {
						m.from[i] = linePaintPoint{x: target.x, y: m.prevYs[idx], base: m.prevLows[idx]}
					} else {
						m.from[i] = linePaintPoint{x: target.x, y: base, base: base}
					}
				} else if matched > 0 && hasFiniteOld {
					entryX := min(1.06, target.x+slotStep*0.65)
					m.from[i] = linePaintPoint{x: entryX, y: lastFiniteOld.y, base: prevBase}
				} else {
					m.from[i] = target
				}
			}
		}

		// Choose curve transition strategy for SparklineLine.
		m.mode = sparklineMorphPoints
		if kind == SparklineLine && !m.enter && n > 0 && prevKind == uint8(SparklineLine) {
			if samePointMask {
				m.mode = sparklineMorphPoints
			} else if len(m.prevYs) >= 2 && n >= 2 && !sparklineHasNaN(m.prevYs) && !sparklineHasNaN(m.toYs) {
				m.mode = sparklineMorphResample
				m.buildResampleGrid(prevCurve, curve, base)
			} else {
				m.mode = sparklineMorphCrossfade
				m.fadeXs = append(m.fadeXs[:0], m.prevXs...)
				m.fadeYs = append(m.fadeYs[:0], m.prevYs...)
				m.fadeLows = append(m.fadeLows[:0], m.prevLows...)
				m.fadeCurve = prevCurve
			}
		}
	}
	if reduced {
		m.started = time.Time{}
	}
}

func (m *sparklinePaint) syncCursor(now time.Time, selected int, reduced bool) {
	if selected < 0 || selected >= len(m.to) {
		m.cursorIndex = -1
		m.cursorStarted = time.Time{}
		return
	}
	target := m.to[selected]
	missing := math.IsNaN(float64(target.y))
	ty := target.y
	if missing {
		ty = m.base
	}
	if m.cursorIndex < 0 || reduced {
		m.cursorFromX, m.cursorToX = target.x, target.x
		m.cursorFromY, m.cursorToY = ty, ty
		m.cursorStarted = time.Time{}
	} else if m.cursorIndex != selected || m.cursorToX != target.x || m.cursorToY != ty {
		cq := sparklineEaseOut(m.cursorStarted, now, sparklineCursorDuration)
		curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
		curY := m.cursorFromY + (m.cursorToY-m.cursorFromY)*cq
		if m.cursorMissing || missing {
			curY = ty
		}
		m.cursorFromX, m.cursorToX = curX, target.x
		m.cursorFromY, m.cursorToY = curY, ty
		m.cursorStarted = now
	}
	m.cursorIndex = selected
	m.cursorMissing = missing
}

func (m *sparklinePaint) draw(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chart.Curve, primary, negColor ui.Color, selected int, hasDiverging bool, reduced bool, t *ui.Theme) {
	if r.W < 1 || r.H < 1 {
		return
	}
	now := p.Now()
	m.paintedAt = now
	dq := sparklineEaseOut(m.started, now, sparklineMotionDuration)
	cq := sparklineEaseOut(m.cursorStarted, now, sparklineCursorDuration)
	if reduced {
		dq, cq = 1, 1
	}

	p.Clip(r, 0, func() {
		if o.Kind == SparklineBar {
			m.drawBars(p, r, o, primary, negColor, selected, hasDiverging, dq, t)
		} else {
			m.drawLine(p, r, o, curve, primary, selected, hasDiverging, dq, cq, t)
		}
	})

	if !reduced && (dq < 1 || cq < 1) {
		p.AnimationFrame()
	}
}

func sparklinePlotRect(r ui.Rect, kind SparklineKind, inline bool) ui.Rect {
	var padX, padY float32
	if kind == SparklineBar {
		padX = min(1.5, r.W*0.08)
		padY = min(2.0, r.H*0.12)
	} else if inline || r.H <= 28 {
		padX = min(4.0, r.W*0.15)
		padY = min(3.8, r.H*0.18)
	} else {
		padX = min(6.0, r.W*0.15)
		padY = min(6.5, r.H*0.18)
	}
	return ui.Rect{
		X: r.X + padX,
		Y: r.Y + padY,
		W: max(0, r.W-2*padX),
		H: max(0, r.H-2*padY),
	}
}

func sparklineDashedLine(p *ui.Painter, x0, x1, y float32, c ui.Color) {
	for x := x0; x < x1; x += 7 {
		p.Line(x, y, min(x+3.5, x1), y, 1, c)
	}
}

type sparklineLayer struct {
	xs, ys    []float32
	linePath  *ui.Path
	areaPath  *ui.Path
	alpha     float32
	lastValid int
}

func sparklineLastFiniteIndex(ys []float32) int {
	for i := len(ys) - 1; i >= 0; i-- {
		if !math.IsNaN(float64(ys[i])) {
			return i
		}
	}
	return -1
}

func (m *sparklinePaint) drawLine(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chart.Curve, color ui.Color, selected int, hasDiverging bool, dq, cq float32, t *ui.Theme) {
	plot := sparklinePlotRect(r, SparklineLine, o.Inline)
	if len(m.to) == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.45))
		return
	}
	if !o.Inline && r.H >= 20 {
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, t.Border.Alpha(0.36))
	}
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	curBase := m.fromBase + (m.base-m.fromBase)*dq
	if hasDiverging {
		zy := chart.Y(plot, curBase)
		p.Line(plot.X, zy, plot.X+plot.W, zy, 1, t.TextMuted.Alpha(0.30))
	}

	var layersBuf [2]sparklineLayer
	layerCount := 0

	buildLayer := func(xs, lows, ys []float32, c chart.Curve, pathBuf *ui.Path, alpha float32) {
		last := sparklineLastFiniteIndex(ys)
		if last < 0 || alpha <= 1e-3 {
			return
		}
		var lp, ap *ui.Path
		if len(xs) >= 2 {
			lp = chart.LineInto(pathBuf, plot, xs, ys, c)
			if o.Area {
				ap = chart.Area(plot, xs, lows, ys, c)
			}
		}
		layersBuf[layerCount] = sparklineLayer{
			xs:        xs,
			ys:        ys,
			linePath:  lp,
			areaPath:  ap,
			alpha:     alpha,
			lastValid: last,
		}
		layerCount++
	}

	if dq >= 1 {
		last := sparklineLastFiniteIndex(m.toYs)
		if last >= 0 {
			var lp, ap *ui.Path
			if len(m.toXs) >= 2 {
				key := sparklinePathKey{revision: m.revision, plot: plot, curve: curve, area: o.Area}
				if !m.pathValid || m.pathKey != key {
					chart.LineInto(&m.path, plot, m.toXs, m.toYs, curve)
					if o.Area {
						m.cachedArea = chart.Area(plot, m.toXs, m.toLows, m.toYs, curve)
					} else {
						m.cachedArea = nil
					}
					m.pathKey, m.pathValid = key, true
				}
				lp, ap = &m.path, m.cachedArea
			}
			layersBuf[0] = sparklineLayer{
				xs:        m.toXs,
				ys:        m.toYs,
				linePath:  lp,
				areaPath:  ap,
				alpha:     1,
				lastValid: last,
			}
			layerCount = 1
		}
	} else {
		m.pathValid = false
		switch m.mode {
		case sparklineMorphResample:
			gLen := len(m.gridXs)
			m.xs = sparklineGrow(m.xs, gLen)
			m.ys = sparklineGrow(m.ys, gLen)
			m.lows = sparklineGrow(m.lows, gLen)
			for i := range gLen {
				m.xs[i] = m.gridXs[i]
				m.ys[i] = m.gridFromY[i] + (m.gridToY[i]-m.gridFromY[i])*dq
				m.lows[i] = m.gridFromLow[i] + (m.gridToLow[i]-m.gridFromLow[i])*dq
			}
			buildLayer(m.xs, m.lows, m.ys, chart.CurveLinear, &m.path, 1)

		case sparklineMorphCrossfade:
			buildLayer(m.fadeXs, m.fadeLows, m.fadeYs, m.fadeCurve, &m.fadePath, 1-dq)
			buildLayer(m.toXs, m.toLows, m.toYs, curve, &m.path, dq)

		default:
			n := len(m.to)
			m.xs = sparklineGrow(m.xs, n)
			m.ys = sparklineGrow(m.ys, n)
			m.lows = sparklineGrow(m.lows, n)
			for i := range n {
				pt := lineMix(m.from[i], m.to[i], dq)
				m.xs[i], m.ys[i], m.lows[i] = pt.x, pt.y, pt.base
			}
			buildLayer(m.xs, m.lows, m.ys, curve, &m.path, 1)
		}
	}

	layers := layersBuf[:layerCount]
	if len(layers) == 0 {
		// All observations are missing; show dashed baseline and optional missing cursor.
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 20 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.42))
		if selected >= 0 && selected < len(m.to) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
			cx := chart.X(plot, curX)
			cy := chart.Y(plot, curBase)
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
			drawHollowDot(p, cx, cy, min(7.5, r.H*0.36), t.TextMuted.Alpha(0.8), t.Background)
		}
		return
	}

	strokeW := float32(2.15)
	if o.Inline || r.H <= 28 {
		strokeW = 1.85
	}
	topAlpha := float32(0.14)
	if t.Dark {
		topAlpha = 0.16
	}

	paintLayers := func(factor float32) {
		for _, l := range layers {
			a := l.alpha * factor
			if a <= 1e-3 {
				continue
			}
			if len(l.xs) == 1 {
				sx, sy := chart.X(plot, l.xs[0]), chart.Y(plot, l.ys[0])
				dot := min(float32(5.6), min(r.W, r.H)*0.42)
				drawRestingDot(p, sx, sy, dot, color.Alpha(a), t.Background)
				continue
			}
			if l.areaPath != nil {
				p.FillPathGradient(l.areaPath, ui.LinearGradient{
					Angle: 180,
					From:  color.Alpha(topAlpha * a),
					To:    color.Alpha(0),
				})
			}
			if l.linePath != nil {
				p.StrokePath(l.linePath, strokeW, color.Alpha(a))
			}
			for i := range l.xs {
				if math.IsNaN(float64(l.ys[i])) {
					continue
				}
				isolated := (i == 0 || math.IsNaN(float64(l.ys[i-1]))) && (i == len(l.ys)-1 || math.IsNaN(float64(l.ys[i+1])))
				if isolated {
					d := min(float32(4.4), r.H*0.3)
					ix, iy := chart.X(plot, l.xs[i]), chart.Y(plot, l.ys[i])
					p.Fill(ui.Rect{X: ix - d/2, Y: iy - d/2, W: d, H: d}, color.Alpha(a), d/2)
				}
			}
		}
	}

	renderBody := func() {
		if len(m.to) == 1 && len(layers) == 1 && len(layers[0].xs) == 1 {
			// Settled single-sample series renders one honest centered mark, never a fake line.
			sx, sy := chart.X(plot, layers[0].xs[0]), chart.Y(plot, layers[0].ys[0])
			dot := min(float32(5.6), min(r.W, r.H)*0.42)
			if selected == 0 {
				p.Line(sx, r.Y, sx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
				drawActiveDot(p, sx, sy, min(8.0, dot+2.2), color, t.Background)
			} else {
				drawRestingDot(p, sx, sy, dot, color, t.Background)
			}
			return
		}

		if selected >= 0 && selected < len(m.to) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
			curY := m.cursorFromY + (m.cursorToY-m.cursorFromY)*cq
			if dq < 1 && m.mode == sparklineMorphPoints && !m.cursorMissing {
				pt := lineMix(m.from[selected], m.to[selected], dq)
				curX, curY = pt.x, pt.y
			}
			cx := chart.X(plot, curX)
			leftW := max(0, min(r.W, cx-r.X))
			rightW := max(0, r.W-leftW)
			if leftW > 0 {
				p.Clip(ui.Rect{X: r.X, Y: r.Y, W: leftW, H: r.H}, 0, func() { paintLayers(1) })
			}
			if rightW > 0 {
				p.Clip(ui.Rect{X: r.X + leftW, Y: r.Y, W: rightW, H: r.H}, 0, func() { paintLayers(0.28) })
			}
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
			if m.cursorMissing {
				cy := chart.Y(plot, curBase)
				drawHollowDot(p, cx, cy, min(7.6, r.H*0.36), t.TextMuted.Alpha(0.82), t.Background)
			} else {
				cy := chart.Y(plot, curY)
				dot := float32(8.0)
				if o.Inline || r.H <= 28 {
					dot = min(6.0, r.H*0.34)
				}
				drawActiveDot(p, cx, cy, dot, color, t.Background)
			}
			return
		}

		paintLayers(1)
		if r.W >= 36 && r.H >= 16 {
			dot := float32(4.4)
			if o.Inline || r.H <= 28 {
				dot = 3.6
			}
			for _, l := range layers {
				if len(l.xs) >= 2 && l.lastValid >= 0 && l.alpha > 1e-3 {
					lx, ly := chart.X(plot, l.xs[l.lastValid]), chart.Y(plot, l.ys[l.lastValid])
					drawRestingDot(p, lx, ly, dot, color.Alpha(l.alpha), t.Background)
				}
			}
		}
	}

	if m.enter && dq < 1 {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * dq, H: r.H}, 0, renderBody)
	} else {
		renderBody()
	}
}

func (m *sparklinePaint) drawBars(p *ui.Painter, r ui.Rect, o SparklineOptions, primary, negColor ui.Color, selected int, hasDiverging bool, dq float32, t *ui.Theme) {
	plot := sparklinePlotRect(r, SparklineBar, o.Inline)
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	n := len(m.to)
	if n == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.45))
		return
	}
	curBase := m.fromBase + (m.base-m.fromBase)*dq
	baseLineY := chart.Y(plot, max(0, min(1, curBase)))
	baseColor := t.Border.Alpha(0.50)
	if hasDiverging {
		baseColor = t.TextMuted.Alpha(0.28)
	}
	p.Line(plot.X, baseLineY, plot.X+plot.W, baseLineY, 1, baseColor)

	slotW := plot.W / float32(n)
	gap := min(4.0, max(1.2, slotW*0.26))
	if slotW <= 2.5 {
		gap = max(0.4, slotW*0.15)
	}
	barW := max(1.0, slotW-gap)
	if n == 1 {
		barW = min(14.0, plot.W*0.36)
	}

	for i := range n {
		pt := lineMix(m.from[i], m.to[i], dq)
		cx := chart.X(plot, pt.x)
		bx := cx - barW/2
		if selected == i {
			slotX := plot.X + float32(i)*slotW
			p.Fill(ui.Rect{X: slotX, Y: r.Y, W: slotW, H: r.H}, t.TextMuted.Alpha(0.08), 2.5)
		}
		raw := m.raw[i]
		if math.IsNaN(raw) || math.IsNaN(float64(pt.y)) {
			continue
		}

		bFrac := max(0, min(1, pt.base))
		yFrac := max(0, min(1, pt.y))
		yBase := chart.Y(plot, bFrac)
		yVal := chart.Y(plot, yFrac)
		delta := yVal - yBase

		isNeg := yFrac < bFrac-1e-4 || (math.Abs(float64(yFrac-bFrac)) <= 1e-4 && raw < 0)
		barColor := primary
		if isNeg && negColor != (ui.Color{}) {
			barColor = negColor
		}
		alpha := float32(1)
		if selected >= 0 && selected != i {
			alpha = 0.42
		}

		if raw == 0 && math.Abs(float64(delta)) <= 0.6 {
			// True zero renders a 1 DIP baseline hairline so zero never looks missing.
			p.Fill(ui.Rect{X: bx, Y: yBase - 0.6, W: barW, H: 1.2}, barColor.Alpha(0.75*alpha), 0.5)
			continue
		}

		var top, h float32
		switch {
		case delta < -0.05:
			h = max(1.8, -delta)
			top = yBase - h
		case delta > 0.05:
			h = max(1.8, delta)
			top = yBase
		case dq >= 1 && raw < 0:
			h = 1.8
			top = yBase
		case dq >= 1 && raw > 0:
			h = 1.8
			top = yBase - h
		default:
			h = 1.2
			top = yBase - 0.6
		}
		radius := min(2.6, min(barW*0.36, h*0.5))
		p.Fill(ui.Rect{X: bx, Y: top, W: barW, H: h}, barColor.Alpha(alpha), radius)
	}
}

func drawRestingDot(p *ui.Painter, x, y, d float32, color, bg ui.Color) {
	ring := d + 2.6
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawActiveDot(p *ui.Painter, x, y, d float32, color, bg ui.Color) {
	halo := d + 8.6
	ring := d + 3.8
	p.Fill(ui.Rect{X: x - halo/2, Y: y - halo/2, W: halo, H: halo}, color.Alpha(0.22), halo/2)
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawHollowDot(p *ui.Painter, x, y, d float32, stroke, bg ui.Color) {
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, stroke, d/2)
	inner := max(1.5, d-2.4)
	p.Fill(ui.Rect{X: x - inner/2, Y: y - inner/2, W: inner, H: inner}, bg, inner/2)
}
