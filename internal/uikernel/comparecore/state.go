package comparecore

import (
	"math"
	"time"
)

// PointerEventKind identifies the phase of a primary pointer input event.
type PointerEventKind uint8

const (
	// PointerDown begins tracking a primary pointer press.
	PointerDown PointerEventKind = iota
	// PointerMove updates the live pointer coordinate while pressed.
	PointerMove
	// PointerUp finishes or cancels a primary pointer press.
	PointerUp
)

// PointerEvent carries UI-independent primary pointer coordinates and button
// state into State.HandlePointerEvent.
type PointerEvent struct {
	Kind     PointerEventKind
	Button   int
	X        float32
	Y        float32
	Clicks   int
	Canceled bool
}

// FrameInput summarizes the host environment and option inputs for one
// comparison build frame.
type FrameInput struct {
	RawPos           float64
	BoundChanged     bool
	WindowHidden     bool
	InView           bool
	Disabled         bool
	Reduced          bool
	ShortcutRepeated bool
	Step             float64
}

// FramePlan carries lifecycle decisions computed by State.BeginFrame.
type FramePlan struct {
	Rebound       bool
	Cut           bool
	Reduced       bool
	RotateControl bool
	RestorePos    bool
	RestoredPos   float64
	Current       float64
	FineStep      float64
	CoarseStep    float64
}

// PointerStepInput supplies live drag and pointer release metrics for
// State.ResolvePointer.
type PointerStepInput struct {
	RawPos         float64
	Current        float64
	Width          float32
	Height         float32
	RTL            bool
	Reduced        bool
	Interaction    Interaction
	DisableFlick   bool
	SpringDuration time.Duration
	PressCanceled  bool
	DragDX         float32
	HeldPrimary    bool
	DragVX         float32
	DragEnded      bool
}

// Edit describes a position edit and callback schedule produced by pointer
// gestures. Callers apply it after confirming live eligibility.
type Edit struct {
	Pending    bool
	WriteValue bool
	NextPos    float64
	Origin     float64
	FireChange bool
	FireCommit bool

	preview   bool
	immediate bool
	motion    MotionKind
	flickVel  float32
	hasFlickV bool
}

// MotionPlan directs the UI layer to jump or animate the visual divider channel.
type MotionPlan struct {
	Target      float32
	Jump        bool
	Kind        MotionKind
	UseFlickVel bool
	FlickVel    float32
}

// VisualFinishInput supplies the sampled animation channel and hit-test
// configuration after advancing visual motion for the current frame.
type VisualFinishInput struct {
	Target        float32
	LogicalPos    float64
	HasLogicalPos bool
	RawShown      float32
	PosSettled    bool
	Reduced       bool
	Mode          Interaction
	Edge          EdgeBehavior
	RTL           bool
	Disabled      bool
}

// VisualResult reports the clamped visual divider position and whether the
// HandleOnly+EdgeHide rail should pass input through.
type VisualResult struct {
	Shown      float32
	RailHidden bool
}

type hitTestSnapshot struct {
	mode       Interaction
	edge       EdgeBehavior
	shown      float32
	rtl        bool
	disabled   bool
	railHidden bool
}

// State holds the pure, UI-independent state machine for a comparison slider,
// including pointer gesture tracking, motion selection, and the latest
// hit-test snapshot. The host owns position storage.
type State struct {
	initialized bool
	hasLast     bool
	lastValue   float64
	wasCut      bool

	pressActive       bool
	pressOnHandle     bool
	useGrabOffset     bool
	lastClickOnHandle bool
	suppressUntilUp   bool
	dragRebased       bool
	rawDragOrigin     float64
	dragNetDX         float32
	dragWidth         float32
	dragRTL           bool
	dragMoved         bool
	grabOffset        float32
	uncommitted       bool

	// Primary pointer handler avoids flagClickable so focused Enter/Space pass
	// through to host controls and AT advertises slider range actions only.
	ptrDownSeen      bool
	ptrDownX         float32
	ptrDownY         float32
	ptrX             float32
	ptrY             float32
	ptrDownClicks    int
	ptrClickPending  bool
	ptrClickX        float32
	ptrClickY        float32
	ptrClickClicks   int
	clickInvalidated bool

	immediate   bool
	motion      MotionKind
	useFlickVel bool
	flickVel    float32
	lastShown   float32
	keyStepped  bool

	hit hitTestSnapshot
}

// NewState initializes a State centered at the default 50% split.
func NewState() State {
	return State{
		lastShown: float32(defaultPosition),
	}
}

// PressActive reports whether a primary pointer press gesture is in progress.
func (s *State) PressActive() bool {
	return s.pressActive
}

// Dragging reports whether an active pointer press has crossed the drag
// movement threshold.
func (s *State) Dragging() bool {
	return s.pressActive && s.dragMoved
}

// Cut reports whether the latest frame cut interaction (hidden or disabled).
func (s *State) Cut() bool {
	return s.wasCut
}

// Uncommitted reports whether an in-progress drag has written a preview value
// that has not yet been committed or rolled back.
func (s *State) Uncommitted() bool {
	return s.uncommitted
}

// RawDragOrigin returns the un-normalized caller signal value captured when
// the current drag began so cancellations preserve NaN and out-of-range values.
func (s *State) RawDragOrigin() float64 {
	return s.rawDragOrigin
}

// BeginFrame reconciles rebinding, visibility/disabled cuts, uncommitted drag
// rollback, repeated keyboard stepping, and external host writes at the start
// of a build pass.
func (s *State) BeginFrame(in FrameInput) FramePlan {
	var plan FramePlan
	rawPos := in.RawPos

	// Rebinding to a different caller pointer retires native pointer capture
	// and jumps directly to the new source without an artificial glide.
	rebound := !s.initialized || in.BoundChanged
	if rebound {
		s.hasLast = false
		s.lastClickOnHandle = false
		s.uncommitted = false
		s.motion = MotionGlide
		s.clearGesture()
		plan.RotateControl = true
		s.immediate = true
	}

	// After the initial build pass, !InView covers routes that started hidden
	// as well as routes hidden later, preventing invisible animation frames.
	visible := in.InView && !in.WindowHidden
	hidden := in.WindowHidden || (s.initialized && !visible)
	cut := hidden || in.Disabled
	reduced := in.Reduced || cut

	if cut && !s.wasCut {
		if s.uncommitted && SameFloat(rawPos, s.lastValue) {
			rawPos = s.rawDragOrigin
			s.lastValue = rawPos
			plan.RestorePos = true
			plan.RestoredPos = rawPos
		}
		s.uncommitted = false
		s.clearGesture()
		plan.RotateControl = true
		s.motion = MotionGlide
		s.immediate = true
	}
	s.wasCut = cut

	if s.keyStepped {
		s.keyStepped = false
		if in.ShortcutRepeated {
			s.immediate = true
		}
	}

	// An external host write supersedes any active pointer drag and glides
	// smoothly to the new target (or jumps under ReduceMotion/cut).
	externalWrite := !rebound && s.hasLast && !SameFloat(rawPos, s.lastValue)
	if externalWrite {
		if s.pressActive {
			s.clearGesture()
			plan.RotateControl = true
		}
		s.uncommitted = false
		s.motion = MotionGlide
		s.useFlickVel = false
		s.flickVel = 0
		s.immediate = reduced
	}

	plan.Rebound = rebound
	plan.Cut = cut
	plan.Reduced = reduced
	plan.Current = ClampPosition(rawPos)
	plan.FineStep, plan.CoarseStep = resolveKeyStep(in.Step)
	return plan
}

// HandlePointerEvent records raw primary pointer down/move/up events without
// claiming click activation on keyboard Enter/Space.
func (s *State) HandlePointerEvent(ev PointerEvent) bool {
	if ev.Button != 0 {
		return false
	}
	switch ev.Kind {
	case PointerDown:
		if !isFinite32(ev.X) {
			return false
		}
		s.ptrDownSeen = true
		s.ptrDownX = ev.X
		s.ptrX = ev.X
		if isFinite32(ev.Y) {
			s.ptrDownY = ev.Y
			s.ptrY = ev.Y
		} else {
			s.ptrDownY = float32(math.NaN())
			s.ptrY = float32(math.NaN())
		}
		s.clickInvalidated = false
		s.ptrDownClicks = ev.Clicks
		return true
	case PointerMove:
		if !s.ptrDownSeen || !isFinite32(ev.X) {
			return false
		}
		s.ptrX = ev.X
		if isFinite32(ev.Y) {
			s.ptrY = ev.Y
			if !s.dragMoved && isFinite32(s.ptrDownY) && abs32(ev.Y-s.ptrDownY) > clickCancelVerticalDIP {
				s.clickInvalidated = true
			}
		}
		return true
	case PointerUp:
		if ev.Canceled {
			s.ptrDownSeen = false
			s.ptrDownClicks = 0
			s.ptrClickPending = false
			s.ptrClickClicks = 0
			s.clickInvalidated = false
		} else if s.ptrDownSeen {
			if isFinite32(ev.X) {
				s.ptrX = ev.X
				s.ptrClickX = ev.X
			} else {
				s.ptrClickX = s.ptrX
			}
			if isFinite32(ev.Y) {
				s.ptrY = ev.Y
				s.ptrClickY = ev.Y
			} else {
				s.ptrClickY = s.ptrY
			}
			s.ptrClickPending = true
			s.ptrClickClicks = ev.Clicks
			s.ptrDownSeen = false
		}
		return false
	default:
		return false
	}
}

// ResolvePointer evaluates pointer drag, flick inertia, click glide,
// double-click reset, and press cancellation into a deferred Edit.
func (s *State) ResolvePointer(in PointerStepInput) Edit {
	current := ClampPosition(in.Current)
	widthValid := isFinite32(in.Width) && in.Width > 0
	dx := in.DragDX
	if !isFinite32(dx) {
		dx = 0
	}
	vx := in.DragVX
	if !isFinite32(vx) {
		vx = 0
	}

	if in.PressCanceled {
		var edit Edit
		if s.uncommitted || (s.pressActive && s.dragMoved) {
			if !SameFloat(in.RawPos, s.rawDragOrigin) {
				edit = Edit{
					Pending:    true,
					WriteValue: true,
					NextPos:    s.rawDragOrigin,
					Origin:     s.rawDragOrigin,
					FireChange: true,
					immediate:  true,
					motion:     MotionGlide,
				}
			} else {
				s.uncommitted = false
			}
		}
		s.clearGesture()
		return edit
	}

	if in.HeldPrimary {
		if s.suppressUntilUp {
			return Edit{}
		}
		if !s.pressActive {
			s.pressActive = true
			s.dragRebased = false
			s.rawDragOrigin = in.RawPos
			s.dragNetDX = 0
			s.dragWidth = in.Width
			s.dragRTL = in.RTL
			s.dragMoved = false
			pressX := s.ptrDownX
			if !s.ptrDownSeen {
				pressX = s.ptrX - dx
			}
			divX := dividerX(s.lastShown, in.Width, in.RTL)
			s.pressOnHandle = in.Interaction == HandleOnly || (widthValid && isFinite32(pressX) && abs32(pressX-divX) <= handleHitHalfDIP+6)
			s.useGrabOffset = s.pressOnHandle
			if s.pressOnHandle && isFinite32(pressX) {
				s.grabOffset = pressX - divX
			} else {
				s.grabOffset = 0
			}
			doubleClickDown := s.ptrDownClicks >= 2
			s.ptrDownClicks = 0
			if doubleClickDown && (in.Interaction == HandleOnly || (s.pressOnHandle && s.lastClickOnHandle)) {
				s.lastClickOnHandle = s.pressOnHandle
				s.suppressUntilUp = true
				s.pressActive = false
				if !SameFloat(in.RawPos, defaultPosition) {
					return Edit{
						Pending:    true,
						WriteValue: true,
						NextPos:    defaultPosition,
						Origin:     in.RawPos,
						FireChange: true,
						FireCommit: true,
						immediate:  in.Reduced,
						motion:     MotionGlide,
					}
				}
				return Edit{}
			}
		} else if widthValid && (in.RTL != s.dragRTL || (isFinite32(s.dragWidth) && s.dragWidth > 0 && in.Width != s.dragWidth)) {
			// Re-anchor grab offset when layout direction or width changes mid-drag
			// so the next small pointer move continues smoothly from the current split.
			s.dragRebased = true
			prevX := s.ptrX - dx
			if isFinite32(prevX) {
				newDivX := dividerX(s.lastShown, in.Width, in.RTL)
				s.grabOffset = prevX - newDivX
				s.useGrabOffset = true
				if !s.dragMoved {
					s.ptrDownX = prevX
					s.dragNetDX = 0
				}
			}
			s.dragWidth = in.Width
			s.dragRTL = in.RTL
		}
		if !s.dragMoved {
			if s.ptrDownSeen && isFinite32(s.ptrX) && isFinite32(s.ptrDownX) {
				if abs32(s.ptrX-s.ptrDownX) > dragThresholdDIP {
					s.dragMoved = true
				}
			} else if dx != 0 {
				s.dragNetDX += dx
				if abs32(s.dragNetDX) > dragThresholdDIP {
					s.dragMoved = true
				}
			}
		}
		if s.dragMoved && widthValid {
			targetX := float64(s.ptrX)
			if s.useGrabOffset {
				targetX -= float64(s.grabOffset)
			}
			next := positionFromX(targetX, in.Width, in.RTL)
			if !SameFloat(next, current) || !SameFloat(in.RawPos, next) {
				return Edit{
					Pending:    true,
					WriteValue: true,
					NextPos:    next,
					Origin:     s.rawDragOrigin,
					FireChange: true,
					preview:    true,
					immediate:  true,
					motion:     MotionGlide,
				}
			}
		}
		return Edit{}
	}

	// Only consume pending pointer release once the drag frame has ended.
	ptrClick := s.ptrClickPending
	ptrClickX := s.ptrClickX
	ptrClickY := s.ptrClickY
	ptrClickClicks := s.ptrClickClicks
	clickInvalidated := s.clickInvalidated
	s.ptrClickPending = false
	s.ptrClickClicks = 0
	s.clickInvalidated = false

	if s.suppressUntilUp {
		s.suppressUntilUp = false
		s.ptrDownSeen = false
		s.ptrDownClicks = 0
		return Edit{}
	}

	if s.pressActive {
		wasMoved := s.dragMoved
		wasOnHandle := s.pressOnHandle
		rawOrigin := s.rawDragOrigin
		useGrabOffset := s.useGrabOffset
		grabOffset := s.grabOffset
		dragWidth := s.dragWidth
		dragRTL := s.dragRTL
		s.pressActive = false
		s.pressOnHandle = false
		s.useGrabOffset = false
		s.dragMoved = false
		s.dragNetDX = 0
		s.grabOffset = 0
		s.ptrDownSeen = false
		s.ptrDownClicks = 0

		if wasMoved {
			sameLayout := widthValid && in.Width == dragWidth && in.RTL == dragRTL
			if in.DragEnded && !in.DisableFlick && !in.Reduced && sameLayout && abs32(vx) >= flickMinSpeedDIP {
				vPos64 := float64(vx) / float64(in.Width)
				if in.RTL {
					vPos64 = -vPos64
				}
				target := 1.0
				if vPos64 < 0 {
					target = 0.0
				}
				dist := float32(math.Abs(target - current))
				vPos := float32(max(-12.0, min(12.0, vPos64)))
				vel := clampFlickVelocity(vPos, dist, in.SpringDuration)
				changed := !SameFloat(in.RawPos, target)
				committed := !SameFloat(target, rawOrigin)
				if changed || committed {
					return Edit{
						Pending:    true,
						WriteValue: changed,
						NextPos:    target,
						Origin:     rawOrigin,
						FireChange: changed,
						FireCommit: committed,
						immediate:  false,
						motion:     MotionFlick,
						flickVel:   vel,
						hasFlickV:  dist > settledEpsilon,
					}
				}
				s.uncommitted = false
				return Edit{}
			}
			final := current
			if sameLayout && ptrClick && isFinite32(ptrClickX) {
				if wasOnHandle && !s.dragRebased && ptrClickX == s.ptrDownX {
					// The drawn handle uses float32 coordinates. Avoid rounding the
					// original value through pixels when the grab returns to its start.
					final = ClampPosition(rawOrigin)
				} else {
					targetX := float64(ptrClickX)
					if useGrabOffset {
						targetX -= float64(grabOffset)
					}
					final = positionFromX(targetX, in.Width, in.RTL)
				}
			}
			changed := !SameFloat(in.RawPos, final)
			committed := !SameFloat(final, rawOrigin)
			if changed || committed {
				return Edit{
					Pending:    true,
					WriteValue: changed,
					NextPos:    final,
					Origin:     rawOrigin,
					FireChange: changed,
					FireCommit: committed,
					immediate:  true,
					motion:     MotionGlide,
				}
			}
			s.uncommitted = false
			return Edit{}
		}

		if !ptrClick || clickInvalidated || clickOutsideBounds(ptrClickX, ptrClickY, in.Width, in.Height) {
			return Edit{}
		}
		return s.resolvePointerClick(in.RawPos, current, in.Width, widthValid, ptrClickX, in.RTL, in.Reduced, wasOnHandle, ptrClickClicks, in.Interaction)
	}

	// Sub-frame real pointer click or double-click (press and release in one tick).
	if ptrClick {
		s.ptrDownClicks = 0
		if clickInvalidated || clickOutsideBounds(ptrClickX, ptrClickY, in.Width, in.Height) {
			return Edit{}
		}
		divX := dividerX(s.lastShown, in.Width, in.RTL)
		onHandle := in.Interaction == HandleOnly || (widthValid && isFinite32(ptrClickX) && abs32(ptrClickX-divX) <= handleHitHalfDIP+6)
		return s.resolvePointerClick(in.RawPos, current, in.Width, widthValid, ptrClickX, in.RTL, in.Reduced, onHandle, ptrClickClicks, in.Interaction)
	}

	return Edit{}
}

func clickOutsideBounds(x, y, w, h float32) bool {
	if isFinite32(w) && w > 0 && isFinite32(x) && (x < 0 || x > w) {
		return true
	}
	if isFinite32(h) && h > 0 && isFinite32(y) && (y < 0 || y > h) {
		return true
	}
	return false
}

func (s *State) resolvePointerClick(
	rawPos, current float64,
	width float32,
	widthValid bool,
	px float32,
	rtl, reduced, onHandle bool,
	clicks int,
	mode Interaction,
) Edit {
	if clicks >= 2 && (mode == HandleOnly || (onHandle && s.lastClickOnHandle)) {
		s.lastClickOnHandle = onHandle
		if !SameFloat(rawPos, defaultPosition) {
			return Edit{
				Pending:    true,
				WriteValue: true,
				NextPos:    defaultPosition,
				Origin:     rawPos,
				FireChange: true,
				FireCommit: true,
				immediate:  reduced,
				motion:     MotionGlide,
			}
		}
		return Edit{}
	}
	s.lastClickOnHandle = onHandle
	if mode == SurfaceDrag && widthValid {
		next := positionFromX(float64(px), width, rtl)
		if !SameFloat(next, current) || !SameFloat(rawPos, next) {
			return Edit{
				Pending:    true,
				WriteValue: true,
				NextPos:    next,
				Origin:     rawPos,
				FireChange: true,
				FireCommit: true,
				immediate:  reduced,
				motion:     MotionGlide,
			}
		}
	}
	return Edit{}
}

// ApplyEdit commits a resolved pointer Edit to internal state after the
// controller confirms live eligibility.
func (s *State) ApplyEdit(edit Edit) {
	if edit.WriteValue {
		s.lastValue = edit.NextPos
		s.hasLast = true
	}
	s.uncommitted = edit.preview
	s.immediate = edit.immediate
	s.motion = edit.motion
	s.flickVel = edit.flickVel
	s.useFlickVel = edit.hasFlickV
}

// ApplyKeyStep computes a keyboard delta or Home/End jump from rawPos and
// updates internal motion state when the position changes.
func (s *State) ApplyKeyStep(rawPos, delta float64, absolute bool, target float64, reduced bool) (next float64, changed bool) {
	cur := ClampPosition(rawPos)
	if absolute {
		next = ClampPosition(target)
	} else {
		next = stepPosition(cur, delta)
	}
	if SameFloat(next, cur) && SameFloat(rawPos, next) {
		return next, false
	}
	s.lastValue = next
	s.hasLast = true
	s.uncommitted = false
	s.useFlickVel = false
	s.flickVel = 0
	s.immediate = reduced
	s.keyStepped = true
	s.motion = MotionKey
	return next, true
}

// PlanMotion decides whether the visual divider channel should jump directly
// to current or animate with the active glide, keyboard, or flick spring.
func (s *State) PlanMotion(current float64, reduced bool) MotionPlan {
	target := float32(ClampPosition(current))
	if !s.initialized || s.immediate || reduced || (s.pressActive && s.dragMoved) {
		s.immediate = false
		s.useFlickVel = false
		s.flickVel = 0
		s.motion = MotionGlide
		return MotionPlan{
			Target: target,
			Jump:   true,
			Kind:   MotionGlide,
		}
	}
	plan := MotionPlan{
		Target: target,
		Kind:   s.motion,
	}
	if s.motion == MotionFlick && s.useFlickVel {
		plan.UseFlickVel = true
		plan.FlickVel = s.flickVel
		s.useFlickVel = false
		s.flickVel = 0
	}
	return plan
}

// FinishVisual clamps the sampled visual position, updates settlement and
// hit-test state, and reports whether the rail should hide under
// HandleOnly+EdgeHide.
func (s *State) FinishVisual(in VisualFinishInput) VisualResult {
	target := clamp01(in.Target)
	shown := clamp01(in.RawShown)
	settled := in.PosSettled || (s.pressActive && s.dragMoved) || in.Reduced
	if settled && !s.pressActive {
		shown = target
		s.motion = MotionGlide
	}
	s.lastShown = shown
	s.initialized = true

	logicalEdge := ExactEdge(float64(target))
	if in.HasLogicalPos {
		logicalEdge = ExactEdge(in.LogicalPos)
	}
	railHidden := in.Mode == HandleOnly && in.Edge == EdgeHide && !s.pressActive && settled && logicalEdge
	s.hit = hitTestSnapshot{
		mode:       in.Mode,
		edge:       in.Edge,
		shown:      shown,
		rtl:        in.RTL,
		disabled:   in.Disabled,
		railHidden: railHidden,
	}
	return VisualResult{
		Shown:      shown,
		RailHidden: railHidden,
	}
}

// HitTest tests whether pointer coordinates (x, y) hit the interactive divider
// region inside r according to the latest frame's visual snapshot.
func (s *State) HitTest(x, y float32, r Rect) bool {
	if s.hit.disabled || !isFinite32(x) || !isFinite32(y) || !validBounds(r) {
		return false
	}
	if s.hit.mode == SurfaceDrag {
		return true
	}
	// HandleOnly mode: when docked at 0 or 1 with EdgeHide, pass all
	// pointer events through to the active full-screen viewport.
	if s.hit.railHidden {
		return false
	}
	localX := float64(x) - float64(r.X)
	divX := dividerX(s.hit.shown, r.W, s.hit.rtl)
	onLeft := float64(divX) <= float64(r.W)*0.5
	if s.hit.edge == EdgePeek && atEdge(s.hit.shown) {
		return pointInEdgePeekBand(x, y, r, onLeft)
	}
	if math.Abs(localX-float64(divX)) <= float64(handleHitHalfDIP) {
		return true
	}
	edgeT := edgeProximity(s.hit.shown)
	if (s.hit.edge == EdgeHide || edgeT < 0.999) && pointInRect(x, y, centerHandleBox(r, r.X+divX, 0, 0)) {
		return true
	}
	if s.hit.edge == EdgePeek && edgeT >= 0.5 && pointInEdgePeekBand(x, y, r, onLeft) {
		return true
	}
	return false
}

// RecordLastValue records the caller's raw position at the end of a build pass
// so subsequent external writes are detected accurately.
func (s *State) RecordLastValue(rawPos float64) {
	s.hasLast = true
	s.lastValue = rawPos
}

func (s *State) clearGesture() {
	s.pressActive = false
	s.pressOnHandle = false
	s.useGrabOffset = false
	s.suppressUntilUp = false
	s.ptrDownSeen = false
	s.ptrDownClicks = 0
	s.ptrClickPending = false
	s.ptrClickClicks = 0
	s.clickInvalidated = false
	s.dragNetDX = 0
	s.dragMoved = false
	s.grabOffset = 0
	s.useFlickVel = false
	s.flickVel = 0
}
