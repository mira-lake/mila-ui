package chartcore

import (
	"math"
	"slices"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// SparklineSamples stores reusable normalized coordinate slices and optional wide ordinates.
type SparklineSamples struct {
	Xs, Ys, Lows  []float32
	Wide          []*WideOrdinates
	LastValid     int
	StrokeVisible bool
	filterStroke  bool
	Isolated      []int
}

// UpdateStats caches the last finite observation index and visible isolated point
// indices in place without heap allocations when capacity suffices.
func (s *SparklineSamples) UpdateStats() {
	s.LastValid = LastFiniteIndex(s.Ys)
	s.StrokeVisible = false
	var missing, outside bool
	s.Isolated = s.Isolated[:0]
	n := min(len(s.Xs), len(s.Ys))
	for i := range n {
		y := s.Ys[i]
		if i > 0 && !s.StrokeVisible {
			s.StrokeVisible = strokeIntersectsPlot(s.Ys[i-1], y)
		}
		if math.IsNaN(float64(y)) {
			missing = true
			continue
		}
		if y < 0 || y > 1 {
			outside = true
			continue
		}
		if (i == 0 || math.IsNaN(float64(s.Ys[i-1]))) && (i == n-1 || math.IsNaN(float64(s.Ys[i+1]))) {
			s.Isolated = append(s.Isolated, i)
		}
	}
	s.filterStroke = missing && outside && s.StrokeVisible
}

// Resize grows or shrinks sample buffers in place without allocating when capacity suffices.
func (s *SparklineSamples) Resize(n int) {
	s.Xs = ResizeSlice(s.Xs, n)
	s.Ys = ResizeSlice(s.Ys, n)
	s.Lows = ResizeSlice(s.Lows, n)
	if s.Wide != nil {
		clear(s.Wide)
		s.Wide = ResizeSlice(s.Wide, n)
	}
}

func (s *SparklineSamples) shrinkOversized(need, limit int) {
	if need > limit {
		return
	}
	if cap(s.Xs) > limit {
		s.Xs = nil
	}
	if cap(s.Ys) > limit {
		s.Ys = nil
	}
	if cap(s.Lows) > limit {
		s.Lows = nil
	}
	if cap(s.Wide) > limit {
		clear(s.Wide[:cap(s.Wide)])
		s.Wide = nil
	}
	if cap(s.Isolated) > limit {
		s.Isolated = nil
	}
}

// Set writes one projected sample into index i, allocating Wide storage only when needed.
func (s *SparklineSamples) Set(i int, point TrendPaintPoint) {
	s.Xs[i], s.Ys[i], s.Lows[i] = point.X, point.Y, point.Base
	if point.Outside != nil && s.Wide == nil {
		s.Wide = make([]*WideOrdinates, len(s.Xs))
	}
	if s.Wide != nil {
		s.Wide[i] = point.Outside
	}
}

// CopyFrom copies all coordinate buffers from src into s, reusing existing capacity.
func (s *SparklineSamples) CopyFrom(src SparklineSamples) {
	s.Resize(len(src.Xs))
	copy(s.Xs, src.Xs)
	copy(s.Ys, src.Ys)
	copy(s.Lows, src.Lows)
	if src.Wide != nil {
		s.Wide = append(s.Wide[:0], src.Wide...)
	} else if s.Wide != nil {
		clear(s.Wide)
		s.Wide = nil
	}
}

// CanResample requires ordered X positions and finite Y values within slope headroom.
func (s SparklineSamples) CanResample() bool {
	// Slope arithmetic uses float32. Crossfade geometry that needs high-precision
	// clipping instead of sampling its off-screen tails.
	if !slices.IsSorted(s.Xs) {
		return false
	}
	for _, y := range s.Ys {
		if math.IsNaN(float64(y)) || y < -(1<<20) || y > 1<<20 {
			return false
		}
	}
	return true
}

// NeedsClip reports whether any sample Y exceeds the safe unclipped render radius.
func (s SparklineSamples) NeedsClip(plotH, scale float32) bool {
	if plotH <= 0 || scale <= 0 {
		return false
	}
	limit := float32(1<<20) / (scale * plotH)
	for _, y := range s.Ys {
		if y < 0.5-limit || y > 0.5+limit {
			return true
		}
	}
	return false
}

// LastFiniteIndex returns the highest index in ys with a non-NaN value, or -1 if none.
func LastFiniteIndex(ys []float32) int {
	for i := len(ys) - 1; i >= 0; i-- {
		if !math.IsNaN(float64(ys[i])) {
			return i
		}
	}
	return -1
}

// EaseOutCubic computes cubic ease-out progress in [0, 1] for duration d.
func EaseOutCubic(started, now time.Time, d time.Duration) float32 {
	if started.IsZero() || d <= 0 {
		return 1
	}
	return kernelbase.EaseOutCubic(float32(now.Sub(started)) / float32(d))
}

// SparklineMonotoneSlopes computes Steffen monotone slopes into dst[:n].
func SparklineMonotoneSlopes(dst, xs, ys []float32) []float32 {
	n := min(len(xs), len(ys))
	dst = ResizeSlice(dst, n)
	if n < 3 {
		clear(dst)
		return dst
	}
	for i := 1; i < n-1; i++ {
		dst[i] = monotoneSlope3(xs[i-1], ys[i-1], xs[i], ys[i], xs[i+1], ys[i+1])
	}
	dst[0] = monotoneEndSlope(xs[0], ys[0], xs[1], ys[1], dst[1])
	dst[n-1] = monotoneEndSlope(xs[n-2], ys[n-2], xs[n-1], ys[n-1], dst[n-2])
	return dst
}

func sparklineInterval(xs, ys, slopes []float32, curve Curve, x float32, i int) float32 {
	n := len(xs)
	if i == 0 {
		return ys[0]
	}
	if i >= n || x >= xs[n-1] {
		return ys[n-1]
	}
	x0, x1 := xs[i-1], xs[i]
	y0, y1 := ys[i-1], ys[i]
	dx := x1 - x0
	if dx <= 1e-6 {
		return y1
	}
	switch curve {
	case CurveStepAfter:
		if x < x1-1e-5 {
			return y0
		}
		return y1
	case CurveMonotone:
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

// SparklinePathKey identifies cached settled sparkline path geometry.
type SparklinePathKey struct {
	Revision uint64
	Plot     Rect
	Curve    Curve
	Area     bool
	Scale    float32
}

// SparklineMotionState retains geometry caches, morphing/resampling buffers, and
// smooth cursor glide state across sparkline frames.
type SparklineMotionState struct {
	Geom SparklineGeomCache

	Revision  uint64
	Kind      SparklineKind
	Curve     Curve
	Mode      SparklineMorphMode
	Lo, Hi    float64
	FromBase  float32
	Base      float32
	Started   time.Time
	PaintedAt time.Time
	duration  time.Duration
	Enter     bool

	IDs             []string
	Raw             []float64
	From, To        []TrendPaintPoint
	Target, Samples SparklineSamples

	oldMap      map[string]TrendPaintPoint
	previous    SparklineSamples
	slopes      []float32
	GridXs      []float32
	GridFromY   []float32
	GridToY     []float32
	GridFromLow []float32
	GridToLow   []float32

	Outgoing  SparklineSamples
	FadeCurve Curve

	CursorIndex            int
	CursorFromX, CursorToX float32
	CursorFromY, CursorToY float32
	CursorMissing          bool
	CursorStarted          time.Time
}

// NewSparklineMotionState returns a sparkline motion state initialized with no active cursor.
func NewSparklineMotionState() SparklineMotionState {
	return SparklineMotionState{CursorIndex: -1}
}

// StopMotion settles both data and cursor transitions immediately.
func (m *SparklineMotionState) StopMotion() {
	m.Started = time.Time{}
	m.CursorStarted = time.Time{}
	if len(m.To) <= maxRetainedSparklineGridCap {
		m.Outgoing.shrinkOversized(0, maxRetainedSparklineGridCap)
		m.trimOversizedBuffers(0, len(m.To))
	}
}

// MarkPainted records the paint timestamp used to sample mid-flight transitions.
func (m *SparklineMotionState) MarkPainted(now time.Time) {
	m.PaintedAt = now
}

// InterpolateBase returns the animated zero-baseline fraction at progress dq.
func (m *SparklineMotionState) InterpolateBase(dq float32) float32 {
	return m.FromBase + (m.Base-m.FromBase)*dq
}

// MorphPoints interpolates point-by-point positions into dst without allocating.
func (m *SparklineMotionState) MorphPoints(dst *SparklineSamples, progress float32) {
	dst.Resize(len(m.To))
	for i := range m.To {
		dst.Set(i, MixTrendPoint(m.From[i], m.To[i], progress))
	}
}

// SampleResampled fills m.Samples at progress dq from the precomputed dense resample grid.
func (m *SparklineMotionState) SampleResampled(dq float32) {
	gLen := len(m.GridXs)
	m.Samples.Resize(gLen)
	for i := range gLen {
		m.Samples.Xs[i] = m.GridXs[i]
		m.Samples.Ys[i] = m.GridFromY[i] + (m.GridToY[i]-m.GridFromY[i])*dq
		m.Samples.Lows[i] = m.GridFromLow[i] + (m.GridToLow[i]-m.GridFromLow[i])*dq
	}
}

func (m *SparklineMotionState) snapshotLiveLine(dq float32) Curve {
	if dq >= 1 {
		m.previous.CopyFrom(m.Target)
		return m.Curve
	}
	switch m.Mode {
	case SparklineMorphResample:
		n := len(m.GridXs)
		m.previous.Resize(n)
		copy(m.previous.Xs, m.GridXs)
		for i := range n {
			m.previous.Ys[i] = m.GridFromY[i] + (m.GridToY[i]-m.GridFromY[i])*dq
			m.previous.Lows[i] = m.GridFromLow[i] + (m.GridToLow[i]-m.GridFromLow[i])*dq
		}
		return CurveLinear
	case SparklineMorphCrossfade:
		if dq < 0.5 {
			m.previous.CopyFrom(m.Outgoing)
			return m.FadeCurve
		}
		m.previous.CopyFrom(m.Target)
		return m.Curve
	default:
		m.MorphPoints(&m.previous, dq)
		return m.Curve
	}
}

const maxRetainedSparklineGridCap = 512

func shrinkOversizedFloat32(s []float32, keepLen, limit int) []float32 {
	if keepLen > limit || cap(s) <= limit {
		return s
	}
	if keepLen <= 0 {
		return nil
	}
	return append(make([]float32, 0, keepLen), s[:keepLen]...)
}

func (m *SparklineMotionState) trimOversizedBuffers(gridNeed, sampleNeed int) {
	m.GridXs = shrinkOversizedFloat32(m.GridXs, gridNeed, maxRetainedSparklineGridCap)
	m.GridFromY = shrinkOversizedFloat32(m.GridFromY, gridNeed, maxRetainedSparklineGridCap)
	m.GridFromLow = shrinkOversizedFloat32(m.GridFromLow, gridNeed, maxRetainedSparklineGridCap)
	m.GridToY = shrinkOversizedFloat32(m.GridToY, gridNeed, maxRetainedSparklineGridCap)
	m.GridToLow = shrinkOversizedFloat32(m.GridToLow, gridNeed, maxRetainedSparklineGridCap)
	if sampleNeed <= maxRetainedSparklineGridCap && cap(m.slopes) > maxRetainedSparklineGridCap {
		m.slopes = nil
	}
	m.previous.shrinkOversized(sampleNeed, maxRetainedSparklineGridCap)
	m.Samples.shrinkOversized(sampleNeed, maxRetainedSparklineGridCap)
}

func (m *SparklineMotionState) buildResampleGrid(prevCurve, nextCurve Curve, nextBase float32, includePrevXs bool) {
	const denseSamples = 49
	capHint := denseSamples + 2*len(m.Target.Xs)
	if includePrevXs {
		capHint += 2 * len(m.previous.Xs)
	}
	grid := m.GridXs[:0]
	if cap(grid) < capHint {
		grid = make([]float32, 0, capHint)
	}
	// Step shoulders form a separate sorted run: the next shoulder can
	// precede the previous sample in a dense cluster.
	var dense [denseSamples]float32
	for i := range dense {
		dense[i] = float32(i) / float32(denseSamples-1)
	}
	runs := [5][]float32{dense[:], m.Target.Xs}
	if includePrevXs {
		runs[2] = m.previous.Xs
	}
	if nextCurve == CurveStepAfter && len(runs[1]) > 1 {
		runs[3] = runs[1][1:]
	}
	if prevCurve == CurveStepAfter && len(runs[2]) > 1 {
		runs[4] = runs[2][1:]
	}
	for {
		best, x := -1, float32(2)
		for j, run := range runs {
			if len(run) == 0 {
				continue
			}
			v := kernelbase.Clamp01(run[0])
			if j >= 3 {
				v = max(0, v-2e-4)
			}
			if v < x {
				best, x = j, v
			}
		}
		if best < 0 {
			break
		}
		runs[best] = runs[best][1:]
		if len(grid) == 0 || x-grid[len(grid)-1] > 5e-5 {
			grid = append(grid, x)
		}
	}
	m.GridXs = grid

	gLen := len(m.GridXs)
	m.GridFromY = ResizeSlice(m.GridFromY, gLen)
	m.GridFromLow = ResizeSlice(m.GridFromLow, gLen)
	m.GridToY = ResizeSlice(m.GridToY, gLen)
	m.GridToLow = ResizeSlice(m.GridToLow, gLen)

	m.sampleGrid(&m.previous, prevCurve, m.GridFromY, m.GridFromLow)
	m.sampleGrid(&m.Target, nextCurve, m.GridToY, nil)
	for i := range m.GridToLow {
		m.GridToLow[i] = nextBase
	}
}

func (m *SparklineMotionState) sampleGrid(src *SparklineSamples, curve Curve, ys, lows []float32) {
	m.slopes = m.slopes[:0]
	if curve == CurveMonotone {
		m.slopes = SparklineMonotoneSlopes(m.slopes, src.Xs, src.Ys)
	}
	j := 0
	for i, x := range m.GridXs {
		for j < len(src.Xs) && src.Xs[j] < x {
			j++
		}
		ys[i] = sparklineInterval(src.Xs, src.Ys, m.slopes, curve, x, j)
		if lows != nil {
			lows[i] = sparklineInterval(src.Xs, src.Lows, nil, CurveLinear, x, j)
		}
	}
}

// A retarget can precede the first paint that aligns Started with the
// current frame. Both data and cursor glides start at the last drawn pose.
func (m *SparklineMotionState) paintedProgress(now time.Time) float32 {
	if !m.PaintedAt.IsZero() && !m.Started.IsZero() && !m.PaintedAt.Before(m.Started) && m.PaintedAt.Before(now) {
		now = m.PaintedAt
	}
	return EaseOutCubic(m.Started, now, m.duration)
}

// Prepare retargets sparkline transition endpoints and chooses between point morph,
// dense grid resampling, or crossfade when snapshot, kind, curve, or domain changes.
// Returns true when any cached settled path should be invalidated.
func (m *SparklineMotionState) Prepare(
	now time.Time,
	duration time.Duration,
	s *SparklineState,
	xs []float32,
	y Linear,
	base float32,
	kind SparklineKind,
	curve Curve,
	reduced bool,
) (invalidated bool) {
	if s == nil || len(xs) != len(s.Points()) {
		return false
	}
	points := s.Points()
	if kind == SparklineBar {
		// Keep the baseline and endpoints in the same interpolation range.
		base = max(-0.25, min(1.25, y.At(0)))
	}
	if m.Revision != s.Revision() || m.Kind != kind || m.Curve != curve || m.Lo != y.Lo || m.Hi != y.Hi || m.Base != base {
		invalidated = true
		dqPrev := m.paintedProgress(now)

		isFirst := m.Revision == 0
		prevKind := m.Kind
		prevMode := m.Mode
		n := len(xs)
		snap := reduced || n == 0
		prevBase := base
		var prevCurve Curve
		var lastFiniteOld TrendPaintPoint
		hasFiniteOld, samePointMask := false, false
		matched := false
		if !snap && len(m.IDs) > 0 {
			prevBase = m.InterpolateBase(dqPrev)
			if prevKind == SparklineLine {
				prevCurve = m.snapshotLiveLine(dqPrev)
			} else {
				m.MorphPoints(&m.previous, dqPrev)
			}
			if m.oldMap == nil {
				m.oldMap = make(map[string]TrendPaintPoint, len(m.IDs))
			}
			samePointMask = prevKind == kind && prevCurve == curve && len(m.IDs) == n && (prevMode == SparklineMorphPoints || dqPrev >= 1)
			for i, id := range m.IDs {
				pt := MixTrendPoint(m.From[i], m.To[i], dqPrev)
				m.oldMap[id] = pt
				missing := math.IsNaN(float64(pt.Y))
				if !missing {
					lastFiniteOld = pt
					hasFiniteOld = true
				}
				if samePointMask && (points[i].ID != id || missing != math.IsNaN(points[i].Value)) {
					samePointMask = false
				}
			}
			for _, p := range points {
				if _, ok := m.oldMap[p.ID]; ok {
					matched = true
					break
				}
			}
		}
		unordered := !snap && kind == SparklineBar && !matched && !slices.IsSorted(m.previous.Xs)
		wasEmpty := len(m.IDs) == 0
		m.Enter = isFirst || (wasEmpty && n > 0)
		m.Revision, m.Kind, m.Curve = s.Revision(), kind, curve
		m.Lo, m.Hi = y.Lo, y.Hi
		m.FromBase, m.Base = prevBase, base
		m.Started = now
		m.duration = duration

		slotStep := float32(0)
		if n > 1 {
			slotStep = 1.0 / float32(n-1)
		}
		if n <= maxRetainedSparklineGridCap && cap(m.IDs) > maxRetainedSparklineGridCap {
			m.IDs, m.Raw, m.From, m.To = nil, nil, nil, nil
			m.Target = SparklineSamples{}
		}
		m.IDs = ResizeSlice(m.IDs, n)
		m.Raw = ResizeSlice(m.Raw, n)
		m.From = ResizeSlice(m.From, n)
		m.To = ResizeSlice(m.To, n)
		m.Target.Resize(n)

		for i, p := range points {
			m.IDs[i] = p.ID
			m.Raw[i] = p.Value
			target := TrendPaintPoint{X: xs[i], Y: y.At(p.Value), Base: base}
			if kind == SparklineLine {
				target = ProjectTrendPoint(xs[i], p.Value, nil, y)
				target.Base = base
			} else if !math.IsNaN(p.Value) {
				target.Y = max(-0.25, min(1.25, target.Y))
			}
			m.To[i] = target
			m.Target.Set(i, target)

			switch {
			case snap:
				m.From[i] = target
				continue
			case m.Enter:
				if kind == SparklineBar && !math.IsNaN(p.Value) {
					m.From[i] = TrendPaintPoint{X: target.X, Y: base, Base: base}
				} else {
					m.From[i] = target
				}
			case math.IsNaN(p.Value):
				m.From[i] = target
			default:
				if prev, ok := m.oldMap[p.ID]; ok && !math.IsNaN(float64(prev.Y)) {
					m.From[i] = prev
				} else if kind == SparklineBar {
					if matched {
						entryX := min(1.06, target.X+slotStep*0.65)
						m.From[i] = TrendPaintPoint{X: entryX, Y: base, Base: base}
					} else if idx := nearestPainted(m.previous.Xs, target.X, unordered); idx >= 0 && !math.IsNaN(float64(m.previous.Ys[idx])) {
						m.From[i] = TrendPaintPoint{X: target.X, Y: m.previous.Ys[idx], Base: m.previous.Lows[idx]}
					} else {
						m.From[i] = TrendPaintPoint{X: target.X, Y: base, Base: base}
					}
				} else if matched && hasFiniteOld {
					entryX := min(1.06, target.X+slotStep*0.65)
					m.From[i] = lastFiniteOld
					m.From[i].X, m.From[i].Base = entryX, prevBase
				} else {
					m.From[i] = target
				}
			}
			if kind == SparklineBar && !math.IsNaN(float64(m.From[i].Y)) {
				m.From[i].Y = max(-0.25, min(1.25, m.From[i].Y))
				m.From[i].Outside = nil
			}
		}

		m.Target.UpdateStats()
		m.Mode = SparklineMorphPoints
		if !snap && kind == SparklineLine && !m.Enter && prevKind == SparklineLine {
			if samePointMask {
				m.Mode = SparklineMorphPoints
			} else if len(m.previous.Ys) >= 2 && n >= 2 && m.previous.CanResample() && m.Target.CanResample() {
				m.Mode = SparklineMorphResample
				includePrevXs := prevMode != SparklineMorphResample || dqPrev >= 1
				m.buildResampleGrid(prevCurve, curve, base, includePrevXs)
			} else {
				m.Mode = SparklineMorphCrossfade
				m.Outgoing.CopyFrom(m.previous)
				m.Outgoing.UpdateStats()
				m.FadeCurve = prevCurve
			}
		}
		gridNeed := 0
		sampleNeed := n
		if m.Mode == SparklineMorphResample {
			gridNeed = len(m.GridXs)
			sampleNeed = gridNeed
		}
		m.trimOversizedBuffers(gridNeed, sampleNeed)
		if snap || len(m.oldMap) > maxRetainedSparklineGridCap && n <= maxRetainedSparklineGridCap {
			m.oldMap = nil
		} else {
			clear(m.oldMap)
		}
		if m.Mode != SparklineMorphCrossfade {
			m.Outgoing.shrinkOversized(0, maxRetainedSparklineGridCap)
		}
	}
	if reduced || len(xs) == 0 {
		m.StopMotion()
	}
	return invalidated
}

// SyncCursor retargets the smooth inspection cursor glide for selected.
func (m *SparklineMotionState) SyncCursor(now time.Time, cursorDuration time.Duration, selected int, reduced bool) {
	if selected < 0 || selected >= len(m.To) {
		m.CursorIndex = -1
		m.CursorStarted = time.Time{}
		return
	}
	target := m.To[selected]
	missing := math.IsNaN(float64(target.Y))
	ty := max(-0.25, min(1.25, target.Y))
	if missing {
		ty = kernelbase.Clamp01(m.Base)
	}
	if m.CursorIndex < 0 || reduced {
		m.CursorFromX, m.CursorToX = target.X, target.X
		m.CursorFromY, m.CursorToY = ty, ty
		m.CursorStarted = time.Time{}
	} else if m.CursorIndex == selected && m.Mode == SparklineMorphPoints && !m.Started.IsZero() && !m.CursorMissing && !missing {
		// Data motion already moves this point. Preserve any ongoing glide.
		m.CursorToX, m.CursorToY = target.X, ty
	} else if m.CursorIndex != selected || m.CursorToX != target.X || m.CursorToY != ty {
		cq := EaseOutCubic(m.CursorStarted, now, cursorDuration)
		dq := m.paintedProgress(now)
		curX, curY := m.CursorPosition(m.CursorIndex, dq, cq)
		if m.CursorMissing || missing {
			curY = ty
		}
		m.CursorFromX, m.CursorToX = curX, target.X
		m.CursorFromY, m.CursorToY = curY, ty
		m.CursorStarted = now
	}
	m.CursorIndex = selected
	m.CursorMissing = missing
}

// CursorPosition returns the current interpolated cursor coordinates (curX, curY)
// for selected at data progress dq and cursor progress cq.
func (m *SparklineMotionState) CursorPosition(selected int, dq, cq float32) (curX, curY float32) {
	toX, toY := m.CursorToX, m.CursorToY
	if dq < 1 && m.Mode == SparklineMorphPoints && !m.CursorMissing && selected >= 0 && selected < len(m.To) {
		pt := MixTrendPoint(m.From[selected], m.To[selected], dq)
		if !math.IsNaN(float64(pt.Y)) {
			toX, toY = pt.X, max(-0.25, min(1.25, pt.Y))
		}
	}
	if cq >= 1 {
		return toX, toY
	}
	return m.CursorFromX + (toX-m.CursorFromX)*cq, m.CursorFromY + (toY-m.CursorFromY)*cq
}
