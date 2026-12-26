package imagecore

const dragMoveThresholdSq = float32(16)

type stageDrag struct {
	active, moved, onImage bool
	backdropEligible       bool
	startX, startY         float32
	lastX, lastY           float32
}

type stageGesture struct {
	drag        stageDrag
	backdropTap bool
}

// PointerDownAction classifies the outcome of a primary pointer press on the
// modal stage surface.
type PointerDownAction uint8

const (
	// PointerDownNone indicates the press was ignored (closed or non-finite coordinates).
	PointerDownNone PointerDownAction = iota
	// PointerDownDrag indicates a drag or potential backdrop-tap gesture started.
	PointerDownDrag
	// PointerDownToggleZoom indicates a double-click on the image should toggle
	// point-anchored zoom.
	PointerDownToggleZoom
)

// DragActive reports whether a primary pointer drag gesture is currently active.
func (s *State) DragActive() bool { return s.gesture.drag.active }

// BackdropTap reports whether the most recent completed press was a clean tap
// on empty backdrop margin outside the image.
func (s *State) BackdropTap() bool { return s.gesture.backdropTap }

func (s *State) resetGesture() {
	s.gesture = stageGesture{}
	s.ResetScrollGesture()
}

// ResetScrollGesture clears precise-touchpad scroll gesture tracking (for
// example when window focus loss drops a trailing ScrollEnded event).
func (s *State) ResetScrollGesture() {
	s.scrollGestureZoom = false
	s.scrollInProgress = false
}

func (s *State) cancelBackdropTap() {
	if s.gesture.drag.active {
		s.gesture.drag.backdropEligible = false
	}
}

// PointerDown starts a drag/backdrop-tap gesture or recognizes a double-click
// zoom toggle when pressing on the image.
func (s *State) PointerDown(x, y float32, clicks int, onImage bool) PointerDownAction {
	if !s.open || !isFinite(x) || !isFinite(y) {
		return PointerDownNone
	}
	s.gesture.backdropTap = false
	if clicks == 2 && onImage {
		s.gesture.drag = stageDrag{}
		return PointerDownToggleZoom
	}
	s.gesture.drag = stageDrag{
		active:           true,
		onImage:          onImage,
		backdropEligible: !onImage,
		startX:           x,
		startY:           y,
		lastX:            x,
		lastY:            y,
	}
	return PointerDownDrag
}

// DragMoveDelta returns the incremental pointer delta from the previous drag
// point to (x, y) and reports whether this move is eligible to pan the image
// (i.e. started on the image or moved past the backdrop tap threshold).
func (s *State) DragMoveDelta(x, y float32) (dx, dy float32, panEligible bool) {
	if !s.open || !s.gesture.drag.active || !isFinite(x) || !isFinite(y) {
		return 0, 0, false
	}
	drag := s.gesture.drag
	moved := drag.moved
	if !moved {
		sx, sy := x-drag.startX, y-drag.startY
		moved = sx*sx+sy*sy > dragMoveThresholdSq
	}
	if !drag.onImage && !moved {
		return 0, 0, false
	}
	return x - drag.lastX, y - drag.lastY, true
}

// TrackDragWithoutPan advances drag pointer tracking and threshold/backdrop-tap
// invalidation without applying any viewport pan, used when a running viewport
// animation has not yet reached a pannable state along the drag direction.
func (s *State) TrackDragWithoutPan(x, y float32) {
	if !s.open || !s.gesture.drag.active || !isFinite(x) || !isFinite(y) {
		return
	}
	drag := &s.gesture.drag
	dx, dy := x-drag.startX, y-drag.startY
	if dx*dx+dy*dy > dragMoveThresholdSq {
		drag.moved = true
		drag.backdropEligible = false
	}
	drag.lastX, drag.lastY = x, y
}

// PointerMove advances an active drag gesture, marking movement past the tap
// threshold and applying incremental pan deltas against the live image size.
// It reports whether the viewport pan offset changed.
func (s *State) PointerMove(x, y, imgW, imgH float32, layout StageLayout) bool {
	if !s.open || !s.gesture.drag.active || !isFinite(x) || !isFinite(y) {
		return false
	}
	drag := &s.gesture.drag
	dx, dy := x-drag.startX, y-drag.startY
	if dx*dx+dy*dy > dragMoveThresholdSq {
		drag.moved = true
		drag.backdropEligible = false
	}
	// Defer panning for presses that began on empty backdrop until movement
	// exceeds the tap slop threshold so minor pointer jitter never pans and
	// simultaneously dismisses the viewer.
	if !drag.onImage && !drag.moved {
		drag.lastX, drag.lastY = x, y
		return false
	}
	// Another input can zoom or move the image while the button is held.
	// Apply only this move to the live viewport.
	panned := s.PanBy(x-drag.lastX, y-drag.lastY, imgW, imgH, layout, true)
	drag.lastX, drag.lastY = x, y
	return panned
}

// PointerUp finishes an active drag gesture and sets BackdropTap when the
// press ended cleanly without canceling, dragging, viewport changes, or
// starting on the image.
func (s *State) PointerUp(x, y float32, canceled bool) bool {
	if !s.gesture.drag.active {
		return false
	}
	moved := s.gesture.drag.moved
	canceled = canceled || !isFinite(x) || !isFinite(y)
	if !moved && !canceled {
		dx, dy := x-s.gesture.drag.startX, y-s.gesture.drag.startY
		if dx*dx+dy*dy > dragMoveThresholdSq {
			moved = true
		}
	}
	s.gesture.backdropTap = !canceled && !moved && !s.gesture.drag.onImage && s.gesture.drag.backdropEligible
	s.gesture.drag = stageDrag{}
	return true
}
