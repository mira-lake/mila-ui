package imageviewer

import (
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	minManualScale = float32(0.1)
	maxManualScale = float32(8.0)
	zoomStepFactor = float32(1.5)
)

var (
	requestGeneration atomic.Uint64
	nextImageViewerID atomic.Uint64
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
	actionStepIn stageAction = iota
	actionStepOut
	actionSetActual
)

type stageDrag struct {
	active, moved, onImage bool
	startX, startY         float32
	lastX, lastY           float32
}

// State owns single-image viewer presentation and viewport state for one
// window. Retain State on the caller's window model; never store Elements or
// Contexts in it. Mutate on the UI thread or inside Window.Update.
type State struct {
	instanceID        uint64
	paintedOpen       bool
	paintedGeneration uint64
	paintUntil        time.Time
	open              bool
	req               Request
	item              Item
	mode              zoomMode
	scale             float32
	panX              float32
	panY              float32
	immediate         bool

	pending       []stageAction
	lastFitScale  float32
	lastEffective float32

	drag        stageDrag
	backdropTap bool
}

func (s *State) stateID() string {
	if s.instanceID == 0 {
		s.instanceID = nextImageViewerID.Add(1)
	}
	return strconv.FormatUint(s.instanceID, 16)
}

// Open freezes item's occurrence identity, increments the request generation,
// resets zoom and pan to the initial fitted view, and opens the viewer.
func (s *State) Open(item Item) Request {
	if s == nil {
		return Request{}
	}

	s.req.Generation = requestGeneration.Add(1)
	s.req.Origin = item.Origin
	s.item = item
	s.open = true
	s.resetViewport()
	s.lastFitScale = 0
	s.lastEffective = 0
	s.resetGesture()
	return s.req
}

// Close dismisses the viewer, advances the request generation so late updates
// fail, and releases references to the opened item and trigger handle.
func (s *State) Close() {
	if s == nil {
		return
	}

	s.open = false
	s.req.Generation = requestGeneration.Add(1)
	s.item = Item{}
	s.resetGesture()
	s.pending = nil
}

// Invalidate closes the viewer and rejects pending updates only when the
// currently open occurrence matches origin. It reports whether it closed.
func (s *State) Invalidate(origin Origin) bool {
	if s == nil || !s.open || s.req.Origin != origin {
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
	if s == nil || !s.open || req != s.req || item.Origin != req.Origin {
		return false
	}
	oldW, oldH := ui.ImageSize(s.item.Image)
	newW, newH := ui.ImageSize(item.Image)
	if item.Trigger == nil {
		item.Trigger = s.item.Trigger
	}
	if newW <= 0 || newH <= 0 || s.mode == zoomFit && (oldW != newW || oldH != newH) {
		// A zoom command before the next layout must use the new fit scale.
		s.lastFitScale = 0
	} else if s.mode == zoomCustom && oldW > 0 && newW > 0 && oldW != newW {
		adjusted := s.scale * (oldW / newW)
		if finitePositive(adjusted) {
			s.scale = adjusted
		}
	}
	s.item = item
	return true
}

// IsOpen reports whether the viewer is currently open.
func (s *State) IsOpen() bool { return s != nil && s.open }

// Request returns the active or most recent request token.
func (s *State) Request() Request {
	if s == nil {
		return Request{}
	}
	return s.req
}

// Current returns a snapshot of the currently displayed item, or a zero Item
// when closed.
func (s *State) Current() Item {
	if s == nil || !s.open {
		return Item{}
	}
	return s.item
}

// IsFitted reports whether the viewer is resting in fit-to-stage mode with zero
// pan offset.
func (s *State) IsFitted() bool {
	return s != nil && s.mode == zoomFit && s.panX == 0 && s.panY == 0
}

// EffectiveScale returns the most recently resolved DIP scale factor, or 1 when
// not yet laid out.
func (s *State) EffectiveScale() float32 {
	if s == nil {
		return 1
	}
	if s.mode == zoomCustom && s.scale > 0 {
		return s.scale
	}
	if s.lastEffective > 0 {
		return s.lastEffective
	}
	return 1
}

// Pan returns the current stage center offset in DIPs.
func (s *State) Pan() (x, y float32) {
	if s == nil {
		return 0, 0
	}
	return s.panX, s.panY
}

// Fit returns the image to the available stage bounds and centers the viewport.
func (s *State) Fit() {
	if s == nil || !s.open {
		return
	}
	s.resetViewport()
}

// Reset is an alias for Fit, restoring the fitted stage scale and centered pan.
func (s *State) Reset() { s.Fit() }

// ActualSize sets zoom to 1:1 (one source pixel or SVG unit per DIP) and
// centers or clamps the viewport on the next layout pass.
func (s *State) ActualSize() {
	s.zoom(actionSetActual)
}

// ZoomIn steps magnification up around the stage center without reversing when
// the fitted scale lies outside manual limits.
func (s *State) ZoomIn() {
	s.zoom(actionStepIn)
}

// ZoomOut steps magnification down around the stage center without reversing
// when the fitted scale lies outside manual limits.
func (s *State) ZoomOut() {
	s.zoom(actionStepOut)
}

func (s *State) zoom(action stageAction) {
	if s == nil || !s.open {
		return
	}
	if s.lastFitScale <= 0 {
		s.pending = append(s.pending, action)
		return
	}
	cur := s.currentScale(s.lastFitScale)
	next := float32(1)
	switch action {
	case actionStepIn:
		next = clampZoom(cur*zoomStepFactor, cur)
	case actionStepOut:
		next = clampZoom(cur/zoomStepFactor, cur)
	}
	// Choosing 1:1 is explicit even when the fitted image already has that scale.
	if next != cur || action == actionSetActual {
		s.setScale(cur, next, 0, 0, false)
	}
}

func (s *State) resetViewport() {
	s.mode = zoomFit
	s.scale = 0
	s.panX = 0
	s.panY = 0
	s.immediate = false
	s.pending = nil
}

func (s *State) resetGesture() {
	s.drag = stageDrag{}
	s.backdropTap = false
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

func (s *State) setScale(cur, next, anchorX, anchorY float32, immediate bool) {
	ratio := next / cur
	s.panX += (anchorX - s.panX) * (1 - ratio)
	s.panY += (anchorY - s.panY) * (1 - ratio)
	s.mode = zoomCustom
	s.scale = next
	s.immediate = immediate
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
