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
		if h == 0 || dx == 0 || (h > 0) != (dx > 0) || !kernelbase.IsFinite64(h) || !kernelbase.IsFinite64(dx) || delta.Sign() == 0 {
			return 0
		}
		other := new(big.Float).Sub(safeBigFloat(ys[j+1]), safeBigFloat(ys[j]))
		ratio, _ := other.Quo(other, delta).Float64()
		if math.IsInf(ratio, 1) {
			return 2
		}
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

func (w trendWindow) clamp64(y float64) float64 {
	if math.IsNaN(y) {
		return w.min
	}
	return max(w.min, min(w.max, y))
}

func (w trendWindow) y64(value float64) float32 {
	return PlotY(w.rect, float32(w.clamp64(value)))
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

type clipSeries struct {
	r       Rect
	xs, ys  []float32
	wide    []*WideOrdinates
	useBase bool
	from    int
	count   int
	rev     bool
}

func (s clipSeries) orig(i int) int {
	if s.rev {
		return s.from + s.count - 1 - i
	}
	return s.from + i
}

func (s clipSeries) x(i int) float32 {
	return PlotX(s.r, s.xs[s.orig(i)])
}

func (s clipSeries) yRaw(i int) float64 {
	return float64(s.ys[s.orig(i)])
}

func (s clipSeries) wideAt(i int) *big.Float {
	if s.wide == nil {
		return nil
	}
	idx := s.orig(i)
	if idx >= len(s.wide) || s.wide[idx] == nil {
		return nil
	}
	if s.useBase {
		if s.wide[idx].Base != nil && !s.wide[idx].Base.IsInf() {
			return s.wide[idx].Base
		}
		return nil
	}
	return safeBigFloat(s.wide[idx].Y)
}

func (s clipSeries) isFast(i int) bool {
	return s.wideAt(i) == nil && kernelbase.IsFinite64(s.yRaw(i))
}

func (s clipSeries) bigAt(i int) *big.Float {
	if w := s.wideAt(i); w != nil {
		return w
	}
	return finiteBigFloat(s.yRaw(i))
}

func (s clipSeries) yScreen(w trendWindow, i int) float32 {
	if s.isFast(i) {
		return w.y64(s.yRaw(i))
	}
	return w.y(s.bigAt(i))
}

func monotoneControls64(s clipSeries, i int) (float64, float64) {
	yi, yi1 := s.yRaw(i), s.yRaw(i+1)
	delta := yi1 - yi
	dx := float64(s.x(i+1) - s.x(i))
	tangent := func(j int) float64 {
		h := float64(s.x(j+1) - s.x(j))
		if h == 0 || dx == 0 || (h > 0) != (dx > 0) || !kernelbase.IsFinite64(h) || !kernelbase.IsFinite64(dx) || delta == 0 {
			return 0
		}
		other := s.yRaw(j+1) - s.yRaw(j)
		ratio := other / delta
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
	if i+2 < s.count {
		right = tangent(i + 1)
	}
	if i == 0 {
		left = (3 - right) / 2
	}
	if i+2 == s.count {
		right = (3 - left) / 2
	}
	return yi*(1-left/3) + yi1*(left/3), yi1*(1-right/3) + yi*(right/3)
}

func monotoneControlsWide(s clipSeries, i int) (*big.Float, *big.Float) {
	lo := max(0, i-1)
	hi := min(s.count, i+3)
	var xBuf [4]float32
	var yBuf [4]*big.Float
	n := hi - lo
	for k := range n {
		xBuf[k] = s.x(lo + k)
		yBuf[k] = s.bigAt(lo + k)
	}
	return MonotoneControls(xBuf[:n], yBuf[:n], i-lo)
}

func emitLinePair(s1, s2 PathSink, x, y float32) {
	if s1 != nil {
		s1.LineTo(x, y)
	}
	if s2 != nil {
		s2.LineTo(x, y)
	}
}

func emitCubePair(s1, s2 PathSink, cx1, cy1, cx2, cy2, x, y float32) {
	if s1 != nil {
		s1.CubeTo(cx1, cy1, cx2, cy2, x, y)
	}
	if s2 != nil {
		s2.CubeTo(cx1, cy1, cx2, cy2, x, y)
	}
}

func (w trendWindow) traceRun(s clipSeries, curve Curve, s1, s2 PathSink) {
	x0, y0 := s.x(0), s.yScreen(w, 0)
	if s1 != nil {
		s1.MoveTo(x0, y0)
	}
	if s2 != nil {
		s2.MoveTo(x0, y0)
	}
	w.boundaryRun(s, curve, s1, s2)
}

func (w trendWindow) boundaryRun(s clipSeries, curve Curve, s1, s2 PathSink) {
	for i := 0; i+1 < s.count; i++ {
		x0, x1 := s.x(i), s.x(i+1)
		fast := s.isFast(i) && s.isFast(i+1)
		if fast && curve == CurveMonotone && s.count > 2 {
			if i > 0 && !s.isFast(i-1) {
				fast = false
			}
			if i+2 < s.count && !s.isFast(i+2) {
				fast = false
			}
		}
		if fast {
			a, b := s.yRaw(i), s.yRaw(i+1)
			y0, y1 := w.y64(a), w.y64(b)
			if y0 == y1 {
				emitLinePair(s1, s2, x1, y1)
				continue
			}
			switch curve {
			case CurveStepBefore:
				emitLinePair(s1, s2, x0, y1)
			case CurveStepAfter:
				emitLinePair(s1, s2, x1, y0)
			case CurveStep:
				mid := (x0 + x1) / 2
				emitLinePair(s1, s2, mid, y0)
				emitLinePair(s1, s2, mid, y1)
			case CurveMonotone:
				if s.count > 2 {
					c1, c2 := monotoneControls64(s, i)
					w.cubic64(x0, x1, a, c1, c2, b, s1, s2, 0)
					continue
				}
				fallthrough
			default:
				if edgeA := w.clamp64(a); a != edgeA {
					t := (edgeA - a) / (b - a)
					emitLinePair(s1, s2, x0+float32(t)*(x1-x0), PlotY(w.rect, float32(edgeA)))
				}
				if edgeB := w.clamp64(b); b != edgeB {
					t := (edgeB - a) / (b - a)
					emitLinePair(s1, s2, x0+float32(t)*(x1-x0), PlotY(w.rect, float32(edgeB)))
				}
			}
			emitLinePair(s1, s2, x1, y1)
			continue
		}

		// High-precision fallback only for segments touching wide or infinite ordinates.
		a, b := s.bigAt(i), s.bigAt(i+1)
		y0, y1 := w.y(a), w.y(b)
		if y0 == y1 {
			emitLinePair(s1, s2, x1, y1)
			continue
		}
		switch curve {
		case CurveStepBefore:
			emitLinePair(s1, s2, x0, y1)
		case CurveStepAfter:
			emitLinePair(s1, s2, x1, y0)
		case CurveStep:
			mid := (x0 + x1) / 2
			emitLinePair(s1, s2, mid, y0)
			emitLinePair(s1, s2, mid, y1)
		case CurveMonotone:
			if s.count > 2 {
				c1, c2 := monotoneControlsWide(s, i)
				w.cubicBig(x0, x1, a, c1, c2, b, s1, s2, 0)
				continue
			}
			fallthrough
		default:
			for _, end := range [2]*big.Float{a, b} {
				edge := w.clamp(end)
				if end.Cmp(big.NewFloat(edge)) != 0 {
					t := CutFraction(a, b, edge)
					emitLinePair(s1, s2, x0+float32(t)*(x1-x0), PlotY(w.rect, float32(edge)))
				}
			}
		}
		emitLinePair(s1, s2, x1, y1)
	}
}

func (w trendWindow) cubic64(x0, x1 float32, a, c1, c2, b float64, s1, s2 PathSink, depth int) {
	outside := max(a, b) <= w.min || min(a, b) >= w.max
	mid := x0 + (x1-x0)/2
	if outside || depth >= 32 || !kernelbase.IsFinite64(a) || !kernelbase.IsFinite64(b) ||
		!kernelbase.IsFinite64(c1) || !kernelbase.IsFinite64(c2) ||
		!kernelbase.IsFinite64(float64(x0)) || !kernelbase.IsFinite64(float64(x1)) || !kernelbase.IsFinite64(float64(mid)) ||
		mid == x0 || mid == x1 || math.Abs(float64(x1-x0)) <= float64(w.tolerance) {
		emitLinePair(s1, s2, x1, w.y64(b))
		return
	}
	if min(a, b) >= w.min && max(a, b) <= w.max {
		dx := (x1 - x0) / 3
		emitCubePair(s1, s2, x0+dx, w.y64(c1), x1-dx, w.y64(c2), x1, w.y64(b))
		return
	}
	ac, cc, cb := (a+c1)*0.5, (c1+c2)*0.5, (c2+b)*0.5
	left, right := (ac+cc)*0.5, (cc+cb)*0.5
	center := (left + right) * 0.5
	w.cubic64(x0, mid, a, ac, left, center, s1, s2, depth+1)
	w.cubic64(mid, x1, center, right, cb, b, s1, s2, depth+1)
}

// A monotone cubic stays between its endpoints. Keep in-window pieces as
// native cubics and discard the curvature of wholly off-screen pieces.
// Split a crossing by de Casteljau until its x uncertainty is subpixel.
func (w trendWindow) cubicBig(x0, x1 float32, a, c1, c2, b *big.Float, s1, s2 PathSink, depth int) {
	y0, _ := a.Float64()
	y1, _ := b.Float64()
	outside := max(y0, y1) <= w.min || min(y0, y1) >= w.max
	mid := x0 + (x1-x0)/2
	if outside || depth >= 32 || !kernelbase.IsFinite64(float64(x0)) || !kernelbase.IsFinite64(float64(x1)) || !kernelbase.IsFinite64(float64(mid)) ||
		mid == x0 || mid == x1 || math.Abs(float64(x1-x0)) <= float64(w.tolerance) {
		emitLinePair(s1, s2, x1, w.y(b))
		return
	}
	if min(y0, y1) >= w.min && max(y0, y1) <= w.max {
		dx := (x1 - x0) / 3
		emitCubePair(s1, s2, x0+dx, w.y(c1), x1-dx, w.y(c2), x1, w.y(b))
		return
	}
	ac, cc, cb := wideLerp(a, c1, 0.5), wideLerp(c1, c2, 0.5), wideLerp(c2, b, 0.5)
	left, right := wideLerp(ac, cc, 0.5), wideLerp(cc, cb, 0.5)
	center := wideLerp(left, right, 0.5)
	w.cubicBig(x0, mid, a, ac, left, center, s1, s2, depth+1)
	w.cubicBig(mid, x1, center, right, cb, b, s1, s2, depth+1)
}

func clipDefinedRuns(xs, ys, lows []float32, fn func(from, to int)) {
	n := min(len(xs), len(ys))
	withBase := lows != nil
	if withBase {
		n = min(n, len(lows))
	}
	from := -1
	for i := 0; i <= n; i++ {
		if i < n && kernelbase.IsFinite64(float64(xs[i])) && !math.IsNaN(float64(ys[i])) && (!withBase || !math.IsNaN(float64(lows[i]))) {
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

// ClipLinePath emits clipped line geometry into sink with subpixel-accurate
// boundary intersections for off-screen runs.
func ClipLinePath(sink PathSink, r Rect, xs, ys []float32, wide []*WideOrdinates, curve Curve, scale float32) {
	if sink == nil {
		return
	}
	w := newTrendWindow(r, scale)
	clipDefinedRuns(xs, ys, nil, func(from, to int) {
		s := clipSeries{r: r, xs: xs, ys: ys, wide: wide, from: from, count: to - from}
		w.traceRun(s, curve, sink, nil)
	})
}

// ClipAreaPaths emits clipped area fill and upper-boundary stroke paths into
// fillSink and strokeSink, returning the cropped vertical gradient interval [top, bottom].
func ClipAreaPaths(fillSink, strokeSink PathSink, r Rect, xs, ys, lows []float32, wide []*WideOrdinates, curve Curve, scale float32) (gradientTop, gradientBottom float32) {
	if lows == nil {
		ClipLinePath(strokeSink, r, xs, ys, wide, curve, scale)
		return 0, 0
	}
	w := newTrendWindow(r, scale)
	var (
		hasFast   bool
		hasWide   bool
		bottom64  float64
		top64     float64
		bottomBig *big.Float
		topBig    *big.Float
	)
	includeBig := func(v *big.Float) {
		if !hasWide {
			bottomBig, topBig, hasWide = v, v, true
			return
		}
		if v.Cmp(bottomBig) < 0 {
			bottomBig = v
		}
		if v.Cmp(topBig) > 0 {
			topBig = v
		}
	}
	includeSeries := func(s clipSeries, i int) {
		if s.isFast(i) {
			v := s.yRaw(i)
			if !hasFast {
				bottom64, top64, hasFast = v, v, true
			} else {
				bottom64 = min(bottom64, v)
				top64 = max(top64, v)
			}
			return
		}
		includeBig(s.bigAt(i))
	}

	clipDefinedRuns(xs, ys, lows, func(from, to int) {
		count := to - from
		high := clipSeries{r: r, xs: xs, ys: ys, wide: wide, from: from, count: count}
		low := clipSeries{r: r, xs: xs, ys: lows, wide: wide, useBase: true, from: from, count: count}
		w.traceRun(high, curve, fillSink, strokeSink)
		for i := range count {
			includeSeries(low, i)
			includeSeries(high, i)
		}
		if fillSink != nil {
			lowRev := clipSeries{r: r, xs: xs, ys: lows, wide: wide, useBase: true, from: from, count: count, rev: true}
			fillSink.LineTo(lowRev.x(0), lowRev.yScreen(w, 0))
			back := curve
			switch back {
			case CurveStepBefore:
				back = CurveStepAfter
			case CurveStepAfter:
				back = CurveStepBefore
			}
			w.boundaryRun(lowRev, back, fillSink, nil)
			fillSink.Close()
		}
	})

	// Gradients span the path's bounds. Cropping the path keeps the
	// corresponding interval of the original top-to-bottom ramp.
	gradientTop, gradientBottom = 0, 1
	if !hasFast && !hasWide {
		return gradientTop, gradientBottom
	}
	if !hasWide {
		if top64 != bottom64 {
			den := bottom64 - top64
			gradientTop = float32((w.clamp64(top64) - top64) / den)
			gradientBottom = float32((w.clamp64(bottom64) - top64) / den)
		}
		return gradientTop, gradientBottom
	}
	if hasFast {
		includeBig(big.NewFloat(bottom64))
		includeBig(big.NewFloat(top64))
	}
	if topBig != nil && topBig.Cmp(bottomBig) != 0 {
		gradientTop = float32(CutFraction(topBig, bottomBig, w.clamp(topBig)))
		gradientBottom = float32(CutFraction(topBig, bottomBig, w.clamp(bottomBig)))
	}
	return gradientTop, gradientBottom
}

func definedFloat32(vs ...float32) bool {
	for _, v := range vs {
		if !kernelbase.IsFinite32(v) {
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

func monotoneSlope3(x0, y0, x1, y1, x2, y2 float32) float32 {
	h0, h1 := x1-x0, x2-x1
	if h0 == 0 || h1 == 0 || (h0 > 0) != (h1 > 0) {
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

func emitCurveForward(s1, s2 PathSink, r Rect, xs, ys []float32, from, to int, curve Curve) {
	x0, y0 := PlotX(r, xs[from]), PlotY(r, ys[from])
	if s1 != nil {
		s1.MoveTo(x0, y0)
	}
	if s2 != nil {
		s2.MoveTo(x0, y0)
	}
	count := to - from
	if count < 2 {
		return
	}
	switch curve {
	case CurveMonotone:
		if count < 3 {
			for i := from + 1; i < to; i++ {
				emitLinePair(s1, s2, PlotX(r, xs[i]), PlotY(r, ys[i]))
			}
			return
		}
		x1, y1 := PlotX(r, xs[from+1]), PlotY(r, ys[from+1])
		x2, y2 := PlotX(r, xs[from+2]), PlotY(r, ys[from+2])
		m1 := monotoneSlope3(x0, y0, x1, y1, x2, y2)
		m0 := monotoneEndSlope(x0, y0, x1, y1, m1)
		dx := (x1 - x0) / 3
		emitCubePair(s1, s2, x0+dx, y0+dx*m0, x1-dx, y1-dx*m1, x1, y1)
		prevX, prevY, prevM := x1, y1, m1
		curX, curY := x2, y2
		for i := from + 2; i < to-1; i++ {
			nextX, nextY := PlotX(r, xs[i+1]), PlotY(r, ys[i+1])
			curM := monotoneSlope3(prevX, prevY, curX, curY, nextX, nextY)
			dx = (curX - prevX) / 3
			emitCubePair(s1, s2, prevX+dx, prevY+dx*prevM, curX-dx, curY-dx*curM, curX, curY)
			prevX, prevY, prevM = curX, curY, curM
			curX, curY = nextX, nextY
		}
		endM := monotoneEndSlope(prevX, prevY, curX, curY, prevM)
		dx = (curX - prevX) / 3
		emitCubePair(s1, s2, prevX+dx, prevY+dx*prevM, curX-dx, curY-dx*endM, curX, curY)
	case CurveStepAfter:
		for i := from + 1; i < to; i++ {
			x1, y1 := PlotX(r, xs[i]), PlotY(r, ys[i])
			emitLinePair(s1, s2, x1, y0)
			emitLinePair(s1, s2, x1, y1)
			x0, y0 = x1, y1
		}
	case CurveStepBefore:
		for i := from + 1; i < to; i++ {
			x1, y1 := PlotX(r, xs[i]), PlotY(r, ys[i])
			emitLinePair(s1, s2, x0, y1)
			emitLinePair(s1, s2, x1, y1)
			x0, y0 = x1, y1
		}
	case CurveStep:
		for i := from + 1; i < to; i++ {
			x1, y1 := PlotX(r, xs[i]), PlotY(r, ys[i])
			mid := (x0 + x1) / 2
			emitLinePair(s1, s2, mid, y0)
			emitLinePair(s1, s2, mid, y1)
			emitLinePair(s1, s2, x1, y1)
			x0, y0 = x1, y1
		}
	default:
		for i := from + 1; i < to; i++ {
			emitLinePair(s1, s2, PlotX(r, xs[i]), PlotY(r, ys[i]))
		}
	}
}

func emitAreaBottomReverse(sink PathSink, r Rect, xs, lo []float32, from, to int, curve Curve) {
	if lo == nil {
		y0 := PlotY(r, 0)
		sink.LineTo(PlotX(r, xs[to-1]), y0)
		if to-from > 1 {
			sink.LineTo(PlotX(r, xs[from]), y0)
		}
		return
	}
	last := to - 1
	xLast, yLast := PlotX(r, xs[last]), PlotY(r, lo[last])
	sink.LineTo(xLast, yLast)
	count := to - from
	if count < 2 {
		return
	}
	switch curve {
	case CurveMonotone:
		if count < 3 {
			for i := last - 1; i >= from; i-- {
				sink.LineTo(PlotX(r, xs[i]), PlotY(r, lo[i]))
			}
			return
		}
		xA, yA := PlotX(r, xs[last-2]), PlotY(r, lo[last-2])
		xB, yB := PlotX(r, xs[last-1]), PlotY(r, lo[last-1])
		xC, yC := xLast, yLast
		mB := monotoneSlope3(xA, yA, xB, yB, xC, yC)
		mC := monotoneEndSlope(xB, yB, xC, yC, mB)
		dx := (xC - xB) / 3
		sink.CubeTo(xC-dx, yC-dx*mC, xB+dx, yB+dx*mB, xB, yB)
		rightX, rightY, rightM := xB, yB, mB
		curX, curY := xA, yA
		for i := last - 2; i > from; i-- {
			leftX, leftY := PlotX(r, xs[i-1]), PlotY(r, lo[i-1])
			curM := monotoneSlope3(leftX, leftY, curX, curY, rightX, rightY)
			dx = (rightX - curX) / 3
			sink.CubeTo(rightX-dx, rightY-dx*rightM, curX+dx, curY+dx*curM, curX, curY)
			rightX, rightY, rightM = curX, curY, curM
			curX, curY = leftX, leftY
		}
		m0 := monotoneEndSlope(curX, curY, rightX, rightY, rightM)
		dx = (rightX - curX) / 3
		sink.CubeTo(rightX-dx, rightY-dx*rightM, curX+dx, curY+dx*m0, curX, curY)
	case CurveStepAfter:
		x1 := xLast
		for i := last; i > from; i-- {
			x0, y0 := PlotX(r, xs[i-1]), PlotY(r, lo[i-1])
			sink.LineTo(x1, y0)
			sink.LineTo(x0, y0)
			x1 = x0
		}
	case CurveStepBefore:
		y1 := yLast
		for i := last; i > from; i-- {
			x0, y0 := PlotX(r, xs[i-1]), PlotY(r, lo[i-1])
			sink.LineTo(x0, y1)
			sink.LineTo(x0, y0)
			y1 = y0
		}
	case CurveStep:
		x1, y1 := xLast, yLast
		for i := last; i > from; i-- {
			x0, y0 := PlotX(r, xs[i-1]), PlotY(r, lo[i-1])
			mid := (x0 + x1) / 2
			sink.LineTo(mid, y1)
			sink.LineTo(mid, y0)
			sink.LineTo(x0, y0)
			x1, y1 = x0, y0
		}
	default:
		for i := last - 1; i >= from; i-- {
			sink.LineTo(PlotX(r, xs[i]), PlotY(r, lo[i]))
		}
	}
}

// BuildLinePath emits an unclipped line path for normalized samples (xs, ys) in r
// directly into sink without temporary segment allocations.
func BuildLinePath(sink PathSink, r Rect, xs, ys []float32, curve Curve) {
	if sink == nil {
		return
	}
	n := min(len(xs), len(ys))
	if curve == CurveLinear {
		started := false
		for i := range n {
			x, y := xs[i], ys[i]
			if !definedFloat32(x, y) {
				started = false
				continue
			}
			px, py := r.X+r.W*x, r.Y+r.H*(1-y)
			if !started {
				sink.MoveTo(px, py)
				started = true
			} else {
				sink.LineTo(px, py)
			}
		}
		return
	}
	definedRuns(n, func(i int) bool { return definedFloat32(xs[i], ys[i]) }, func(from, to int) {
		emitCurveForward(sink, nil, r, xs, ys, from, to, curve)
	})
}

// BuildAreaAndLinePaths emits a closed area fill into fillSink and its upper
// boundary stroke into strokeSink in a single pass with zero temporary allocations.
func BuildAreaAndLinePaths(fillSink, strokeSink PathSink, r Rect, xs, lo, hi []float32, curve Curve) {
	if fillSink == nil && strokeSink == nil {
		return
	}
	n := min(len(xs), len(hi))
	if lo != nil {
		n = min(n, len(lo))
	}
	definedRuns(n, func(i int) bool {
		if lo != nil {
			return definedFloat32(xs[i], hi[i], lo[i])
		}
		return definedFloat32(xs[i], hi[i])
	}, func(from, to int) {
		emitCurveForward(fillSink, strokeSink, r, xs, hi, from, to, curve)
		if fillSink != nil {
			emitAreaBottomReverse(fillSink, r, xs, lo, from, to, curve)
			fillSink.Close()
		}
	})
}
