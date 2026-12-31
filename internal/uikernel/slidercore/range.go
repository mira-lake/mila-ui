package slidercore

import "math"

// RangeDragInput carries the per-frame pointer and value state for a dual-thumb
// range slider drag update.
type RangeDragInput struct {
	Hit    int
	LocalX float32
	DragDX float32
	Width  float32
	Inset  float32
	RTL    bool
	Low    float64
	High   float64
	MinVal float64
	MaxVal float64
	Step   float64
}

// RangeDragResult reports the resolved endpoints and active thumb after a drag
// update or track click on a range slider.
type RangeDragResult struct {
	Low        float64
	High       float64
	ActiveKnob int
	Changed    bool
	Applied    bool
}

// RangeDrag tracks active thumb ownership, overlap disambiguation, and keyboard
// preemption across pointer frames for a dual-thumb range slider. The zero value
// is idle and ready for use.
type RangeDrag struct {
	active      bool
	knob        int
	keyClaimed  bool
	pending     bool
	overlapGrab bool
	startValue  float64
}

// Reset returns the drag tracker to its idle state.
func (d *RangeDrag) Reset() {
	*d = RangeDrag{}
}

// Knob returns the currently captured thumb index (0 or 1), or -1 when idle.
func (d *RangeDrag) Knob() int {
	if !d.active {
		return -1
	}
	return d.knob
}

// KeyClaimed reports whether keyboard input preempted an in-flight pointer drag.
func (d *RangeDrag) KeyClaimed() bool {
	return d.keyClaimed
}

// MarkKeyClaimed tells the caller to skip Update until the next press.
func (d *RangeDrag) MarkKeyClaimed() {
	d.keyClaimed = true
}

// NormalizeRange clamps and orders a low/high pair within [minVal, maxVal],
// replacing NaN endpoints with their respective scale bounds.
func NormalizeRange(low, high, minVal, maxVal float64) (float64, float64) {
	if !IsFinite64(minVal) || !IsFinite64(maxVal) {
		return 0, 0
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	if math.IsNaN(low) {
		low = minVal
	}
	if math.IsNaN(high) {
		high = maxVal
	}
	low = math.Max(minVal, math.Min(maxVal, low))
	high = math.Max(minVal, math.Min(maxVal, high))
	if low > high {
		low, high = high, low
	}
	return normalizeZero(low), normalizeZero(high)
}

// RangeRawFraction maps a local pointer X coordinate into an unclamped logical
// track fraction, mirroring for RTL layouts.
func RangeRawFraction(localX, width, inset float32, rtl bool) float64 {
	x, w := trackPosition(localX, width, inset, rtl)
	return x / w
}

func trackPosition(localX, width, inset float32, rtl bool) (float64, float64) {
	if !IsFinite32(localX) || !IsFinite32(width) || !IsFinite32(inset) {
		return 0, 1
	}
	x := float64(localX) - float64(inset)
	span := float64(width) - 2*float64(inset)
	if span <= 0 {
		span = 1
	}
	if rtl {
		x = span - x
	}
	return x, span
}

// RangeSelectThumb chooses which range endpoint (0 for low, 1 for high) owns a
// track interaction at xVal. Ties favor the low endpoint unless xVal > high.
func RangeSelectThumb(xVal, low, high float64) int {
	if math.IsNaN(xVal) || math.IsNaN(low) || math.IsNaN(high) {
		return 0
	}
	if math.Abs(xVal-high) < math.Abs(xVal-low) || xVal > high {
		return 1
	}
	return 0
}

// RangeEndpointStep clamps target to [from, until], snaps it onto the scale
// grid [minVal, maxVal] / step without escaping [from, until], and reports
// whether the endpoint changed from current.
func RangeEndpointStep(current, target, from, until, minVal, maxVal, step float64) (float64, bool) {
	if math.IsNaN(target) || !IsFinite64(minVal) || !IsFinite64(maxVal) || !IsFinite64(from) || !IsFinite64(until) {
		return current, false
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	if from > until {
		from, until = until, from
	}
	from = math.Max(minVal, math.Min(maxVal, from))
	until = math.Max(minVal, math.Min(maxVal, until))
	clamped := math.Max(from, math.Min(until, target))
	snapped := SnapValue(clamped, minVal, maxVal, step)
	if snapped < from {
		snapped = from
	} else if snapped > until {
		snapped = until
	}
	snapped = normalizeZero(snapped)
	if SameFloat(snapped, current) {
		return current, false
	}
	return snapped, true
}

// RangeApplyKey applies a keyboard navigation action to knob (0 for low, 1 for
// high) while enforcing non-crossing bounds and step quantization.
func RangeApplyKey(low, high, minVal, maxVal, step float64, knob int, action KeyAction) (newLow, newHigh float64, changed bool) {
	low, high = NormalizeRange(low, high, minVal, maxVal)
	if !IsFinite64(minVal) || !IsFinite64(maxVal) {
		return low, high, false
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	keyStep, pageStep := StepSizes(minVal, maxVal, step)

	from, until := minVal, high
	cur := low
	if knob == 1 {
		from, until = low, maxVal
		cur = high
	} else if knob != 0 {
		return low, high, false
	}

	// A host can change the grid without changing the value. Count the
	// first stop in the requested direction as the first arrow step.
	var target float64
	switch action {
	case KeyStepBack, KeyStepForward:
		target = cur
		if step > 0 {
			if _, onGrid := gridIndex(cur, minVal, step); !onGrid {
				target = SnapValue(cur, minVal, maxVal, step)
			}
		}
		if action == KeyStepBack && target >= cur {
			target -= keyStep
		} else if action == KeyStepForward && target <= cur {
			target += keyStep
		}
	case KeyPageBack:
		target = cur - pageStep
	case KeyPageForward:
		target = cur + pageStep
	case KeyHome:
		target = from
	case KeyEnd:
		target = until
	default:
		return low, high, false
	}
	next, ok := RangeEndpointStep(cur, target, from, until, minVal, maxVal, step)
	if (target >= cur && next < cur) || (target <= cur && next > cur) {
		return low, high, false
	}
	if knob == 0 {
		return next, high, ok
	}
	return low, next, ok
}

// Update advances the range drag state for one pressed frame, resolving
// overlapping thumbs on the first effective directional step.
func (d *RangeDrag) Update(in RangeDragInput) RangeDragResult {
	low, high := NormalizeRange(in.Low, in.High, in.MinVal, in.MaxVal)
	minVal, maxVal := in.MinVal, in.MaxVal
	if !IsFinite64(minVal) || !IsFinite64(maxVal) {
		return RangeDragResult{Low: low, High: high, ActiveKnob: 0}
	}
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	hit := in.Hit
	if hit != 0 && hit != 1 {
		hit = -1
	}

	xVal := TrackValue(in.LocalX, in.Width, in.Inset, in.RTL, minVal, maxVal)

	if !d.active {
		d.active = true
		d.knob = hit
		if hit < 0 {
			d.knob = RangeSelectThumb(xVal, low, high)
		}
		d.pending = low == high
		// A tie between adjacent stops cannot move inward without collapsing
		// the range. Wait for the same directional step as overlapping thumbs.
		if hit < 0 && low < high && in.Step > 0 {
			if n, exact := gridIndex(high, low, in.Step); exact && n == 1 {
				// Translate half a pointer sample's rounding interval into value units.
				// The endpoints can also round independently on decimal grids.
				halfULP := float64(math.Nextafter32(in.LocalX, math.MaxFloat32)-in.LocalX) / 2
				span := float64(in.Width) - 2*float64(in.Inset)
				tol := halfULP*(maxVal-minVal)/span + math.Ldexp(max(math.Abs(minVal), math.Abs(maxVal)), -50)
				d.pending = low < xVal && xVal < high && math.Abs(xVal-(low+(high-low)/2)) <= tol
			}
		}
		d.overlapGrab = d.pending && hit >= 0
		d.startValue = low
	}

	if d.overlapGrab {
		// Measure displacement in the current coordinate system, even if
		// direction or track width changed while the thumbs were touching.
		pixels := float64(in.Width) - 2*float64(in.Inset)
		var df float64
		if pixels > 0 && IsFinite64(pixels) && IsFinite32(in.DragDX) {
			df = float64(in.DragDX) / pixels
		}
		if in.RTL {
			df = -df
		}

		span := maxVal - minVal
		if math.IsInf(span, 0) {
			delta := df * (maxVal*0.5 - minVal*0.5)
			xVal = d.startValue + delta + delta
		} else {
			xVal = d.startValue + df*span
		}
		if math.IsNaN(xVal) {
			xVal = d.startValue
		}
	}

	apply := true
	if d.pending {
		to := SnapValue(xVal, minVal, maxVal, in.Step)
		switch {
		case xVal < low && to < low:
			d.knob = 0
			d.pending = false
		case xVal > high && to > high:
			d.knob = 1
			d.pending = false
		default:
			apply = false
		}
	}

	changed := false
	if apply {
		if d.knob == 0 {
			low, changed = RangeEndpointStep(low, xVal, minVal, high, minVal, maxVal, in.Step)
		} else {
			high, changed = RangeEndpointStep(high, xVal, low, maxVal, minVal, maxVal, in.Step)
		}
	}
	return RangeDragResult{
		Low:        low,
		High:       high,
		ActiveKnob: d.knob,
		Changed:    changed,
		Applied:    apply,
	}
}

// RangeKnobLabel returns the accessible label for thumb idx (0=minimum, 1=maximum),
// using localized minLabel/maxLabel suffixes when supplied.
func RangeKnobLabel(groupLabel, minLabel, maxLabel string, idx int) string {
	suffix := minLabel
	if idx == 1 {
		suffix = maxLabel
		if suffix == "" {
			suffix = "maximum"
		}
	} else if suffix == "" {
		suffix = "minimum"
	}
	if groupLabel == "" {
		return suffix
	}
	return groupLabel + " " + suffix
}

// RangeActiveThumb resolves which range thumb owns the floating bubble and
// z-order emphasis on the current frame.
func RangeActiveThumb(lastThumb int, pressed bool, dragKnob int, focused0, focused1 bool) int {
	switch {
	case pressed && dragKnob >= 0:
		return dragKnob
	case focused0:
		return 0
	case focused1:
		return 1
	default:
		return lastThumb
	}
}

// RangeLowOnTop reports whether the low thumb should paint above the high thumb.
func RangeLowOnTop(activeThumb int, pressed, focused0, hover0 bool) bool {
	return (activeThumb == 0 && (pressed || focused0)) || hover0
}

// TrackValue maps the pointer to a bounded scale. Multiply before dividing
// when possible to keep exact stops exact on the way back from pixels.
func TrackValue(localX, width, inset float32, rtl bool, minVal, maxVal float64) float64 {
	x, w := trackPosition(localX, width, inset, rtl)
	if x <= 0 {
		return minVal
	}
	if x >= w {
		return maxVal
	}
	span := maxVal - minVal
	if scaled := x * span; IsFinite64(scaled) && scaled != 0 {
		return minVal + scaled/w
	}
	frac := x / w
	if math.IsInf(span, 0) {
		half := maxVal*.5 - minVal*.5
		return minVal + frac*half + frac*half
	}
	return minVal + frac*span
}
