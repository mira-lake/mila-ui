package recordercore

import "time"

// ActionKind identifies a user-triggered recorder intent.
type ActionKind uint8

const (
	// ActionNone represents no actionable intent.
	ActionNone ActionKind = iota
	// ActionStart requests starting a new recording from Idle.
	ActionStart
	// ActionConfirm requests finishing an active recording.
	ActionConfirm
	// ActionCancel requests aborting a Recording or Processing session.
	ActionCancel
)

// ActionAvailability holds the phase and availability flags from the latest
// completed build pass used to gate cached deferred action slots.
type ActionAvailability struct {
	Phase       Phase
	Unavailable bool
	HasStart    bool
	HasConfirm  bool
	HasCancel   bool
}

func canDispatch(avail ActionAvailability, kind ActionKind) bool {
	if avail.Unavailable {
		return false
	}
	phase := NormalizePhase(avail.Phase)
	switch kind {
	case ActionStart:
		return phase == PhaseIdle && avail.HasStart
	case ActionConfirm:
		return phase == PhaseRecording && avail.HasConfirm
	case ActionCancel:
		return phase != PhaseIdle && avail.HasCancel
	default:
		return false
	}
}

// ActionSlots caches bound action closures and refreshes phase, availability,
// and handler slots from the latest completed build pass. Ineligible handlers
// are cleared immediately on refresh so retired closures are not retained.
//
// Because Options is passed by value, ActionSlots reflects the latest
// completed build (plus framework-level ancestor-disabled gating on the
// completed tree before actions run). Hosts that revoke a recording session
// inside a same-pass OnChange notice without rebuilding should also re-check
// their live recording identity/phase inside the callback itself.
type ActionSlots struct {
	avail     ActionAvailability
	onStart   func()
	onConfirm func()
	onCancel  func()
	startFn   func()
	confirmFn func()
	cancelFn  func()
}

// Refresh updates the slot availability and live handlers from the current
// build pass, clearing any handler that is no longer eligible.
func (a *ActionSlots) Refresh(avail ActionAvailability, onStart, onConfirm, onCancel func()) {
	a.avail = avail
	if canDispatch(avail, ActionStart) {
		a.onStart = onStart
	} else {
		a.onStart = nil
	}
	if canDispatch(avail, ActionConfirm) {
		a.onConfirm = onConfirm
	} else {
		a.onConfirm = nil
	}
	if canDispatch(avail, ActionCancel) {
		a.onCancel = onCancel
	} else {
		a.onCancel = nil
	}
}

// CanDispatch reports whether kind is currently eligible under the latest
// refreshed availability snapshot.
func (a *ActionSlots) CanDispatch(kind ActionKind) bool {
	return canDispatch(a.avail, kind)
}

func (a *ActionSlots) triggerStart() {
	if canDispatch(a.avail, ActionStart) && a.onStart != nil {
		a.onStart()
	}
}

func (a *ActionSlots) triggerConfirm() {
	if canDispatch(a.avail, ActionConfirm) && a.onConfirm != nil {
		a.onConfirm()
	}
}

// TriggerCancel invokes the latest refreshed cancel handler when still eligible.
func (a *ActionSlots) TriggerCancel() {
	if canDispatch(a.avail, ActionCancel) && a.onCancel != nil {
		a.onCancel()
	}
}

// StartAction returns the cached bound start callback closure.
func (a *ActionSlots) StartAction() func() {
	if a.startFn == nil {
		a.startFn = a.triggerStart
	}
	return a.startFn
}

// ConfirmAction returns the cached bound confirm callback closure.
func (a *ActionSlots) ConfirmAction() func() {
	if a.confirmFn == nil {
		a.confirmFn = a.triggerConfirm
	}
	return a.confirmFn
}

// CancelAction returns the cached bound cancel callback closure.
func (a *ActionSlots) CancelAction() func() {
	if a.cancelFn == nil {
		a.cancelFn = a.TriggerCancel
	}
	return a.cancelFn
}

// HasAnchorAction reports whether the strip anchor button has a wired handler
// for phase independent of ancestor disabled/hidden state.
func HasAnchorAction(phase Phase, hasStart, hasConfirm bool) bool {
	switch NormalizePhase(phase) {
	case PhaseIdle:
		return hasStart
	case PhaseRecording:
		return hasConfirm
	default:
		return false
	}
}

// FocusTarget identifies which control inside the recording strip should
// receive programmatic keyboard focus on a phase transition.
type FocusTarget uint8

const (
	// FocusNone leaves focus unchanged.
	FocusNone FocusTarget = iota
	// FocusCancel transfers focus to the Cancel button.
	FocusCancel
	// FocusAnchor transfers focus to the Start/Finish anchor button.
	FocusAnchor
)

// ResolveStripFocus determines keyboard focus transfer across strip phase
// transitions: opening focuses Cancel (or Finish if Cancel is absent),
// Processing moves focus from disabled Finish to Cancel, and closing returns
// strip focus to the Start microphone.
func ResolveStripFocus(moveFocus bool, prevPhase, phase Phase, hasCancel, cancelEnabled, anchorEnabled bool) FocusTarget {
	if !moveFocus {
		return FocusNone
	}
	prev := NormalizePhase(prevPhase)
	cur := NormalizePhase(phase)
	active := cur != PhaseIdle
	if (prev == PhaseIdle || cur == PhaseProcessing) && cancelEnabled {
		return FocusCancel
	}
	if anchorEnabled && (!active || (prev == PhaseIdle && !hasCancel)) {
		return FocusAnchor
	}
	return FocusNone
}

// tooltipSuppressor suppresses a button's hover tooltip when the phase changes
// under a stationary pointer and restores it once the pointer leaves.
type tooltipSuppressor struct {
	hovered     bool
	suppressTip bool
}

func (t *tooltipSuppressor) sync(phaseChanged, hasBounds, over bool) (showTooltip bool) {
	if phaseChanged && t.hovered {
		t.suppressTip = true
	}
	// A newly keyed target has no committed rectangle in the first build.
	// Do not mistake that for a pointer leaving the fixed anchor.
	if !phaseChanged && hasBounds && !over {
		t.suppressTip = false
	}
	if hasBounds {
		t.hovered = over
	}
	return !t.suppressTip
}

// StripFrame holds the derived phase-transition signals for one build pass of
// the expanding recording strip.
type StripFrame struct {
	PrevPhase      Phase
	Active         bool
	PhaseChanged   bool
	Unavailable    bool
	ResetWaveform  bool
	TargetAmount   float32
	SuppressMotion bool
	ProcessingAt   time.Time
}

// StripState holds persistent UI-independent state for an expanding or sliding
// recording strip across frames.
type StripState struct {
	committedDisabled bool
	phase             Phase
	exitPhase         Phase
	exitElapsed       time.Duration
	exitSamples       [WaveformBars]float32
	exitCount         int
	processingAt      time.Time
	tooltip           tooltipSuppressor
	placement         slidePlacementState
	elapsed           elapsedCache
}

// CommittedDisabled reports the last committed ancestor disabled state observed
// during draw.
func (s *StripState) CommittedDisabled() bool {
	return s.committedDisabled
}

// SetCommittedDisabled updates the committed disabled flag and reports whether
// it changed.
func (s *StripState) SetCommittedDisabled(disabled bool) bool {
	if s.committedDisabled == disabled {
		return false
	}
	s.committedDisabled = disabled
	return true
}

// BeginFrame computes phase-transition state for one strip build pass without
// advancing the committed previous phase yet (call CommitPhase at pass end).
// Callers should short-circuit expensive focus-subtree queries on PhaseChanged.
func (s *StripState) BeginFrame(phase Phase, now time.Time, disabled, windowHidden, reduced bool) StripFrame {
	cur := NormalizePhase(phase)
	prev := s.phase
	active := cur != PhaseIdle
	unavailable := disabled || windowHidden
	phaseChanged := cur != prev
	if cur == PhaseProcessing && prev != PhaseProcessing {
		s.processingAt = now
	}
	targetAmount := float32(0)
	if active {
		targetAmount = 1
	}
	return StripFrame{
		PrevPhase:      prev,
		Active:         active,
		PhaseChanged:   phaseChanged,
		Unavailable:    unavailable,
		ResetWaveform:  cur == PhaseRecording && phaseChanged,
		TargetAmount:   targetAmount,
		SuppressMotion: reduced || unavailable,
		ProcessingAt:   s.processingAt,
	}
}

// ResolveContent preserves the active recording's exit snapshot while closing
// and clears retained samples and elapsed strings once the strip settles closed.
func (s *StripState) ResolveContent(phase Phase, elapsed time.Duration, samples []float32, amount float32) (visiblePhase Phase, visibleElapsed time.Duration, visibleSamples []float32, showStrip bool) {
	cur := NormalizePhase(phase)
	active := cur != PhaseIdle
	if active {
		s.exitPhase, s.exitElapsed = cur, elapsed
		if cur == PhaseRecording {
			n := min(len(samples), WaveformBars)
			copy(s.exitSamples[:n], samples[len(samples)-n:])
			clear(s.exitSamples[n:])
			s.exitCount = n
		}
	}
	showStrip = active || clamp01Finite(amount) > stripVisibleEps
	if !active && showStrip {
		return s.exitPhase, s.exitElapsed, s.exitSamples[:s.exitCount], true
	}
	if !active && !showStrip {
		clear(s.exitSamples[:])
		s.exitCount = 0
		s.exitElapsed = 0
		s.exitPhase = PhaseIdle
		s.elapsed.reset()
	}
	return cur, elapsed, samples, showStrip
}

// FormatElapsed returns a cached "M:SS" reading for elapsed with zero
// allocations when the whole second is unchanged.
func (s *StripState) FormatElapsed(elapsed time.Duration) string {
	return s.elapsed.format(elapsed)
}

// SyncAnchorTooltip updates hover tooltip suppression on the strip anchor and
// reports whether the visual tooltip should be displayed.
func (s *StripState) SyncAnchorTooltip(phaseChanged, hasBounds, over bool) bool {
	return s.tooltip.sync(phaseChanged, hasBounds, over)
}

// CommitPhase records the build pass's normalized phase as the previous phase
// for the next frame.
func (s *StripState) CommitPhase(phase Phase) {
	s.phase = NormalizePhase(phase)
}
