package imagecore

import (
	"math"
	"strconv"
	"sync/atomic"
	"time"
)

const (
	minManualScale = float32(0.1)
	maxManualScale = float32(8.0)
	zoomStepFactor = float32(1.5)

	scrollDiscreteFactor = float32(1.2)
	scrollPreciseBase    = 1.0022
	maxPreciseScrollDY   = 10000.0

	maxPendingActions = 64
)

var requestGeneration atomic.Uint64

// Origin identifies one original image occurrence in a specific window
// incarnation so focus return, flight geometry, and invalidation never
// cross-wire slots.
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

// PaintAction identifies what the window-scope paint overlay should render on
// the current build pass.
type PaintAction uint8

const (
	// PaintNone indicates the viewer is settled closed and builds no paint layer.
	PaintNone PaintAction = iota
	// PaintExitFlight retains the closing generation's flight container until its
	// exit duration finishes.
	PaintExitFlight
	// PaintOpen renders the active modal scrim, image flight layer, and dialog.
	PaintOpen
)

// PaintStep summarizes the resolved paint lifecycle transition for one frame.
type PaintStep struct {
	Action         PaintAction
	Generation     uint64
	ReduceMotion   bool
	NeedInvalidate bool
}

// ScrollPhase mirrors touchpad gesture lifecycle stages so gesture intent
// stays locked across modifier releases before finger lift and momentum tails.
type ScrollPhase uint8

const (
	ScrollNoPhase ScrollPhase = iota
	ScrollBegan
	ScrollMoved
	ScrollEnded
	ScrollCanceled
)

// State owns toolkit-independent presentation, lifecycle, viewport zoom/pan,
// paint exit timing, and pointer gesture state for one single-image viewer.
// The zero value is closed and ready to use without a constructor.
type State struct {
	instanceKey string

	paintedOpen       bool
	paintedGeneration uint64
	exitActive        bool
	exitStart         time.Time

	open          bool
	req           Request
	mode          zoomMode
	scale         float32
	panX          float32
	panY          float32
	immediate     bool
	lastStage     Rect
	lastFitScale  float32
	lastEffective float32
	hideCaption   bool
	footerH       float32

	pending       [maxPendingActions]stageAction
	pendingLen    uint8
	pendingActual bool

	cachedPctValid bool
	cachedPercent  float64
	cachedPctText  string

	gesture           stageGesture
	scrollGestureZoom bool // Suppress momentum after zoom or reset until a new pan starts.
	scrollInProgress  bool
}

// InstanceKey returns a stable per-state hexadecimal identifier used to scope
// overlay owners, modal dialogs, and toolbar keys within a window.
func (s *State) InstanceKey() string {
	if s.instanceKey == "" {
		// Reuse the current globally unique generation when mounted after Open.
		id := s.req.Generation
		if id == 0 {
			id = requestGeneration.Add(1)
		}
		s.instanceKey = strconv.FormatUint(id, 16)
	}
	return s.instanceKey
}

// Open freezes origin's occurrence identity, increments the global request
// generation, resets zoom, pan, queued commands, and gestures, and opens the
// viewer.
func (s *State) Open(origin Origin) Request {
	s.req = Request{
		Origin:     origin,
		Generation: requestGeneration.Add(1),
	}
	s.open = true
	s.resetViewport()
	s.lastFitScale = 0
	s.lastEffective = 0
	s.clearScalePercentCache()
	s.resetGesture()
	return s.req
}

// Dismiss closes the viewer, advances the request generation when closing an
// open or populated state so late updates fail, releases retained origin
// strings, and clears active gestures and queued commands. Repeated calls on an
// already dismissed state keep Request unchanged.
func (s *State) Dismiss() {
	wasActive := s.open || s.req.Origin != (Origin{})
	s.open = false
	if wasActive {
		s.req = Request{Generation: requestGeneration.Add(1)}
	}
	s.clearScalePercentCache()
	s.resetGesture()
	s.clearPending()
}

// Invalidate closes the viewer and rejects pending updates only when the
// currently open occurrence matches origin. It reports whether it closed.
func (s *State) Invalidate(origin Origin) bool {
	if !s.open || s.req.Origin != origin {
		return false
	}
	s.Dismiss()
	return true
}

// ApplyUpgrade validates that req matches the live opening and origin matches
// req.Origin, then updates viewport bookkeeping for a source replacement. If a
// higher-resolution image replaces an earlier preview while zoomed manually,
// ApplyUpgrade preserves the on-screen DIP scale so the viewport does not jump
// unexpectedly.
func (s *State) ApplyUpgrade(req Request, origin Origin, oldW, oldH, newW, newH float32) bool {
	if !s.open || req != s.req || origin != req.Origin {
		return false
	}
	validOld := ValidImageSize(oldW, oldH)
	validNew := ValidImageSize(newW, newH)
	if !validNew || !validOld || oldW != newW || oldH != newH {
		// A zoom command before the next layout must use the new fit scale.
		s.lastFitScale = 0
		s.cancelBackdropTap()
	}
	if s.mode == zoomCustom && validOld && validNew && oldW != newW {
		adjusted := float32(float64(s.scale) * (float64(oldW) / float64(newW)))
		if finitePositive(adjusted) {
			s.scale = adjusted
		}
	}
	return true
}

// IsOpen reports whether the viewer is currently open.
func (s *State) IsOpen() bool { return s.open }

// Request returns the active or most recent request token.
func (s *State) Request() Request { return s.req }

// IsCurrent reports whether the viewer is open on generation.
func (s *State) IsCurrent(generation uint64) bool {
	return s.open && s.req.Generation == generation
}

// PaintedOpen reports whether the viewer has already painted its open state on
// a prior frame.
func (s *State) PaintedOpen() bool { return s.paintedOpen }

// IsThumbnailLifted reports whether a thumbnail trigger's image is currently
// lifted into the painted open viewer stage so the resting slot stays hidden.
// When both the open request and candidate thumbnail carry non-empty origins,
// origin identity takes precedence over trigger handle reuse.
func (s *State) IsThumbnailLifted(hasActiveImage, sameTrigger bool, itemOrigin Origin) bool {
	if !s.open || !s.paintedOpen || s.paintedGeneration != s.req.Generation || !hasActiveImage {
		return false
	}
	if s.req.Origin != (Origin{}) && itemOrigin != (Origin{}) {
		return s.req.Origin == itemOrigin
	}
	return sameTrigger
}

// IsFitted reports whether the viewer is resting in fit-to-stage mode with zero
// pan offset.
func (s *State) IsFitted() bool {
	return s.mode == zoomFit && s.panX == 0 && s.panY == 0
}

// EffectiveScale returns the manual target scale when set. In fit mode it
// returns the last resolved scale until layout runs again, or 1 before layout.
func (s *State) EffectiveScale() float32 {
	if s.mode == zoomCustom && finitePositive(s.scale) {
		return s.scale
	}
	if finitePositive(s.lastEffective) {
		return s.lastEffective
	}
	return 1
}

// Pan returns the current stage center offset in DIPs.
func (s *State) Pan() (x, y float32) {
	return s.panX, s.panY
}

// Immediate reports whether the latest viewport change should apply without
// zoom/pan easing on the next paint pass.
func (s *State) Immediate() bool { return s.immediate }

// ClearImmediate resets the one-frame immediate-paint flag after rendering.
func (s *State) ClearImmediate() { s.immediate = false }

// Fit returns the image to the available stage bounds and centers the viewport.
func (s *State) Fit() {
	if !s.open {
		return
	}
	s.cancelBackdropTap()
	s.resetViewport()
}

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

// NeedsPaintLayer reports whether the viewer currently requires an active
// layout-watched paint overlay (open, painted open, or mid-exit flight).
func (s *State) NeedsPaintLayer(now time.Time, exitDuration time.Duration) bool {
	return s.open || s.paintedOpen || s.exitFlightActive(now, exitDuration)
}

// SuspendPaint suspends the open overlay while the retained owner has no usable
// layout or is disabled. It resets gestures, invalidates cached fit scale so
// resizes while suspended recompute fit bounds cleanly, cancels any exit flight
// timer, and reports whether thumbnails outside the hidden route need an
// invalidation.
func (s *State) SuspendPaint() (needInvalidate bool) {
	s.resetGesture()
	s.lastFitScale = 0
	s.exitActive = false
	s.exitStart = time.Time{}
	if s.paintedOpen {
		s.paintedOpen = false
		return true
	}
	return false
}

// AdvancePaint steps the open/closing paint lifecycle for one frame. It guards
// against non-monotonic clocks by expiring an active exit flight whenever now
// precedes the recorded exit start or reaches exitDuration.
func (s *State) AdvancePaint(now time.Time, reduceMotion, windowHidden bool, exitDuration time.Duration) PaintStep {
	if !s.open {
		if s.paintedOpen {
			s.paintedOpen = false
			if !reduceMotion && exitDuration > 0 {
				s.exitActive = true
				s.exitStart = now
			} else {
				s.exitActive = false
				s.exitStart = time.Time{}
			}
		}
		if reduceMotion {
			s.exitActive = false
			s.exitStart = time.Time{}
		}
		if s.exitFlightActive(now, exitDuration) {
			return PaintStep{
				Action:       PaintExitFlight,
				Generation:   s.paintedGeneration,
				ReduceMotion: reduceMotion,
			}
		}
		return PaintStep{Action: PaintNone, ReduceMotion: reduceMotion}
	}

	s.exitActive = false
	s.exitStart = time.Time{}
	// Returning to the same open image does not start another opening flight.
	reduceMotion = reduceMotion || (!s.paintedOpen && s.paintedGeneration == s.req.Generation)
	needInvalidate := !s.paintedOpen || s.paintedGeneration != s.req.Generation
	s.paintedOpen = true
	s.paintedGeneration = s.req.Generation
	if windowHidden {
		s.resetGesture()
	}
	return PaintStep{
		Action:         PaintOpen,
		Generation:     s.paintedGeneration,
		ReduceMotion:   reduceMotion,
		NeedInvalidate: needInvalidate,
	}
}

func (s *State) exitFlightActive(now time.Time, exitDuration time.Duration) bool {
	if !s.exitActive || exitDuration <= 0 {
		s.exitActive = false
		s.exitStart = time.Time{}
		return false
	}
	elapsed := now.Sub(s.exitStart)
	if elapsed < 0 || elapsed >= exitDuration {
		s.exitActive = false
		s.exitStart = time.Time{}
		return false
	}
	return true
}

// UpdateFooter accounts for item changes between Apply and the next layout,
// using the caption visibility of the mounted viewer.
func (s *State) UpdateFooter(in StageInput) {
	if !s.open {
		return
	}
	in.HideCaption = s.hideCaption
	if h := in.footerHeight(); h != s.footerH {
		s.footerH = h
		s.cancelBackdropTap()
		s.lastFitScale = 0
	}
}

// ResolveStage computes the stage and caption-clearance geometry, replays any
// queued pre-layout zoom commands against the fresh fit scale, resolves the
// effective scale, and clamps pan bounds for the current frame.
func (s *State) ResolveStage(in StageInput) StageLayout {
	w := finitePositiveOr(in.WindowW, 1)
	h := finitePositiveOr(in.WindowH, 1)

	hasImage := in.hasValidImage()
	var iw, ih float32
	if hasImage {
		iw, ih = in.ImageW, in.ImageH
	}

	s.hideCaption = in.HideCaption
	s.footerH = in.footerHeight()

	sidePad := float32(24)
	if w < narrowStageSideWidth {
		sidePad = 12
	}
	chromePadX, chromePadY := chromePadding(w)
	topPad := max(stageTopPadding, finiteNonNegative(in.ToolbarClearance))
	stageW := min(w, max(float32(1), w-2*sidePad))
	stageH := stageHeight(h, topPad, chromePadY, s.footerH)
	stage := Rect{X: min(sidePad, w-stageW), Y: min(topPad, h-stageH), W: stageW, H: stageH}
	if stage != s.lastStage {
		s.cancelBackdropTap()
		s.lastStage = stage
	}
	stageCX := stage.X + stageW*0.5
	stageCY := stage.Y + stageH*0.5

	fit, scale := s.resolveViewport(iw, ih, stage)
	var fitW, fitH, targetW, targetH float32
	if hasImage {
		fitW = scaledSpan(iw, fit)
		fitH = scaledSpan(ih, fit)
		targetW = scaledSpan(iw, scale)
		targetH = scaledSpan(ih, scale)
	}
	canPan := hasImage && stage.overflows(targetW, targetH)
	return StageLayout{
		WindowW:    w,
		WindowH:    h,
		ImageW:     iw,
		ImageH:     ih,
		HasImage:   hasImage,
		HasFooter:  s.footerH > 0,
		stage:      stage,
		CenterX:    stageCX,
		CenterY:    stageCY,
		FitScale:   fit,
		Scale:      scale,
		FitW:       fitW,
		FitH:       fitH,
		TargetW:    targetW,
		TargetH:    targetH,
		CanPan:     canPan,
		EmptyMaxW:  min(float32(360), max(float32(160), w-32)),
		FooterMaxW: min(float32(640), max(float32(180), w-2*chromePadX)),
		FooterPadY: chromePadY,
	}
}

// resolveViewport runs queued commands once, before either a layout or live
// input uses the new bounds. Start even the first zoom from a legal offset.
func (s *State) resolveViewport(iw, ih float32, stage Rect) (fit, scale float32) {
	fit = fittedScale(iw, ih, stage.W, stage.H)
	s.lastFitScale = 0
	if ValidImageSize(iw, ih) {
		s.lastFitScale = fit
		if s.pendingActual || s.pendingLen > 0 {
			s.clampPan(iw, ih, s.currentScale(fit), stage)
			if s.pendingActual {
				s.zoom(actionSetActual)
			}
			for _, action := range s.pending[:s.pendingLen] {
				s.zoom(action)
			}
			s.clearPending()
		}
	}
	scale = s.currentScale(fit)
	s.lastEffective = scale
	s.clampPan(iw, ih, scale, stage)
	return fit, scale
}

func (s *State) clampPan(iw, ih, scale float32, stage Rect) {
	s.panX = clampPanAxis(s.panX, scaledSpan(iw, scale), stage.W)
	s.panY = clampPanAxis(s.panY, scaledSpan(ih, scale), stage.H)
}

func (s *State) inputStage(l StageLayout) Rect {
	stage := l.stage
	stage.H = stageHeight(l.WindowH, stage.Y, l.FooterPadY, s.footerH)
	return stage
}

func (s *State) inputViewport(iw, ih float32, l StageLayout) (stage Rect, fit, scale float32) {
	stage = s.inputStage(l)
	// Zooming away and back can leave pan outside the original bounds.
	if stage.H == l.stage.H && iw == l.ImageW && ih == l.ImageH && s.lastFitScale == l.FitScale && s.currentScale(l.FitScale) == l.Scale {
		s.clampPan(iw, ih, l.Scale, stage)
		return stage, l.FitScale, l.Scale
	}
	fit, scale = s.resolveViewport(iw, ih, stage)
	return stage, fit, scale
}

// AdoptVisibleViewport synchronizes the logical viewport to the currently
// displayed animated scale and pan so direct manipulation (wheel, pinch, or
// drag) taking over mid-animation continues smoothly without jumping to an
// unfinished animation target.
func (s *State) AdoptVisibleViewport(scale, panX, panY, imgW, imgH float32, layout StageLayout) bool {
	if !s.open || !finitePositive(scale) || !ValidImageSize(imgW, imgH) || !layout.stage.valid() {
		return false
	}
	// The visible frame supersedes any queued zoom targets.
	s.cancelBackdropTap()
	s.clearPending()
	stage := s.inputStage(layout)
	s.mode = zoomCustom
	s.scale = scale
	s.panX, s.panY = finiteOrZero(panX), finiteOrZero(panY)
	s.clampPan(imgW, imgH, scale, stage)
	s.immediate = true
	return true
}

// ZoomAround magnifies or shrinks around the window point (px, py) against the
// live image size and stage bounds, keeping the pixel under the pointer
// anchored while clamping scale and pan bounds.
func (s *State) ZoomAround(px, py, next float32, relative bool, imgW, imgH float32, layout StageLayout) bool {
	if !s.open || !ValidImageSize(imgW, imgH) || !isFinite(px) || !isFinite(py) || !finitePositive(next) || !layout.stage.valid() {
		return false
	}
	stage, _, cur := s.inputViewport(imgW, imgH, layout)
	return s.zoomAt(px, py, cur, next, relative, imgW, imgH, stage)
}

func (s *State) zoomAt(px, py, cur, next float32, relative bool, imgW, imgH float32, stage Rect) bool {
	if relative {
		// Both factors are finite and positive. Clamp overflow and underflow
		// to the same limits as a keyboard step.
		next *= cur
	}
	next = clampZoom(next, cur)
	if next == cur {
		return false
	}
	// Direct wheel and pinch inputs track the device without easing.
	s.setScale(cur, next, px-(stage.X+stage.W*0.5), py-(stage.Y+stage.H*0.5), relative)
	s.clampPan(imgW, imgH, next, stage)
	s.cancelBackdropTap()
	return true
}

// TogglePointZoom switches between the fitted view and a magnified view
// anchored at (px, py) on double-click.
func (s *State) TogglePointZoom(px, py, imgW, imgH float32, layout StageLayout) bool {
	if !s.open || !ValidImageSize(imgW, imgH) || !isFinite(px) || !isFinite(py) || !layout.stage.valid() {
		return false
	}
	stage, fit, cur := s.inputViewport(imgW, imgH, layout)
	if math.Abs(float64(cur-fit)) > 0.01*float64(fit) || math.Abs(float64(s.panX)) > 1 || math.Abs(float64(s.panY)) > 1 {
		s.Fit()
		return true
	}
	return s.zoomAt(px, py, cur, max(float32(1), fit*2), false, imgW, imgH, stage)
}

// PanBy translates the viewport by (dx, dy) DIPs against the live image size
// and clamps to legal stage pan bounds. It reports whether the clamped pan
// offset changed.
func (s *State) PanBy(dx, dy, imgW, imgH float32, layout StageLayout, immediate bool) bool {
	if !s.open || !ValidImageSize(imgW, imgH) || !isFinite(dx) || !isFinite(dy) || !layout.stage.valid() {
		return false
	}
	stage, _, cur := s.inputViewport(imgW, imgH, layout)
	tw, th := scaledSpan(imgW, cur), scaledSpan(imgH, cur)
	if !ValidImageSize(tw, th) || !stage.overflows(tw, th) {
		return false
	}
	nextX := clampPanAxis(s.panX+dx, tw, stage.W)
	nextY := clampPanAxis(s.panY+dy, th, stage.H)
	if nextX == s.panX && nextY == s.panY {
		return false
	}
	s.panX = nextX
	s.panY = nextY
	s.immediate = immediate
	s.cancelBackdropTap()
	return true
}

// ObserveScrollGesture updates precise-touchpad gesture intent tracking across
// gesture phases and reports whether a trailing momentum or modifier-released
// event belongs to an active zoom gesture and must not flip into panning.
// Invalid deltas also suppress input before any animation is adopted.
func (s *State) ObserveScrollGesture(zoomMod, precise, momentum bool, phase ScrollPhase, dx, dy float32) (suppressPan bool) {
	if !isFinite(dx) || !isFinite(dy) {
		if phase == ScrollEnded || phase == ScrollCanceled {
			s.scrollInProgress = false
		}
		return true
	}
	if !precise {
		s.scrollGestureZoom = false
		s.scrollInProgress = false
		return false
	}
	if momentum {
		s.scrollInProgress = false
		// Momentum coast must never turn into zoom—neither trailing a zoom
		// gesture nor when a modifier key is newly pressed mid-pan coast.
		return s.scrollGestureZoom || zoomMod
	}
	switch phase {
	case ScrollBegan:
		s.scrollInProgress = true
		s.scrollGestureZoom = zoomMod
	case ScrollMoved:
		if !s.scrollInProgress {
			if dx != 0 || dy != 0 {
				s.scrollInProgress = true
				s.scrollGestureZoom = zoomMod
			}
		} else if zoomMod {
			s.scrollGestureZoom = true
		} else if s.scrollGestureZoom {
			return true
		}
	case ScrollEnded, ScrollCanceled:
		s.scrollInProgress = false
		return s.scrollGestureZoom && !zoomMod
	default:
		s.scrollInProgress = false
		if zoomMod {
			s.scrollGestureZoom = true
		} else if dx != 0 || dy != 0 {
			s.scrollGestureZoom = false
		}
	}
	return false
}

// ApplyScroll applies a previously observed (and unsuppressed) wheel zoom or
// 2D precise trackpad pan against the live image dimensions. Callers that need
// to guard animation adoption before applying scroll must call
// ObserveScrollGesture once first and invoke ApplyScroll only when unsuppressed.
func (s *State) ApplyScroll(px, py, dx, dy float32, zoomMod, precise bool, imgW, imgH float32, layout StageLayout) (consumed, changed bool) {
	if !s.open || !ValidImageSize(imgW, imgH) || !layout.stage.valid() {
		return false, false
	}
	if !isFinite(dx) || !isFinite(dy) {
		return true, false
	}
	if zoomMod || !precise {
		if dy == 0 {
			return true, false
		}
		var factor float32
		if !precise {
			if dy < 0 {
				factor = scrollDiscreteFactor
			} else {
				factor = 1 / scrollDiscreteFactor
			}
		} else {
			clampedDY := max(-maxPreciseScrollDY, min(maxPreciseScrollDY, float64(-dy)))
			factor = float32(math.Pow(scrollPreciseBase, clampedDY))
		}
		return true, s.ZoomAround(px, py, factor, true, imgW, imgH, layout)
	}
	if dx == 0 && dy == 0 {
		return true, false
	}
	return true, s.PanBy(-dx, -dy, imgW, imgH, layout, true)
}

func (s *State) zoom(action stageAction) {
	if !s.open {
		return
	}
	if !finitePositive(s.lastFitScale) {
		s.cancelBackdropTap()
		s.enqueuePending(action)
		return
	}
	cur := s.currentScale(s.lastFitScale)
	next := nextZoomScale(cur, action)
	// Choosing 1:1 is explicit even when the fitted image already has that scale.
	if next != cur || action == actionSetActual {
		s.setScale(cur, next, 0, 0, false)
		s.cancelBackdropTap()
	}
}

func nextZoomScale(cur float32, action stageAction) float32 {
	switch action {
	case actionStepIn:
		return clampZoom(cur*zoomStepFactor, cur)
	case actionStepOut:
		return clampZoom(cur/zoomStepFactor, cur)
	default:
		return 1
	}
}

// enqueuePending records pre-layout zoom actions in a bounded FIFO buffer so
// queued commands before the first stage pass never allocate or grow without
// bound. ActualSize sets an explicit 1:1 anchor and clears earlier steps;
// subsequent relative steps queue in a bounded FIFO buffer so overflowing steps
// truncate the oldest relative step while preserving the 1:1 anchor.
func (s *State) enqueuePending(action stageAction) {
	if action == actionSetActual {
		s.clearPending()
		s.pendingActual = true
		return
	}
	if int(s.pendingLen) < len(s.pending) {
		s.pending[s.pendingLen] = action
		s.pendingLen++
		return
	}
	copy(s.pending[:], s.pending[1:])
	s.pending[len(s.pending)-1] = action
}

func (s *State) clearScalePercentCache() {
	s.cachedPctValid = false
	s.cachedPercent = 0
	s.cachedPctText = ""
}

func (s *State) clearPending() {
	for i := range int(s.pendingLen) {
		s.pending[i] = 0
	}
	s.pendingLen = 0
	s.pendingActual = false
}

func (s *State) resetViewport() {
	s.mode = zoomFit
	s.scale = 0
	s.panX = 0
	s.panY = 0
	s.immediate = false
	s.clearPending()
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
	if !finitePositive(cur) || !finitePositive(next) {
		return
	}
	ratio := float64(next) / float64(cur)
	if !isFinite64(ratio) || ratio <= 0 {
		return
	}
	ax := float64(finiteOrZero(anchorX))
	ay := float64(finiteOrZero(anchorY))
	px := float64(finiteOrZero(s.panX)) + (ax-float64(finiteOrZero(s.panX)))*(1-ratio)
	py := float64(finiteOrZero(s.panY)) + (ay-float64(finiteOrZero(s.panY)))*(1-ratio)
	s.panX = finiteOrZero(float32(px))
	s.panY = finiteOrZero(float32(py))
	s.mode = zoomCustom
	s.scale = next
	s.immediate = immediate
}

// A fitted or resolution-preserving scale can lie outside manual limits.
// Allow steps back toward those limits without jumping to the nearest limit.
func clampZoom(next, current float32) float32 {
	if !finitePositive(current) {
		current = 1
	}
	if math.IsNaN(float64(next)) {
		return current
	}
	lo := min(minManualScale, current)
	hi := max(maxManualScale, current)
	if next < lo {
		return lo
	}
	if next > hi {
		return hi
	}
	return next
}

func clampPanAxis(pan, imgSpan, stageSpan float32) float32 {
	if math.IsNaN(float64(pan)) || !finitePositive(imgSpan) || !finitePositive(stageSpan) || imgSpan <= stageSpan {
		return 0
	}
	limit := (imgSpan - stageSpan) * 0.5
	if !finitePositive(limit) {
		return 0
	}
	if pan < -limit {
		return -limit
	}
	if pan > limit {
		return limit
	}
	return pan
}
