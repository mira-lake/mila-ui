package chartcore

import (
	"math"
	"math/big"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// PathSink receives vector path primitives emitted by chart path builders.
type PathSink interface {
	MoveTo(x, y float32)
	LineTo(x, y float32)
	CubeTo(cx1, cy1, cx2, cy2, x, y float32)
	Close()
}

// WideOrdinates retains arbitrary-precision plot fractions for off-screen points
// whose float32 coordinates would lose precision or overflow during transitions.
type WideOrdinates struct {
	Y, Base *big.Float
}

// TrendPaintPoint holds one normalized sample position plus optional wide ordinates.
type TrendPaintPoint struct {
	X, Y, Base float32
	Outside    *WideOrdinates
}

// NeedsWideOrdinate reports whether y or base exceeds safe float32 motion headroom.
func NeedsWideOrdinate(y, base float32) bool {
	const limit = math.MaxFloat32 / 4
	return y < -limit || y > limit || base < -limit || base > limit
}

// ProjectTrendPoint maps a sample (x, value) and optional band base through scale,
// attaching high-precision wide ordinates when coordinates exceed float32 headroom.
func ProjectTrendPoint(x float32, value float64, base *float64, scale Linear) TrendPaintPoint {
	p := TrendPaintPoint{X: x, Y: scale.At(value)}
	if base != nil {
		p.Base = scale.At(*base)
	}
	baseFinite := base == nil || kernelbase.IsFinite64(*base)
	// Require finite bounds and values before constructing big.Float to avoid ErrNaN panics.
	if kernelbase.IsFinite64(value) && baseFinite && kernelbase.IsFinite64(scale.Lo) && kernelbase.IsFinite64(scale.Hi) && NeedsWideOrdinate(p.Y, p.Base) {
		span := new(big.Float).Sub(big.NewFloat(scale.Hi), big.NewFloat(scale.Lo))
		if span.Sign() != 0 {
			fraction := func(v float64) *big.Float {
				num := new(big.Float).Sub(big.NewFloat(v), big.NewFloat(scale.Lo))
				return num.Quo(num, span)
			}
			p.Outside = &WideOrdinates{Y: fraction(value)}
			if base != nil {
				p.Outside.Base = fraction(*base)
			}
		}
	}
	return p
}

func finiteBigFloat(v float64) *big.Float {
	if math.IsNaN(v) {
		return big.NewFloat(0)
	}
	if math.IsInf(v, 0) {
		return big.NewFloat(math.Copysign(math.MaxFloat64, v))
	}
	return big.NewFloat(v)
}

func safeBigFloat(v *big.Float) *big.Float {
	if v == nil {
		return big.NewFloat(0)
	}
	if v.IsInf() {
		if v.Sign() < 0 {
			return big.NewFloat(-math.MaxFloat64)
		}
		return big.NewFloat(math.MaxFloat64)
	}
	return v
}

func (p TrendPaintPoint) ordinates(withBase bool) WideOrdinates {
	if p.Outside != nil {
		values := WideOrdinates{Y: safeBigFloat(p.Outside.Y)}
		if withBase {
			if p.Outside.Base != nil && !p.Outside.Base.IsInf() {
				values.Base = p.Outside.Base
			} else {
				values.Base = finiteBigFloat(float64(p.Base))
			}
		}
		return values
	}
	ys := WideOrdinates{Y: finiteBigFloat(float64(p.Y))}
	if withBase {
		ys.Base = finiteBigFloat(float64(p.Base))
	}
	return ys
}

func wideLerp(a, b *big.Float, t float64) *big.Float {
	if !kernelbase.IsFinite64(t) {
		t = 0
	}
	sa, sb := safeBigFloat(a), safeBigFloat(b)
	left := new(big.Float).Mul(sa, big.NewFloat(1-t))
	right := new(big.Float).Mul(sb, big.NewFloat(t))
	return left.Add(left, right)
}

// MixTrendPoint interpolates between a and b at progress q in [0, 1], using wide
// ordinates whenever either endpoint is outside float32 motion headroom.
func MixTrendPoint(a, b TrendPaintPoint, q float32) TrendPaintPoint {
	// A large outgoing ordinate can round away a much smaller target.
	if q == 1 || math.IsNaN(float64(a.Y)) || math.IsNaN(float64(b.Y)) {
		return b
	}
	if a.Outside != nil || b.Outside != nil {
		withBase := (a.Outside != nil && a.Outside.Base != nil) || (b.Outside != nil && b.Outside.Base != nil)
		return MixWidePoint(a, b, q, withBase)
	}
	return TrendPaintPoint{
		X:    a.X + (b.X-a.X)*q,
		Y:    a.Y + (b.Y-a.Y)*q,
		Base: a.Base + (b.Base-a.Base)*q,
	}
}

// MixWidePoint interpolates two points using arbitrary-precision big.Float ordinates.
func MixWidePoint(a, b TrendPaintPoint, q float32, withBase bool) TrendPaintPoint {
	if q == 0 || a == b {
		return a
	}
	from, to := a.ordinates(withBase), b.ordinates(withBase)
	ys := WideOrdinates{Y: wideLerp(from.Y, to.Y, float64(q))}
	p := TrendPaintPoint{X: a.X + (b.X-a.X)*q, Base: a.Base + (b.Base-a.Base)*q}
	p.Y, _ = ys.Y.Float32()
	if withBase {
		ys.Base = wideLerp(from.Base, to.Base, float64(q))
		p.Base, _ = ys.Base.Float32()
	}
	if NeedsWideOrdinate(p.Y, p.Base) {
		p.Outside = &ys
	}
	return p
}

// CutFraction locates the interpolation fraction where a linear segment from a
// to b crosses horizontal level.
func CutFraction(a, b *big.Float, level float64) float64 {
	if !kernelbase.IsFinite64(level) || a == nil || b == nil || a.IsInf() || b.IsInf() {
		return 0
	}
	num := new(big.Float).Sub(big.NewFloat(level), a)
	den := new(big.Float).Sub(b, a)
	if den.Sign() == 0 {
		return 0
	}
	t, _ := num.Quo(num, den).Float64()
	return t
}

// MonotoneControls computes Steffen monotone cubic interior control ordinates
// for segment [i, i+1] using arbitrary-precision big.Float ratios. Dividing each
// tangent by this segment's secant keeps the result bounded between 0 and 2 even
// when a neighboring secant is many orders of magnitude larger.
func MonotoneControls(xs []float32, ys []*big.Float, i int) (*big.Float, *big.Float) {
	yi, yi1 := safeBigFloat(ys[i]), safeBigFloat(ys[i+1])
	delta := new(big.Float).Sub(yi1, yi)
	dx := float64(xs[i+1] - xs[i])
	tangent := func(j int) float64 {
		h := float64(xs[j+1] - xs[j])
		if h == 0 || dx == 0 || !kernelbase.IsFinite64(h) || !kernelbase.IsFinite64(dx) || delta.Sign() == 0 {
			return 0
		}
		other := new(big.Float).Sub(safeBigFloat(ys[j+1]), safeBigFloat(ys[j]))
		ratio, _ := other.Quo(other, delta).Float64()
		if !kernelbase.IsFinite64(ratio) {
			return 0
		}
		ratio *= dx / h
		return max(0, min(2, 2*ratio, (ratio*dx+h)/(dx+h)))
	}
	var left, right float64
	if i > 0 {
		left = tangent(i - 1)
	}
	if i+2 < len(xs) {
		right = tangent(i + 1)
	}
	if i == 0 {
		left = (3 - right) / 2
	}
	if i+2 == len(xs) {
		right = (3 - left) / 2
	}
	return wideLerp(yi, yi1, left/3), wideLerp(yi1, yi, right/3)
}

type trendWindow struct {
	rect      Rect
	min, max  float64
	tolerance float32
}

func newTrendWindow(r Rect, scale float32) trendWindow {
	pad := float64(1)
	if kernelbase.PosFinite32(r.H) {
		pad = max(pad, 4/float64(r.H))
	}
	if !kernelbase.PosFinite32(scale) {
		scale = 1
	}
	// An off-screen run can follow this margin without its stroke leaking
	// into the plot. Intersections are resolved to 1/16 of a device pixel.
	return trendWindow{rect: r, min: -pad, max: 1 + pad, tolerance: 0.0625 / scale}
}

func (w trendWindow) clamp(y *big.Float) float64 {
	if y == nil {
		return w.min
	}
	f, _ := y.Float64()
	if math.IsNaN(f) {
		return w.min
	}
	return max(w.min, min(w.max, f))
}

func (w trendWindow) y(value *big.Float) float32 {
	return PlotY(w.rect, float32(w.clamp(value)))
}

func clippedRuns(r Rect, xs, ys, lows []float32, wide []*WideOrdinates, draw func([]float32, []*big.Float, []*big.Float)) {
	n := min(len(xs), len(ys))
	withBase := lows != nil
	if withBase {
		n = min(n, len(lows))
	}
	var runX []float32
	var runY, runBase []*big.Float
	for i := 0; i <= n; i++ {
		// Break runs on non-finite X coordinates so off-domain infinities cannot enter path geometry.
		if i == n || !kernelbase.IsFinite64(float64(xs[i])) || math.IsNaN(float64(ys[i])) || (withBase && math.IsNaN(float64(lows[i]))) {
			if len(runX) != 0 {
				draw(runX, runY, runBase)
				runX, runY, runBase = runX[:0], runY[:0], runBase[:0]
			}
			continue
		}
		p := TrendPaintPoint{Y: ys[i]}
		if wide != nil && i < len(wide) {
			p.Outside = wide[i]
		}
		if withBase {
			p.Base = lows[i]
		}
		values := p.ordinates(withBase)
		runX = append(runX, PlotX(r, xs[i]))
		runY = append(runY, values.Y)
		if values.Base != nil {
			runBase = append(runBase, values.Base)
		}
	}
}

func (w trendWindow) trace(xs []float32, ys []*big.Float, curve Curve, sinks ...PathSink) {
	y0 := w.y(ys[0])
	for _, s := range sinks {
		if s != nil {
			s.MoveTo(xs[0], y0)
		}
	}
	w.boundary(xs, ys, curve, sinks...)
}

func (w trendWindow) boundary(xs []float32, ys []*big.Float, curve Curve, sinks ...PathSink) {
	line := func(x, y float32) {
		for _, s := range sinks {
			if s != nil {
				s.LineTo(x, y)
			}
		}
	}
	for i := 0; i+1 < len(xs); i++ {
		x0, x1 := xs[i], xs[i+1]
		a, b := ys[i], ys[i+1]
		y0, y1 := w.y(a), w.y(b)
		if y0 == y1 {
			line(x1, y1)
			continue
		}
		switch curve {
		case CurveStepBefore:
			line(x0, y1)
		case CurveStepAfter:
			line(x1, y0)
		case CurveStep:
			mid := (x0 + x1) / 2
			line(mid, y0)
			line(mid, y1)
		case CurveMonotone:
			if len(xs) > 2 {
				c1, c2 := MonotoneControls(xs, ys, i)
				w.cubic(x0, x1, a, c1, c2, b, sinks, 0)
				continue
			}
			fallthrough
		default:
			for _, end := range [2]*big.Float{a, b} {
				edge := w.clamp(end)
				if end.Cmp(big.NewFloat(edge)) != 0 {
					t := CutFraction(a, b, edge)
					line(x0+float32(t)*(x1-x0), PlotY(w.rect, float32(edge)))
				}
			}
		}
		line(x1, y1)
	}
}

// A monotone cubic stays between its endpoints. Keep in-window pieces as
// native cubics and discard the curvature of wholly off-screen pieces.
// Split a crossing by de Casteljau until its x uncertainty is subpixel.
func (w trendWindow) cubic(x0, x1 float32, a, c1, c2, b *big.Float, sinks []PathSink, depth int) {
	y0, _ := a.Float64()
	y1, _ := b.Float64()
	outside := max(y0, y1) <= w.min || min(y0, y1) >= w.max
	mid := x0 + (x1-x0)/2
	if outside || depth >= 32 || !kernelbase.IsFinite64(float64(x0)) || !kernelbase.IsFinite64(float64(x1)) || !kernelbase.IsFinite64(float64(mid)) ||
		mid == x0 || mid == x1 || math.Abs(float64(x1-x0)) <= float64(w.tolerance) {
		yb := w.y(b)
		for _, s := range sinks {
			if s != nil {
				s.LineTo(x1, yb)
			}
		}
		return
	}
	if min(y0, y1) >= w.min && max(y0, y1) <= w.max {
		dx := (x1 - x0) / 3
		yc1, yc2, yb := w.y(c1), w.y(c2), w.y(b)
		for _, s := range sinks {
			if s != nil {
				s.CubeTo(x0+dx, yc1, x1-dx, yc2, x1, yb)
			}
		}
		return
	}
	ac, cc, cb := wideLerp(a, c1, 0.5), wideLerp(c1, c2, 0.5), wideLerp(c2, b, 0.5)
	left, right := wideLerp(ac, cc, 0.5), wideLerp(cc, cb, 0.5)
	center := wideLerp(left, right, 0.5)
	w.cubic(x0, mid, a, ac, left, center, sinks, depth+1)
	w.cubic(mid, x1, center, right, cb, b, sinks, depth+1)
}

// ClipLinePath emits clipped line geometry into sink with subpixel-accurate
// boundary intersections for off-screen runs.
func ClipLinePath(sink PathSink, r Rect, xs, ys []float32, wide []*WideOrdinates, curve Curve, scale float32) {
	if sink == nil {
		return
	}
	w := newTrendWindow(r, scale)
	clippedRuns(r, xs, ys, nil, wide, func(runX []float32, runY, _ []*big.Float) {
		w.trace(runX, runY, curve, sink)
	})
}

// ClipAreaPaths emits clipped area fill and upper-boundary stroke paths into
// fillSink and strokeSink, returning the cropped vertical gradient interval [top, bottom].
func ClipAreaPaths(fillSink, strokeSink PathSink, r Rect, xs, ys, lows []float32, wide []*WideOrdinates, curve Curve, scale float32) (gradientTop, gradientBottom float32) {
	w := newTrendWindow(r, scale)
	var bottom, top *big.Float
	clippedRuns(r, xs, ys, lows, wide, func(runX []float32, high, low []*big.Float) {
		w.trace(runX, high, curve, fillSink, strokeSink)
		for i := range high {
			for _, y := range [2]*big.Float{low[i], high[i]} {
				if bottom == nil || y.Cmp(bottom) < 0 {
					bottom = y
				}
				if top == nil || y.Cmp(top) > 0 {
					top = y
				}
			}
		}
		// Walking backwards reverses which end owns a step.
		for i, j := 0, len(runX)-1; i < j; i, j = i+1, j-1 {
			runX[i], runX[j] = runX[j], runX[i]
		}
		for i, j := 0, len(low)-1; i < j; i, j = i+1, j-1 {
			low[i], low[j] = low[j], low[i]
		}
		if fillSink != nil {
			fillSink.LineTo(runX[0], w.y(low[0]))
			back := curve
			switch back {
			case CurveStepBefore:
				back = CurveStepAfter
			case CurveStepAfter:
				back = CurveStepBefore
			}
			w.boundary(runX, low, back, fillSink)
			fillSink.Close()
		}
	})
	// Gradients span the path's bounds. Cropping the path keeps the
	// corresponding interval of the original top-to-bottom ramp.
	gradientTop, gradientBottom = 0, 1
	if top != nil && top.Cmp(bottom) != 0 {
		gradientTop = float32(CutFraction(top, bottom, w.clamp(top)))
		gradientBottom = float32(CutFraction(top, bottom, w.clamp(bottom)))
	}
	return gradientTop, gradientBottom
}

type curveSegment struct {
	cubic      bool
	c1, c2, to [2]float32
}

func definedFloat32(vs ...float32) bool {
	for _, v := range vs {
		if v != v {
			return false
		}
	}
	return true
}

func definedRuns(n int, ok func(int) bool, fn func(from, to int)) {
	from := -1
	for i := 0; i <= n; i++ {
		if i < n && ok(i) {
			if from < 0 {
				from = i
			}
			continue
		}
		if from >= 0 {
			fn(from, i)
			from = -1
		}
	}
}

func buildCurveSegments(pts [][2]float32, k Curve) []curveSegment {
	n := len(pts)
	segs := make([]curveSegment, 0, n)
	switch k {
	case CurveMonotone:
		if n < 3 {
			break
		}
		m := make([]float32, n)
		for i := 1; i < n-1; i++ {
			m[i] = monotoneSlope3(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1])
		}
		m[0] = monotoneEndSlope(pts[0][0], pts[0][1], pts[1][0], pts[1][1], m[1])
		m[n-1] = monotoneEndSlope(pts[n-2][0], pts[n-2][1], pts[n-1][0], pts[n-1][1], m[n-2])
		for i := 1; i < n; i++ {
			p0, p1 := pts[i-1], pts[i]
			dx := (p1[0] - p0[0]) / 3
			segs = append(segs, curveSegment{
				cubic: true,
				c1:    [2]float32{p0[0] + dx, p0[1] + dx*m[i-1]},
				c2:    [2]float32{p1[0] - dx, p1[1] - dx*m[i]},
				to:    p1,
			})
		}
		return segs
	case CurveStepAfter, CurveStepBefore, CurveStep:
		for i := 1; i < n; i++ {
			p0, p1 := pts[i-1], pts[i]
			switch k {
			case CurveStepAfter:
				segs = append(segs, curveSegment{to: [2]float32{p1[0], p0[1]}})
			case CurveStepBefore:
				segs = append(segs, curveSegment{to: [2]float32{p0[0], p1[1]}})
			default:
				mid := (p0[0] + p1[0]) / 2
				segs = append(segs, curveSegment{to: [2]float32{mid, p0[1]}}, curveSegment{to: [2]float32{mid, p1[1]}})
			}
			segs = append(segs, curveSegment{to: p1})
		}
		return segs
	}
	for _, p := range pts[1:] {
		segs = append(segs, curveSegment{to: p})
	}
	return segs
}

func emitCurveSegments(sink PathSink, segs []curveSegment) {
	for _, s := range segs {
		if s.cubic {
			sink.CubeTo(s.c1[0], s.c1[1], s.c2[0], s.c2[1], s.to[0], s.to[1])
		} else {
			sink.LineTo(s.to[0], s.to[1])
		}
	}
}

func monotoneSlope3(x0, y0, x1, y1, x2, y2 float32) float32 {
	h0, h1 := x1-x0, x2-x1
	if h0 == 0 || h1 == 0 {
		return 0
	}
	s0, s1 := (y1-y0)/h0, (y2-y1)/h1
	p := (s0*h1 + s1*h0) / (h0 + h1)
	if math.Signbit(float64(s0)) != math.Signbit(float64(s1)) || s0 == 0 || s1 == 0 {
		return 0
	}
	m := min(kernelbase.Abs32(s0), kernelbase.Abs32(s1), 0.5*kernelbase.Abs32(p))
	if s0 < 0 {
		return -2 * m
	}
	return 2 * m
}

func monotoneEndSlope(x0, y0, x1, y1, neighborSlope float32) float32 {
	h := x1 - x0
	if h == 0 {
		return neighborSlope
	}
	return (3*(y1-y0)/h - neighborSlope) / 2
}

// BuildLinePath emits an unclipped line path for normalized samples (xs, ys) in r.
func BuildLinePath(sink PathSink, r Rect, xs, ys []float32, curve Curve) {
	if sink == nil {
		return
	}
	n := min(len(xs), len(ys))
	definedRuns(n, func(i int) bool { return definedFloat32(xs[i], ys[i]) }, func(from, to int) {
		if curve == CurveLinear {
			sink.MoveTo(PlotX(r, xs[from]), PlotY(r, ys[from]))
			for i := from + 1; i < to; i++ {
				sink.LineTo(PlotX(r, xs[i]), PlotY(r, ys[i]))
			}
			return
		}
		pts := make([][2]float32, 0, to-from)
		for i := from; i < to; i++ {
			pts = append(pts, [2]float32{PlotX(r, xs[i]), PlotY(r, ys[i])})
		}
		sink.MoveTo(pts[0][0], pts[0][1])
		emitCurveSegments(sink, buildCurveSegments(pts, curve))
	})
}

// BuildAreaPath emits a closed area path between lo (nil means 0) and hi across xs in r.
func BuildAreaPath(sink PathSink, r Rect, xs, lo, hi []float32, curve Curve) {
	if sink == nil {
		return
	}
	n := min(len(xs), len(hi))
	if lo != nil {
		n = min(n, len(lo))
	}
	lowAt := func(i int) float32 {
		if lo == nil {
			return 0
		}
		return lo[i]
	}
	definedRuns(n, func(i int) bool { return definedFloat32(xs[i], hi[i], lowAt(i)) }, func(from, to int) {
		top := make([][2]float32, 0, to-from)
		bottom := make([][2]float32, 0, to-from)
		for i := from; i < to; i++ {
			top = append(top, [2]float32{PlotX(r, xs[i]), PlotY(r, hi[i])})
			bottom = append(bottom, [2]float32{PlotX(r, xs[i]), PlotY(r, lowAt(i))})
		}
		sink.MoveTo(top[0][0], top[0][1])
		emitCurveSegments(sink, buildCurveSegments(top, curve))
		segs := buildCurveSegments(bottom, curve)
		last := bottom[len(bottom)-1]
		sink.LineTo(last[0], last[1])
		for i := len(segs) - 1; i >= 0; i-- {
			prev := bottom[0]
			if i > 0 {
				prev = segs[i-1].to
			}
			if s := segs[i]; s.cubic {
				sink.CubeTo(s.c2[0], s.c2[1], s.c1[0], s.c1[1], prev[0], prev[1])
			} else {
				sink.LineTo(prev[0], prev[1])
			}
		}
		sink.Close()
	})
}
