package chartcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// FontKey identifies the typography parameters that affect measured tick widths.
type FontKey struct {
	Family   string
	Size     float32
	Features string
	Lang     string
}

// AxisMeasureKey uniquely identifies cached tick label measurements for one axis. Owner must be comparable.
type AxisMeasureKey struct {
	Owner      any
	LabelRev   uint64
	GeomRev    uint64
	Font       FontKey
	Horizontal bool
}

const (
	maxAxisLabelCacheEntries = 1024
	eagerTrendXMeasureLimit  = 16
)

// AxisFitState retains measured tick widths and thinned tick slices across frames
// so resize and hover passes avoid redundant text measurement.
type AxisFitState struct {
	MeasureKey      AxisMeasureKey
	NumericTicks    []Tick
	Widths          []float32
	MaxW            float32
	FittedW         float32
	Fitted          []Tick
	FittedGen       uint64
	fittedRegular   bool
	trendPointCount int

	invalidMeasure bool
	labelFont      FontKey
	labelCache     map[string]float32

	vertFont   FontKey
	vertLineH  float32
	vertKey    AxisMeasureKey
	vertH      float32
	vertCount  int
	vertFitted []Tick
	vertGen    uint64
}

// Reset discards cached label measurements and fitted ticks.
func (f *AxisFitState) Reset() {
	*f = AxisFitState{FittedW: -1, vertH: -1, FittedGen: f.FittedGen + 1, vertGen: f.vertGen + 1}
}

func (f *AxisFitState) measureLabel(font FontKey, label string, measure func(string) float32) float32 {
	if f.labelFont != font {
		if len(f.labelCache) > 0 {
			clear(f.labelCache)
		}
		f.labelFont = font
	}
	if w, ok := f.labelCache[label]; ok {
		return w
	}
	var w float32
	if measure != nil {
		w = measure(label)
	}
	if measure == nil || !kernelbase.IsFinite32(w) || w < 0 {
		f.invalidMeasure = true
		return 0
	}
	if f.labelCache == nil {
		f.labelCache = make(map[string]float32, 32)
	} else if len(f.labelCache) >= maxAxisLabelCacheEntries {
		clear(f.labelCache)
	}
	f.labelCache[label] = w
	return w
}

// NeedsCategoriesMeasure reports whether FitCategories would call measure for key and tickCount.
func (f *AxisFitState) NeedsCategoriesMeasure(key AxisMeasureKey, tickCount int) bool {
	return tickCount > 1 && (f.invalidMeasure || f.trendPointCount != 0 || f.NumericTicks != nil || f.MeasureKey != key || len(f.Widths) != tickCount)
}

// NeedsNumericBottomMeasure reports whether FitNumericBottom would call measure for key and ticks.
func (f *AxisFitState) NeedsNumericBottomMeasure(key AxisMeasureKey, ticks []Tick) bool {
	return len(ticks) > 1 && (f.invalidMeasure || f.MeasureKey != key || !ticksEqualExact(f.NumericTicks, ticks) || len(f.Widths) != len(ticks))
}

// NeedsTrendXFit reports whether FitTrendX needs to recompute ticks for key, pointCount, regular, and plotW.
func (f *AxisFitState) NeedsTrendXFit(key AxisMeasureKey, pointCount int, regular bool, plotW float32) bool {
	return pointCount > 1 && (f.invalidMeasure || f.MeasureKey != key || f.trendPointCount != pointCount || f.fittedRegular != regular || f.FittedW != plotW || f.Fitted == nil)
}

// FitCategories measures category ticks on key changes and returns the thinned
// tick slice fitting plotW along with the immutable width snapshot.
func (f *AxisFitState) FitCategories(key AxisMeasureKey, ticks []Tick, plotW float32, measure func(string) float32) ([]Tick, []float32) {
	return f.fitTickAxis(key, ticks, plotW, measure, false)
}

// FitVerticalCategories thins vertical category ticks for horizontal bar charts
// using the cached single-line label height so labels never overlap vertically.
func (f *AxisFitState) FitVerticalCategories(key AxisMeasureKey, ticks []Tick, plotH float32, measureLineH func() float32) ([]Tick, uint64) {
	if len(ticks) <= 1 {
		if f.vertKey != key || !SameTickSlice(f.vertFitted, ticks) || f.vertH != plotH {
			f.vertGen++
		}
		f.vertKey, f.vertH, f.vertCount, f.vertFitted = key, plotH, len(ticks), ticks
		return ticks, f.vertGen
	}
	if f.vertFont != key.Font || f.vertLineH <= 0 {
		var h float32
		if measureLineH != nil {
			h = measureLineH()
		}
		if !kernelbase.PosFinite32(h) {
			f.vertLineH = 0
			f.vertGen++
			return SelectVerticalCategoryTicks(ticks, max(key.Font.Size*1.2, 12), plotH), f.vertGen
		}
		f.vertFont = key.Font
		f.vertLineH = h
		f.vertH = -1
	}
	if f.vertKey == key && f.vertCount == len(ticks) && f.vertH == plotH && f.vertFitted != nil {
		return f.vertFitted, f.vertGen
	}
	f.vertKey = key
	f.vertCount = len(ticks)
	f.vertH = plotH
	f.vertFitted = SelectVerticalCategoryTicks(ticks, f.vertLineH, plotH)
	f.vertGen++
	return f.vertFitted, f.vertGen
}

// FitNumericBottom measures horizontal numeric value ticks and thins them to fit plotW.
func (f *AxisFitState) FitNumericBottom(key AxisMeasureKey, ticks []Tick, plotW float32, measure func(string) float32) ([]Tick, []float32) {
	return f.fitTickAxis(key, ticks, plotW, measure, true)
}

func (f *AxisFitState) fitTickAxis(key AxisMeasureKey, ticks []Tick, plotW float32, measure func(string) float32, numeric bool) ([]Tick, []float32) {
	if len(ticks) <= 1 {
		f.trendPointCount = 0
		if f.MeasureKey != key || !SameTickSlice(f.Fitted, ticks) || f.FittedW != plotW {
			f.FittedGen++
		}
		f.MeasureKey, f.NumericTicks, f.Widths, f.MaxW, f.FittedW, f.Fitted = key, nil, nil, 0, plotW, ticks
		return ticks, nil
	}
	needsMeasure := f.NeedsCategoriesMeasure(key, len(ticks))
	if numeric {
		needsMeasure = f.NeedsNumericBottomMeasure(key, ticks)
	}
	if needsMeasure {
		f.invalidMeasure = false
		f.trendPointCount = 0
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(ticks))
		maxW := float32(0)
		for i, tick := range ticks {
			w := f.measureLabel(key.Font, tick.Label, measure)
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.MeasureKey = key
		if numeric {
			f.NumericTicks = cloneTicks(ticks)
		} else {
			f.NumericTicks = nil
		}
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
	n := len(points)
	if n == 0 {
		f.Reset()
		return nil, nil, 0
	}
	if len(xs) < n {
		f.Reset()
		return SelectTrendXTicks(points, xs, nil, 0, regular, plotW), nil, 0
	}
	if n == 1 {
		out := []Tick{{At: xs[0], Label: points[0].Label}}
		if f.MeasureKey != key || !SameTickSlice(f.Fitted, out) || f.FittedW != plotW {
			f.FittedGen++
		}
		f.MeasureKey, f.NumericTicks, f.Widths, f.MaxW, f.FittedW, f.Fitted = key, nil, nil, 0, plotW, out
		f.fittedRegular, f.trendPointCount = regular, 1
		return out, nil, 0
	}
	if !f.NeedsTrendXFit(key, n, regular, plotW) {
		return f.Fitted, f.Widths, f.MaxW
	}
	if n <= eagerTrendXMeasureLimit {
		if f.invalidMeasure || f.trendPointCount != n || f.MeasureKey != key || len(f.Widths) != n {
			f.invalidMeasure = false
			// Allocate a fresh slice so any Draw callback from an earlier pass keeps
			// its own immutable measurement snapshot.
			widths := make([]float32, n)
			maxW := float32(0)
			for i, p := range points {
				w := f.measureLabel(key.Font, p.Label, measure)
				widths[i] = w
				maxW = max(maxW, w)
			}
			f.MeasureKey = key
			f.NumericTicks = nil
			f.Widths = widths
			f.MaxW = maxW
			f.FittedW = -1
		}
		f.Fitted = SelectTrendXTicks(points, xs, f.Widths, f.MaxW, regular, plotW)
		f.FittedW = plotW
		f.fittedRegular = regular
		f.trendPointCount = n
		f.FittedGen++
		return f.Fitted, f.Widths, f.MaxW
	}
	f.invalidMeasure = false
	fitted, maxW := selectTrendXTicksLazy(points, xs, regular, plotW, func(label string) float32 {
		return f.measureLabel(key.Font, label, measure)
	})
	f.MeasureKey = key
	f.NumericTicks = nil
	f.Widths = nil
	f.MaxW = maxW
	f.Fitted = fitted
	f.FittedW = plotW
	f.fittedRegular = regular
	f.trendPointCount = n
	f.FittedGen++
	return f.Fitted, nil, f.MaxW
}

// SelectVerticalCategoryTicks picks the smallest uniform stride across vertical
// category ticks so no two retained single-line labels overlap within plotH.
func SelectVerticalCategoryTicks(ticks []Tick, lineH, plotH float32) []Tick {
	n := len(ticks)
	if n <= 1 || !kernelbase.PosFinite32(plotH) || !kernelbase.PosFinite32(lineH) {
		return ticks
	}
	const minGap = float32(2)
	need := lineH + minGap
	for step := 1; step < n; step++ {
		fits := true
		for i := step; i < n; i += step {
			prev := i - step
			dist := kernelbase.Abs32(ticks[i].At-ticks[prev].At) * plotH
			if !(dist >= need) {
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
	if dx <= 0 || !kernelbase.IsFinite64(dx) {
		return false
	}
	tol := 1e-6 * math.Abs(dx)
	for i := 2; i < len(points); i++ {
		step := points[i].X - points[i-1].X
		if !kernelbase.IsFinite64(step) || math.Abs(step-dx) > tol {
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
	useSpan := hiX > loX && kernelbase.IsFinite64(span)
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
	if !kernelbase.PosFinite32(plotW) {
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
		if unitPx <= 0 || !kernelbase.IsFinite64(ratio) || ratio >= float64(last) {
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
		step := regularStride(last, baseStep)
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

func selectTrendXTicksLazy(points []TrendPoint, xs []float32, regular bool, plotW float32, measure func(string) float32) ([]Tick, float32) {
	n := len(points)
	if n == 0 {
		return nil, 0
	}
	if n == 1 || len(xs) < n {
		if len(xs) == 0 {
			return []Tick{{At: 0.5, Label: points[0].Label}}, 0
		}
		return []Tick{{At: xs[0], Label: points[0].Label}}, 0
	}
	if !kernelbase.PosFinite32(plotW) {
		plotW = 600
	}
	const minGap = float32(6)
	last := n - 1
	spanPx := (xs[last] - xs[0]) * plotW
	w0 := max(float32(0), measure(points[0].Label))
	wLast := max(float32(0), measure(points[last].Label))
	maxW := max(w0, wLast)
	endNeed := (w0+wLast)/2 + minGap

	if regular && n >= 3 {
		if spanPx <= 0 || math.IsNaN(float64(spanPx)) {
			return []Tick{{At: xs[0], Label: points[0].Label}}, maxW
		}
		unitPx := spanPx / float32(last)
		densityStep := max(1, (last+7)/8)
		baseStep := densityStep
		for {
			minPitch := max(maxW+minGap, 28)
			ratio := float64(minPitch / unitPx)
			var minStep int
			if unitPx <= 0 || !kernelbase.IsFinite64(ratio) || ratio >= float64(last) {
				minStep = last
			} else {
				minStep = max(1, int(math.Ceil(ratio)))
			}
			baseStep = max(baseStep, minStep)
			if baseStep >= last {
				if spanPx < endNeed {
					return []Tick{{At: xs[0], Label: points[0].Label}}, maxW
				}
				return []Tick{
					{At: xs[0], Label: points[0].Label},
					{At: xs[last], Label: points[last].Label},
				}, maxW
			}
			step := regularStride(last, baseStep)
			// Measure only candidate ticks for this stride and verify pairwise clearance.
			localMaxW := maxW
			prevIdx := 0
			prevW := w0
			fits := true
			for i := step; i < n; i += step {
				wi := max(float32(0), measure(points[i].Label))
				if wi > localMaxW {
					localMaxW = wi
				}
				if (xs[i]-xs[prevIdx])*plotW < (prevW+wi)/2+minGap {
					fits = false
				}
				prevIdx, prevW = i, wi
			}
			if localMaxW > maxW {
				maxW = localMaxW
				if !fits || max(maxW+minGap, 28) > float32(step)*unitPx {
					continue
				}
			}
			if !fits {
				baseStep = step + 1
				continue
			}
			out := make([]Tick, 0, last/step+1)
			for i := 0; i < n; i += step {
				out = append(out, Tick{At: xs[i], Label: points[i].Label})
			}
			return out, maxW
		}
	}

	// Irregular X: skip indices below the geometric lower bound via binary search,
	// measuring only candidate points that can potentially clear the previous and last tick.
	out := []Tick{{At: xs[0], Label: points[0].Label}}
	lastIdx := 0
	lastW := w0
	endFloorX := xs[last] - (wLast/2+minGap)/plotW
	// Limit shaping in dense clusters to one candidate per screen pixel.
	bucketEnd := float32(0)
	i := 1
	for i < last {
		minX := max(bucketEnd, xs[lastIdx]+(lastW/2+minGap)/plotW)
		if xs[i] < minX {
			// Binary search for the first index >= i with xs[j] >= minX.
			lo, hi := i, last
			for lo < hi {
				mid := int(uint(lo+hi) >> 1)
				if xs[mid] < minX {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			i = lo
			if i >= last {
				break
			}
		}
		if xs[i] > endFloorX {
			break
		}
		bucketEnd = xs[i] + 1/plotW
		wi := max(float32(0), measure(points[i].Label))
		if wi > maxW {
			maxW = wi
		}
		needPrev := (lastW+wi)/2 + minGap
		needEnd := (wi+wLast)/2 + minGap
		if (xs[i]-xs[lastIdx])*plotW >= needPrev && (xs[last]-xs[i])*plotW >= needEnd {
			out = append(out, Tick{At: xs[i], Label: points[i].Label})
			lastIdx = i
			lastW = wi
		}
		i++
	}
	if (xs[last]-xs[lastIdx])*plotW >= (lastW+wLast)/2+minGap {
		out = append(out, Tick{At: xs[last], Label: points[last].Label})
	}
	return out, maxW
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

func ticksEqualExact(a, b []Tick) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func cloneTicks(ticks []Tick) []Tick {
	if ticks == nil {
		return nil
	}
	out := make([]Tick, len(ticks))
	copy(out, ticks)
	return out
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

// Density already caps the interval count at eight. Search counts in
// descending order to find the smallest admissible divisor of last.
func regularStride(last, base int) int {
	limit := base + max(2, base/2)
	for count := last / base; count >= 3; count-- {
		if last%count == 0 && last/count <= limit {
			return last / count
		}
	}
	return base
}
