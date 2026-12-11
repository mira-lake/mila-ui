package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Bespoke tactile safety-interlock timing constants:
	// - slideDetentDuration: crisp 110ms damped micro-kick when crossing the unlock detent.
	// - slideSweepDuration: 460ms one-shot directional specular sweep on fresh hover/focus entry.
	slideDetentDuration = 110 * time.Millisecond
	slideSweepDuration  = 460 * time.Millisecond
	// The docked orbital turns once per 960ms.
	slideBusyPeriod = 960 * time.Millisecond
)

var (
	slideReturnSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.16, Precision: 0.002, Velocity: -1e-4}}
	slideDockSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationFast, Bounce: 0.08, Precision: 0.002}}
	slideHoverSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
	slideArmedSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
)

type slideMotionWatchSnap struct {
	sig          *ui.Signal[bool]
	targetKey    string
	done         bool
	busy         bool
	disabled     bool
	hidden       bool
	winActive    bool
	reduced      bool
	dragging     bool
	dragProgress float32
	keyMode      bool
	keyProgress  float32
	threshold    float32
	hovered      bool
	focused      bool
	focusVisible bool
	visualRest   bool
}

func (ctrl *slideController) attachMotionWatch() {
	st := ctrl.st
	track := ctrl.track

	ui.Watch(func() slideMotionWatchSnap {
		sig := ctrl.readSig()
		done := sig != nil && sig.Get()
		wh := ctrl.winHidden.Get()
		iv := ctrl.inView.Get()
		return slideMotionWatchSnap{
			sig:          sig,
			targetKey:    ctrl.readTargetKey(),
			done:         done,
			busy:         ctrl.readBusy(),
			disabled:     ctrl.readDisabled(),
			hidden:       wh || !iv,
			winActive:    ctrl.winActive.Get(),
			reduced:      ctrl.reduced.Get(),
			dragging:     st.draggingSig.Get(),
			dragProgress: st.dragProgressSig.Get(),
			keyMode:      st.keyModeSig.Get(),
			keyProgress:  st.keyProgressSig.Get(),
			threshold:    ctrl.readThreshold(),
			hovered:      ctrl.hoveredSig.Get(),
			focused:      track.Focused(),
			focusVisible: track.FocusVisible(),
			visualRest:   st.visualAnim.Settled(),
		}
	}, func(next, _ slideMotionWatchSnap) {
		if !*ctrl.alive {
			return
		}
		if ctrl.inView.Peek() {
			*ctrl.seenInView = true
		}

		now := ctrl.c.Now()
		targetSwitched := false
		if st.lastConfirmed != next.sig || st.lastTargetKey != next.targetKey {
			st.lastConfirmed = next.sig
			st.lastTargetKey = next.targetKey
			st.cancelGesture()
			st.clearPulses()
			targetSwitched = true
			next.dragging = false
			next.dragProgress = 0
			next.keyMode = false
			next.keyProgress = 0
		}

		if next.disabled || next.busy || next.done || next.hidden {
			if next.dragging || next.keyMode || next.keyProgress > 0 {
				st.cancelGesture()
				next.dragging = false
				next.dragProgress = 0
				next.keyMode = false
				next.keyProgress = 0
			}
			if next.disabled || next.hidden {
				st.clearPulses()
			}
		}
		if (next.dragging || next.keyMode) && !next.focused {
			st.cancelGesture()
			next.dragging = false
			next.dragProgress = 0
			next.keyMode = false
			next.keyProgress = 0
		}

		if !next.done && st.wasDone {
			// A later host reset clears the pulse and lets the handle spring home.
			st.confirmStart = time.Time{}
			st.cancelGesture()
		}
		st.wasDone = next.done

		unavailable := next.disabled || next.busy || next.done
		still := next.reduced || next.disabled || !next.winActive

		rawProgress := float32(0)
		switch {
		case next.done || next.busy:
			rawProgress = 1
		case next.dragging:
			rawProgress = next.dragProgress
		case next.keyMode:
			rawProgress = next.keyProgress
		}
		armed := !next.done && !next.disabled && !next.busy && rawProgress >= next.threshold
		st.armedSig.Set(armed)

		if armed && !st.wasArmed && !still && !next.hidden {
			st.detentStart = now
		}
		st.wasArmed = armed

		activeNow := next.dragging || next.keyMode || rawProgress > 0
		wake := !unavailable && !next.hidden && !activeNow && (next.hovered || next.focusVisible)
		if wake && !st.wasWake && !st.wasActive && !still {
			st.sweepStart = now
		}
		if !st.sweepStart.IsZero() && (!wake || activeNow || unavailable || next.hidden || still || now.Sub(st.sweepStart) >= slideSweepDuration) {
			st.sweepStart = time.Time{}
		}
		st.wasWake = wake
		st.wasActive = activeNow

		visualTarget := rawProgress
		if armed || next.done || next.busy {
			visualTarget = 1
		}

		snap := targetSwitched || st.snapToRest
		st.snapToRest = false

		switch {
		case snap || still || next.hidden:
			st.visualAnim.Jump(visualTarget)
		case next.dragging && !armed:
			st.visualAnim.Jump(visualTarget)
		case next.dragging && armed:
			if st.visualAnim.Target() != visualTarget {
				st.visualAnim.Animate(visualTarget, slideDockSpring)
			}
		case next.done || next.busy || next.keyMode:
			if st.visualAnim.Target() != visualTarget {
				st.visualAnim.Animate(visualTarget, slideDockSpring)
			}
		default:
			if st.visualAnim.Target() != 0 || ui.Untrack(st.visualAnim.Settled) {
				st.visualAnim.Animate(0, slideReturnSpring)
			}
		}

		if !next.dragging && (ui.Untrack(st.visualAnim.Settled) || st.visualAnim.Peek() <= 0.01) {
			st.allowReturnGrab = false
		}

		hoverTarget := float32(0)
		if !unavailable && (next.hovered || next.focusVisible || next.dragging) {
			hoverTarget = 1
		}
		armedTarget := float32(0)
		if armed || next.done || next.busy {
			armedTarget = 1
		}

		if still || next.hidden || snap {
			st.hoverAnim.Jump(hoverTarget)
			st.armedAnim.Jump(armedTarget)
		} else {
			st.hoverAnim.Animate(hoverTarget, slideHoverSpring)
			st.armedAnim.Animate(armedTarget, slideArmedSpring)
		}
		ctrl.repaint()
	})
}

func sampleSlideNudge(p *ui.Painter, pNow, nudgeStart time.Time, visualProgress float32, rtl, reduced bool, pace motion.FramePace) float32 {
	if reduced || nudgeStart.IsZero() || visualProgress >= 0.05 {
		return 0
	}
	elapsed := pNow.Sub(nudgeStart)
	if elapsed < 0 || elapsed >= theme.DurationSlow {
		return 0
	}
	t := float32(elapsed) / float32(theme.DurationSlow)
	dir := float32(1)
	if rtl {
		dir = -1
	}
	motion.RequestFrame(p, pace)
	return dir * 7.5 * float32(math.Sin(float64(t)*math.Pi)) * (1 - t*0.35)
}

func sampleSlideDetent(p *ui.Painter, pNow, detentStart time.Time, rtl, reduced bool, pace motion.FramePace) (kick, pop, ring float32) {
	if reduced || detentStart.IsZero() {
		return 0, 0, 0
	}
	elapsed := pNow.Sub(detentStart)
	if elapsed < 0 || elapsed >= slideDetentDuration {
		return 0, 0, 0
	}
	t := float32(elapsed) / float32(slideDetentDuration)
	dir := float32(1)
	if rtl {
		dir = -1
	}
	motion.RequestFrame(p, pace)
	kick = dir * 2.5 * float32(math.Sin(float64(t)*2.5*math.Pi)*math.Exp(-3.2*float64(t)))
	pop = 0.055 * float32(math.Sin(float64(t)*math.Pi))
	ring = t
	return kick, pop, ring
}

func sampleSlideConfirmFlash(p *ui.Painter, pNow, confirmStart time.Time, done, reduced bool, pace motion.FramePace) float32 {
	if reduced || confirmStart.IsZero() || !done {
		return 0
	}
	elapsed := pNow.Sub(confirmStart)
	if elapsed < 0 || elapsed >= theme.DurationSpring {
		return 0
	}
	t := float32(elapsed) / float32(theme.DurationSpring)
	motion.RequestFrame(p, pace)
	return (1 - t) * (1 - t) * 0.24
}

func sampleSlideSweep(p *ui.Painter, pNow, sweepStart time.Time, visualProgress float32, disabled, reduced bool, pace motion.FramePace) (eased, env float32, ok bool) {
	if reduced || disabled || sweepStart.IsZero() || visualProgress >= 0.05 {
		return 0, 0, false
	}
	elapsed := pNow.Sub(sweepStart)
	if elapsed < 0 || elapsed >= slideSweepDuration {
		return 0, 0, false
	}
	t := float32(elapsed) / float32(slideSweepDuration)
	eased = 1 - (1-t)*(1-t)*(1-t)
	env = float32(math.Sin(float64(t) * math.Pi))
	motion.RequestFrame(p, pace)
	return eased, env, true
}
