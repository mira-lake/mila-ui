package chartcore

import (
	"math"
	"math/big"
	"time"
)

const (
	lineDimAmount      float32 = 0.75
	lineDimAmountBlack float32 = 0.48
)

// LineDimFactor returns the canvas mix attenuation factor for non-highlighted trend series.
func LineDimFactor(black bool) float32 {
	if black {
		return lineDimAmountBlack
	}
	return lineDimAmount
}

// LineMarkerBounds expands plot rectangle r by the marker overhang margin so
// edge markers remain visible when checking paint clip overlap.
func LineMarkerBounds(r Rect) Rect {
	if r.W <= 0 || r.H <= 0 {
		return Rect{}
	}
	return Rect{X: r.X - 8, Y: r.Y - 8, W: r.W + 16, H: r.H + 16}
}

// TrendMotionSeries retains per-series interpolation endpoints, reusable sampled
// coordinate buffers, isolated-point indices, and path cache metadata.
type TrendMotionSeries struct {
	ID                          string
	Hidden                      bool
	From, To                    []TrendPaintPoint
	Xs, Ys                      []float32
	Lows                        []float32
	Wide                        []*WideOrdinates
	samples                     []wideSample
	blend                       wideBlend
	Isolated                    []int
	GradientTop, GradientBottom float32
	PathRect                    Rect
	PathCurve                   Curve
	PathScale                   float32
	PathSettled                 bool
}

func shrinkTrendBuffer(capacity, n int) bool {
	return capacity > 1024 && n < capacity/4
}

func (v *TrendMotionSeries) reset(n int, area bool) {
	if shrinkTrendBuffer(cap(v.To), n) {
		*v = TrendMotionSeries{ID: v.ID, Hidden: v.Hidden}
	}
	v.From = ResizeSlice(v.From, n)
	v.To = ResizeSlice(v.To, n)
	v.Xs = ResizeSlice(v.Xs, n)
	v.Ys = ResizeSlice(v.Ys, n)
	if area {
		v.Lows = ResizeSlice(v.Lows, n)
	} else {
		v.Lows = nil
	}
	v.PathSettled = false
}

// MarkerVisible reports whether point i has a sampled Y coordinate inside [0, 1].
func (v *TrendMotionSeries) MarkerVisible(i int) bool {
	return i >= 0 && i < len(v.Ys) && v.Ys[i] >= 0 && v.Ys[i] <= 1
}

// IsolatedAt reports whether point i has no defined immediate neighbor.
func (v *TrendMotionSeries) IsolatedAt(i int) bool {
	if i < 0 || i >= len(v.Ys) {
		return false
	}
	return (i == 0 || math.IsNaN(float64(v.Ys[i-1]))) &&
		(i == len(v.Ys)-1 || math.IsNaN(float64(v.Ys[i+1])))
}

// A sample owns its results until the next frame. Never use endpoint
// storage as a destination because retargeting still needs both originals.
type wideSample struct {
	values  WideOrdinates
	y, base big.Float
}

type wideBlend struct{ left, right, from, to, weight big.Float }

func (w *wideBlend) mix(dst, a, b *big.Float, x, y, q float32) float32 {
	if a == nil {
		a = w.from.SetFloat64(float64(x))
	}
	if b == nil {
		b = w.to.SetFloat64(float64(y))
	}
	w.left.Mul(a, w.weight.SetFloat64(1-float64(q)))
	w.right.Mul(b, w.weight.SetFloat64(float64(q)))
	dst.Add(&w.left, &w.right)
	// Float32 rounds through a temporary mantissa even for certain overflow.
	if dst.MantExp(nil) > 128 {
		return float32(math.Inf(dst.Sign()))
	}
	v, _ := dst.Float32()
	return v
}

func (v *TrendMotionSeries) samplePoint(i int, q float32, w *wideBlend) TrendPaintPoint {
	a, b := v.From[i], v.To[i]
	if q <= 0 {
		return a
	}
	if q >= 1 || a.Outside == nil && b.Outside == nil || math.IsNaN(float64(a.Y)) || math.IsNaN(float64(b.Y)) {
		return MixTrendPoint(a, b, q)
	}
	if len(v.samples) != len(v.To) {
		v.samples = ResizeSlice(v.samples, len(v.To))
	}
	dst := &v.samples[i]
	var from, to WideOrdinates
	if a.Outside != nil {
		from = *a.Outside
	}
	if b.Outside != nil {
		to = *b.Outside
	}
	p := TrendPaintPoint{Y: w.mix(&dst.y, from.Y, to.Y, a.Y, b.Y, q)}
	dst.values = WideOrdinates{Y: &dst.y}
	if v.Lows != nil {
		p.Base = w.mix(&dst.base, from.Base, to.Base, a.Base, b.Base, q)
		dst.values.Base = &dst.base
	}
	if NeedsWideOrdinate(p.Y, p.Base) {
		p.Outside = &dst.values
	}
	return p
}

// All consumers of a motion frame settle at the target for invalid progress.
func trendProgress(q float32) float32 {
	if q >= 0 && q <= 1 {
		return q
	}
	return 1
}

// Sample interpolates series coordinates at progress q in place, returning whether
// any point exceeds the safe unclipped render radius for plotH and scale.
func (v *TrendMotionSeries) Sample(q, plotH, scale float32) bool {
	q = trendProgress(q)
	// Path masks snap to quarter pixels and accept spans up to 2^22 device pixels.
	// A radius of 2^20 retains sub-quarter-pixel precision and leaves room for
	// both tails and the boundary stroke.
	limit := float32(math.Inf(1))
	if plotH > 0 && scale > 0 {
		limit = float32(1<<20) / (scale * plotH)
	}
	clip := false

	for i := range v.To {
		point := v.samplePoint(i, q, &v.blend)
		px := v.To[i].X
		if q < 1 {
			px = v.From[i].X + (v.To[i].X-v.From[i].X)*q
		}
		v.Xs[i], v.Ys[i] = px, point.Y
		if v.Lows != nil {
			v.Lows[i] = point.Base
		}
		if v.Wide != nil {
			v.Wide[i] = point.Outside
		}
		clip = clip || point.Y < 0.5-limit || point.Y > 0.5+limit ||
			(v.Lows != nil && (point.Base < 0.5-limit || point.Base > 0.5+limit))
	}
	return clip
}

// UpdateIsolated recomputes the indices of isolated visible points in place without allocating.
func (v *TrendMotionSeries) UpdateIsolated() {
	v.Isolated = v.Isolated[:0]
	for i, y := range v.Ys {
		if y >= 0 && y <= 1 && v.IsolatedAt(i) {
			v.Isolated = append(v.Isolated, i)
		}
	}
}

// TrendMotionState manages finite paint-time transitions across trend snapshots.
type TrendMotionState struct {
	Owner      any
	Revision   uint64
	Visibility uint64
	Kind       uint8
	Lo, Hi     float64
	Started    time.Time
	Enter      bool
	FromX, ToX []float32
	Series     []*TrendMotionSeries

	pointIndex map[string]int
	oldSeries  map[string]*TrendMotionSeries
	previous   []TrendPaintPoint
	prevX      []float32
}

// Progress returns cubic ease-out transition progress in [0, 1].
func (m *TrendMotionState) Progress(now time.Time, duration time.Duration) float32 {
	return EaseOutCubic(m.Started, now, duration)
}

// StopMotion settles any in-flight transition immediately.
func (m *TrendMotionState) StopMotion() {
	m.Started = time.Time{}
}

// SelectedX returns the shared interpolated normalized X coordinate for point
// index selected at progress q, independent of per-series missing Y values.
func (m *TrendMotionState) SelectedX(selected int, q float32) (float32, bool) {
	if selected < 0 || selected >= len(m.ToX) {
		return 0, false
	}
	q = trendProgress(q)
	if q < 1 && selected < len(m.FromX) {
		return m.FromX[selected] + (m.ToX[selected]-m.FromX[selected])*q, true
	}
	return m.ToX[selected], true
}

func (m *TrendMotionState) animatesX(selected int) bool {
	return selected >= 0 && selected < len(m.FromX) && selected < len(m.ToX) && m.FromX[selected] != m.ToX[selected]
}

// AnimatesSelected reports whether selected currently has an in-flight
// horizontal X transition or a visible vertical Y transition.
func (m *TrendMotionState) AnimatesSelected(selected int) bool {
	if selected < 0 || m.Started.IsZero() {
		return false
	}
	if m.animatesX(selected) {
		return true
	}
	for _, v := range m.Series {
		if v.Hidden || selected >= len(v.To) || selected >= len(v.From) {
			continue
		}
		fromY, toY := v.From[selected].Y, v.To[selected].Y
		if !math.IsNaN(float64(fromY)) && !math.IsNaN(float64(toY)) &&
			(fromY != toY || v.From[selected].Outside != nil || v.To[selected].Outside != nil) {
			return true
		}
	}
	return false
}

// CollectSampledAnchors populates dst[:0] with visible animated Y coordinates
// (in plot-local pixels) at selected for progress q.
func (m *TrendMotionState) CollectSampledAnchors(dst []float32, selected int, q, plotH float32) []float32 {
	if dst == nil {
		dst = []float32{}
	}
	dst = dst[:0]
	if selected < 0 || plotH <= 0 {
		return dst
	}
	q = trendProgress(q)
	for _, v := range m.Series {
		if v.Hidden || selected >= len(v.To) {
			continue
		}
		pt := v.To[selected]
		if q < 1 && selected < len(v.From) {
			pt = MixTrendPoint(v.From[selected], pt, q)
		}
		if pt.Y >= 0 && pt.Y <= 1 {
			dst = append(dst, (1-pt.Y)*plotH)
		}
	}
	return dst
}

// Prepare retargets per-series endpoints whenever owner, mode, visibility,
// snapshot revision, or Y domain changes.
func (m *TrendMotionState) Prepare(now time.Time, duration time.Duration, owner any, s *TrendState, xs []float32, y Linear, reduced bool, geometry *AreaGeometry) bool {
	kind, visibility := uint8(0), uint64(0)
	if geometry != nil {
		kind = uint8(geometry.Mode) + 1
		visibility = geometry.Visibility
	}
	if m.Owner != owner || (geometry == nil) != (m.Kind == 0) {
		// A new state or a switch between a line and a filled band
		// starts its own motion, even when the point IDs match.
		*m = TrendMotionState{}
	}
	// Equal revisions can belong to different host states at the same plot.
	changed := m.Owner != owner || m.Kind != kind || m.Visibility != visibility || m.Revision != s.GeometryRev() || m.Lo != y.Lo || m.Hi != y.Hi
	if changed {
		q := m.Progress(now, duration)
		m.Enter = m.Revision == 0
		m.Owner, m.Kind, m.Visibility = owner, kind, visibility
		m.Revision, m.Lo, m.Hi, m.Started = s.GeometryRev(), y.Lo, y.Hi, now
		m.retarget(s.data, xs, y, geometry, q, reduced)
	}
	if reduced {
		m.Started = time.Time{}
	}
	return changed
}

// Retain each series' buffers by ID. All rows share the same point order,
// so one index and one row of scratch suffice even when both axes reorder.
func (m *TrendMotionState) retarget(data TrendSnapshot, xs []float32, y Linear, geometry *AreaGeometry, q float32, reduced bool) {
	if m.oldSeries == nil {
		m.oldSeries = make(map[string]*TrendMotionSeries, len(data.Series))
		m.pointIndex = make(map[string]int, len(xs))
	}
	var prevX []float32
	if !reduced && len(m.ToX) > 0 {
		m.prevX = ResizeSlice(m.prevX, len(m.ToX))
		prevX = m.prevX
		if q >= 1 {
			copy(prevX, m.ToX)
		} else {
			for i := range m.ToX {
				prevX[i] = m.FromX[i] + (m.ToX[i]-m.FromX[i])*q
			}
		}
	}
	shrinkPoints := shrinkTrendBuffer(cap(m.ToX), len(xs))
	if shrinkPoints {
		m.FromX, m.ToX = nil, nil
	}
	m.FromX = ResizeSlice(m.FromX, len(xs))
	m.ToX = ResizeSlice(m.ToX, len(xs))
	for i := range xs {
		fromX := xs[i]
		if len(prevX) != 0 {
			if j, ok := m.pointIndex[data.Points[i].ID]; ok && j < len(prevX) {
				fromX = prevX[j]
			}
		}
		m.FromX[i], m.ToX[i] = fromX, xs[i]
	}
	for _, v := range m.Series {
		m.oldSeries[v.ID] = v
	}
	shrinkSeries := shrinkTrendBuffer(cap(m.Series), len(data.Series))
	if shrinkSeries {
		m.Series = nil
	}
	m.Series = ResizeSlice(m.Series, len(data.Series))
	for k, series := range data.Series {
		v := m.oldSeries[series.ID]
		var previous []TrendPaintPoint
		if v == nil {
			v = &TrendMotionSeries{ID: series.ID}
		} else if !reduced {
			m.previous = ResizeSlice(m.previous, len(v.To))
			previous = m.previous
			for i := range v.To {
				previous[i] = MixTrendPoint(v.From[i], v.To[i], q)
			}
		}
		m.Series[k] = v
		v.reset(len(xs), geometry != nil)
		wide := false
		for i, value := range series.Values {
			var base *float64
			if geometry != nil {
				value, base = geometry.High[k][i], &geometry.Low[k][i]
			}
			target := ProjectTrendPoint(m.ToX[i], value, base, y)
			from := target
			if len(previous) != 0 {
				if j, ok := m.pointIndex[data.Points[i].ID]; ok {
					from = previous[j]
				}
			}
			from.X = m.FromX[i]
			v.From[i], v.To[i] = from, target
			wide = wide || from.Outside != nil || target.Outside != nil
		}
		if wide {
			v.Wide = ResizeSlice(v.Wide, len(xs))
			clear(v.Wide)
		} else {
			v.Wide = nil
			v.samples = nil
		}
	}
	if shrinkPoints {
		m.previous, m.prevX = nil, nil
		m.pointIndex = make(map[string]int, len(xs))
	} else {
		clear(m.previous)
		m.previous = m.previous[:0]
		m.prevX = m.prevX[:0]
		clear(m.pointIndex)
	}
	if shrinkSeries {
		m.oldSeries = make(map[string]*TrendMotionSeries, len(data.Series))
	} else {
		clear(m.oldSeries)
	}
	for i, point := range data.Points {
		m.pointIndex[point.ID] = i
	}
}

// CollectTrendReadoutPoints populates caller-provided scratch slices with visible
// curve samples in plot-local coordinates and active anchor Y positions at selected.
// A NaN Y preserves the X of a gap next to a visible point without adding a marker there.
func CollectTrendReadoutPoints(
	anchorsDst []float32,
	curveDst []Point2D,
	s *TrendState,
	g *AreaGeometry,
	xs []float32,
	y Linear,
	selected int,
	plotW, plotH float32,
) ([]float32, []Point2D) {
	anchorsDst = anchorsDst[:0]
	curveDst = curveDst[:0]
	if plotW <= 0 || plotH <= 0 {
		return anchorsDst, curveDst
	}
	for k, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		values := series.Values
		if g != nil && k < len(g.High) && len(g.High[k]) == len(values) {
			values = g.High[k]
		}
		n := min(len(values), len(xs))
		visible := func(i int) bool {
			if i < 0 || i >= n {
				return false
			}
			yf := y.At(values[i])
			return yf >= 0 && yf <= 1
		}
		for i := range n {
			val := values[i]
			if math.IsNaN(val) {
				if visible(i-1) || visible(i+1) {
					curveDst = append(curveDst, Point2D{X: xs[i] * plotW, Y: float32(val)})
				}
				continue
			}
			yf := y.At(val)
			if yf < 0 || yf > 1 {
				continue
			}
			py := (1 - yf) * plotH
			curveDst = append(curveDst, Point2D{X: xs[i] * plotW, Y: py})
			if i == selected {
				anchorsDst = append(anchorsDst, py)
			}
		}
	}
	return anchorsDst, curveDst
}
