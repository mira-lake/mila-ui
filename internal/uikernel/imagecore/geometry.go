package imagecore

import "math"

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
)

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

// StageInput describes the window dimensions, decoded image size, and footer
// visibility flags used to resolve the viewer stage and caption clearance.
type StageInput struct {
	WindowW     float32
	WindowH     float32
	ImageW      float32
	ImageH      float32
	HasImage    bool
	HasTitle    bool
	HasCaption  bool
	HasMetadata bool
	Loading     bool
	HasError    bool
	HideCaption bool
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

// ImageOverflows reports whether the shown image dimensions exceed the fitted
// stage bounds on either axis.
func (l StageLayout) ImageOverflows(shownW, shownH float32) bool {
	if !l.stage.valid() {
		return false
	}
	return (isFinite(shownW) && shownW > l.stage.W) || (isFinite(shownH) && shownH > l.stage.H)
}

// FlightMotion computes continuous enter and exit flight deltas from a live
// trigger rectangle to the fitted and currently shown stage boxes. When trigger
// or image dimensions are invalid, HasTrigger is false so callers fall back to
// an in-place fade.
func (l StageLayout) FlightMotion(shownW, shownH, shownPanX, shownPanY float32, trigger Rect) FlightMotion {
	if !trigger.valid() || !finitePositive(l.FitW) || !finitePositive(l.FitH) || !finitePositive(shownW) || !finitePositive(shownH) {
		return FlightMotion{}
	}
	if !isFinite(l.CenterX) || !isFinite(l.CenterY) {
		return FlightMotion{}
	}
	tcx := trigger.X + trigger.W*0.5
	tcy := trigger.Y + trigger.H*0.5
	img := l.ImageRect(shownW, shownH, shownPanX, shownPanY)
	imgCX := img.X + img.W*0.5
	imgCY := img.Y + img.H*0.5

	enterRatio := minFiniteRatio(trigger.W, l.FitW, trigger.H, l.FitH)
	exitRatio := minFiniteRatio(trigger.W, shownW, trigger.H, shownH)
	enterScale := clampFinite(enterRatio, minFlightScale, maxFlightScale)
	exitScale := clampFinite(exitRatio, minFlightScale, maxFlightScale)

	enterX := tcx - l.CenterX
	enterY := tcy - l.CenterY
	exitX := tcx - imgCX
	exitY := tcy - imgCY
	if !isFinite(enterX) || !isFinite(enterY) || !isFinite(exitX) || !isFinite(exitY) {
		return FlightMotion{}
	}
	return FlightMotion{
		HasTrigger: true,
		EnterX:     enterX,
		EnterY:     enterY,
		EnterScale: enterScale,
		ExitX:      exitX,
		ExitY:      exitY,
		ExitScale:  exitScale,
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
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func finitePositive(v float32) bool {
	return v > 0 && isFinite(v)
}

func finitePositiveOr(v, fallback float32) float32 {
	if finitePositive(v) {
		return v
	}
	return fallback
}

func finiteNonNegative(v float32) float32 {
	if !isFinite(v) || v < 0 {
		return 0
	}
	return v
}

func finiteOrZero(v float32) float32 {
	if !isFinite(v) {
		return 0
	}
	return v
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clampFinite(v, lo, hi float32) float32 {
	if !isFinite(lo) {
		return 0
	}
	if !isFinite(hi) || hi < lo || math.IsNaN(float64(v)) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
