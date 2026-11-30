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
	// The docked orbital turns once per 960ms, sampling at 30fps.
	slideBusyPeriod    = 960 * time.Millisecond
	slideBusyFrameStep = time.Second / 30
)

var (
	slideReturnSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.16, Precision: 0.002}}
	slideDockSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationFast, Bounce: 0.08, Precision: 0.002}}
	slideHoverSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
	slideArmedSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
)

type slideMotionFrame struct {
	rawProgress    float32
	visualProgress float32
	hoverBlend     float32
	armedBlend     float32
	armed          bool
}

func sampleSlideMotion(
	track ui.Element,
	st *slideState,
	threshold float32,
	disabled, busy, done, unavailable, hidden, reduced, targetSwitched bool,
	now time.Time,
) slideMotionFrame {
	rawProgress := float32(0)
	switch {
	case done || busy:
		rawProgress = 1
	case st.dragging:
		rawProgress = st.dragProgress
	case st.keyMode:
		rawProgress = st.keyProgress
	}
	armed := !done && !disabled && !busy && rawProgress >= threshold

	// Fire the crisp threshold detent micro-impulse when crossing into armed.
	if armed && !st.wasArmed && !reduced && !hidden {
		st.detentStart = now
	}
	st.wasArmed = armed

	// Trigger a single finite light-wave sweep on fresh hover or focus entry at
	// rest, never immediately after releasing an aborted drag or keyboard step.
	activeNow := st.dragging || st.keyMode || rawProgress > 0
	wake := !unavailable && !hidden && !activeNow && (track.Hovered() || track.FocusVisible())
	if wake && !st.wasWake && !st.wasActive && !reduced {
		st.sweepStart = now
	}
	if !st.sweepStart.IsZero() && (!wake || activeNow || unavailable || hidden || reduced || now.Sub(st.sweepStart) >= slideSweepDuration) {
		st.sweepStart = time.Time{}
	}
	st.wasWake = wake
	st.wasActive = activeNow

	// Visual target applies subtle magnetic docking once past the threshold.
	visualTarget := rawProgress
	if armed || done || busy {
		visualTarget = 1
	}

	var visualProgress float32
	switch {
	case targetSwitched || reduced || hidden:
		visualProgress = track.Jump("mila-slide-pos", visualTarget)
	case st.dragging && !armed:
		// 1:1 zero-lag direct tracking while dragging below the detent.
		visualProgress = track.Jump("mila-slide-pos", visualTarget)
	case st.dragging && armed:
		// Smooth magnetic pull into the destination cradle upon crossing threshold.
		visualProgress = track.AnimateTo("mila-slide-pos", visualTarget, slideDockSpring)
	case done || busy || st.keyMode:
		visualProgress = track.AnimateTo("mila-slide-pos", visualTarget, slideDockSpring)
	default:
		// Elastic damped spring return when released early or reset by host.
		visualProgress = track.AnimateTo("mila-slide-pos", 0, slideReturnSpring)
	}
	visualProgress = min(max(visualProgress, 0), 1)
	st.lastVisualProgress = visualProgress
	if !st.dragging && visualProgress <= 0.01 {
		st.allowReturnGrab = false
	}

	hoverTarget := float32(0)
	if !unavailable && (track.Hovered() || track.FocusVisible() || st.dragging) {
		hoverTarget = 1
	}
	armedTarget := float32(0)
	if armed || done || busy {
		armedTarget = 1
	}
	var hoverBlend, armedBlend float32
	if reduced || hidden || targetSwitched {
		hoverBlend = track.Jump("mila-slide-hover", hoverTarget)
		armedBlend = track.Jump("mila-slide-armed", armedTarget)
	} else {
		hoverBlend = track.AnimateTo("mila-slide-hover", hoverTarget, slideHoverSpring)
		armedBlend = track.AnimateTo("mila-slide-armed", armedTarget, slideArmedSpring)
	}

	return slideMotionFrame{
		rawProgress:    rawProgress,
		visualProgress: visualProgress,
		hoverBlend:     hoverBlend,
		armedBlend:     armedBlend,
		armed:          armed,
	}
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
