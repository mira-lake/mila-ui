package chart

import (
	"math"
	"math/big"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// A finite observation divided by a subnormal axis span can exceed even
// float64. Wide exponents are needed only for off-screen Area geometry.
// Keeping ordinates in plot fractions also lets motion mix two different axes.
type areaOrdinates struct{ high, low *big.Float }

func projectAreaPoint(x float32, high, low float64, y chart.Linear) linePaintPoint {
	p := linePaintPoint{x: x, y: y.At(high), base: y.At(low)}
	if !math.IsNaN(high) && needsWideOrdinate(p.y, p.base) {
		span := big.NewFloat(y.Hi - y.Lo)
		fraction := func(v float64) *big.Float {
			return new(big.Float).Quo(big.NewFloat(v-y.Lo), span)
		}
		p.outside = &areaOrdinates{fraction(high), fraction(low)}
	}
	return p
}

// Keep enough headroom for b-a in the ordinary float32 motion formula.
func needsWideOrdinate(y, base float32) bool {
	const limit = math.MaxFloat32 / 4
	return y < -limit || y > limit || base < -limit || base > limit
}

func (p linePaintPoint) ordinates() areaOrdinates {
	if p.outside != nil {
		return *p.outside
	}
	return areaOrdinates{big.NewFloat(float64(p.y)), big.NewFloat(float64(p.base))}
}

func areaLerp(a, b *big.Float, t float64) *big.Float {
	left := new(big.Float).Mul(a, big.NewFloat(1-t))
	right := new(big.Float).Mul(b, big.NewFloat(t))
	return left.Add(left, right)
}

func mixAreaPoint(a, b linePaintPoint, q float32) linePaintPoint {
	if q == 0 || a == b {
		return a
	}
	from, to := a.ordinates(), b.ordinates()
	high := areaLerp(from.high, to.high, float64(q))
	low := areaLerp(from.low, to.low, float64(q))
	y, _ := high.Float32()
	base, _ := low.Float32()
	p := linePaintPoint{x: a.x + (b.x-a.x)*q, y: y, base: base}
	if needsWideOrdinate(y, base) {
		p.outside = &areaOrdinates{high, low}
	}
	return p
}

type areaWindow struct {
	rect      ui.Rect
	min, max  float64
	tolerance float32
}

func (w areaWindow) clamp(y *big.Float) float64 {
	f, _ := y.Float64()
	return max(w.min, min(w.max, f))
}

func (w areaWindow) y(value *big.Float) float32 {
	return chart.Y(w.rect, float32(w.clamp(value)))
}

// clipArea rebuilds the same two cached native paths as the ordinary SDK
// branch. Close the fill along both clipped boundaries; stroke only the
// outside boundary. Rails beyond the stroke keep off-screen edges invisible.
func (v *linePaintSeries) clipArea(r ui.Rect, curve chart.Curve, scale float32) {
	pad := float64(1)
	if r.H > 0 {
		pad = max(pad, 4/float64(r.H))
	}
	w := areaWindow{r, -pad, 1 + pad, .0625 / scale}
	v.fill = &ui.Path{}
	v.path.Reset()
	var bottom, top *big.Float
	var xs []float32
	var high, low []*big.Float
	finishRun := func() {
		if len(xs) == 0 {
			return
		}
		v.fill.MoveTo(xs[0], w.y(high[0]))
		v.path.MoveTo(xs[0], w.y(high[0]))
		w.boundary(xs, high, curve, v.fill, &v.path)
		// Walking backwards reverses which end owns a step.
		slices.Reverse(xs)
		slices.Reverse(low)
		v.fill.LineTo(xs[0], w.y(low[0]))
		back := curve
		switch back {
		case chart.CurveStepBefore:
			back = chart.CurveStepAfter
		case chart.CurveStepAfter:
			back = chart.CurveStepBefore
		}
		w.boundary(xs, low, back, v.fill)
		v.fill.Close()
		xs, high, low = xs[:0], high[:0], low[:0]
	}
	for i, x := range v.xs {
		if math.IsNaN(float64(v.ys[i])) {
			finishRun()
			continue
		}
		p := linePaintPoint{y: v.ys[i], base: v.lows[i]}
		if v.wide != nil {
			p.outside = v.wide[i]
		}
		ys := p.ordinates()
		xs = append(xs, chart.X(r, x))
		high, low = append(high, ys.high), append(low, ys.low)
		for _, y := range []*big.Float{ys.low, ys.high} {
			if bottom == nil || y.Cmp(bottom) < 0 {
				bottom = y
			}
			if top == nil || y.Cmp(top) > 0 {
				top = y
			}
		}
	}
	finishRun()
	// MyGo spans the gradient across the path's bounds. Cropping the path
	// keeps the corresponding interval of the original top-to-bottom ramp.
	v.gradientTop, v.gradientBottom = 0, 1
	if top != nil && top.Cmp(bottom) != 0 {
		v.gradientTop = float32(areaFraction(top, bottom, w.clamp(top)))
		v.gradientBottom = float32(areaFraction(top, bottom, w.clamp(bottom)))
	}
}

// areaFraction locates a horizontal cut between two unclipped ordinates.
func areaFraction(a, b *big.Float, level float64) float64 {
	num := new(big.Float).Sub(big.NewFloat(level), a)
	den := new(big.Float).Sub(b, a)
	t, _ := num.Quo(num, den).Float64()
	return t
}

func (w areaWindow) boundary(xs []float32, ys []*big.Float, curve chart.Curve, paths ...*ui.Path) {
	line := func(x, y float32) {
		for _, p := range paths {
			p.LineTo(x, y)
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
		case chart.CurveStepBefore:
			line(x0, y1)
		case chart.CurveStepAfter:
			line(x1, y0)
		case chart.CurveStep:
			mid := (x0 + x1) / 2
			line(mid, y0)
			line(mid, y1)
		case chart.CurveMonotone:
			if len(xs) > 2 {
				c1, c2 := areaControls(xs, ys, i)
				w.cubic(x0, x1, a, c1, c2, b, paths)
				continue
			}
			fallthrough
		default:
			for _, end := range []*big.Float{a, b} {
				edge := w.clamp(end)
				if end.Cmp(big.NewFloat(edge)) != 0 {
					t := areaFraction(a, b, edge)
					line(x0+float32(t)*(x1-x0), chart.Y(w.rect, float32(edge)))
				}
			}
		}
		line(x1, y1)
	}
}

// Steffen's monotone tangents, as in MyGo's CurveMonotone. Divide each
// tangent by this segment's secant: the result is bounded between 0 and 2,
// even when the neighboring secant is many orders of magnitude larger.
func areaControls(xs []float32, ys []*big.Float, i int) (*big.Float, *big.Float) {
	delta := new(big.Float).Sub(ys[i+1], ys[i])
	dx := float64(xs[i+1] - xs[i])
	tangent := func(j int) float64 {
		h := float64(xs[j+1] - xs[j])
		if h == 0 || dx == 0 {
			return 0
		}
		other := new(big.Float).Sub(ys[j+1], ys[j])
		ratio, _ := other.Quo(other, delta).Float64()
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
	return areaLerp(ys[i], ys[i+1], left/3), areaLerp(ys[i+1], ys[i], right/3)
}

// A monotone cubic stays between its endpoints. Keep in-window pieces as
// native cubics and discard the curvature of wholly off-screen pieces.
// Split a crossing by de Casteljau until its x uncertainty is subpixel.
func (w areaWindow) cubic(x0, x1 float32, a, c1, c2, b *big.Float, paths []*ui.Path) {
	y0, _ := a.Float64()
	y1, _ := b.Float64()
	outside := max(y0, y1) <= w.min || min(y0, y1) >= w.max
	mid := x0 + (x1-x0)/2
	if outside || mid == x0 || mid == x1 || math.Abs(float64(x1-x0)) <= float64(w.tolerance) {
		for _, p := range paths {
			p.LineTo(x1, w.y(b))
		}
		return
	}
	if min(y0, y1) >= w.min && max(y0, y1) <= w.max {
		dx := (x1 - x0) / 3
		for _, p := range paths {
			p.CubeTo(x0+dx, w.y(c1), x1-dx, w.y(c2), x1, w.y(b))
		}
		return
	}
	ac, cc, cb := areaLerp(a, c1, .5), areaLerp(c1, c2, .5), areaLerp(c2, b, .5)
	left, right := areaLerp(ac, cc, .5), areaLerp(cc, cb, .5)
	center := areaLerp(left, right, .5)
	w.cubic(x0, mid, a, ac, left, center, paths)
	w.cubic(mid, x1, center, right, cb, b, paths)
}
