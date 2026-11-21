package chart

import (
	"math/big"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// clipArea closes each band along its base and retains the original gradient.
func (v *linePaintSeries) clipArea(w trendWindow, curve chart.Curve) {
	v.fill = &ui.Path{}
	var bottom, top *big.Float
	v.clippedRuns(w.rect, func(xs []float32, high, low []*big.Float) {
		w.trace(xs, high, curve, v.fill, &v.path)
		for i := range high {
			for _, y := range []*big.Float{low[i], high[i]} {
				if bottom == nil || y.Cmp(bottom) < 0 {
					bottom = y
				}
				if top == nil || y.Cmp(top) > 0 {
					top = y
				}
			}
		}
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
	})
	// MyGo spans the gradient across the path's bounds. Cropping the path
	// keeps the corresponding interval of the original top-to-bottom ramp.
	v.gradientTop, v.gradientBottom = 0, 1
	if top != nil && top.Cmp(bottom) != 0 {
		v.gradientTop = float32(cutFraction(top, bottom, w.clamp(top)))
		v.gradientBottom = float32(cutFraction(top, bottom, w.clamp(bottom)))
	}
}
