package chart

import (
	"math"
	"math/big"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// A legal observation divided by a subnormal axis span can exceed float64.
// Keep off-screen geometry in plot fractions so it can move between axes.
// A Line has only y. Area also has the base of its band.
type wideOrdinates struct{ y, base *big.Float }

func projectTrendPoint(x float32, value float64, base *float64, scale chart.Linear) linePaintPoint {
	p := linePaintPoint{x: x, y: scale.At(value)}
	if base != nil {
		p.base = scale.At(*base)
	}
	if !math.IsNaN(value) && needsWideOrdinate(p.y, p.base) {
		span := big.NewFloat(scale.Hi - scale.Lo)
		fraction := func(v float64) *big.Float {
			return new(big.Float).Quo(big.NewFloat(v-scale.Lo), span)
		}
		p.outside = &wideOrdinates{y: fraction(value)}
		if base != nil {
			p.outside.base = fraction(*base)
		}
	}
	return p
}

// Keep enough headroom for b-a in the ordinary float32 motion formula.
func needsWideOrdinate(y, base float32) bool {
	const limit = math.MaxFloat32 / 4
	return y < -limit || y > limit || base < -limit || base > limit
}

func (p linePaintPoint) ordinates(withBase bool) wideOrdinates {
	if p.outside != nil {
		values := *p.outside
		if withBase && values.base == nil {
			values.base = big.NewFloat(float64(p.base))
		}
		return values
	}
	ys := wideOrdinates{y: big.NewFloat(float64(p.y))}
	if withBase {
		ys.base = big.NewFloat(float64(p.base))
	}
	return ys
}

func wideLerp(a, b *big.Float, t float64) *big.Float {
	left := new(big.Float).Mul(a, big.NewFloat(1-t))
	right := new(big.Float).Mul(b, big.NewFloat(t))
	return left.Add(left, right)
}

func mixWidePoint(a, b linePaintPoint, q float32, withBase bool) linePaintPoint {
	if q == 0 || a == b {
		return a
	}
	from, to := a.ordinates(withBase), b.ordinates(withBase)
	ys := wideOrdinates{y: wideLerp(from.y, to.y, float64(q))}
	p := linePaintPoint{x: a.x + (b.x-a.x)*q, base: a.base + (b.base-a.base)*q}
	p.y, _ = ys.y.Float32()
	if withBase {
		ys.base = wideLerp(from.base, to.base, float64(q))
		p.base, _ = ys.base.Float32()
	}
	if needsWideOrdinate(p.y, p.base) {
		p.outside = &ys
	}
	return p
}

type trendWindow struct {
	rect      ui.Rect
	min, max  float64
	tolerance float32
}

func (w trendWindow) clamp(y *big.Float) float64 {
	f, _ := y.Float64()
	return max(w.min, min(w.max, f))
}

func (w trendWindow) y(value *big.Float) float32 {
	return chart.Y(w.rect, float32(w.clamp(value)))
}

// clipPaths builds the current series stroke. A band also traces the same
// upper boundary into its fill and closes it along its own lower boundary.
func (v *linePaintSeries) clipPaths(r ui.Rect, curve chart.Curve, scale float32) {
	pad := float64(1)
	if r.H > 0 {
		pad = max(pad, 4/float64(r.H))
	}
	// An off-screen run can follow this margin without its stroke leaking
	// into the plot. Intersections are resolved to 1/16 of a device pixel.
	w := trendWindow{r, -pad, 1 + pad, .0625 / scale}
	v.path.Reset()
	if v.lows != nil {
		v.clipArea(w, curve)
		return
	}
	v.clippedRuns(r, func(xs []float32, ys, _ []*big.Float) {
		w.trace(xs, ys, curve, &v.path)
	})
}

// clippedRuns passes each contiguous set of observations to the path builder.
// Its scratch lasts for the callback. Only a filled band has lower ordinates.
func (v *linePaintSeries) clippedRuns(r ui.Rect, draw func([]float32, []*big.Float, []*big.Float)) {
	var xs []float32
	var ys, bases []*big.Float
	for i := 0; i <= len(v.xs); i++ {
		if i == len(v.xs) || math.IsNaN(float64(v.ys[i])) {
			if len(xs) != 0 {
				draw(xs, ys, bases)
				xs, ys, bases = xs[:0], ys[:0], bases[:0]
			}
			continue
		}
		p := linePaintPoint{y: v.ys[i]}
		if v.wide != nil {
			p.outside = v.wide[i]
		}
		if v.lows != nil {
			p.base = v.lows[i]
		}
		values := p.ordinates(v.lows != nil)
		xs = append(xs, chart.X(r, v.xs[i]))
		ys = append(ys, values.y)
		if values.base != nil {
			bases = append(bases, values.base)
		}
	}
}

func (w trendWindow) trace(xs []float32, ys []*big.Float, curve chart.Curve, paths ...*ui.Path) {
	for _, p := range paths {
		p.MoveTo(xs[0], w.y(ys[0]))
	}
	w.boundary(xs, ys, curve, paths...)
}

// cutFraction locates a horizontal cut between two unclipped ordinates.
func cutFraction(a, b *big.Float, level float64) float64 {
	num := new(big.Float).Sub(big.NewFloat(level), a)
	den := new(big.Float).Sub(b, a)
	t, _ := num.Quo(num, den).Float64()
	return t
}

func (w trendWindow) boundary(xs []float32, ys []*big.Float, curve chart.Curve, paths ...*ui.Path) {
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
				c1, c2 := monotoneControls(xs, ys, i)
				w.cubic(x0, x1, a, c1, c2, b, paths)
				continue
			}
			fallthrough
		default:
			for _, end := range []*big.Float{a, b} {
				edge := w.clamp(end)
				if end.Cmp(big.NewFloat(edge)) != 0 {
					t := cutFraction(a, b, edge)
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
func monotoneControls(xs []float32, ys []*big.Float, i int) (*big.Float, *big.Float) {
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
	return wideLerp(ys[i], ys[i+1], left/3), wideLerp(ys[i+1], ys[i], right/3)
}

// A monotone cubic stays between its endpoints. Keep in-window pieces as
// native cubics and discard the curvature of wholly off-screen pieces.
// Split a crossing by de Casteljau until its x uncertainty is subpixel.
func (w trendWindow) cubic(x0, x1 float32, a, c1, c2, b *big.Float, paths []*ui.Path) {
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
	ac, cc, cb := wideLerp(a, c1, .5), wideLerp(c1, c2, .5), wideLerp(c2, b, .5)
	left, right := wideLerp(ac, cc, .5), wideLerp(cc, cb, .5)
	center := wideLerp(left, right, .5)
	w.cubic(x0, mid, a, ac, left, center, paths)
	w.cubic(mid, x1, center, right, cb, b, paths)
}
