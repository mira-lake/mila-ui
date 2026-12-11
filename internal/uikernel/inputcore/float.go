package inputcore

import "math"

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
type Rect struct {
	X, Y, W, H float32
}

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
type PathOpKind uint8

const (
	// PathMoveTo starts a subpath at (X, Y).
	PathMoveTo PathOpKind = iota
	// PathLineTo adds a straight segment to (X, Y).
	PathLineTo
	// PathCubeTo adds a cubic Bezier segment with controls (X1, Y1), (X2, Y2) to (X, Y).
	PathCubeTo
)

// PathOp is one stack-allocated drawing command in a NotchedRectPath.
type PathOp struct {
	Kind                 PathOpKind
	X1, Y1, X2, Y2, X, Y float32
}

// NotchedRectPath holds up to 10 path commands tracing an inset-aligned rounded
// rectangle outline with an opening along its top edge. When UseFallback is
// true, the opening collapsed and the caller should stroke an unbroken rounded
// rectangle instead.
type NotchedRectPath struct {
	Ops         [10]PathOp
	Count       int
	UseFallback bool
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func sanitizeNonNeg32(v float32) float32 {
	if !isFinite32(v) || v < 0 {
		return 0
	}
	return v
}

func clampUnit32(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// ComputeFloatTrailingLayout calculates trailing insets and reveal button
// sizing from controlHeight, iconSize, and spaceInline using float32 arithmetic
// with overflow clamping for extreme inputs.
func ComputeFloatTrailingLayout(controlHeight, iconSize, spaceInline float32, hasEndIcon, hasReveal bool) FloatTrailingLayout {
	h := sanitizeNonNeg32(controlHeight)
	icon := sanitizeNonNeg32(iconSize)
	space := sanitizeNonNeg32(spaceInline)
	revealSide := max(float32(0), h-8)
	switch {
	case hasEndIcon && hasReveal:
		total := FloatIconGap + icon + space + revealSide + floatRevealOuterPad
		if !isFinite32(total) {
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
		if !isFinite32(total) {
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
		if !isFinite32(total) {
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
	ph := sanitizeNonNeg32(controlHeight)
	bw := sanitizeNonNeg32(borderWidth)
	if underlined {
		ph -= bw
	}
	targetY := bw * 0.5
	if isSmall {
		targetY = floatNotchSmallCenterY
	}
	out := targetY - ph*0.5
	if !isFinite32(out) {
		return 0
	}
	return out
}

// FloatPlaceholderAlpha reports whether placeholder text should be rendered and
// its alpha multiplier [0, 1] as the floating label clears the input line.
func FloatPlaceholderAlpha(floatProgress float32, hasLabel bool) (show bool, alpha float32) {
	if !hasLabel {
		return true, 1
	}
	p := clampUnit32(floatProgress)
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
	p := clampUnit32(floatProgress)
	offY := float32(0)
	if isFinite32(insideOffsetY) {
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
	p := clampUnit32(floatProgress)
	offY := float32(0)
	if isFinite32(notchOffsetY) {
		offY = notchOffsetY * p
	}
	rs := sanitizeNonNeg32(raisedStart)
	re := sanitizeNonNeg32(raisedEnd)
	st := sanitizeNonNeg32(restStart)
	en := sanitizeNonNeg32(restEnd)
	shiftX := st - rs
	dir := float32(1)
	originX := float32(0)
	if rtl {
		dir = -1
		originX = 1
	}
	tx := dir * shiftX * (1 - p)
	if !isFinite32(tx) {
		tx = 0
	}
	curEnd := re + (en-re+shiftX)*(1-p)
	if !isFinite32(curEnd) || curEnd < 0 {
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
	if !isFinite32(floatProgress) || floatProgress <= floatNotchOpenStart {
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
	open := clampUnit32(s.Open)
	if open <= 0 || !isFinite32(r.X) || !isFinite32(r.Y) || !isFinite32(r.W) || !isFinite32(r.H) ||
		!isFinite32(laidLabelW) || !isFinite32(s.RaisedStart) || !isFinite32(s.RaisedEnd) || !isFinite32(s.Radius) {
		return 0, 0, false
	}
	if r.W <= 0 || laidLabelW <= 0 {
		return 0, 0, false
	}
	raisedStart := max(float32(0), s.RaisedStart)
	raisedEnd := max(float32(0), s.RaisedEnd)
	radius := max(float32(0), s.Radius)

	boxW := max(float32(0), r.W-raisedStart-raisedEnd)
	if !isFinite32(boxW) || boxW <= 0 {
		return 0, 0, false
	}
	renderedW := min(laidLabelW, boxW) * floatLabelScale
	if !isFinite32(renderedW) || renderedW <= 0 {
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
	if !isFinite32(fullStart) || !isFinite32(fullEnd) || !isFinite32(minX) || !isFinite32(maxX) {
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
	if !isFinite32(mid) || !isFinite32(half) || !isFinite32(start) || !isFinite32(end) || end <= start {
		return 0, 0, false
	}
	return start, end, true
}

// ComputeFloatFocusRingGeometry computes expanded outer focus ring and halo
// rectangles, corner radii, and round-cap gap insets around r using float32
// arithmetic with explicit overflow fallback.
func ComputeFloatFocusRingGeometry(r Rect, radius, offset, width float32) FloatFocusRingGeometry {
	if !isFinite32(r.X) || !isFinite32(r.Y) || !isFinite32(r.W) || !isFinite32(r.H) {
		return FloatFocusRingGeometry{}
	}
	rad := sanitizeNonNeg32(radius)
	off := float32(0)
	if isFinite32(offset) {
		off = offset
	}
	w := sanitizeNonNeg32(width)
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
	if !isFinite32(expand) ||
		!isFinite32(outer.X) || !isFinite32(outer.Y) || !isFinite32(outer.W) || !isFinite32(outer.H) ||
		!isFinite32(halo.X) || !isFinite32(halo.Y) || !isFinite32(halo.W) || !isFinite32(halo.H) ||
		!isFinite32(ringRadius) || !isFinite32(haloRadius) {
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
	if !isFinite32(r.X) || !isFinite32(r.Y) || !isFinite32(r.W) || !isFinite32(r.H) ||
		!isFinite32(radius) || !isFinite32(width) || !isFinite32(gapStart) || !isFinite32(gapEnd) {
		return NotchedRectPath{}, false
	}
	if r.W <= 0 || r.H <= 0 || width <= 0 {
		return NotchedRectPath{}, false
	}
	half := width * 0.5
	x0, y0 := r.X+half, r.Y+half
	x1, y1 := r.X+r.W-half, r.Y+r.H-half
	if !isFinite32(x0) || !isFinite32(y0) || !isFinite32(x1) || !isFinite32(y1) || x1 <= x0 || y1 <= y0 {
		return NotchedRectPath{}, false
	}

	cr := max(float32(0), radius-half)
	spanW := (x1 - x0) * 0.5
	spanH := (y1 - y0) * 0.5
	if !isFinite32(spanW) || !isFinite32(spanH) {
		return NotchedRectPath{}, false
	}
	cr = min(cr, min(spanW, spanH))

	minGap := x0 + cr
	maxGap := x1 - cr
	gs := max(gapStart, minGap)
	ge := min(gapEnd, maxGap)
	if !isFinite32(gs) || !isFinite32(ge) || ge <= gs {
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
