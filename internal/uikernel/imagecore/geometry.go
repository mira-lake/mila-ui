package imagecore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	defaultThumbnailWidth  = float32(240)
	defaultThumbnailHeight = float32(156)

	narrowChromeWidth    = float32(520)
	narrowStageSideWidth = float32(560)
	stageTopPadding      = float32(64)
	stageBottomPadding   = float32(24)
	footerSingleLineH    = float32(32)
	footerTwoLineH       = float32(56)
	footerClearanceGap   = float32(16)
	minFlightScale       = float32(0.04)
	maxFlightScale       = float32(4.0)

	// MaxSVGRasterPixels caps SVG rasterization below the 4096-pixel backend
	// ceiling with margin for fractional display scale rounding.
	MaxSVGRasterPixels  = 4094
	minSVGQuantizePx    = 32
	svgHysteresisFactor = 1.75
)

var svgRasterTiers = [...]int{32, 64, 128, 256, 512, 1024, 2048, MaxSVGRasterPixels}

func nearestSVGTier(v float64) int {
	for i := 0; i < len(svgRasterTiers)-1; i++ {
		t0 := float64(svgRasterTiers[i])
		t1 := float64(svgRasterTiers[i+1])
		if v*v < t0*t1 {
			return svgRasterTiers[i]
		}
	}
	return svgRasterTiers[len(svgRasterTiers)-1]
}

// Rect represents a 2D rectangle in device-independent pixels (DIPs).
type Rect struct {
	X, Y, W, H float32
}

func (r Rect) valid() bool {
	return isFinite(r.X) && isFinite(r.Y) && finitePositive(r.W) && finitePositive(r.H)
}

// Contains reports whether the finite point (x, y) lies inside the half-open
// rectangle [X, X+W) x [Y, Y+H).
func (r Rect) Contains(x, y float32) bool {
	if !r.valid() || !isFinite(x) || !isFinite(y) {
		return false
	}
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

// StageInput describes the window dimensions, decoded image size, top toolbar
// clearance, and footer visibility flags used to resolve the viewer stage and
// caption clearance.
type StageInput struct {
	WindowW          float32
	WindowH          float32
	ImageW           float32
	ImageH           float32
	ToolbarClearance float32
	HasImage         bool
	HasTitle         bool
	HasCaption       bool
	HasMetadata      bool
	Loading          bool
	HasError         bool
	HideCaption      bool
}

func (in StageInput) hasValidImage() bool {
	return in.HasImage && ValidImageSize(in.ImageW, in.ImageH)
}

func (in StageInput) footerHeight() float32 {
	top := !in.HideCaption && (in.HasTitle || in.HasMetadata)
	sub := (!in.HideCaption && in.HasCaption) || ((in.Loading || in.HasError) && in.hasValidImage())
	switch {
	case top && sub:
		return footerTwoLineH
	case top || sub:
		return footerSingleLineH
	default:
		return 0
	}
}

func stageHeight(windowH, topPad, chromePadY, footerH float32) float32 {
	bottomPad := stageBottomPadding
	if footerH > 0 {
		bottomPad = chromePadY + footerH + footerClearanceGap
	}
	return min(windowH, max(float32(1), windowH-topPad-bottomPad))
}

// Keep finite positive image dimensions representable at extreme scales.
func scaledSpan(span, scale float32) float32 {
	v := span * scale
	if v > math.MaxFloat32 {
		return math.MaxFloat32
	}
	if v == 0 && span > 0 {
		return math.SmallestNonzeroFloat32
	}
	return v
}

// StageLayout holds the computed stage bounds, caption-clearance geometry,
// resolved zoom scale, and target image spans for one viewer build pass.
type StageLayout struct {
	WindowW    float32
	WindowH    float32
	ImageW     float32
	ImageH     float32
	HasImage   bool
	HasFooter  bool
	stage      Rect
	CenterX    float32
	CenterY    float32
	FitScale   float32
	Scale      float32
	FitW       float32
	FitH       float32
	TargetW    float32
	TargetH    float32
	CanPan     bool
	EmptyMaxW  float32
	FooterMaxW float32
	FooterPadY float32
}

// FlightMotion holds the trigger-aligned enter and exit transform deltas and
// clamped scale factors for a single-image opening/closing flight.
type FlightMotion struct {
	HasTrigger bool
	EnterX     float32
	EnterY     float32
	EnterScale float32
	ExitX      float32
	ExitY      float32
	ExitScale  float32
}

// ImageRect returns the stage-centered image rectangle for the currently shown
// dimensions and pan offset. Non-finite inputs normalize safely to zero.
func (l StageLayout) ImageRect(shownW, shownH, shownPanX, shownPanY float32) Rect {
	w := finiteNonNegative(shownW)
	h := finiteNonNegative(shownH)
	px := finiteOrZero(shownPanX)
	py := finiteOrZero(shownPanY)
	cx := finiteOrZero(l.CenterX)
	cy := finiteOrZero(l.CenterY)
	return Rect{
		X: cx + px - w*0.5,
		Y: cy + py - h*0.5,
		W: w,
		H: h,
	}
}

// SnapDevicePixel rounds a device-pixel coordinate using the same half-up
// snapping rule used by the rendering layer.
func SnapDevicePixel(v float32) float32 {
	return float32(math.Floor(float64(v) + 0.5 + 1e-3))
}

// PaintedImageRect returns the device-pixel-snapped pre-flight image rectangle
// in window DIPs, guaranteeing at least one device pixel of thickness along
// each axis so ultra-thin images stay both visible and clickable without
// changing logical zoom or aspect ratio.
func (l StageLayout) PaintedImageRect(shownW, shownH, shownPanX, shownPanY, dpiScale float32) Rect {
	raw := l.ImageRect(shownW, shownH, shownPanX, shownPanY)
	if !(raw.W > 0) || !(raw.H > 0) {
		return Rect{}
	}
	scale := dpiScale
	if !finitePositive(scale) {
		scale = 1
	}
	dx0 := SnapDevicePixel(raw.X * scale)
	dy0 := SnapDevicePixel(raw.Y * scale)
	dx1 := SnapDevicePixel((raw.X + raw.W) * scale)
	dy1 := SnapDevicePixel((raw.Y + raw.H) * scale)
	if dx1 <= dx0 {
		cx := SnapDevicePixel((raw.X + raw.W*0.5) * scale)
		dx0, dx1 = cx, cx+1
	}
	if dy1 <= dy0 {
		cy := SnapDevicePixel((raw.Y + raw.H*0.5) * scale)
		dy0, dy1 = cy, cy+1
	}
	// At extreme spans the device-pixel range may exceed float32.
	if !ValidImageSize(dx1-dx0, dy1-dy0) {
		raw.W = max(raw.W, 1/scale)
		raw.H = max(raw.H, 1/scale)
		return raw
	}
	return Rect{
		X: dx0 / scale,
		Y: dy0 / scale,
		W: (dx1 - dx0) / scale,
		H: (dy1 - dy0) / scale,
	}
}

// ScreenImageRect returns the painted image rectangle in window DIPs after
// snapping to device pixels and composing the outer flight translation and
// scale (anchored at the stage center) over the inner shown rectangle.
func (l StageLayout) ScreenImageRect(shownW, shownH, shownPanX, shownPanY, flightX, flightY, flightScale, dpiScale float32) Rect {
	fs := finiteNonNegative(flightScale)
	if fs <= 0 {
		return Rect{}
	}
	painted := l.PaintedImageRect(shownW, shownH, shownPanX, shownPanY, dpiScale)
	if !painted.valid() {
		return Rect{}
	}
	fx := finiteOrZero(flightX)
	fy := finiteOrZero(flightY)
	if fx == 0 && fy == 0 && fs == 1 {
		return painted
	}
	cx := finiteOrZero(l.CenterX)
	cy := finiteOrZero(l.CenterY)
	return Rect{
		X: cx + fx + (painted.X-cx)*fs,
		Y: cy + fy + (painted.Y-cy)*fs,
		W: finiteNonNegative(painted.W * fs),
		H: finiteNonNegative(painted.H * fs),
	}
}

// FlightToInnerPoint maps a window DIP coordinate through the inverse of the
// active outer flight transform into the inner stage coordinate space.
func (l StageLayout) FlightToInnerPoint(px, py, flightX, flightY, flightScale float32) (float32, float32) {
	fs := finiteNonNegative(flightScale)
	fx := finiteOrZero(flightX)
	fy := finiteOrZero(flightY)
	if !(fs > 0) || (fx == 0 && fy == 0 && fs == 1) || !isFinite(px) || !isFinite(py) {
		return px, py
	}
	cx := finiteOrZero(l.CenterX)
	cy := finiteOrZero(l.CenterY)
	return cx + (px-cx-fx)/fs, cy + (py-cy-fy)/fs
}

// ImageOverflows reports whether the shown image dimensions exceed the fitted
// stage bounds by more than half a DIP, allowing for fit rounding.
func (l StageLayout) ImageOverflows(shownW, shownH float32) bool {
	if !l.stage.valid() {
		return false
	}
	return l.stage.overflows(finiteOrZero(shownW), finiteOrZero(shownH))
}

func (stage Rect) overflows(w, h float32) bool {
	return w > stage.W+0.5 || h > stage.H+0.5
}

// CanPanDelta reports whether applying pan delta (dx, dy) against the currently
// visible image dimensions and pan offset would move the clamped pan position.
func (l StageLayout) CanPanDelta(shownW, shownH, panX, panY, dx, dy float32) bool {
	if !l.stage.valid() || !finitePositive(shownW) || !finitePositive(shownH) || !isFinite(dx) || !isFinite(dy) {
		return false
	}
	if !l.stage.overflows(shownW, shownH) {
		return false
	}
	curX := clampPanAxis(finiteOrZero(panX), shownW, l.stage.W)
	curY := clampPanAxis(finiteOrZero(panY), shownH, l.stage.H)
	nextX := clampPanAxis(curX+dx, shownW, l.stage.W)
	nextY := clampPanAxis(curY+dy, shownH, l.stage.H)
	return nextX != curX || nextY != curY
}

// SVGRasterSize computes integer device-pixel raster dimensions (pw, ph) for
// an SVG drawn at (wantW, wantH) DIPs at dpiScale, capped to MaxSVGRasterPixels.
// Cached dimensions must be from the same SVG geometry.
// While gestureActive is true and a cached size is present, it reuses the
// cached dimensions inside a centered 1.75x hysteresis band and otherwise picks
// the nearest power-of-two tier so continuous pinch/wheel gestures avoid
// per-frame re-rasterization and reverse-boundary thrashing.
func SVGRasterSize(wantW, wantH, dpiScale float32, cachedW, cachedH int, gestureActive bool) (pw, ph int) {
	if !finitePositive(wantW) || !finitePositive(wantH) {
		return 0, 0
	}
	scale := dpiScale
	if !finitePositive(scale) {
		scale = 1
	}
	dw := float64(wantW) * float64(scale)
	dh := float64(wantH) * float64(scale)
	maxDim := max(dw, dh)
	if maxDim > MaxSVGRasterPixels {
		factor := float64(MaxSVGRasterPixels) / maxDim
		dw *= factor
		dh *= factor
		maxDim = float64(MaxSVGRasterPixels)
	}
	exactW := max(1, min(MaxSVGRasterPixels, int(math.Round(dw))))
	exactH := max(1, min(MaxSVGRasterPixels, int(math.Round(dh))))

	if !gestureActive {
		return exactW, exactH
	}
	if maxDim < float64(minSVGQuantizePx) {
		if cachedW > 0 && cachedH > 0 && max(cachedW, cachedH) == minSVGQuantizePx {
			return cachedW, cachedH
		}
		ratio := float64(minSVGQuantizePx) / maxDim
		qw := max(1, min(MaxSVGRasterPixels, int(math.Round(dw*ratio))))
		qh := max(1, min(MaxSVGRasterPixels, int(math.Round(dh*ratio))))
		return qw, qh
	}
	if cachedW > 0 && cachedH > 0 && max(cachedW, cachedH) <= MaxSVGRasterPixels {
		cachedMajor := float64(max(cachedW, cachedH))
		if maxDim*svgHysteresisFactor >= cachedMajor && maxDim <= cachedMajor*svgHysteresisFactor {
			return cachedW, cachedH
		}
	}
	tier := nearestSVGTier(maxDim)
	// Scale from unrounded maxDim so the quantized major axis equals tier
	// exactly without rounding drift at small sizes.
	ratio := float64(tier) / maxDim
	qw := max(1, min(MaxSVGRasterPixels, int(math.Round(dw*ratio))))
	qh := max(1, min(MaxSVGRasterPixels, int(math.Round(dh*ratio))))
	return qw, qh
}

// FlightMotion computes continuous enter and exit flight deltas from a live
// trigger rectangle to the currently shown image. When trigger
// is invalid or lies completely outside the window, HasTrigger is false so
// callers fall back to an in-place fade.
func (l StageLayout) FlightMotion(shownW, shownH, shownPanX, shownPanY float32, trigger Rect) FlightMotion {
	if !trigger.valid() || !finitePositive(l.FitW) || !finitePositive(l.FitH) || !finitePositive(shownW) || !finitePositive(shownH) {
		return FlightMotion{}
	}
	if !isFinite(l.CenterX) || !isFinite(l.CenterY) {
		return FlightMotion{}
	}
	if finitePositive(l.WindowW) && finitePositive(l.WindowH) {
		if trigger.X+trigger.W <= 0 || trigger.X >= l.WindowW ||
			trigger.Y+trigger.H <= 0 || trigger.Y >= l.WindowH {
			return FlightMotion{}
		}
	}
	tcx := trigger.X + trigger.W*0.5
	tcy := trigger.Y + trigger.H*0.5

	ratio := minFiniteRatio(trigger.W, shownW, trigger.H, shownH)
	scale := clampFinite(ratio, minFlightScale, maxFlightScale)
	// The outer flight scale also scales the inner pan about the stage center.
	x := tcx - l.CenterX - scale*finiteOrZero(shownPanX)
	y := tcy - l.CenterY - scale*finiteOrZero(shownPanY)
	if !isFinite(x) || !isFinite(y) {
		return FlightMotion{}
	}
	return FlightMotion{
		HasTrigger: true,
		EnterX:     x,
		EnterY:     y,
		EnterScale: scale,
		ExitX:      x,
		ExitY:      y,
		ExitScale:  scale,
	}
}

// ValidImageSize reports whether width and height are both finite and positive.
func ValidImageSize(width, height float32) bool {
	return finitePositive(width) && finitePositive(height)
}

// ThumbnailMetrics normalizes caller-supplied thumbnail dimensions and corner
// radius, falling back to standard card proportions and fallbackRadius on
// non-finite or non-positive inputs.
func ThumbnailMetrics(width, height, radius, fallbackRadius float32) (w, h, r float32) {
	w = finitePositiveOr(width, defaultThumbnailWidth)
	h = finitePositiveOr(height, defaultThumbnailHeight)
	fb := finiteNonNegative(fallbackRadius)
	r = finitePositiveOr(radius, fb)
	return w, h, r
}

func chromePadding(windowW float32) (padX, padY float32) {
	if !isFinite(windowW) || windowW < narrowChromeWidth {
		return 10, 8
	}
	return 16, 12
}

func fittedScale(imageW, imageH, stageW, stageH float32) float32 {
	if !finitePositive(imageW) || !finitePositive(imageH) || !finitePositive(stageW) || !finitePositive(stageH) {
		return 1
	}
	scale := float32(1)
	if sx := stageW / imageW; sx < scale {
		scale = sx
	}
	if sy := stageH / imageH; sy < scale {
		scale = sy
	}
	if finitePositive(scale) {
		return scale
	}
	return 1
}

func minFiniteRatio(numA, denA, numB, denB float32) float32 {
	a := float64(numA) / float64(denA)
	b := float64(numB) / float64(denB)
	if a < b {
		return float32(a)
	}
	return float32(b)
}

func isFinite(v float32) bool {
	return kernelbase.IsFinite32(v)
}

func isFinite64(v float64) bool {
	return kernelbase.IsFinite64(v)
}

func finitePositive(v float32) bool {
	return kernelbase.PosFinite32(v)
}

func finitePositiveOr(v, fallback float32) float32 {
	return kernelbase.PosFiniteOrDefault32(v, fallback)
}

func finiteNonNegative(v float32) float32 {
	return kernelbase.NonNegFinite32(v)
}

func finiteOrZero(v float32) float32 {
	return kernelbase.FiniteOrZero32(v)
}

func abs32(v float32) float32 {
	return kernelbase.Abs32(v)
}

func clampFinite(v, lo, hi float32) float32 {
	if !kernelbase.IsFinite32(lo) {
		return 0
	}
	if !kernelbase.IsFinite32(hi) {
		return lo
	}
	return kernelbase.Clamp32(v, lo, hi)
}
