package slidercore

// Precision slider track, thumb, and tick geometry constants in DIP.
const (
	PrecisionTrackHeight     float32 = 4
	PrecisionThumbRestR      float32 = 8
	PrecisionThumbHoverR     float32 = 8.5
	PrecisionThumbActiveR    float32 = 9
	PrecisionThumbInnerR     float32 = 6
	PrecisionThumbHCInnerR   float32 = 5
	PrecisionTickWidth       float32 = 1.5
	PrecisionTickHeight      float32 = 3.5
	PrecisionTickOffsetBelow float32 = 12
	PrecisionMaxTicks                = 61
)

// PrecisionTrackGeometry holds the precomputed track, fill, and tick span
// layout for a precision single or range slider.
type PrecisionTrackGeometry struct {
	Valid       bool
	TrackRect   Rect
	TrackRadius float32
	HasFill     bool
	FillRect    Rect
	XMin        float32
	XMax        float32
	TickY       float32
	FillLeft    float32
	FillRight   float32
}

// PrecisionTick describes one painted tick mark beneath a precision track.
type PrecisionTick struct {
	Rect   Rect
	Radius float32
	Filled bool
}

// PrecisionThumbGeometry holds the computed concentric ring and optional focus
// halo geometry for a precision slider thumb.
type PrecisionThumbGeometry struct {
	OuterR     float32
	InnerR     float32
	RingW      float32
	OuterRect  Rect
	InnerRect  Rect
	HasHalo    bool
	HaloRect   Rect
	HaloRadius float32
}

// PrecisionFillStart returns the track edge where a single precision slider's
// active fill begins, accounting for layout direction.
func PrecisionFillStart(x, width, inset float32, rtl bool) float32 {
	if !IsFinite32(x) || !IsFinite32(width) || !IsFinite32(inset) {
		return 0
	}
	if rtl {
		return min(x+width, x+width-inset+PrecisionThumbRestR)
	}
	return max(x, x+inset-PrecisionThumbRestR)
}

// ComputePrecisionTrack computes the capsule track, active fill rectangle, and
// tick baseline coordinates inside bounds r.
func ComputePrecisionTrack(r Rect, inset, cy, fillStartX, fillEndX float32) PrecisionTrackGeometry {
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !IsFinite32(r.W) || !IsFinite32(r.H) ||
		!IsFinite32(r.X+r.W) || !IsFinite32(r.Y+r.H) ||
		!IsFinite32(inset) || !IsFinite32(cy) || !IsFinite32(fillStartX) || !IsFinite32(fillEndX) ||
		r.W <= 0 || r.H <= 0 {
		return PrecisionTrackGeometry{}
	}
	xMin := r.X + inset
	xMax := r.X + r.W - inset
	if xMax < xMin {
		mid := r.X + r.W/2
		xMin, xMax = mid, mid
	}
	trackLeft := max(r.X, xMin-PrecisionThumbRestR)
	trackRight := min(r.X+r.W, xMax+PrecisionThumbRestR)
	trackW := max(0, trackRight-trackLeft)
	if trackW <= 0 {
		return PrecisionTrackGeometry{}
	}
	trackR := PrecisionTrackHeight / 2
	trackRect := Rect{
		X: trackLeft,
		Y: cy - trackR,
		W: trackW,
		H: PrecisionTrackHeight,
	}
	fl := max(trackLeft, min(fillStartX, fillEndX))
	fr := min(trackRight, max(fillStartX, fillEndX))
	hasFill := fr > fl
	var fillRect Rect
	if hasFill {
		fillRect = Rect{
			X: fl,
			Y: trackRect.Y,
			W: fr - fl,
			H: PrecisionTrackHeight,
		}
	}
	return PrecisionTrackGeometry{
		Valid:       true,
		TrackRect:   trackRect,
		TrackRadius: trackR,
		HasFill:     hasFill,
		FillRect:    fillRect,
		XMin:        xMin,
		XMax:        xMax,
		TickY:       cy + PrecisionTickOffsetBelow,
		FillLeft:    fl,
		FillRight:   fr,
	}
}

// AppendPrecisionTicks appends the tick mark descriptors for geom into dst,
// reusing caller-owned capacity with zero heap allocations.
func AppendPrecisionTicks(dst []PrecisionTick, geom PrecisionTrackGeometry, ticks int) []PrecisionTick {
	if !geom.Valid || ticks <= 1 {
		return dst
	}
	if ticks > PrecisionMaxTicks {
		ticks = PrecisionMaxTicks
	}
	span := max(0, geom.XMax-geom.XMin)
	tickR := PrecisionTickWidth / 2
	for i := range ticks {
		tx := geom.XMin + span*(float32(i)/float32(ticks-1))
		filled := geom.HasFill && tx >= geom.FillLeft-0.5 && tx <= geom.FillRight+0.5
		dst = append(dst, PrecisionTick{
			Rect: Rect{
				X: tx - tickR,
				Y: geom.TickY,
				W: PrecisionTickWidth,
				H: PrecisionTickHeight,
			},
			Radius: tickR,
			Filled: filled,
		})
	}
	return dst
}

// ComputePrecisionThumb computes the hollow-ring thumb radii, concentric rects,
// and optional outer focus halo geometry at center (cx, cy).
func ComputePrecisionThumb(
	cx, cy, hover, active, borderWidthStrong, focusOffset, focusWidth float32,
	highContrast, focused, hasHaloColor bool,
) PrecisionThumbGeometry {
	if !IsFinite32(cx) {
		cx = 0
	}
	if !IsFinite32(cy) {
		cy = 0
	}
	if !IsFinite32(hover) {
		hover = 0
	}
	if !IsFinite32(active) {
		active = 0
	}
	if !IsFinite32(borderWidthStrong) || borderWidthStrong < 0 {
		borderWidthStrong = 0
	}
	hover = max(0, min(1, hover))
	active = max(0, min(1, active))
	emphasis := max(hover, active)
	outerR := PrecisionThumbRestR +
		(PrecisionThumbHoverR-PrecisionThumbRestR)*emphasis +
		(PrecisionThumbActiveR-PrecisionThumbHoverR)*active
	innerR := PrecisionThumbInnerR
	if highContrast {
		innerR = PrecisionThumbHCInnerR
	}
	ringW := max(borderWidthStrong, outerR-innerR)
	outerRect := Rect{
		X: cx - outerR,
		Y: cy - outerR,
		W: 2 * outerR,
		H: 2 * outerR,
	}
	innerRect := Rect{
		X: cx - innerR,
		Y: cy - innerR,
		W: 2 * innerR,
		H: 2 * innerR,
	}
	out := PrecisionThumbGeometry{
		OuterR:    outerR,
		InnerR:    innerR,
		RingW:     ringW,
		OuterRect: outerRect,
		InnerRect: innerRect,
	}
	if focused && hasHaloColor {
		width := focusWidth
		if !IsFinite32(width) || width <= 0 {
			width = borderWidthStrong
		}
		if !IsFinite32(focusOffset) {
			focusOffset = 0
		}
		haloD := focusOffset + width + borderWidthStrong
		out.HasHalo = true
		out.HaloRect = Rect{
			X: outerRect.X - haloD,
			Y: outerRect.Y - haloD,
			W: outerRect.W + 2*haloD,
			H: outerRect.H + 2*haloD,
		}
		out.HaloRadius = max(0, outerR+haloD)
	}
	return out
}
