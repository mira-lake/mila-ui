package inputcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// FloatHorizontalPad is the default horizontal inset for floating-label inputs.
	FloatHorizontalPad float32 = 12
	// FloatIconGap is the spacing between a leading/trailing icon and editor text.
	FloatIconGap float32 = 8

	floatLabelScale        float32 = 0.85
	floatTrailingText      float32 = 4
	floatRevealOuterPad    float32 = 6
	floatNotchCubicKappa   float32 = 0.55228475
	floatNotchPad          float32 = 4
	floatNotchOpenStart    float32 = 0.35
	floatNotchSmallCenterY float32 = -1.5
	floatFocusHaloWidth    float32 = 2
)

// FloatSizeClass selects size-specific vertical metrics for FloatInput.
type FloatSizeClass uint8

const (
	// FloatSizeDefault corresponds to the standard medium control height.
	FloatSizeDefault FloatSizeClass = iota
	// FloatSizeSmall corresponds to the small control height.
	FloatSizeSmall
	// FloatSizeLarge corresponds to the large control height.
	FloatSizeLarge
)

// Rect is a pure 2D rectangle in logical DIP coordinates.
type Rect = kernelbase.Rect

// FloatMetrics describes vertical dimensions and label offset for FloatInside.
type FloatMetrics struct {
	Height       float32
	EditorPadTop float32
	EditorPadBot float32
	LabelOffsetY float32
}

// FloatTrailingLayout describes horizontal spacing for trailing end-icon and
// password reveal controls inside FloatInput.
type FloatTrailingLayout struct {
	HasTrailing   bool
	EditorPadEnd  float32
	RowPadStart   float32
	RowPadEnd     float32
	Gap           float32
	RevealSide    float32
	TotalEndInset float32
}

// FloatLabelTransform describes the interpolated floating label transform for
// the current progress value.
type FloatLabelTransform struct {
	Scale      float32
	OffsetY    float32
	OriginX    float32
	TranslateX float32
	CurrentEnd float32
}

// FloatNotchSpec parameterizes top-border cutout placement around a raised
// floating label.
type FloatNotchSpec struct {
	RaisedStart float32
	RaisedEnd   float32
	Radius      float32
	Open        float32
	RTL         bool
}

// FloatFocusRingGeometry holds outer focus-ring and optional halo bounds,
// radii, and round-cap notch insets.
type FloatFocusRingGeometry struct {
	OuterRect    Rect
	HaloRect     Rect
	RingRadius   float32
	HaloRadius   float32
	HaloWidth    float32
	HaloCapInset float32
	RingCapInset float32
}

// PathOpKind identifies one vector path command emitted for a notched border.
type PathOpKind = kernelbase.PathOpKind

const (
	// PathMoveTo starts a subpath at (X, Y).
	PathMoveTo = kernelbase.PathMoveTo
	// PathLineTo adds a straight segment to (X, Y).
	PathLineTo = kernelbase.PathLineTo
	// PathCubeTo adds a cubic Bezier segment with controls (X1, Y1), (X2, Y2) to (X, Y).
	PathCubeTo = kernelbase.PathCubeTo
)

// PathOp is one stack-allocated drawing command in a NotchedRectPath.
type PathOp = kernelbase.PathOp

// NotchedRectPath holds up to 10 path commands tracing an inset-aligned rounded
// rectangle outline with an opening along its top edge. When UseFallback is
// true, the opening collapsed and the caller should stroke an unbroken rounded
// rectangle instead.
type NotchedRectPath struct {
	Ops         [10]PathOp
	Count       int
	UseFallback bool
}

// ComputeFloatTrailingLayout calculates trailing insets and reveal button
// sizing from controlHeight, iconSize, and spaceInline using float32 arithmetic
// with overflow clamping for extreme inputs.
func ComputeFloatTrailingLayout(controlHeight, iconSize, spaceInline float32, hasEndIcon, hasReveal bool) FloatTrailingLayout {
	h := kernelbase.NonNegFinite32(controlHeight)
	icon := kernelbase.NonNegFinite32(iconSize)
	space := kernelbase.NonNegFinite32(spaceInline)
	revealSide := max(float32(0), h-8)
	switch {
	case hasEndIcon && hasReveal:
		total := FloatIconGap + icon + space + revealSide + floatRevealOuterPad
		if !kernelbase.IsFinite32(total) {
			total = math.MaxFloat32
		}
		return FloatTrailingLayout{
			HasTrailing:   true,
			EditorPadEnd:  0,
			RowPadStart:   FloatIconGap,
			RowPadEnd:     floatRevealOuterPad,
			Gap:           space,
			RevealSide:    revealSide,
			TotalEndInset: total,
		}
	case hasEndIcon:
		total := FloatIconGap + icon + FloatHorizontalPad
		if !kernelbase.IsFinite32(total) {
			total = math.MaxFloat32
		}
		return FloatTrailingLayout{
			HasTrailing:   true,
			EditorPadEnd:  0,
			RowPadStart:   FloatIconGap,
			RowPadEnd:     FloatHorizontalPad,
			RevealSide:    revealSide,
			TotalEndInset: total,
		}
	case hasReveal:
		total := floatTrailingText + floatTrailingText + revealSide + floatRevealOuterPad
		if !kernelbase.IsFinite32(total) {
			total = math.MaxFloat32
		}
		return FloatTrailingLayout{
			HasTrailing:   true,
			EditorPadEnd:  floatTrailingText,
			RowPadStart:   floatTrailingText,
			RowPadEnd:     floatRevealOuterPad,
			RevealSide:    revealSide,
			TotalEndInset: total,
		}
	default:
		return FloatTrailingLayout{
			EditorPadEnd:  FloatHorizontalPad,
			RevealSide:    revealSide,
			TotalEndInset: FloatHorizontalPad,
		}
	}
}

// FloatInsideMetrics returns the contained frame height, editor vertical
// padding, and raised label vertical offset for FloatInside.
func FloatInsideMetrics(size FloatSizeClass) FloatMetrics {
	switch size {
	case FloatSizeSmall:
		return FloatMetrics{
			Height:       46,
			EditorPadTop: 18,
			EditorPadBot: 4,
			LabelOffsetY: -10.5,
		}
	case FloatSizeLarge:
		return FloatMetrics{
			Height:       58,
			EditorPadTop: 22,
			EditorPadBot: 8,
			LabelOffsetY: -13.5,
		}
	default:
		return FloatMetrics{
			Height:       52,
			EditorPadTop: 20,
			EditorPadBot: 6,
			LabelOffsetY: -12,
		}
	}
}

// FloatNotchOffsetY computes the vertical translation required to center a
// raised FloatNotch label on the top border line.
func FloatNotchOffsetY(controlHeight, borderWidth float32, isSmall, underlined bool) float32 {
	ph := kernelbase.NonNegFinite32(controlHeight)
	bw := kernelbase.NonNegFinite32(borderWidth)
	if underlined {
		ph -= bw
	}
	targetY := bw * 0.5
	if isSmall {
		targetY = floatNotchSmallCenterY
	}
	return kernelbase.FiniteOrZero32(targetY - ph*0.5)
}

// FloatPlaceholderAlpha reports whether placeholder text should be rendered and
// its alpha multiplier [0, 1] as the floating label clears the input line.
func FloatPlaceholderAlpha(floatProgress float32, hasLabel bool) (show bool, alpha float32) {
	if !hasLabel {
		return true, 1
	}
	p := kernelbase.Clamp01(floatProgress)
	if p <= 0.5 {
		return false, 0
	}
	if p >= 1 {
		return true, 1
	}
	return true, min(float32(1), (p-0.5)*2)
}

// ComputeFloatInsideLabelTransform computes the floating label transform for
// FloatInside.
func ComputeFloatInsideLabelTransform(floatProgress, insideOffsetY float32, rtl bool) FloatLabelTransform {
	p := kernelbase.Clamp01(floatProgress)
	offY := float32(0)
	if kernelbase.IsFinite32(insideOffsetY) {
		offY = insideOffsetY * p
	}
	originX := float32(0)
	if rtl {
		originX = 1
	}
	return FloatLabelTransform{
		Scale:   1 - (1-floatLabelScale)*p,
		OffsetY: offY,
		OriginX: originX,
	}
}

// ComputeFloatNotchLabelTransform computes the floating label transform and
// animated end inset for FloatNotch using float32 evaluation order.
func ComputeFloatNotchLabelTransform(floatProgress, notchOffsetY, raisedStart, raisedEnd, restStart, restEnd float32, rtl bool) FloatLabelTransform {
	p := kernelbase.Clamp01(floatProgress)
	offY := float32(0)
	if kernelbase.IsFinite32(notchOffsetY) {
		offY = notchOffsetY * p
	}
	rs := kernelbase.NonNegFinite32(raisedStart)
	re := kernelbase.NonNegFinite32(raisedEnd)
	st := kernelbase.NonNegFinite32(restStart)
	en := kernelbase.NonNegFinite32(restEnd)
	shiftX := st - rs
	dir := float32(1)
	originX := float32(0)
	if rtl {
		dir = -1
		originX = 1
	}
	tx := kernelbase.FiniteOrZero32(dir * shiftX * (1 - p))
	curEnd := re + (en-re+shiftX)*(1-p)
	if !kernelbase.IsFinite32(curEnd) || curEnd < 0 {
		curEnd = re
	}
	return FloatLabelTransform{
		Scale:      1 - (1-floatLabelScale)*p,
		OffsetY:    offY,
		OriginX:    originX,
		TranslateX: tx,
		CurrentEnd: curEnd,
	}
}

// FloatNotchOpen maps floatProgress into the [0, 1] top-border opening ramp,
// remaining closed until floatProgress passes 0.35.
func FloatNotchOpen(floatProgress float32) float32 {
	if !kernelbase.IsFinite32(floatProgress) || floatProgress <= floatNotchOpenStart {
		return 0
	}
	if floatProgress >= 1 {
		return 1
	}
	return (floatProgress - floatNotchOpenStart) / (1 - floatNotchOpenStart)
}

// GapBounds computes the horizontal cutout [start, end] along the top border of
// r for a floating label whose committed layout width is laidLabelW, preserving
// float32 evaluation order for finite inputs and guarding non-finite/overflow cases.
// Callers supply the committed layout width of the actual floating label node
// so the cutout follows inherited Font(), LetterSpacing(), locale shaping, and
// single-line ellipsis truncation without re-shaping text during paint.
func (s FloatNotchSpec) GapBounds(r Rect, laidLabelW float32) (start, end float32, ok bool) {
	open := kernelbase.Clamp01(s.Open)
	if open <= 0 || !kernelbase.IsFiniteRect(r) ||
		!kernelbase.IsFinite32(laidLabelW) || !kernelbase.IsFinite32(s.RaisedStart) || !kernelbase.IsFinite32(s.RaisedEnd) || !kernelbase.IsFinite32(s.Radius) {
		return 0, 0, false
	}
	if r.W <= 0 || laidLabelW <= 0 {
		return 0, 0, false
	}
	raisedStart := max(float32(0), s.RaisedStart)
	raisedEnd := max(float32(0), s.RaisedEnd)
	radius := max(float32(0), s.Radius)

	boxW := max(float32(0), r.W-raisedStart-raisedEnd)
	if !kernelbase.PosFinite32(boxW) {
		return 0, 0, false
	}
	renderedW := min(laidLabelW, boxW) * floatLabelScale
	if !kernelbase.PosFinite32(renderedW) {
		return 0, 0, false
	}

	var fullStart, fullEnd float32
	if s.RTL {
		fullEnd = r.X + r.W - raisedStart + floatNotchPad
		fullStart = r.X + r.W - raisedStart - renderedW - floatNotchPad
	} else {
		fullStart = r.X + raisedStart - floatNotchPad
		fullEnd = r.X + raisedStart + renderedW + floatNotchPad
	}

	minX := r.X + radius + 1
	maxX := r.X + r.W - radius - 1
	if !kernelbase.IsFinite32(fullStart) || !kernelbase.IsFinite32(fullEnd) || !kernelbase.IsFinite32(minX) || !kernelbase.IsFinite32(maxX) {
		return 0, 0, false
	}
	fullStart = max(fullStart, minX)
	fullEnd = min(fullEnd, maxX)
	if fullEnd <= fullStart {
		return 0, 0, false
	}

	mid := (fullStart + fullEnd) * 0.5
	half := (fullEnd - fullStart) * 0.5 * open
	start = mid - half
	end = mid + half
	if !kernelbase.IsFinite32(mid) || !kernelbase.IsFinite32(half) || !kernelbase.IsFinite32(start) || !kernelbase.IsFinite32(end) || end <= start {
		return 0, 0, false
	}
	return start, end, true
}

// ComputeFloatFocusRingGeometry computes expanded outer focus ring and halo
// rectangles, corner radii, and round-cap gap insets around r using float32
// arithmetic with explicit overflow fallback.
func ComputeFloatFocusRingGeometry(r Rect, radius, offset, width float32) FloatFocusRingGeometry {
	if !kernelbase.IsFiniteRect(r) {
		return FloatFocusRingGeometry{}
	}
	rad := kernelbase.NonNegFinite32(radius)
	off := kernelbase.FiniteOrZero32(offset)
	w := kernelbase.NonNegFinite32(width)
	expand := off + w
	outer := Rect{
		X: r.X - expand,
		Y: r.Y - expand,
		W: r.W + 2*expand,
		H: r.H + 2*expand,
	}
	ringRadius := max(float32(0), rad+expand)
	haloW := floatFocusHaloWidth
	halo := Rect{
		X: outer.X - haloW,
		Y: outer.Y - haloW,
		W: outer.W + 2*haloW,
		H: outer.H + 2*haloW,
	}
	haloRadius := max(float32(0), ringRadius+haloW)
	if !kernelbase.IsFinite32(expand) ||
		!kernelbase.IsFiniteRect(outer) ||
		!kernelbase.IsFiniteRect(halo) ||
		!kernelbase.IsFinite32(ringRadius) || !kernelbase.IsFinite32(haloRadius) {
		return FloatFocusRingGeometry{}
	}
	return FloatFocusRingGeometry{
		OuterRect:    outer,
		HaloRect:     halo,
		RingRadius:   ringRadius,
		HaloRadius:   haloRadius,
		HaloWidth:    floatFocusHaloWidth,
		HaloCapInset: floatFocusHaloWidth * 0.5,
		RingCapInset: w * 0.5,
	}
}

// BuildNotchedRectPath emits an inset-aligned rounded rectangle outline with a
// horizontal opening along its top edge between gapStart and gapEnd, preserving
// float32 evaluation order for finite inputs. Returns (path, false) when r or
// width is degenerate or non-finite so nothing should paint, and
// (NotchedRectPath{UseFallback: true}, true) when the clamped gap collapses so
// the caller should stroke an unbroken rounded rectangle.
func BuildNotchedRectPath(r Rect, radius, width, gapStart, gapEnd float32) (NotchedRectPath, bool) {
	if !kernelbase.IsFiniteRect(r) ||
		!kernelbase.IsFinite32(radius) || !kernelbase.IsFinite32(width) || !kernelbase.IsFinite32(gapStart) || !kernelbase.IsFinite32(gapEnd) {
		return NotchedRectPath{}, false
	}
	if r.W <= 0 || r.H <= 0 || width <= 0 {
		return NotchedRectPath{}, false
	}
	half := width * 0.5
	x0, y0 := r.X+half, r.Y+half
	x1, y1 := r.X+r.W-half, r.Y+r.H-half
	if !kernelbase.IsFinite32(x0) || !kernelbase.IsFinite32(y0) || !kernelbase.IsFinite32(x1) || !kernelbase.IsFinite32(y1) || x1 <= x0 || y1 <= y0 {
		return NotchedRectPath{}, false
	}

	cr := max(float32(0), radius-half)
	spanW := (x1 - x0) * 0.5
	spanH := (y1 - y0) * 0.5
	if !kernelbase.IsFinite32(spanW) || !kernelbase.IsFinite32(spanH) {
		return NotchedRectPath{}, false
	}
	cr = min(cr, min(spanW, spanH))

	minGap := x0 + cr
	maxGap := x1 - cr
	gs := max(gapStart, minGap)
	ge := min(gapEnd, maxGap)
	if !kernelbase.IsFinite32(gs) || !kernelbase.IsFinite32(ge) || ge <= gs {
		return NotchedRectPath{UseFallback: true}, true
	}

	var out NotchedRectPath
	emit := func(op PathOp) {
		out.Ops[out.Count] = op
		out.Count++
	}
	emit(PathOp{Kind: PathMoveTo, X: ge, Y: y0})
	if cr <= 0 {
		emit(PathOp{Kind: PathLineTo, X: x1, Y: y0})
		emit(PathOp{Kind: PathLineTo, X: x1, Y: y1})
		emit(PathOp{Kind: PathLineTo, X: x0, Y: y1})
		emit(PathOp{Kind: PathLineTo, X: x0, Y: y0})
		emit(PathOp{Kind: PathLineTo, X: gs, Y: y0})
		return out, true
	}

	k := cr * floatNotchCubicKappa
	if ge < x1-cr {
		emit(PathOp{Kind: PathLineTo, X: x1 - cr, Y: y0})
	}
	emit(PathOp{Kind: PathCubeTo, X1: x1 - cr + k, Y1: y0, X2: x1, Y2: y0 + cr - k, X: x1, Y: y0 + cr})
	emit(PathOp{Kind: PathLineTo, X: x1, Y: y1 - cr})
	emit(PathOp{Kind: PathCubeTo, X1: x1, Y1: y1 - cr + k, X2: x1 - cr + k, Y2: y1, X: x1 - cr, Y: y1})
	emit(PathOp{Kind: PathLineTo, X: x0 + cr, Y: y1})
	emit(PathOp{Kind: PathCubeTo, X1: x0 + cr - k, Y1: y1, X2: x0, Y2: y1 - cr + k, X: x0, Y: y1 - cr})
	emit(PathOp{Kind: PathLineTo, X: x0, Y: y0 + cr})
	emit(PathOp{Kind: PathCubeTo, X1: x0, Y1: y0 + cr - k, X2: x0 + cr - k, Y2: y0, X: x0 + cr, Y: y0})
	if gs > x0+cr {
		emit(PathOp{Kind: PathLineTo, X: gs, Y: y0})
	}
	return out, true
}
