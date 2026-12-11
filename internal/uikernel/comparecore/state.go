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

// Edit describes a deferred position edit and callback schedule produced by
// pointer gestures. Callers apply it at tree end after live eligibility checks.
type Edit struct {
	Pending    bool
	WriteValue bool
	NextPos    float64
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
	Target     float32
	RawShown   float32
	PosSettled bool
	Reduced    bool
	Mode       Interaction
	Edge       EdgeBehavior
	RTL        bool
	Disabled   bool
}

// VisualResult reports the clamped visual divider position and whether the
// HandleOnly+EdgeHide rail should pass input through.
type VisualResult struct {
	Shown      float32
	RailHidden bool
}

type hitTestSnapshot struct {
	mode     Interaction
	edge     EdgeBehavior
	shown    float32
	rtl      bool
	disabled bool
	settled  bool
}

// State holds the pure, UI-independent state machine for a comparison slider,
// including unbound local fallback storage, pointer gesture tracking, motion
// selection, and the latest hit-test snapshot.
type State struct {
	// LocalPos stores the normalized split position when no external position
	// pointer is supplied.
	LocalPos float64

	initialized bool
	hasLast     bool
	lastValue   float64
	wasCut      bool

	pressActive       bool
	pressOnHandle     bool
	lastClickOnHandle bool
	suppressUntilUp   bool
	dragOrigin        float64
	dragAccum         float32
	dragMoved         bool
	grabOffset        float32
	uncommitted       bool

	// Primary pointer handler avoids flagClickable so focused Enter/Space pass
	// through to host controls and AT advertises slider range actions only.
	ptrDownSeen     bool
	ptrDownX        float32
	ptrX            float32
	ptrDownClicks   int
	ptrClickPending bool
	ptrClickX       float32
	ptrClickClicks  int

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
		LocalPos:  defaultPosition,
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
		if s.uncommitted && sameFloat(rawPos, s.lastValue) {
			rawPos = s.dragOrigin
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
	externalWrite := !rebound && s.hasLast && !sameFloat(rawPos, s.lastValue)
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
	plan.Current = clampPosition(rawPos)
	plan.FineStep, plan.CoarseStep = resolveKeyStep(in.Step)
	return plan
}

// RailHiddenBeforeInput reports whether HandleOnly+EdgeHide is already docked
// and settled at an edge before pointer and shortcut handlers attach.
func (s *State) RailHiddenBeforeInput(mode Interaction, edge EdgeBehavior, current float64, posSettled bool) bool {
	return mode == HandleOnly && edge == EdgeHide && !s.pressActive &&
		atEdge(float32(clampPosition(current))) && atEdge(s.lastShown) && posSettled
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
		s.ptrDownClicks = ev.Clicks
		return true
	case PointerMove:
		if !s.ptrDownSeen || !isFinite32(ev.X) {
			return false
		}
		s.ptrX = ev.X
		return true
	case PointerUp:
		if ev.Canceled {
			s.ptrDownSeen = false
			s.ptrDownClicks = 0
			s.ptrClickPending = false
			s.ptrClickClicks = 0
		} else if s.ptrDownSeen {
			if isFinite32(ev.X) {
				s.ptrX = ev.X
				s.ptrClickX = ev.X
			} else {
				s.ptrClickX = s.ptrX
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
	current := clampPosition(in.Current)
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
			if !sameFloat(in.RawPos, s.dragOrigin) {
				edit = Edit{
					Pending:    true,
					WriteValue: true,
					NextPos:    s.dragOrigin,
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
			s.dragOrigin = current
			s.dragAccum = 0
			s.dragMoved = false
			pressX := s.ptrDownX
			if !s.ptrDownSeen {
				pressX = s.ptrX - dx
			}
			divX := dividerX(s.lastShown, in.Width, in.RTL)
			s.pressOnHandle = in.Interaction == HandleOnly || (widthValid && isFinite32(pressX) && abs32(pressX-divX) <= handleHitHalfDIP+6)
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
				if !sameFloat(in.RawPos, defaultPosition) {
					return Edit{
						Pending:    true,
						WriteValue: true,
						NextPos:    defaultPosition,
						FireChange: true,
						FireCommit: true,
						immediate:  in.Reduced,
						motion:     MotionGlide,
					}
				}
				return Edit{}
			}
		}
		if dx != 0 && !s.dragMoved {
			s.dragAccum += abs32(dx)
			if s.dragAccum > dragThresholdDIP {
				s.dragMoved = true
			}
		}
		if s.dragMoved && widthValid {
			targetX := float64(s.ptrX)
			if s.pressOnHandle {
				targetX -= float64(s.grabOffset)
			}
			next := positionFromX(targetX, in.Width, in.RTL)
			if !sameFloat(next, current) || !sameFloat(in.RawPos, next) {
				return Edit{
					Pending:    true,
					WriteValue: true,
					NextPos:    next,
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
	ptrClickClicks := s.ptrClickClicks
	s.ptrClickPending = false
	s.ptrClickClicks = 0

	if s.suppressUntilUp {
		s.suppressUntilUp = false
		s.ptrDownSeen = false
		s.ptrDownClicks = 0
		return Edit{}
	}

	if s.pressActive {
		wasMoved := s.dragMoved
		wasOnHandle := s.pressOnHandle
		origin := s.dragOrigin
		s.pressActive = false
		s.dragMoved = false
		s.grabOffset = 0
		s.ptrDownSeen = false
		s.ptrDownClicks = 0

		if wasMoved {
			if in.DragEnded && !in.DisableFlick && !in.Reduced && widthValid && abs32(vx) >= flickMinSpeedDIP {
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
				changed := !sameFloat(in.RawPos, target)
				committed := !sameFloat(target, origin)
				if changed || committed {
					return Edit{
						Pending:    true,
						WriteValue: changed,
						NextPos:    target,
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
			if !sameFloat(current, origin) {
				return Edit{
					Pending:    true,
					FireCommit: true,
					motion:     MotionGlide,
				}
			}
			s.uncommitted = false
			return Edit{}
		}

		if !ptrClick {
			return Edit{}
		}
		return s.resolvePointerClick(in.RawPos, current, in.Width, widthValid, ptrClickX, in.RTL, in.Reduced, wasOnHandle, ptrClickClicks, in.Interaction)
	}

	// Sub-frame real pointer click or double-click (press and release in one tick).
	if ptrClick {
		s.ptrDownClicks = 0
		divX := dividerX(s.lastShown, in.Width, in.RTL)
		onHandle := in.Interaction == HandleOnly || (widthValid && isFinite32(ptrClickX) && abs32(ptrClickX-divX) <= handleHitHalfDIP+6)
		return s.resolvePointerClick(in.RawPos, current, in.Width, widthValid, ptrClickX, in.RTL, in.Reduced, onHandle, ptrClickClicks, in.Interaction)
	}

	return Edit{}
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
		if !sameFloat(rawPos, defaultPosition) {
			return Edit{
				Pending:    true,
				WriteValue: true,
				NextPos:    defaultPosition,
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
		if !sameFloat(next, current) || !sameFloat(rawPos, next) {
			return Edit{
				Pending:    true,
				WriteValue: true,
				NextPos:    next,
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
// deferred tree-end callback confirms live eligibility.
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
	cur := clampPosition(rawPos)
	if absolute {
		next = clampPosition(target)
	} else {
		next = stepPosition(cur, delta)
	}
	if sameFloat(next, cur) && sameFloat(rawPos, next) {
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
	target := float32(clampPosition(current))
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

	railHidden := in.Mode == HandleOnly && in.Edge == EdgeHide && !s.pressActive && settled && atEdge(shown)
	s.hit = hitTestSnapshot{
		mode:     in.Mode,
		edge:     in.Edge,
		shown:    shown,
		rtl:      in.RTL,
		disabled: in.Disabled,
		settled:  settled,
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
	if s.hit.edge == EdgeHide && s.hit.settled && atEdge(s.hit.shown) {
		return false
	}
	localX := float64(x) - float64(r.X)
	divX := float64(dividerX(s.hit.shown, r.W, s.hit.rtl))
	if s.hit.edge == EdgePeek && atEdge(s.hit.shown) {
		localY := float64(y) - float64(r.Y)
		cy := float64(r.H) * 0.5
		if math.Abs(localY-cy) > min(float64(edgeHitHalfHDIP), float64(r.H)*0.5) {
			return false
		}
		if divX <= float64(r.W)*0.5 {
			return localX >= 0 && localX <= float64(edgeHitWidthDIP)
		}
		return localX >= float64(r.W)-float64(edgeHitWidthDIP) && localX <= float64(r.W)
	}
	return math.Abs(localX-divX) <= float64(handleHitHalfDIP)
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
	s.suppressUntilUp = false
	s.ptrDownSeen = false
	s.ptrDownClicks = 0
	s.ptrClickPending = false
	s.ptrClickClicks = 0
	s.dragAccum = 0
	s.dragMoved = false
	s.grabOffset = 0
	s.useFlickVel = false
	s.flickVel = 0
}
