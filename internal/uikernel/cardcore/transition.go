package cardcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Outcome classifies the terminal execution status of a tool call for
// completion handoff transitions.
type Outcome uint8

const (
	// OutcomeNone marks an active, pending, or undecorated non-terminal state.
	OutcomeNone Outcome = iota
	// OutcomeSuccess marks a completed successful execution.
	OutcomeSuccess
	// OutcomeFailed marks a failed execution or group with failures.
	OutcomeFailed
	// OutcomeStopped marks an explicit cancellation, denial, or interruption.
	OutcomeStopped
)

// OutcomeInput holds the execution flags used to classify a tool-call outcome.
type OutcomeInput struct {
	Busy          bool
	Attention     bool
	SoftAttention bool
	Failed        bool
	HasFailure    bool
	Succeeded     bool
	StoppedIcon   bool
}

func executionFailed(failed, hasFailure bool) bool {
	return failed || hasFailure
}

// ClassifyOutcome determines whether the current tool-call state represents a
// terminal completion receipt. Only explicit stopped terminal markers
// (cancellation, permission denial, or interruption) count as OutcomeStopped;
// non-terminal icons and decorative status colors never consume a completion
// handoff.
func ClassifyOutcome(in OutcomeInput) Outcome {
	if in.Busy || in.Attention || in.SoftAttention {
		return OutcomeNone
	}
	if executionFailed(in.Failed, in.HasFailure) {
		return OutcomeFailed
	}
	if in.Succeeded {
		return OutcomeSuccess
	}
	if in.StoppedIcon {
		return OutcomeStopped
	}
	return OutcomeNone
}

// HandoffAction instructs the UI shell how to synchronize its native progress
// animation channel for a status handoff step.
type HandoffAction uint8

const (
	// HandoffNone leaves the native animation channel untouched.
	HandoffNone HandoffAction = iota
	// HandoffJumpSettled snaps the native channel to 1 without scheduling frames.
	HandoffJumpSettled
	// HandoffAnimate advances the native channel toward 1 and calls Finish.
	HandoffAnimate
)

// HandoffStepInput provides one build pass's execution state for StatusHandoff.
type HandoffStepInput struct {
	ActuallyBusy  bool
	VisualBusy    bool
	Outcome       Outcome
	HasResultMark bool
	Instant       bool
	Now           time.Time
}

// HandoffStepResult reports the native animation action and transition edges
// produced by StatusHandoff.Step.
type HandoffStepResult struct {
	Action       HandoffAction
	Started      bool
	SaveBusyInk  bool
	WithCheck    bool
	CompletedNow bool
	Reclassified bool
}

// StatusHandoff tracks the busy-to-terminal status slot transition state
// machine, preserving split-receipt latching, arc-freeze timestamps, and
// immediate reclassification cancellation.
type StatusHandoff struct {
	initialized   bool
	sawBusy       bool
	hadBusyVisual bool
	active        bool
	fromArc       bool
	withCheck     bool
	outcome       Outcome
	frozenAt      time.Time
	hasNow        bool
	lastNow       time.Time
}

func (st *StatusHandoff) clampNow(now time.Time) time.Time {
	if !st.hasNow || !now.Before(st.lastNow) {
		st.lastNow = now
		st.hasNow = true
		return now
	}
	return st.lastNow
}

// FrozenAt returns the monotonic timestamp captured when the busy spinner
// stopped so the fading frozen arc matches its last rendered angle.
func (st *StatusHandoff) FrozenAt() time.Time {
	if st == nil {
		return time.Time{}
	}
	return st.frozenAt
}

// WithCheck reports whether the active handoff includes the intermediate
// success checkmark beat.
func (st *StatusHandoff) WithCheck() bool {
	return st != nil && st.withCheck
}

// FromArc reports whether the active handoff started from a visible busy
// spinner arc that should crossfade out.
func (st *StatusHandoff) FromArc() bool {
	return st != nil && st.fromArc
}

// Step advances the status handoff state machine for one build pass.
func (st *StatusHandoff) Step(in HandoffStepInput) HandoffStepResult {
	effectiveNow := st.clampNow(in.Now)
	if !st.initialized {
		st.initialized = true
		st.sawBusy = in.ActuallyBusy
		st.hadBusyVisual = in.VisualBusy
		st.outcome = in.Outcome
		return HandoffStepResult{
			Action:      HandoffJumpSettled,
			SaveBusyInk: true,
		}
	}
	if in.ActuallyBusy {
		st.sawBusy = true
		st.hadBusyVisual = in.VisualBusy
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = OutcomeNone
		return HandoffStepResult{
			Action:      HandoffJumpSettled,
			SaveBusyInk: true,
		}
	}
	// Execution stopped without a known receipt yet (for example, Busy cleared
	// on an earlier frame before the result arrived, or entered Attention).
	// Keep sawBusy latched so the real receipt still triggers once, while
	// clearing hadBusyVisual so a later receipt never flashes a stale Arc.
	if in.Outcome == OutcomeNone {
		st.hadBusyVisual = false
		if st.active {
			st.active = false
			st.fromArc = false
			st.withCheck = false
			st.outcome = OutcomeNone
			return HandoffStepResult{
				Action:       HandoffJumpSettled,
				Reclassified: true,
			}
		}
		st.outcome = OutcomeNone
		return HandoffStepResult{Action: HandoffNone}
	}
	if in.Instant {
		completedNow := false
		if st.sawBusy {
			st.sawBusy = false
			completedNow = true
		}
		st.hadBusyVisual = false
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = in.Outcome
		return HandoffStepResult{
			Action:       HandoffJumpSettled,
			CompletedNow: completedNow,
		}
	}
	completedNow := false
	started := false
	if st.sawBusy {
		st.sawBusy = false
		completedNow = true
		started = true
		st.fromArc = st.hadBusyVisual
		st.hadBusyVisual = false
		st.active = true
		st.outcome = in.Outcome
		st.withCheck = in.Outcome == OutcomeSuccess && !in.HasResultMark
		st.frozenAt = effectiveNow
	} else if st.active && (in.Outcome != st.outcome || (st.withCheck && in.HasResultMark)) {
		// Reclassified while the previous handoff (such as a success check
		// beat) was still on screen: immediately drop the stale confirmation so
		// the updated outcome mark renders on this exact frame.
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = in.Outcome
		return HandoffStepResult{
			Action:       HandoffJumpSettled,
			Reclassified: true,
		}
	} else {
		st.outcome = in.Outcome
	}
	if !st.active {
		return HandoffStepResult{
			Action:       HandoffNone,
			CompletedNow: completedNow,
		}
	}
	return HandoffStepResult{
		Action:       HandoffAnimate,
		Started:      started,
		WithCheck:    st.withCheck,
		CompletedNow: completedNow,
	}
}

// Finish settles an in-flight handoff once the native channel reaches 1 and
// reports settled, returning whether the handoff remains active and its clamped
// progress in [0, 1].
func (st *StatusHandoff) Finish(progress float32, settled bool) (active bool, clamped float32) {
	if st == nil || !st.active {
		return false, 1
	}
	if math.IsNaN(float64(progress)) {
		if settled {
			st.active = false
			st.fromArc = false
			st.withCheck = false
			return false, 1
		}
		return true, 0
	}
	if progress >= 1 && settled {
		st.active = false
		st.fromArc = false
		st.withCheck = false
		return false, 1
	}
	return true, kernelbase.Clamp01(progress)
}

// HandoffSlotFrame describes the visual layer opacities and scales inside the
// 16-DIP status slot during a status handoff transition.
type HandoffSlotFrame struct {
	ShowFrozenArc bool
	ArcAlpha      float32
	ArcScale      float32
	ShowCheck     bool
	CheckAlpha    float32
	CheckScale    float32
	ApplySettled  bool
	SettledAlpha  float32
	SettledScale  float32
}

// SampleHandoffSlot computes the frozen-arc, checkmark-beat, and settled-mark
// transforms at normalized progress in [0, 1].
func SampleHandoffSlot(active, withCheck, fromArc bool, progress float32) HandoffSlotFrame {
	frame := HandoffSlotFrame{
		SettledAlpha: 1,
		SettledScale: 1,
	}
	if !active {
		return frame
	}
	p := kernelbase.Clamp01(progress)
	frame.ApplySettled = true
	if withCheck {
		const (
			enterEnd  = float32(180.0 / 680.0)
			settleBeg = float32(460.0 / 680.0)
		)
		switch {
		case p < enterEnd:
			u := kernelbase.EaseOutCubic(p / enterEnd)
			outAlpha := 1 - u
			outScale := 1 - .18*u
			if fromArc && outAlpha > .01 {
				frame.ShowFrozenArc = true
				frame.ArcAlpha = outAlpha
				frame.ArcScale = outScale
			}
			frame.ShowCheck = true
			frame.CheckAlpha = u
			frame.CheckScale = .72 + .28*u
			frame.SettledAlpha = 0
			frame.SettledScale = .78
		case p < settleBeg:
			frame.ShowCheck = true
			frame.CheckAlpha = 1
			frame.CheckScale = 1
			frame.SettledAlpha = 0
			frame.SettledScale = .78
		default:
			u := kernelbase.EaseOutCubic((p - settleBeg) / (1 - settleBeg))
			checkAlpha := 1 - u
			checkScale := 1 - .16*u
			if checkAlpha > .01 {
				frame.ShowCheck = true
				frame.CheckAlpha = checkAlpha
				frame.CheckScale = checkScale
			}
			frame.SettledAlpha = u
			frame.SettledScale = .78 + .22*u
		}
		return frame
	}
	outT := kernelbase.EaseOutCubic(kernelbase.Clamp01(p / .68))
	outAlpha := 1 - outT
	outScale := 1 - .16*outT
	if fromArc && outAlpha > .01 {
		frame.ShowFrozenArc = true
		frame.ArcAlpha = outAlpha
		frame.ArcScale = outScale
	}
	inT := kernelbase.EaseOutCubic(p)
	frame.SettledAlpha = inT
	frame.SettledScale = .78 + .22*inT
	return frame
}
