package comparecore

import "time"

// WipeAction directs how Wipe updates its curtain animation channel on the
// current build pass.
type WipeAction uint8

const (
	// WipeJump jumps the animation channel directly to Target and settles.
	WipeJump WipeAction = iota
	// WipeHoldDisabled holds the rendered position at Target while a late
	// ancestor Disabled(true) is active without disturbing PaintedShown.
	WipeHoldDisabled
	// WipeAnimate advances the curtain sweep spring toward Target.
	WipeAnimate
)

// WipeFrameInput summarizes the active pane, visibility, disabled state,
// reduced-motion preference, and spring duration for one Wipe build pass.
type WipeFrameInput struct {
	Active        Pane
	Visible       bool
	DisabledNow   bool
	DisabledKnown bool
	Reduced       bool
	Duration      time.Duration
	DefaultDur    time.Duration
}

// WipePlan carries the curtain-wipe channel update resolved by
// WipeState.BeginFrame.
type WipePlan struct {
	Action       WipeAction
	Target       float32
	PreJump      bool
	PreJumpValue float32
	Velocity     float32
	Duration     time.Duration
}

// WipeState holds the pure, UI-independent state machine for programmatic
// curtain-wipe transitions, including late-ancestor disable recovery.
type WipeState struct {
	paintDisabled bool
	initialized   bool
	resumed       bool
	paintedShown  float32
	channelVal    float32
}

// PaintDisabled reports the latest observed disabled state held by WipeState.
func (w *WipeState) PaintDisabled() bool {
	return w.paintDisabled
}

// BeginFrame resolves whether the current Wipe pass should jump immediately,
// hold at Target while late-disabled, or animate (re-seeding from PaintedShown
// on same-frame re-enable).
func (w *WipeState) BeginFrame(in WipeFrameInput) WipePlan {
	if in.DisabledNow {
		w.paintDisabled = true
		w.resumed = false
	} else if in.DisabledKnown && w.paintDisabled {
		w.paintDisabled = false
		w.resumed = true
	}

	target := float32(1)
	if in.Active == After {
		target = 0
	}

	hardInstant := !w.initialized || !in.Visible || in.Reduced || in.DisabledNow
	w.initialized = true

	switch {
	case hardInstant:
		w.resumed = false
		return WipePlan{
			Action: WipeJump,
			Target: target,
		}
	case w.paintDisabled:
		// Previous frame saw a late ancestor Disabled(true) after Children
		// returned. Jump shown to target for this pass; if DrawOver observes
		// that the ancestor re-enabled on this same frame, it keeps
		// paintedShown intact and schedules the resumed sweep from there.
		return WipePlan{
			Action: WipeHoldDisabled,
			Target: target,
		}
	default:
		dur := in.Duration
		if dur <= 0 {
			dur = in.DefaultDur
		}
		if dur < 0 {
			dur = 0
		}
		plan := WipePlan{
			Action:   WipeAnimate,
			Target:   target,
			Duration: dur,
		}
		if w.resumed {
			w.resumed = false
			if w.channelVal != w.paintedShown {
				plan.PreJump = true
				plan.PreJumpValue = w.paintedShown
				w.channelVal = w.paintedShown
				if target != w.paintedShown {
					// Clear any synthetic Jump velocity on the resumed sweep.
					if target > w.paintedShown {
						plan.Velocity = 1e-6
					} else {
						plan.Velocity = -1e-6
					}
				}
			}
		}
		return plan
	}
}

// FinishJump records the settled value returned from an immediate channel jump.
func (w *WipeState) FinishJump(rawShown float32) float32 {
	shown := clamp01(rawShown)
	w.channelVal = shown
	w.paintedShown = shown
	return shown
}

// FinishAnimate clamps the sampled animation channel, snaps to target when
// settled, records channelVal, and reports whether the sweep hairline should
// paint during DrawOver.
func (w *WipeState) FinishAnimate(rawShown, target float32, settled bool) (shown float32, drawSweep bool) {
	shown = clamp01(rawShown)
	if settled {
		shown = clamp01(target)
	}
	w.channelVal = shown
	drawSweep = !settled && shown > 0 && shown < 1
	return shown, drawSweep
}

// ObservePaint updates late-ancestor disable recovery state during DrawOver.
// When an ancestor re-enables, it preserves paintedShown and marks resumed so
// the rebuild sweeps smoothly from the last painted edge.
func (w *WipeState) ObservePaint(shown float32, paintDisabled bool) {
	changed := paintDisabled != w.paintDisabled
	w.paintDisabled = paintDisabled
	if !paintDisabled && changed {
		w.resumed = true
		return
	}
	w.paintedShown = clamp01(shown)
}
