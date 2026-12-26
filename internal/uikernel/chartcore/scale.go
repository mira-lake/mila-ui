package chartcore

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// MaxDrawableValue bounds observation magnitudes so sums, differences, and
// padded domains stay finite across float64 scale computations.
const MaxDrawableValue = math.MaxFloat64 / 8

// MinTickSpan is the smallest linear domain span for which decimal reciprocal
// tick generation is attempted before falling back to endpoint ticks.
const MinTickSpan = 4 * 0x1p-1022

const maxGeneratedTicks = 4096

// Rect is an axis-aligned rectangle in device-independent coordinates.
type Rect = kernelbase.Rect

// Point2D is a two-dimensional coordinate in device-independent pixels.
type Point2D struct {
	X, Y float32
}

// Span is a normalized stretch along one plot axis, where 0 is the start
// (left or bottom) and 1 is the end (right or top).
type Span struct {
	Lo, Hi float32
}

// Mid returns the midpoint of the span.
func (s Span) Mid() float32 {
	return (s.Lo + s.Hi) / 2
}

// Range is an explicit finite increasing numeric domain.
type Range struct {
	Min, Max float64
}

// Tick is one labeled mark along a numeric or categorical axis.
type Tick struct {
	At    float32
	Value float64
	Label string
}

// Curve selects how adjacent defined points are connected in line and area paths.
type Curve uint8

const (
	// CurveLinear connects adjacent points with straight segments.
	CurveLinear Curve = iota
	// CurveMonotone connects points with a monotone cubic spline without overshoot.
	CurveMonotone
	// CurveStepAfter holds each value horizontally until the next point.
	CurveStepAfter
	// CurveStepBefore transitions vertically at the preceding point.
	CurveStepBefore
	// CurveStep transitions halfway between consecutive points.
	CurveStep
)

// Align specifies horizontal or vertical anchor alignment for floating overlays.
type Align uint8

const (
	// AlignStart anchors the leading edge (left or top) at the target coordinate.
	AlignStart Align = iota
	// AlignCenter centers the overlay on the target coordinate.
	AlignCenter
	// AlignEnd anchors the trailing edge (right or bottom) at the target coordinate.
	AlignEnd
)

// Segment is a stacked interval from Lo to Hi in data units.
type Segment struct {
	Lo, Hi float64
}

// Stacking selects how multiple series are piled at each observation index.
type Stacking uint8

const (
	// StackingStandard piles positive values up from zero and negative values down.
	StackingStandard Stacking = iota
	// StackingNormalized piles values as shares of the sum of absolute magnitudes.
	StackingNormalized
	// StackingCenter piles values symmetrically around zero.
	StackingCenter
)

// Slice is one angular sector of a pie or donut in clockwise radians from twelve o'clock.
type Slice struct {
	Start, End, Pad float64
}

// ValueExtent tracks the observed minimum and maximum finite values.
type ValueExtent struct {
	Lo, Hi float64
	Known  bool
}

// Include updates the extent with v when v is finite.
func (e *ValueExtent) Include(v float64) {
	if !kernelbase.IsFinite64(v) {
		return
	}
	if !e.Known {
		e.Lo, e.Hi, e.Known = v, v, true
		return
	}
	e.Lo, e.Hi = min(e.Lo, v), max(e.Hi, v)
}

// SameValue compares two float64 samples bit-for-bit so signed zeros and NaN
// payloads compare identically when preserving snapshot revisions.
func SameValue(a, b float64) bool {
	return math.Float64bits(a) == math.Float64bits(b)
}

// ValidRange reports whether hasRange is false or r specifies a finite increasing
// domain within drawable magnitude bounds.
func ValidRange(r Range, hasRange bool) bool {
	return !hasRange || (kernelbase.IsFinite64(r.Min) && kernelbase.IsFinite64(r.Max) && r.Min < r.Max &&
		kernelbase.IsFinite64(r.Max-r.Min) && max(math.Abs(r.Min), math.Abs(r.Max)) <= MaxDrawableValue)
}

// FormatValue formats a numeric observation with compact general precision.
func FormatValue(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// TrimDecimalZero strips redundant trailing fractional zeros from fixed-decimal
// tick labels while leaving scientific notation untouched.
func TrimDecimalZero(label string) string {
	if !strings.ContainsRune(label, '.') || strings.ContainsAny(label, "eE") {
		return label
	}
	trimmed := strings.TrimRight(label, "0")
	trimmed = strings.TrimRight(trimmed, ".")
	if trimmed == "-0" {
		return "0"
	}
	return trimmed
}

// TrimDefaultTicks strips trailing decimal zeros from every tick label in place.
func TrimDefaultTicks(ticks []Tick) []Tick {
	for i := range ticks {
		ticks[i].Label = TrimDecimalZero(ticks[i].Label)
	}
	return ticks
}

// FormatCompactShare formats value/total as a concise percentage string.
func FormatCompactShare(value, total float64) string {
	if !kernelbase.IsFinite64(value) || !kernelbase.IsFinite64(total) || total <= 0 {
		return "—"
	}
	pct := 100 * StackFraction(value, total)
	if value > 0 && pct < 0.05 {
		return "<0.1%"
	}
	return TrimDecimalZero(fmt.Sprintf("%.1f", pct)) + "%"
}

// WithUnit appends unit separated by a space when unit is nonempty.
func WithUnit(text, unit string) string {
	if unit == "" {
		return text
	}
	return text + " " + unit
}

// FormatSparklineUnit attaches unit to a compact sparkline reading, omitting the
// separator space for percentage and per-unit suffixes.
func FormatSparklineUnit(val, unit string) string {
	if unit == "" {
		return val
	}
	if unit == "%" || strings.HasPrefix(unit, "/") {
		return val + unit
	}
	return val + " " + unit
}

// ResizeSlice reuses capacity in s to return a slice of length n, clearing any
// truncated tail so retained pointers can be collected.
func ResizeSlice[T any](s []T, n int) []T {
	if n < 0 {
		n = 0
	}
	if n > cap(s) {
		return make([]T, n, max(n, cap(s)+cap(s)/2))
	}
	if n < len(s) {
		clear(s[n:])
	}
	return s[:n]
}

// PlotX maps a normalized horizontal plot fraction f in [0, 1] into pixel X within r.
func PlotX(r Rect, f float32) float32 {
	return r.X + f*r.W
}

// PlotY maps a normalized vertical plot fraction f in [0, 1] (0 bottom, 1 top) into pixel Y within r.
func PlotY(r Rect, f float32) float32 {
	return r.Y + (1-f)*r.H
}

// RectOverlapArea returns the intersection area of a and b, or 0 when disjoint or degenerate.
func RectOverlapArea(a, b Rect) float32 {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return 0
	}
	w := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	h := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	return max(0, w) * max(0, h)
}

// Linear maps numbers linearly from Lo to Hi onto normalized plot coordinates [0, 1].
type Linear struct {
	Lo, Hi float64
	Clamp  bool
	Format func(float64) string
}

// NewLinear returns a linear scale spanning lo to hi.
func NewLinear(lo, hi float64) Linear {
	return Linear{Lo: lo, Hi: hi}
}

// At returns the normalized plot coordinate for v. NaN propagates so missing
// observations remain distinguishable from finite positions.
func (s Linear) At(v float64) float32 {
	// Reject NaN domain bounds alongside NaN observations so invalid scales never emit finite coordinates.
	if math.IsNaN(v) || math.IsNaN(s.Lo) || math.IsNaN(s.Hi) {
		return float32(math.NaN())
	}
	if s.Hi == s.Lo {
		return 0.5
	}
	span := s.Hi - s.Lo
	var f float64
	if math.IsInf(span, 0) {
		// Halving keeps wide opposite-signed domains finite without changing the ratio.
		f = (v*0.5 - s.Lo*0.5) / (s.Hi*0.5 - s.Lo*0.5)
	} else {
		f = (v - s.Lo) / span
	}
	if s.Clamp {
		f = max(0, min(1, f))
	}
	return float32(f)
}

// Span returns the normalized stretch from a to b along the scale.
func (s Linear) Span(a, b float64) Span {
	return Span{Lo: s.At(a), Hi: s.At(b)}
}

func floatULP(v float64) float64 {
	a := math.Abs(v)
	return math.Nextafter(a, math.Inf(1)) - a
}

func stepResolvable(lo, hi, inc float64) bool {
	if !kernelbase.IsFinite64(inc) || inc == 0 {
		return false
	}
	step := inc
	if inc < 0 {
		step = 1 / -inc
	}
	if !kernelbase.IsFinite64(step) || step <= 0 {
		return false
	}
	return step > max(floatULP(lo), floatULP(hi))
}

// Nice expands the domain to round tick boundaries for roughly count ticks.
func (s Linear) Nice(count int) Linear {
	// Guard non-finite inputs, non-positive counts, and overflowed step expansions.
	if count <= 0 || !kernelbase.IsFinite64(s.Lo) || !kernelbase.IsFinite64(s.Hi) || s.Lo == s.Hi {
		return s
	}
	lo, hi := s.Lo, s.Hi
	reverse := hi < lo
	if reverse {
		lo, hi = hi, lo
	}
	if !kernelbase.IsFinite64(hi - lo) {
		return s
	}
	origLo, origHi := lo, hi
	var prev float64
	for range 10 {
		step := tickIncrement(lo, hi, float64(count))
		if step == prev || !stepResolvable(lo, hi, step) {
			break
		}
		var nextLo, nextHi float64
		switch {
		case step > 0:
			fLo, cHi := math.Floor(lo/step), math.Ceil(hi/step)
			nextLo, nextHi = fLo*step, cHi*step
			if nextLo > origLo {
				nextLo = (fLo - 1) * step
			}
			if nextHi < origHi {
				nextHi = (cHi + 1) * step
			}
		case step < 0:
			cLo, fHi := math.Ceil(lo*step), math.Floor(hi*step)
			nextLo, nextHi = cLo/step, fHi/step
			if nextLo > origLo {
				nextLo = (cLo + 1) / step
			}
			if nextHi < origHi {
				nextHi = (fHi - 1) / step
			}
		default:
			return s
		}
		if !kernelbase.IsFinite64(nextLo) || !kernelbase.IsFinite64(nextHi) ||
			!kernelbase.IsFinite64(nextHi-nextLo) ||
			nextLo > origLo || nextHi < origHi ||
			nextLo > lo || nextHi < hi {
			break
		}
		lo, hi = nextLo, nextHi
		prev = step
	}
	if reverse {
		lo, hi = hi, lo
	}
	s.Lo, s.Hi = lo, hi
	return s
}

// Ticks returns roughly count round ticks inside the domain.
func (s Linear) Ticks(count int) []Tick {
	return s.TicksInto(nil, count)
}

// TicksInto appends roughly count round ticks inside the domain into dst[:0].
func (s Linear) TicksInto(dst []Tick, count int) []Tick {
	values := linearTickValues(s.Lo, s.Hi, float64(count))
	if len(values) == 0 {
		return dst[:0]
	}
	format := s.Format
	if format == nil {
		step := math.Abs(tickStep(s.Lo, s.Hi, float64(count)))
		decimals := 0
		if step > 0 && step < 1 && kernelbase.IsFinite64(step) {
			decimals = max(0, int(-math.Floor(math.Log10(step)+1e-9)))
			if decimals <= 15 {
				scaled := step * math.Pow10(decimals)
				if scaled != math.Round(scaled) {
					decimals++
				}
			}
		}
		// Fall back to general formatting when sub-1e-15 steps or huge magnitudes
		// would produce excessively long fixed-decimal strings.
		if decimals > 15 || max(math.Abs(s.Lo), math.Abs(s.Hi)) >= 1e12 {
			format = FormatValue
		} else {
			format = func(v float64) string {
				if v == 0 {
					v = 0
				}
				return strconv.FormatFloat(v, 'f', decimals, 64)
			}
		}
	}
	reverse := s.Hi < s.Lo
	dst = dst[:0]
	if cap(dst) < len(values) {
		dst = make([]Tick, 0, len(values))
	}
	for _, v := range values {
		at := s.At(v)
		if !kernelbase.IsFinite64(v) || !kernelbase.IsFinite64(float64(at)) || at < 0 || at > 1 {
			continue
		}
		if len(dst) > 0 {
			prev := dst[len(dst)-1]
			if at <= prev.At {
				continue
			}
			if (!reverse && v <= prev.Value) || (reverse && v >= prev.Value) {
				continue
			}
		}
		dst = append(dst, Tick{At: at, Value: v, Label: format(v)})
	}
	if len(dst) == 0 && s.Lo != s.Hi && kernelbase.IsFinite64(s.Lo) && kernelbase.IsFinite64(s.Hi) {
		dst = append(dst,
			Tick{At: s.At(s.Lo), Value: s.Lo, Label: format(s.Lo)},
			Tick{At: s.At(s.Hi), Value: s.Hi, Label: format(s.Hi)},
		)
	}
	return dst
}

var (
	tickE10 = math.Sqrt(50)
	tickE5  = math.Sqrt(10)
	tickE2  = math.Sqrt(2)
)

func tickSpec(lo, hi, count float64) (i1, i2, inc float64) {
	if !(count > 0) || !kernelbase.IsFinite64(lo) || !kernelbase.IsFinite64(hi) || !kernelbase.IsFinite64(hi-lo) {
		return 1, 0, 0
	}
	step := (hi - lo) / max(0, count)
	if !(step > 0) || !kernelbase.IsFinite64(step) {
		return 1, 0, 0
	}
	power := math.Floor(math.Log10(step))
	pow10 := math.Pow(10, power)
	if pow10 == 0 || !kernelbase.IsFinite64(pow10) {
		return 1, 0, 0
	}
	e := step / pow10
	factor := 1.0
	switch {
	case e >= tickE10:
		factor = 10
	case e >= tickE5:
		factor = 5
	case e >= tickE2:
		factor = 2
	}
	if power < 0 {
		inc = math.Pow(10, -power) / factor
		if !kernelbase.IsFinite64(inc) || inc == 0 {
			return 1, 0, 0
		}
		i1, i2 = math.Round(lo*inc), math.Round(hi*inc)
		if i1/inc < lo {
			i1++
		}
		if i2/inc > hi {
			i2--
		}
		inc = -inc
	} else {
		inc = pow10 * factor
		if !kernelbase.IsFinite64(inc) || inc == 0 {
			return 1, 0, 0
		}
		i1, i2 = math.Round(lo/inc), math.Round(hi/inc)
		if i1*inc < lo {
			i1++
		}
		if i2*inc > hi {
			i2--
		}
	}
	if i2 < i1 && 0.5 <= count && count < 2 {
		return tickSpec(lo, hi, count*2)
	}
	return i1, i2, inc
}

func linearTickValues(lo, hi, count float64) []float64 {
	if !(count > 0) || !kernelbase.IsFinite64(lo) || !kernelbase.IsFinite64(hi) || !kernelbase.IsFinite64(count) {
		return nil
	}
	if lo == hi {
		return []float64{lo}
	}
	reverse := hi < lo
	if reverse {
		lo, hi = hi, lo
	}
	if !kernelbase.IsFinite64(hi - lo) {
		return nil
	}
	endpoints := func() []float64 {
		if reverse {
			return []float64{hi, lo}
		}
		return []float64{lo, hi}
	}
	i1, i2, inc := tickSpec(lo, hi, count)
	if !(i2 >= i1) || !kernelbase.IsFinite64(inc) || inc == 0 {
		return nil
	}
	span := i2 - i1
	// Cap generated ticks to prevent adversarial counts from causing unbounded allocation.
	if !kernelbase.IsFinite64(span) || span > float64(maxGeneratedTicks-1) {
		return nil
	}
	if !stepResolvable(lo, hi, inc) {
		if count > float64(maxGeneratedTicks) {
			return nil
		}
		return endpoints()
	}
	n := int(span) + 1
	out := make([]float64, 0, n)
	for i := range n {
		k := i
		if reverse {
			k = n - 1 - i
		}
		var v float64
		if inc < 0 {
			v = (i1 + float64(k)) / -inc
		} else {
			v = (i1 + float64(k)) * inc
		}
		if !kernelbase.IsFinite64(v) || v < lo || v > hi {
			continue
		}
		if len(out) > 0 {
			prev := out[len(out)-1]
			if (!reverse && v <= prev) || (reverse && v >= prev) {
				continue
			}
		}
		out = append(out, v)
	}
	if len(out) < 2 && count <= float64(maxGeneratedTicks) {
		return endpoints()
	}
	return out
}

func tickIncrement(lo, hi, count float64) float64 {
	_, _, inc := tickSpec(lo, hi, count)
	return inc
}

func tickStep(lo, hi, count float64) float64 {
	reverse := hi < lo
	if reverse {
		lo, hi = hi, lo
	}
	inc := tickIncrement(lo, hi, count)
	if inc < 0 {
		inc = 1 / -inc
	}
	if reverse {
		return -inc
	}
	return inc
}

// AxisTickFormatter selects FormatValue automatically for tiny or huge domains
// where fixed-decimal formatting would overflow or crowd the axis.
func AxisTickFormatter(axis Linear, format func(float64) string) func(float64) string {
	if format == nil && (axis.Hi-axis.Lo < 1e-6 || max(math.Abs(axis.Lo), math.Abs(axis.Hi)) >= 1e12) {
		return FormatValue
	}
	return format
}

// FinishLinearScale applies optional domain overrides, nice rounding for normal
// spans, default label trimming, and endpoint tick fallback for extreme spans.
func FinishLinearScale(lo, hi float64, domain Range, hasDomain bool, format func(float64) string) (Linear, []Tick) {
	if hasDomain {
		lo, hi = domain.Min, domain.Max
	}
	scale := NewLinear(lo, hi)
	// Nice scales and round ticks use decimal reciprocals. Keep tiny domains
	// in their original scale and label the endpoints directly.
	if !hasDomain && hi-lo >= MinTickSpan {
		scale = scale.Nice(4)
	}
	scale.Format = AxisTickFormatter(scale, format)
	if scale.Hi-scale.Lo >= MinTickSpan {
		if ticks := scale.Ticks(4); len(ticks) >= 2 {
			if scale.Format == nil {
				ticks = TrimDefaultTicks(ticks)
			}
			return scale, ticks
		}
	}
	f := scale.Format
	if f == nil {
		f = FormatValue
	}
	return scale, []Tick{
		{At: scale.At(scale.Lo), Value: scale.Lo, Label: f(scale.Lo)},
		{At: scale.At(scale.Hi), Value: scale.Hi, Label: f(scale.Hi)},
	}
}

// NormalizedScale returns a fixed 0..1 scale formatted as whole percentages.
func NormalizedScale() (Linear, []Tick) {
	y := NewLinear(0, 1)
	y.Format = func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }
	return y, y.Ticks(4)
}

// Band divides a normalized axis into equal-width categorical bands with inner
// and outer padding expressed as fractions of the band step.
type Band struct {
	Labels       []string
	Inner, Outer float32
	Align        float32
}

// NewBand creates a centered categorical band scale with zero padding.
func NewBand(labels ...string) Band {
	return Band{Labels: labels, Align: 0.5}
}

// Padding sets inner (between bands) and outer (leading/trailing) padding ratios.
func (b Band) Padding(inner, outer float32) Band {
	b.Inner = max(0, min(1, inner))
	b.Outer = max(0, outer)
	return b
}

func (b Band) step() (step, start float32) {
	n := float32(len(b.Labels))
	step = 1 / max(1, n-b.Inner+2*b.Outer)
	start = (1 - step*(n-b.Inner)) * b.Align
	return step, start
}

// Width returns the normalized width of each band.
func (b Band) Width() float32 {
	step, _ := b.step()
	return step * (1 - b.Inner)
}

// Band returns the normalized span of the i-th category band.
func (b Band) Band(i int) Span {
	step, start := b.step()
	lo := start + step*float32(i)
	return Span{Lo: lo, Hi: lo + b.Width()}
}

// At returns the normalized midpoint of the i-th category band.
func (b Band) At(i int) float32 {
	return b.Band(i).Mid()
}

// Ticks returns a centered tick for every label in the band scale.
func (b Band) Ticks() []Tick {
	return b.TicksInto(nil)
}

// TicksInto populates dst[:0] with a centered tick for every label in the band scale.
func (b Band) TicksInto(dst []Tick) []Tick {
	dst = ResizeSlice(dst, len(b.Labels))
	for i, l := range b.Labels {
		dst[i] = Tick{At: b.At(i), Value: float64(i), Label: l}
	}
	return dst
}

// Stack piles series values at each observation index according to how.
// Missing (NaN) or out-of-range values contribute zero height.
func Stack(series [][]float64, how Stacking) [][]Segment {
	n := 0
	for _, s := range series {
		n = max(n, len(s))
	}
	out := make([][]Segment, len(series))
	for s := range series {
		out[s] = make([]Segment, n)
	}
	value := func(s, i int) float64 {
		if i >= len(series[s]) || math.IsNaN(series[s][i]) {
			return 0
		}
		return series[s][i]
	}
	for i := range n {
		up, down, total := 0.0, 0.0, 0.0
		for s := range series {
			v := value(s, i)
			total += math.Abs(v)
			switch {
			case how == StackingCenter:
				out[s][i] = Segment{Lo: up, Hi: up + v}
				up += v
			case v < 0:
				out[s][i] = Segment{Lo: down + v, Hi: down}
				down += v
			default:
				out[s][i] = Segment{Lo: up, Hi: up + v}
				up += v
			}
		}
		shift, scale := 0.0, 1.0
		switch how {
		case StackingCenter:
			shift = -up / 2
		case StackingNormalized:
			if total > 0 {
				scale = 1 / total
			}
		}
		for s := range series {
			seg := &out[s][i]
			seg.Lo, seg.Hi = (seg.Lo+shift)*scale, (seg.Hi+shift)*scale
		}
	}
	return out
}

// Nearest returns the index in ascending slice xs closest to f, breaking ties
// toward the lower index. Returns -1 when xs is empty or f is NaN.
func Nearest(xs []float32, f float32) int {
	// Guard NaN lookup so binary search never silently snaps to index 0.
	if len(xs) == 0 || math.IsNaN(float64(f)) {
		return -1
	}
	lo, hi := 0, len(xs)
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if xs[m] < f {
			lo = m + 1
		} else {
			hi = m
		}
	}
	switch {
	case lo == len(xs):
		return lo - 1
	case lo > 0 && f-xs[lo-1] <= xs[lo]-f:
		return lo - 1
	}
	return lo
}
