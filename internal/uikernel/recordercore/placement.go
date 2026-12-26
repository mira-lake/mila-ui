package recordercore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// SlidePlacementInput provides the viewport, optional slide bounds, committed
// anchor bounds, expansion mode, phase, desired width, expansion amount, and
// size metrics for one sliding placement step.
type SlidePlacementInput struct {
	WindowWidth  float32
	SlideBounds  Rect
	AnchorBounds Rect
	Expansion    Expansion
	Phase        Phase
	Width        float32
	Amount       float32
	Metrics      Metrics
}

// SlidePlacementResult reports the chosen physical reveal direction, clamped
// capsule extent, whether a one-shot remeasure is needed, and whether an
// active unmeasured mount should hide itself until bounds commit.
type SlidePlacementResult struct {
	Right          bool
	Extent         float32
	NeedsMeasure   bool
	HideUnmeasured bool
}

type slidePlacementState struct {
	slideRight, slideSet bool
	boundsSet            bool
	windowWidth          float32
	slideLeft, slideEnd  float32
	slot                 float32
}

// ResolveSlidePlacement selects the sliding capsule's physical reveal side and
// clamped horizontal extent inside the allowed slide bounds.
//
// In ExpansionSlideAuto, the chosen side stays stable while the capsule is open
// or closing unless resizing leaves too little room for both actions on the
// current side. Even fixed SlideLeft/SlideRight directions reverse when only
// the opposite side fits both actions.
func (s *StripState) ResolveSlidePlacement(in SlidePlacementInput) SlidePlacementResult {
	window := kernelbase.ClampNonNeg32(in.WindowWidth)
	slot := kernelbase.ClampNonNeg32(in.Metrics.Slot)
	minTwo := kernelbase.ClampNonNeg32(in.Metrics.MinTwoActions)
	width := NormalizeWidth(in.Width, in.Metrics)
	phase := NormalizePhase(in.Phase)
	amount := kernelbase.Clamp01(in.Amount)

	left, end := float32(0), window
	if b := in.SlideBounds; b.W > 0 && kernelbase.IsFinite32(b.X) && kernelbase.IsFinite32(b.W) {
		left = max(float32(0), b.X)
		bEnd := b.X + b.W
		if kernelbase.IsFinite32(bEnd) {
			end = min(window, bEnd)
		} else {
			end64 := float64(b.X) + float64(b.W)
			if end64 < float64(window) {
				end = kernelbase.Saturate32(end64)
			}
		}
	}

	// Bounds come from the committed frame. Remeasure once after mounting,
	// window or slide-bounds resize, or slot-size change. The caller observes
	// anchor movement separately.
	p := &s.placement
	needsMeasure := !p.boundsSet || p.windowWidth != window || p.slideLeft != left || p.slideEnd != end || p.slot != slot
	if needsMeasure {
		p.boundsSet = true
		p.windowWidth, p.slideLeft, p.slideEnd, p.slot = window, left, end, slot
	}

	anchor := in.AnchorBounds
	if !kernelbase.IsFinite32(anchor.X) || !kernelbase.IsFinite32(anchor.W) || anchor.W <= 0 {
		return SlidePlacementResult{
			Right:          in.Expansion == ExpansionSlideRight,
			Extent:         width,
			NeedsMeasure:   needsMeasure,
			HideUnmeasured: phase != PhaseIdle,
		}
	}

	leftSpace := max(slot, slideSpaceLeft(anchor.X, slot, left))
	rightSpace := max(slot, slideSpaceRight(end, anchor.X))

	right := in.Expansion == ExpansionSlideRight
	if in.Expansion == ExpansionSlideAuto {
		// An exit snapshot keeps its side until the strip has fully closed.
		// A fresh opening may already be at full width under reduced motion.
		opening := s.phase == PhaseIdle && phase != PhaseIdle && s.exitPhase == PhaseIdle
		closed := phase == PhaseIdle && amount <= stripVisibleEps
		if !p.slideSet || opening || closed {
			p.slideRight = leftSpace < width && rightSpace > leftSpace
			p.slideSet = true
		}
		right = p.slideRight
	}

	// A preferred direction must not strand Cancel beyond a nearby edge.
	if right && rightSpace < minTwo && leftSpace >= minTwo {
		right = false
	} else if !right && leftSpace < minTwo && rightSpace >= minTwo {
		right = true
	}
	if in.Expansion == ExpansionSlideAuto {
		p.slideRight = right
	}

	space := leftSpace
	if right {
		space = rightSpace
	}
	return SlidePlacementResult{
		Right:        right,
		Extent:       min(width, space),
		NeedsMeasure: needsMeasure,
	}
}

func slideSpaceLeft(anchorX, slot, left float32) float32 {
	r := anchorX + slot - left
	if kernelbase.IsFinite32(r) {
		return r
	}
	v := float64(anchorX) + float64(slot) - float64(left)
	if math.IsNaN(v) {
		return 0
	}
	return kernelbase.Saturate32(v)
}

func slideSpaceRight(end, anchorX float32) float32 {
	r := end - anchorX
	if kernelbase.IsFinite32(r) {
		return r
	}
	v := float64(end) - float64(anchorX)
	if math.IsNaN(v) {
		return 0
	}
	return kernelbase.Saturate32(v)
}
