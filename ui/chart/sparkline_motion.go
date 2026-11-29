package chart

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	sparklineMotionDuration = 240 * time.Millisecond
	sparklineCursorDuration = theme.DurationFast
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
	scale    float32
}

type sparklineSamples struct {
	xs, ys, lows []float32
	wide         []*wideOrdinates
}

func (s *sparklineSamples) resize(n int) {
	s.xs = resizeSamples(s.xs, n)
	s.ys = resizeSamples(s.ys, n)
	s.lows = resizeSamples(s.lows, n)
	if s.wide != nil {
		clear(s.wide)
		s.wide = resizeSamples(s.wide, n)
	}
}

func (s *sparklineSamples) set(i int, point linePaintPoint) {
	s.xs[i], s.ys[i], s.lows[i] = point.x, point.y, point.base
	if point.outside != nil && s.wide == nil {
		s.wide = make([]*wideOrdinates, len(s.xs))
	}
	if s.wide != nil {
		s.wide[i] = point.outside
	}
}

func (s *sparklineSamples) copyFrom(src sparklineSamples) {
	s.resize(len(src.xs))
	copy(s.xs, src.xs)
	copy(s.ys, src.ys)
	copy(s.lows, src.lows)
	if src.wide != nil {
		s.wide = append(s.wide[:0], src.wide...)
	}
}

func (s sparklineSamples) canResample() bool {
	for _, y := range s.ys {
		// Slope arithmetic uses float32. Crossfade geometry that needs
		// high-precision clipping instead of sampling its off-screen tails.
		if math.IsNaN(float64(y)) || y < -(1<<20) || y > 1<<20 {
			return false
		}
	}
	return true
}

type sparklinePaint struct {
	owner *SparklineState
	geom  sparklineGeomCache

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

	ids             []string
	raw             []float64
	from, to        []linePaintPoint
	target, samples sparklineSamples

	oldMap      map[string]linePaintPoint
	previous    sparklineSamples
	slopes      []float32
	gridXs      []float32
	gridFromY   []float32
	gridToY     []float32
	gridFromLow []float32
	gridToLow   []float32

	outgoing  sparklineSamples
	fadeCurve chart.Curve
	fadePath  ui.Path

	path       ui.Path
	cachedArea *ui.Path
	gradient   [2]float32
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

func sparklineEaseOut(started time.Time, now time.Time, d time.Duration) float32 {
	if started.IsZero() || d <= 0 {
		return 1
	}
	p := min(1, max(0, float32(now.Sub(started))/float32(d)))
	return 1 - (1-p)*(1-p)*(1-p)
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
	dst = resizeSamples(dst, n)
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
		m.previous.copyFrom(m.target)
		return m.curve
	}
	switch m.mode {
	case sparklineMorphResample:
		n := len(m.gridXs)
		m.previous.resize(n)
		copy(m.previous.xs, m.gridXs)
		for i := range n {
			m.previous.ys[i] = m.gridFromY[i] + (m.gridToY[i]-m.gridFromY[i])*dq
			m.previous.lows[i] = m.gridFromLow[i] + (m.gridToLow[i]-m.gridFromLow[i])*dq
		}
		return chart.CurveLinear
	case sparklineMorphCrossfade:
		if dq < 0.5 {
			m.previous.copyFrom(m.outgoing)
			return m.fadeCurve
		}
		m.previous.copyFrom(m.target)
		return m.curve
	default:
		m.morphPoints(&m.previous, dq)
		return m.curve
	}
}

func (m *sparklinePaint) morphPoints(dst *sparklineSamples, progress float32) {
	dst.resize(len(m.to))
	for i := range m.to {
		dst.set(i, lineMix(m.from[i], m.to[i], progress))
	}
}

func (m *sparklinePaint) buildResampleGrid(prevCurve, nextCurve chart.Curve, nextBase float32) {
	const denseSamples = 49
	capHint := denseSamples + 2*len(m.previous.xs) + 2*len(m.target.xs)
	grid := slices.Grow(m.gridXs[:0], capHint)
	for i := range denseSamples {
		grid = append(grid, float32(i)/float32(denseSamples-1))
	}
	for i, x := range m.previous.xs {
		cx := max(0, min(1, x))
		if prevCurve == chart.CurveStepAfter && i > 0 {
			grid = append(grid, max(0, cx-2e-4))
		}
		grid = append(grid, cx)
	}
	for i, x := range m.target.xs {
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
	m.gridFromY = resizeSamples(m.gridFromY, gLen)
	m.gridFromLow = resizeSamples(m.gridFromLow, gLen)
	m.gridToY = resizeSamples(m.gridToY, gLen)
	m.gridToLow = resizeSamples(m.gridToLow, gLen)

	if prevCurve == chart.CurveMonotone {
		m.slopes = sparklineMonotoneSlopes(m.slopes, m.previous.xs, m.previous.ys)
	} else {
		m.slopes = m.slopes[:0]
	}
	for i, x := range m.gridXs {
		m.gridFromY[i] = sparklineEvalCurve(m.previous.xs, m.previous.ys, m.slopes, prevCurve, x)
		m.gridFromLow[i] = sparklineEvalCurve(m.previous.xs, m.previous.lows, nil, chart.CurveLinear, x)
	}

	if nextCurve == chart.CurveMonotone {
		m.slopes = sparklineMonotoneSlopes(m.slopes, m.target.xs, m.target.ys)
	} else {
		m.slopes = m.slopes[:0]
	}
	for i, x := range m.gridXs {
		m.gridToY[i] = sparklineEvalCurve(m.target.xs, m.target.ys, m.slopes, nextCurve, x)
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
			m.morphPoints(&m.previous, dqPrev)
		}

		if m.oldMap == nil {
			m.oldMap = make(map[string]linePaintPoint, max(8, len(s.points)))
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
		m.ids = resizeSamples(m.ids, n)
		m.raw = resizeSamples(m.raw, n)
		m.from = resizeSamples(m.from, n)
		m.to = resizeSamples(m.to, n)
		m.target.resize(n)

		for i, p := range s.points {
			m.ids[i] = p.ID
			m.raw[i] = p.Value
			target := linePaintPoint{x: xs[i], y: y.At(p.Value), base: base}
			if kind == SparklineLine {
				target = projectTrendPoint(xs[i], p.Value, nil, y)
				target.base = base
			} else if !math.IsNaN(p.Value) {
				// A bar is a single interval and can use a bounded endpoint.
				target.y = max(-.25, min(1.25, target.y))
			}
			m.to[i] = target
			m.target.set(i, target)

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
					} else if idx := chart.Nearest(m.previous.xs, target.x); idx >= 0 && !math.IsNaN(float64(m.previous.ys[idx])) {
						m.from[i] = linePaintPoint{x: target.x, y: m.previous.ys[idx], base: m.previous.lows[idx]}
					} else {
						m.from[i] = linePaintPoint{x: target.x, y: base, base: base}
					}
				} else if matched > 0 && hasFiniteOld {
					entryX := min(1.06, target.x+slotStep*0.65)
					m.from[i] = lastFiniteOld
					m.from[i].x, m.from[i].base = entryX, prevBase
				} else {
					m.from[i] = target
				}
			}
			if kind == SparklineBar && !math.IsNaN(float64(m.from[i].y)) {
				m.from[i].y = max(-.25, min(1.25, m.from[i].y))
				m.from[i].outside = nil
			}
		}

		// Choose curve transition strategy for SparklineLine.
		m.mode = sparklineMorphPoints
		if kind == SparklineLine && !m.enter && n > 0 && prevKind == uint8(SparklineLine) {
			if samePointMask {
				m.mode = sparklineMorphPoints
			} else if len(m.previous.ys) >= 2 && n >= 2 && m.previous.canResample() && m.target.canResample() {
				m.mode = sparklineMorphResample
				m.buildResampleGrid(prevCurve, curve, base)
			} else {
				m.mode = sparklineMorphCrossfade
				m.outgoing.copyFrom(m.previous)
				m.fadeCurve = prevCurve
			}
		}
		clear(m.oldMap)
	}
	if reduced || len(xs) == 0 {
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
	ty := max(-.25, min(1.25, target.y))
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
