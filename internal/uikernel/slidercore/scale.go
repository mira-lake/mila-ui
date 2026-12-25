package slidercore

import (
	"math"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Rect is a UI-independent axis-aligned rectangle in DIP coordinates.
type Rect = kernelbase.Rect

// Align identifies logical horizontal text or item alignment.
type Align uint8

const (
	// AlignStart aligns content to the logical start edge.
	AlignStart Align = iota
	// AlignCenter centers content horizontally.
	AlignCenter
	// AlignEnd aligns content to the logical end edge.
	AlignEnd
)

// ScaleError classifies invalid slider scale bounds, step, or mark inputs.
type ScaleError uint8

const (
	// ScaleOK indicates valid finite increasing bounds, step, and marks.
	ScaleOK ScaleError = iota
	// ScaleInvalidBounds indicates non-finite, non-increasing, or overflowing bounds.
	ScaleInvalidBounds
	// ScaleInvalidStep indicates a non-finite or negative step.
	ScaleInvalidStep
	// ScaleIndivisibleStep indicates a positive step that does not divide max-min evenly.
	ScaleIndivisibleStep
)

// KeyAction identifies a discrete keyboard navigation command on a slider.
type KeyAction uint8

const (
	// KeyStepBack decreases the slider value by one step.
	KeyStepBack KeyAction = iota
	// KeyStepForward increases the slider value by one step.
	KeyStepForward
	// KeyPageBack decreases the slider value by one page step.
	KeyPageBack
	// KeyPageForward increases the slider value by one page step.
	KeyPageForward
	// KeyHome moves the slider value to its lower bound.
	KeyHome
	// KeyEnd moves the slider value to its upper bound.
	KeyEnd
)

// MarkPlacement describes the logical placement of a single scale mark label.
type MarkPlacement struct {
	StartPercent float32
	MarginStart  float32
	Align        Align
}

// IsFinite32 reports whether v is neither NaN nor infinite.
func IsFinite32(v float32) bool {
	return kernelbase.IsFinite32(v)
}

// IsFinite64 reports whether v is neither NaN nor infinite.
func IsFinite64(v float64) bool {
	return kernelbase.IsFinite64(v)
}

// SameFloat reports whether a and b are equal, treating two NaNs as equal.
func SameFloat(a, b float64) bool {
	return a == b || (math.IsNaN(a) && math.IsNaN(b))
}

// ValidateScale verifies finite increasing bounds and a finite nonnegative step
// that evenly divides maxVal-minVal when positive.
func ValidateScale(minVal, maxVal, step float64) ScaleError {
	span := maxVal - minVal
	if !IsFinite64(minVal) || !IsFinite64(maxVal) || span <= 0 || math.IsInf(span, 0) {
		return ScaleInvalidBounds
	}
	if !IsFinite64(step) || step < 0 {
		return ScaleInvalidStep
	}
	if step > 0 {
		intervals := span / step
		if math.IsInf(intervals, 0) || intervals < 1 || math.Abs(intervals-math.Round(intervals)) > 1e-8 {
			return ScaleIndivisibleStep
		}
	}
	return ScaleOK
}

// ValidateMark reports whether value is finite and lies within [minVal, maxVal].
func ValidateMark(value, minVal, maxVal float64) bool {
	return !math.IsNaN(value) && value >= minVal && value <= maxVal
}

// Fraction maps v within [minVal, maxVal] to a clamped [0, 1] fraction.
// Invalid, non-increasing, or NaN inputs return 0.
func Fraction(v, minVal, maxVal float64) float32 {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) || maxVal <= minVal || math.IsNaN(v) {
		return 0
	}
	if v <= minVal {
		return 0
	}
	if v >= maxVal {
		return 1
	}
	span := maxVal - minVal
	var frac float64
	if math.IsInf(span, 0) {
		frac = (v*0.5 - minVal*0.5) / (maxVal*0.5 - minVal*0.5)
	} else {
		frac = (v - minVal) / span
	}
	if math.IsNaN(frac) {
		return 0
	}
	return float32(math.Max(0, math.Min(1, frac)))
}

// VisualFraction maps v to a physical [0, 1] left-to-right fraction, mirroring
// across the track when rtl is true.
func VisualFraction(v, minVal, maxVal float64, rtl bool) float32 {
	f := Fraction(v, minVal, maxVal)
	if rtl {
		return 1 - f
	}
	return f
}

// ThumbCenterX computes the physical center X of a thumb along a track of
// origin x, total width w, and symmetric end inset for visualFrac in [0, 1].
func ThumbCenterX(x, w, inset, visualFrac float32) float32 {
	if !IsFinite32(x) || !IsFinite32(w) || !IsFinite32(inset) || !IsFinite32(visualFrac) {
		if IsFinite32(x) {
			return x
		}
		return 0
	}
	var out float32
	if w <= 2*inset {
		out = float32(float64(x) + float64(w)*0.5)
	} else {
		out = float32(float64(x) + float64(inset) + (float64(w)-2*float64(inset))*float64(visualFrac))
	}
	if !IsFinite32(out) {
		return x
	}
	return out
}

// TickCount returns the number of painted tick marks for [minVal, maxVal] and
// step, or 0 when continuous, invalid, or denser than PrecisionMaxTicks (61).
func TickCount(minVal, maxVal, step float64) int {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) || !IsFinite64(step) || step <= 0 || maxVal <= minVal {
		return 0
	}
	span := maxVal - minVal
	if math.IsInf(span, 0) {
		return 0
	}
	intervals := span / step
	if math.IsNaN(intervals) || math.IsInf(intervals, 0) || intervals > PrecisionMaxTicks {
		return 0
	}
	n := int(math.Floor(intervals+1e-9)) + 1
	if n > PrecisionMaxTicks || n < 0 {
		return 0
	}
	return n
}

// SnapValue clamps v to [minVal, maxVal] and, when step > 0, quantizes it to
// the nearest grid stop minVal + k*step without overshooting maxVal.
func SnapValue(v, minVal, maxVal, step float64) float64 {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) {
		return 0
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	if math.IsNaN(v) {
		v = minVal
	}
	v = math.Max(minVal, math.Min(maxVal, v))
	if !IsFinite64(step) || step <= 0 {
		return normalizeZero(v)
	}
	delta := v - minVal
	if math.IsInf(delta, 0) {
		return normalizeZero(v)
	}
	q := delta / step
	if math.IsNaN(q) || math.IsInf(q, 0) {
		return normalizeZero(v)
	}
	snapped := minVal + math.Round(q)*step
	if !IsFinite64(snapped) {
		return normalizeZero(v)
	}
	if snapped > maxVal {
		snapped -= step
	}
	if snapped > maxVal {
		snapped = maxVal
	}
	if snapped < minVal {
		snapped = minVal
	}
	d := max(FloatDecimals(step), FloatDecimals(minVal))
	if d >= 15 {
		return normalizeZero(snapped)
	}
	var buf [64]byte
	b := strconv.AppendFloat(buf[:0], snapped, 'f', d, 64)
	r, err := strconv.ParseFloat(string(b), 64)
	if err != nil || !IsFinite64(r) {
		return normalizeZero(snapped)
	}
	if r < minVal {
		r = minVal
	} else if r > maxVal {
		r = maxVal
	}
	return normalizeZero(r)
}

// StepSizes computes the single-step and page-step increments for [minVal, maxVal]
// and an optional positive step.
func StepSizes(minVal, maxVal, step float64) (keyStep, pageStep float64) {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) {
		return 0, 0
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	span := maxVal - minVal
	halfSpan := maxVal*0.5 - minVal*0.5
	if !IsFinite64(step) || step < 0 {
		step = 0
	}
	keyStep = step
	if keyStep <= 0 {
		if math.IsInf(span, 0) {
			keyStep = halfSpan / 50
		} else {
			keyStep = span / 100
		}
	}
	if math.IsInf(span, 0) {
		pageStep = halfSpan / 5
	} else {
		pageStep = span / 10
	}
	if step > 0 {
		q := pageStep / step
		if IsFinite64(q) {
			quantized := math.Round(q) * step
			if IsFinite64(quantized) {
				pageStep = max(step, quantized)
			}
		} else {
			pageStep = step
		}
	}
	return keyStep, pageStep
}

// ComputeMarkPlacement computes the percentage position, margin offset, and
// alignment for a scale mark label of width labelWidth.
func ComputeMarkPlacement(value, minVal, maxVal float64, labelWidth float32) MarkPlacement {
	at := Fraction(value, minVal, maxVal)
	if !IsFinite32(labelWidth) || labelWidth < 0 {
		labelWidth = 0
	}
	p := MarkPlacement{
		StartPercent: at * 100,
		MarginStart:  -labelWidth / 2,
		Align:        AlignCenter,
	}
	if at == 0 {
		p.MarginStart = 0
		p.Align = AlignStart
	} else if at == 1 {
		p.MarginStart = -labelWidth
		p.Align = AlignEnd
	}
	return p
}

// FormatNumber formats a floating-point slider value with minimal decimal digits.
func FormatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// ParseNumber parses a user-entered decimal string against [minVal, maxVal] and
// optional positive step, snapping valid stepped inputs cleanly onto the grid.
func ParseNumber(text string, minVal, maxVal, step float64) (float64, bool) {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) || maxVal < minVal {
		return 0, false
	}
	if !IsFinite64(step) || step < 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !IsFinite64(v) || v < minVal || v > maxVal {
		return 0, false
	}
	if step > 0 {
		steps := (v - minVal) / step
		if !IsFinite64(steps) {
			return 0, false
		}
		nearest := math.Round(steps)
		if math.Abs(steps-nearest) > 1e-8 {
			return 0, false
		}
		v = SnapValue(minVal+nearest*step, minVal, maxVal, step)
	}
	return normalizeZero(v), true
}

// FloatSignificantDigits returns the number of significant decimal digits in v's
// shortest scientific representation.
func FloatSignificantDigits(v float64) int {
	if v == 0 || !IsFinite64(v) {
		return 1
	}
	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], math.Abs(v), 'e', -1, 64)
	mantEnd := len(b)
	dot := -1
	for i, c := range b {
		if c == 'e' {
			mantEnd = i
			break
		}
		if c == '.' {
			dot = i
		}
	}
	if dot >= 0 {
		return 1 + (mantEnd - dot - 1)
	}
	return 1
}

// FloatDecimals returns the number of decimal places required to represent v
// exactly in fixed-point notation.
func FloatDecimals(v float64) int {
	if v == 0 || !IsFinite64(v) {
		return 0
	}
	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], math.Abs(v), 'e', -1, 64)
	expIdx := -1
	dot := -1
	for i, c := range b {
		if c == 'e' {
			expIdx = i
			break
		}
		if c == '.' {
			dot = i
		}
	}
	if expIdx < 0 {
		return 0
	}
	digits := 0
	if dot >= 0 {
		digits = expIdx - dot - 1
	}
	exp := 0
	neg := false
	i := expIdx + 1
	if i < len(b) {
		if b[i] == '-' {
			neg = true
			i++
		} else if b[i] == '+' {
			i++
		}
	}
	for ; i < len(b); i++ {
		c := b[i]
		if c < '0' || c > '9' {
			break
		}
		exp = exp*10 + int(c-'0')
	}
	if neg {
		exp = -exp
	}
	return max(digits-exp, 0)
}

// FocusRingGeometry expands r outward for an outer keyboard focus ring around
// a thumb or track, returning ok=false when the resulting rectangle is empty.
func FocusRingGeometry(r Rect, radius, focusOffset, focusWidth, fallbackWidth float32) (ring Rect, ringRadius, strokeWidth float32, ok bool) {
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !IsFinite32(r.W) || !IsFinite32(r.H) {
		return Rect{}, 0, 0, false
	}
	width := focusWidth
	if width <= 0 {
		width = fallbackWidth
	}
	if !IsFinite32(width) || width <= 0 || !IsFinite32(focusOffset) {
		return Rect{}, 0, 0, false
	}
	d := focusOffset + width
	ring = Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
	if ring.W <= 0 || ring.H <= 0 {
		return Rect{}, 0, 0, false
	}
	if !IsFinite32(radius) {
		radius = 0
	}
	return ring, max(0, radius+d), width, true
}

func normalizeZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}
