package imageviewer

import (
	"time"

	"math"

	"github.com/egoist/mygo/ui"
)

const (
	minManualScale = float32(0.1)
	maxManualScale = float32(8.0)
	zoomStepFactor = float32(1.5)
)

// Origin identifies one original image occurrence in a specific window
// incarnation. Callers must distinguish repeated appearances of the same asset
// so focus return, flight geometry, and invalidation never cross-wire slots.
type Origin struct {
	Window string
	Source string
	Item   string
}

// Request freezes one opening incarnation so late asynchronous image updates
// are rejected after close, replacement, or occurrence invalidation.
type Request struct {
	Origin     Origin
	Generation uint64
}

// Item describes caller-owned decoded image content and optional readable
// metadata for one occurrence. Image accepts *ui.Bitmap or *ui.SVG; Trigger
// optionally points to a live ui.Handle bound to the activating control so open
// and close transitions align with its current window bounds.
type Item struct {
	Origin   Origin
	Image    ui.ImageSource
	Trigger  *ui.Handle
	Title    string
	Caption  string
	Metadata string
	Loading  bool
	Error    string
}

type zoomMode uint8

const (
	zoomFit zoomMode = iota
	zoomCustom
)

type stageAction uint8

const (
	actionNone stageAction = iota
	actionStepIn
	actionStepOut
	actionSetActual
)

// State owns single-image viewer presentation and viewport state for one
// window. Retain State on the caller's window model; never store Elements or
// Contexts in it. Mutate on the UI thread or inside Window.Update.
type State struct {
	paintedOpen bool
	paintUntil  time.Time
	open        bool
	req         Request
	item        Item
	mode        zoomMode
	scale       float32
	// resolutionScale admits an equivalent display scale outside manual limits.
	resolutionScale float32
	panX            float32
	panY            float32
	immediate       bool

	pending       stageAction
	lastFitScale  float32
	lastEffective float32

	dragActive     bool
	dragMoved      bool
	dragOnImage    bool
	dragStartX     float32
	dragStartY     float32
	dragOriginPanX float32
	dragOriginPanY float32
	backdropTap    bool
}

// Open freezes item's occurrence identity, increments the request generation,
// resets zoom and pan to the initial fitted view, and opens the viewer.
func (s *State) Open(item Item) Request {
	s.req.Generation++
	s.req.Origin = item.Origin
	s.item = item
	s.open = true
	s.resetViewport(false)
	s.lastFitScale = 0
	s.lastEffective = 0
	s.dragActive = false
	s.dragMoved = false
	s.backdropTap = false
	return s.req
}

// Close dismisses the viewer, advances the request generation so late updates
// fail, and releases references to the opened item and trigger handle.
func (s *State) Close() {
	s.open = false
	s.req.Generation++
	s.item = Item{}
	s.dragActive = false
	s.dragMoved = false
	s.backdropTap = false
	s.pending = actionNone
}

// Invalidate closes the viewer and rejects pending updates only when the
// currently open occurrence matches origin. It reports whether it closed.
func (s *State) Invalidate(origin Origin) bool {
	if !s.open || s.req.Origin != origin {
		return false
	}
	s.Close()
	return true
}

// Apply updates the active item only while req matches the live opening and
// item.Origin matches req.Origin. If a higher-resolution image replaces an
// earlier preview while zoomed manually, Apply preserves the on-screen DIP
// scale so the viewport does not jump unexpectedly.
func (s *State) Apply(req Request, item Item) bool {
	if !s.open || req != s.req || item.Origin != req.Origin {
		return false
	}
	oldW, oldH := ui.ImageSize(s.item.Image)
	newW, newH := ui.ImageSize(item.Image)
	if item.Trigger == nil {
		item.Trigger = s.item.Trigger
	}
	if s.mode == zoomFit && (oldW != newW || oldH != newH) {
		// A zoom command before the next layout must use the new fit scale.
		s.lastFitScale = 0
	} else if s.mode == zoomCustom && oldW > 0 && newW > 0 && oldW != newW {
		adjusted := s.scale * (oldW / newW)
		if finitePositive(adjusted) {
			s.scale = adjusted
			s.resolutionScale = adjusted
		}
	}
	s.item = item
	return true
}

// IsOpen reports whether the viewer is currently open.
func (s *State) IsOpen() bool { return s.open }

// Request returns the active or most recent request token.
func (s *State) Request() Request { return s.req }

// Current returns a snapshot of the currently displayed item, or a zero Item
// when closed.
func (s *State) Current() Item {
	if !s.open {
		return Item{}
	}
	return s.item
}

// IsFitted reports whether the viewer is resting in fit-to-stage mode with zero
// pan offset.
func (s *State) IsFitted() bool {
	return s.mode == zoomFit && s.panX == 0 && s.panY == 0
}

// EffectiveScale returns the most recently resolved DIP scale factor, or 1 when
// not yet laid out.
func (s *State) EffectiveScale() float32 {
	if s.mode == zoomCustom && s.scale > 0 {
		return s.scale
	}
	if s.lastEffective > 0 {
		return s.lastEffective
	}
	return 1
}

// Pan returns the current stage center offset in DIPs.
func (s *State) Pan() (x, y float32) { return s.panX, s.panY }

// Fit returns the image to the available stage bounds and centers the viewport.
func (s *State) Fit() {
	if !s.open {
		return
	}
	s.resetViewport(false)
}

// Reset is an alias for Fit, restoring the fitted stage scale and centered pan.
func (s *State) Reset() { s.Fit() }

// ActualSize sets zoom to 1:1 (one source pixel or SVG unit per DIP) and
// centers or clamps the viewport on the next layout pass.
func (s *State) ActualSize() {
	if !s.open {
		return
	}
	if s.lastFitScale > 0 {
		s.setScaleCentered(1)
		return
	}
	s.pending = actionSetActual
}

// ZoomIn steps magnification up around the stage center without reversing when
// the fitted scale lies outside manual limits.
func (s *State) ZoomIn() {
	if !s.open {
		return
	}
	if s.lastFitScale > 0 {
		cur := s.currentScale(s.lastFitScale)
		s.setScaleCentered(clampZoom(cur*zoomStepFactor, cur))
		return
	}
	s.pending = actionStepIn
}

// ZoomOut steps magnification down around the stage center without reversing
// when the fitted scale lies outside manual limits.
func (s *State) ZoomOut() {
	if !s.open {
		return
	}
	if s.lastFitScale > 0 {
		cur := s.currentScale(s.lastFitScale)
		s.setScaleCentered(clampZoom(cur/zoomStepFactor, cur))
		return
	}
	s.pending = actionStepOut
}

func (s *State) resetViewport(immediate bool) {
	s.mode = zoomFit
	s.scale = 0
	s.resolutionScale = 0
	s.panX = 0
	s.panY = 0
	s.immediate = immediate
	s.pending = actionNone
}

func (s *State) currentScale(fit float32) float32 {
	if s.mode == zoomCustom && finitePositive(s.scale) {
		return s.scale
	}
	if finitePositive(fit) {
		return fit
	}
	return 1
}

func (s *State) setScaleCentered(next float32) {
	if !finitePositive(next) {
		return
	}
	cur := s.currentScale(s.lastFitScale)
	if cur > 0 {
		ratio := next / cur
		s.panX *= ratio
		s.panY *= ratio
	}
	s.mode = zoomCustom
	s.scale = next
	s.immediate = false
	s.pending = actionNone
}

func clampScale(v, fit float32) float32 {
	lo := minManualScale
	hi := maxManualScale
	if finitePositive(fit) {
		lo = min(lo, fit)
		hi = max(hi, fit)
	}
	return max(lo, min(hi, v))
}

// A fitted or resolution-preserving scale can lie outside manual limits.
// Allow steps back toward those limits without jumping to the nearest limit.
func clampZoom(next, current float32) float32 {
	return max(min(minManualScale, current), min(max(maxManualScale, current), next))
}

func clampPanAxis(pan, imgSpan, stageSpan float32) float32 {
	if imgSpan <= stageSpan || stageSpan <= 0 {
		return 0
	}
	limit := (imgSpan - stageSpan) * 0.5
	return max(-limit, min(limit, pan))
}

func finitePositive(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0
}
