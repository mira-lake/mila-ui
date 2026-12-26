package tablecore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	valueBarDefaultMinHeight float32 = 26
	valueBarMaxHeight        float32 = 16
	valueBarInsetY           float32 = 1
	valueBarMinPositiveW     float32 = 3
)

// Rect describes an axis-aligned rectangle in DIP coordinates.
type Rect = kernelbase.Rect

// ValueBarInput holds the UI-independent inputs for one numeric value bar cell.
type ValueBarInput struct {
	Value       float64
	Scale       float64
	Unknown     bool
	UnknownText string
	AnchorEnd   bool
	MinHeight   float32
	RTL         bool
}

// ValueBarPlan captures the normalized classification, target bar ratio,
// resolved height, anchor direction, and fallback unknown text for one cell.
type ValueBarPlan struct {
	IsUnknown      bool
	IsZero         bool
	HasPositiveBar bool
	TargetRatio    float32
	MinHeight      float32
	AnchorRight    bool
	UnknownText    string
}

// ValueBarScale returns the largest finite nonnegative value across n rows for
// a shared metric column scale, skipping unknown, nonfinite, or negative
// observations. It returns 0 when no positive observation exists.
func ValueBarScale(n int, at func(i int) (value float64, known bool)) float64 {
	if at == nil || n <= 0 {
		return 0
	}
	var scale float64
	for i := range n {
		v, ok := at(i)
		if !ok || !kernelbase.IsFinite64(v) || v <= 0 {
			continue
		}
		if v > scale {
			scale = v
		}
	}
	return scale
}

// ResolveValueBar classifies a numeric value bar cell and normalizes its target
// ratio, height floor, horizontal anchor side, and unknown fallback readout.
func ResolveValueBar(in ValueBarInput) ValueBarPlan {
	isUnknown := in.Unknown || !kernelbase.IsFinite64(in.Value) || in.Value < 0
	isZero := !isUnknown && in.Value == 0
	hasValidScale := kernelbase.IsFinite64(in.Scale) && in.Scale > 0
	hasPositiveBar := !isUnknown && in.Value > 0 && hasValidScale

	var targetRatio float32
	if hasPositiveBar {
		ratio := in.Value / in.Scale
		if ratio > 1 {
			ratio = 1
		}
		if ratio > 0 {
			targetRatio = float32(ratio)
		}
	}

	minH := in.MinHeight
	if !(minH > 0 && minH <= math.MaxFloat32) {
		minH = valueBarDefaultMinHeight
	}

	unknownText := in.UnknownText
	if unknownText == "" {
		unknownText = "—"
	}

	return ValueBarPlan{
		IsUnknown:      isUnknown,
		IsZero:         isZero,
		HasPositiveBar: hasPositiveBar,
		TargetRatio:    targetRatio,
		MinHeight:      minH,
		AnchorRight:    in.AnchorEnd != in.RTL,
		UnknownText:    unknownText,
	}
}

// ValueBarRatioOp selects whether the ratio animation channel should jump
// immediately or ease smoothly to its target.
type ValueBarRatioOp uint8

const (
	// ValueBarRatioJump pins the bar ratio channel immediately to target.
	ValueBarRatioJump ValueBarRatioOp = iota
	// ValueBarRatioAnimate eases a settled positive-to-positive value change.
	ValueBarRatioAnimate
)

// ValueBarRatioState tracks mount, entrance-generation, and bar-presence state
// for a single value bar cell.
type ValueBarRatioState struct {
	mounted     bool
	entranceKey string
	hasBar      bool
}

// Step decides whether the bar ratio channel jumps or animates on the current
// build pass and updates s accordingly.
func (s *ValueBarRatioState) Step(hasPositiveBar bool, targetRatio, entranceP float32, entranceKey string, instant, inView bool) (op ValueBarRatioOp, target float32) {
	ratio := kernelbase.Clamp01(targetRatio)
	p := kernelbase.Clamp01(entranceP)
	if s == nil {
		if !hasPositiveBar {
			return ValueBarRatioJump, 0
		}
		return ValueBarRatioJump, ratio
	}

	switch {
	case !hasPositiveBar:
		// Entering unknown, measured zero, or invalid scale clears any prior bar
		// immediately instead of decaying a stale positive bar beside the readout.
		s.mounted = true
		s.entranceKey = entranceKey
		s.hasBar = false
		return ValueBarRatioJump, 0
	case p < 1:
		// During entrance, entranceP is the single progress source for both bar
		// width and numeric count-up; keep the update channel pinned to targetRatio
		// so data updates mid-entrance stay synchronized with the row delay/curve.
		s.mounted = true
		s.entranceKey = entranceKey
		s.hasBar = true
		return ValueBarRatioJump, ratio
	case instant || !inView || !s.mounted || s.entranceKey != entranceKey || !s.hasBar:
		// Newly materialized settled rows (for example via virtualized scroll)
		// and reduced-motion updates jump straight to targetRatio.
		s.mounted = true
		s.entranceKey = entranceKey
		s.hasBar = true
		return ValueBarRatioJump, ratio
	default:
		// Settled positive-to-positive data update eases smoothly to the new ratio.
		return ValueBarRatioAnimate, ratio
	}
}

// ValueBarRect holds the painted bar rectangle and clamped corner radius.
type ValueBarRect struct {
	Rect   Rect
	Radius float32
}

// ResolveValueBarTrack trims a trailing breathing gap from the leading bar
// lane so the bar never collides with the adjacent readout column. When the
// lane shrinks to or below gap, ok is false and the bar collapses cleanly
// while the readout keeps full priority.
func ResolveValueBarTrack(lane Rect, gap float32, rtl bool) (Rect, bool) {
	if !kernelbase.IsFinite32(lane.X) || !kernelbase.IsFinite32(lane.Y) || !kernelbase.IsFinite32(lane.W) || !kernelbase.IsFinite32(lane.H) {
		return Rect{}, false
	}
	if lane.W <= 0 || lane.H <= 0 {
		return Rect{}, false
	}
	if !kernelbase.IsFinite32(gap) || gap < 0 {
		gap = 0
	}
	trackW := lane.W - gap
	if !kernelbase.IsFinite32(trackW) || trackW <= 0 {
		return Rect{}, false
	}
	x := lane.X
	if rtl {
		x = lane.X + gap
		if !kernelbase.IsFinite32(x) {
			return Rect{}, false
		}
	}
	return Rect{X: x, Y: lane.Y, W: trackW, H: lane.H}, true
}

// ResolveValueBarRect computes the painted bar rectangle and corner radius
// inside bounds for one frame. It returns ok=false when no bar should paint.
func ResolveValueBarRect(bounds Rect, plan ValueBarPlan, drawnRatio, entranceP, cornerRadius float32) (ValueBarRect, bool) {
	if plan.IsUnknown || plan.IsZero || !plan.HasPositiveBar {
		return ValueBarRect{}, false
	}
	if !kernelbase.IsFinite32(bounds.X) || !kernelbase.IsFinite32(bounds.Y) || !kernelbase.IsFinite32(bounds.W) || !kernelbase.IsFinite32(bounds.H) {
		return ValueBarRect{}, false
	}
	if bounds.W <= 0 || bounds.H <= 0 {
		return ValueBarRect{}, false
	}
	availH := bounds.H - valueBarInsetY*2
	if !kernelbase.IsFinite32(availH) || availH <= 0 {
		return ValueBarRect{}, false
	}
	barH := min(availH, valueBarMaxHeight)
	ratio := kernelbase.Clamp01(drawnRatio)
	progress := kernelbase.Clamp01(entranceP)
	if progress <= 0 {
		return ValueBarRect{}, false
	}

	sliver := min(bounds.W, valueBarMinPositiveW)
	baseW := max(bounds.W*ratio, sliver)
	baseW = min(baseW, bounds.W)
	barW := baseW * progress
	if !kernelbase.IsFinite32(barW) || barW <= 0 {
		return ValueBarRect{}, false
	}

	x := bounds.X
	if plan.AnchorRight {
		x = bounds.X + bounds.W - barW
		if !kernelbase.IsFinite32(x) {
			x = float32(float64(bounds.X) + float64(bounds.W) - float64(barW))
			if !kernelbase.IsFinite32(x) {
				return ValueBarRect{}, false
			}
		}
	}
	y := bounds.Y + (bounds.H-barH)/2
	if !kernelbase.IsFinite32(y) {
		return ValueBarRect{}, false
	}

	maxRadius := min(barW, barH) / 2
	radius := maxRadius
	if kernelbase.IsFinite32(cornerRadius) {
		if cornerRadius < 0 {
			radius = 0
		} else if cornerRadius < maxRadius {
			radius = cornerRadius
		}
	} else {
		radius = 0
	}

	return ValueBarRect{
		Rect:   Rect{X: x, Y: y, W: barW, H: barH},
		Radius: radius,
	}, true
}

// Cubic-bezier(0.22, 1, 0.36, 1) coefficients matching the value-bar ease-out curve.
const (
	valueBarEaseCX = 3 * float64(float32(0.22))
	valueBarEaseBX = 3*float64(float32(0.36)-float32(0.22)) - valueBarEaseCX
	valueBarEaseAX = 1 - valueBarEaseCX - valueBarEaseBX
	valueBarEaseCY = 3 * float64(float32(1))
	valueBarEaseBY = 3*float64(float32(1)-float32(1)) - valueBarEaseCY
	valueBarEaseAY = 1 - valueBarEaseCY - valueBarEaseBY
)

// ValueBarEase evaluates the cubic-bezier(0.22, 1, 0.36, 1) ease-out curve on
// [0, 1]. NaN, -Inf, and non-positive inputs return 0; +Inf and inputs >= 1
// return 1.
func ValueBarEase(x float32) float32 {
	if !(x > 0) {
		return 0
	}
	if x >= 1 {
		return 1
	}
	curveX := func(t float64) float64 {
		return ((valueBarEaseAX*t+valueBarEaseBX)*t + valueBarEaseCX) * t
	}
	// Newton's method, then bisection where the slope is too flat.
	X := float64(x)
	t := X
	for range 8 {
		dx := (3*valueBarEaseAX*t+2*valueBarEaseBX)*t + valueBarEaseCX
		if math.Abs(dx) < 1e-6 {
			break
		}
		e := curveX(t) - X
		if math.Abs(e) < 1e-7 {
			return kernelbase.Clamp01(float32(((valueBarEaseAY*t+valueBarEaseBY)*t + valueBarEaseCY) * t))
		}
		t -= e / dx
	}
	lo, hi := 0.0, 1.0
	t = X
	for range 40 {
		v := curveX(t)
		if math.Abs(v-X) < 1e-7 {
			break
		}
		if v < X {
			lo = t
		} else {
			hi = t
		}
		t = (lo + hi) / 2
	}
	return kernelbase.Clamp01(float32(((valueBarEaseAY*t+valueBarEaseBY)*t + valueBarEaseCY) * t))
}
