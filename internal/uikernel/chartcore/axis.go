package chartcore

import (
	"math"
	"slices"
)

// FontKey identifies the typography parameters that affect measured tick widths.
type FontKey struct {
	Family   string
	Size     float32
	Features string
	Lang     string
}

// AxisMeasureKey uniquely identifies cached tick label measurements for one axis.
type AxisMeasureKey struct {
	Owner      any
	LabelRev   uint64
	Font       FontKey
	Horizontal bool
}

// AxisFitState retains measured tick widths and thinned tick slices across frames
// so resize and hover passes avoid redundant text measurement.
type AxisFitState struct {
	PlotW        float32
	WinW         float32
	PlotHoriz    bool
	MeasureKey   AxisMeasureKey
	NumericTicks []Tick
	Widths       []float32
	MaxW         float32
	FittedW      float32
	Fitted       []Tick
	FittedGen    uint64
}

// Reset discards cached label measurements and fitted ticks.
func (f *AxisFitState) Reset() {
	f.MeasureKey = AxisMeasureKey{}
	f.NumericTicks = nil
	f.Widths = nil
	f.MaxW = 0
	f.FittedW = -1
	f.Fitted = nil
	f.FittedGen++
}

// NeedsCategoriesMeasure reports whether FitCategories would call measure for key and tickCount.
func (f *AxisFitState) NeedsCategoriesMeasure(key AxisMeasureKey, tickCount int) bool {
	return tickCount > 1 && (f.MeasureKey != key || len(f.Widths) != tickCount)
}

// NeedsNumericBottomMeasure reports whether FitNumericBottom would call measure for key and ticks.
func (f *AxisFitState) NeedsNumericBottomMeasure(key AxisMeasureKey, ticks []Tick) bool {
	return len(ticks) > 1 && (f.MeasureKey != key || !slices.Equal(f.NumericTicks, ticks) || len(f.Widths) != len(ticks))
}

// NeedsTrendXMeasure reports whether FitTrendX would call measure for key and pointCount.
func (f *AxisFitState) NeedsTrendXMeasure(key AxisMeasureKey, pointCount int) bool {
	return pointCount > 1 && (f.MeasureKey != key || len(f.Widths) != pointCount)
}

// EstimatedWidth predicts the plot width before the current frame's layout settles.
func (f *AxisFitState) EstimatedWidth(winW, rootW float32, horizontal bool) float32 {
	if f.PlotW > 0 && f.WinW == winW && f.PlotHoriz == horizontal {
		return f.PlotW
	}
	w := rootW
	if w <= 0 || f.WinW != winW {
		w = winW
	}
	if w <= 0 {
		return 600
	}
	leftEstimate := float32(40)
	if horizontal {
		leftEstimate = 108
	}
	return max(float32(60), w-leftEstimate)
}

// FitCategories measures category ticks on key changes and returns the thinned
// tick slice fitting plotW along with the immutable width snapshot.
func (f *AxisFitState) FitCategories(key AxisMeasureKey, ticks []Tick, plotW float32, measure func(string) float32) ([]Tick, []float32) {
	if len(ticks) <= 1 {
		if f.MeasureKey != key || !SameTickSlice(f.Fitted, ticks) || f.FittedW != plotW {
			f.FittedGen++
		}
		f.MeasureKey, f.NumericTicks, f.Widths, f.MaxW, f.FittedW, f.Fitted = key, nil, nil, 0, plotW, ticks
		return ticks, nil
	}
	if f.NeedsCategoriesMeasure(key, len(ticks)) {
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(ticks))
		maxW := float32(0)
		for i, tick := range ticks {
			var w float32
			if measure != nil {
				w = measure(tick.Label)
			}
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.MeasureKey = key
		f.NumericTicks = nil
		f.Widths = widths
		f.MaxW = maxW
		f.FittedW = -1
	}
	if f.FittedW == plotW && f.Fitted != nil {
		return f.Fitted, f.Widths
	}
	f.Fitted = SelectCategoryTicks(ticks, f.Widths, plotW)
	f.FittedW = plotW
	f.FittedGen++
	return f.Fitted, f.Widths
}

// FitNumericBottom measures horizontal numeric value ticks and thins them to fit plotW.
func (f *AxisFitState) FitNumericBottom(key AxisMeasureKey, ticks []Tick, plotW float32, measure func(string) float32) ([]Tick, []float32) {
	if len(ticks) <= 1 {
		if f.MeasureKey != key || !SameTickSlice(f.Fitted, ticks) || f.FittedW != plotW {
			f.FittedGen++
		}
		f.MeasureKey, f.NumericTicks, f.Widths, f.MaxW, f.FittedW, f.Fitted = key, nil, nil, 0, plotW, ticks
		return ticks, nil
	}
	if f.NeedsNumericBottomMeasure(key, ticks) {
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(ticks))
		maxW := float32(0)
		for i, tick := range ticks {
			var w float32
			if measure != nil {
				w = measure(tick.Label)
			}
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.MeasureKey = key
		f.NumericTicks = slices.Clone(ticks)
		f.Widths = widths
		f.MaxW = maxW
		f.FittedW = -1
	}
	if f.FittedW == plotW && f.Fitted != nil {
		return f.Fitted, f.Widths
	}
	f.Fitted = SelectCategoryTicks(ticks, f.Widths, plotW)
	f.FittedW = plotW
	f.FittedGen++
	return f.Fitted, f.Widths
}

// FitTrendX measures trend point labels and chooses non-overlapping bottom-axis ticks.
func (f *AxisFitState) FitTrendX(key AxisMeasureKey, points []TrendPoint, xs []float32, regular bool, plotW float32, measure func(string) float32) ([]Tick, []float32, float32) {
	if len(points) == 0 {
		f.Reset()
		return nil, nil, 0
	}
	if len(points) == 1 {
		out := []Tick{{At: xs[0], Label: points[0].Label}}
		if f.MeasureKey != key || !SameTickSlice(f.Fitted, out) || f.FittedW != plotW {
			f.FittedGen++
		}
		f.MeasureKey, f.NumericTicks, f.Widths, f.MaxW, f.FittedW, f.Fitted = key, nil, nil, 0, plotW, out
		return out, nil, 0
	}
	if f.NeedsTrendXMeasure(key, len(points)) {
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(points))
		maxW := float32(0)
		for i, p := range points {
			var w float32
			if measure != nil {
				w = measure(p.Label)
			}
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.MeasureKey = key
		f.NumericTicks = nil
		f.Widths = widths
		f.MaxW = maxW
		f.FittedW = -1
	}
	if f.FittedW == plotW && f.Fitted != nil {
		return f.Fitted, f.Widths, f.MaxW
	}
	f.Fitted = SelectTrendXTicks(points, xs, f.Widths, f.MaxW, regular, plotW)
	f.FittedW = plotW
	f.FittedGen++
	return f.Fitted, f.Widths, f.MaxW
}

// ObservePlotWidth records an observed paint rect width and reports whether the
// rendered tick selection differs from what the actual width would choose.
func (f *AxisFitState) ObservePlotWidth(r Rect, winW float32, horizontal bool, rendered []Tick, next func(float32) []Tick) bool {
	if r.W <= 0 {
		return false
	}
	if f.PlotW == r.W && f.WinW == winW && f.PlotHoriz == horizontal {
		return false
	}
	f.PlotW, f.WinW, f.PlotHoriz = r.W, winW, horizontal
	return !SameTickSlice(rendered, next(r.W))
}

// SelectCategoryTicks picks the smallest uniform stride across ticks so no two
// retained labels collide within plotW.
func SelectCategoryTicks(ticks []Tick, widths []float32, plotW float32) []Tick {
	n := len(ticks)
	if n <= 1 || plotW <= 0 || len(widths) < n {
		return ticks
	}
	const minGap = float32(8)
	for step := 1; step < n; step++ {
		fits := true
		for i := step; i < n; i += step {
			prev := i - step
			need := (widths[prev]+widths[i])/2 + minGap
			// Inverted comparison rejects NaN widths or tick positions instead of treating them as fitting.
			if !((ticks[i].At-ticks[prev].At)*plotW >= need) {
				fits = false
				break
			}
		}
		if fits {
			if step == 1 {
				return ticks
			}
			out := make([]Tick, 0, (n+step-1)/step)
			for i := 0; i < n; i += step {
				out = append(out, ticks[i])
			}
			return out
		}
	}
	return ticks[:1]
}

// IsRegularX reports whether points have uniform positive X spacing within relative tolerance.
func IsRegularX(points []TrendPoint) bool {
	if len(points) < 3 {
		return true
	}
	dx := points[1].X - points[0].X
	if dx <= 0 || !IsFinite(dx) {
		return false
	}
	tol := 1e-6 * math.Abs(dx)
	for i := 2; i < len(points); i++ {
		step := points[i].X - points[i-1].X
		if !IsFinite(step) || math.Abs(step-dx) > tol {
			return false
		}
	}
	return true
}

// LineXPositions computes normalized horizontal positions in [0.025, 0.975] for points.
func LineXPositions(points []TrendPoint) []float32 {
	return LineXPositionsInto(nil, points)
}

// LineXPositionsInto populates dst[:0] with normalized horizontal positions for points.
func LineXPositionsInto(dst []float32, points []TrendPoint) []float32 {
	n := len(points)
	dst = ResizeSlice(dst, n)
	if n == 0 {
		return dst
	}
	loX, hiX := points[0].X, points[n-1].X
	span := hiX - loX
	useSpan := hiX > loX && IsFinite(span)
	for i, point := range points {
		dst[i] = 0.5
		if useSpan {
			dst[i] = 0.025 + 0.95*float32((point.X-loX)/span)
		}
	}
	return dst
}

// SelectTrendXTicks chooses legible X-axis ticks for regular or irregular trend series.
func SelectTrendXTicks(points []TrendPoint, xs []float32, widths []float32, maxW float32, regular bool, plotW float32) []Tick {
	n := len(points)
	if n == 0 {
		return nil
	}
	if n == 1 || len(xs) < n || len(widths) < n {
		if len(xs) == 0 {
			return []Tick{{At: 0.5, Label: points[0].Label}}
		}
		return []Tick{{At: xs[0], Label: points[0].Label}}
	}
	if plotW <= 0 || math.IsNaN(float64(plotW)) || math.IsInf(float64(plotW), 0) {
		plotW = 600
	}
	const minGap = float32(6)
	minPitch := max(maxW+minGap, 28)
	last := n - 1
	spanPx := (xs[last] - xs[0]) * plotW
	endNeed := (widths[0]+widths[last])/2 + minGap
	if regular && n >= 3 {
		if spanPx <= 0 || math.IsNaN(float64(spanPx)) {
			return []Tick{{At: xs[0], Label: points[0].Label}}
		}
		unitPx := spanPx / float32(last)
		ratio := float64(minPitch / unitPx)
		var minStep int
		if unitPx <= 0 || !IsFinite(ratio) || ratio >= float64(last) {
			minStep = last
		} else {
			minStep = max(1, int(math.Ceil(ratio)))
		}
		densityStep := max(1, (last+7)/8)
		baseStep := max(minStep, densityStep)
		if baseStep >= last {
			if spanPx < endNeed {
				return []Tick{{At: xs[0], Label: points[0].Label}}
			}
			return []Tick{
				{At: xs[0], Label: points[0].Label},
				{At: xs[last], Label: points[last].Label},
			}
		}
		step := baseStep
		maxSearch := min(last-1, baseStep+max(2, baseStep/2))
		for d := baseStep; d <= maxSearch; d++ {
			if last%d == 0 && last/d >= 3 {
				step = d
				break
			}
		}
		out := make([]Tick, 0, last/step+1)
		for i := 0; i < n; i += step {
			out = append(out, Tick{At: xs[i], Label: points[i].Label})
		}
		return out
	}
	out := []Tick{{At: xs[0], Label: points[0].Label}}
	lastIdx := 0
	for i := 1; i < n-1; i++ {
		needPrev := (widths[lastIdx]+widths[i])/2 + minGap
		needEnd := (widths[i]+widths[last])/2 + minGap
		if (xs[i]-xs[lastIdx])*plotW >= needPrev && (xs[last]-xs[i])*plotW >= needEnd {
			out = append(out, Tick{At: xs[i], Label: points[i].Label})
			lastIdx = i
		}
	}
	if (xs[last]-xs[lastIdx])*plotW >= (widths[lastIdx]+widths[last])/2+minGap {
		out = append(out, Tick{At: xs[last], Label: points[last].Label})
	}
	return out
}

// SameTickSlice reports whether a and b have matching tick positions and labels.
func SameTickSlice(a, b []Tick) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].At != b[i].At || a[i].Label != b[i].Label {
			return false
		}
	}
	return true
}

// PaletteIndex maps an arbitrary signed slot index onto [0, paletteLen).
func PaletteIndex(slot, paletteLen int) int {
	if paletteLen <= 0 {
		return 0
	}
	idx := slot % paletteLen
	if idx < 0 {
		idx += paletteLen
	}
	return idx
}
