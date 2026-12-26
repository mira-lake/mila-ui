package dropzone

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	smoothSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.04},
	}
	snappySpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.08},
	}
	// A refusal nudges toward the leading edge, then rebounds once and settles.
	refusalNudgeLTR = []ui.Keyframe{
		{At: 0},
		{At: theme.DurationPress, Value: -theme.SpaceInline, Ease: ui.EaseOut},
		{At: theme.DurationNormal, Value: theme.SpaceHairline, Ease: ui.EaseInOut},
		{At: theme.DurationSlow, Ease: ui.EaseOut},
	}
	refusalNudgeRTL = []ui.Keyframe{
		{At: 0},
		{At: theme.DurationPress, Value: theme.SpaceInline, Ease: ui.EaseOut},
		{At: theme.DurationNormal, Value: -theme.SpaceHairline, Ease: ui.EaseInOut},
		{At: theme.DurationSlow, Ease: ui.EaseOut},
	}
)

type animTargetKey struct {
	targetBits uint32
	reduced    bool
}

// newTrackedAnimated creates an Animated value that starts settled at init,
// smoothly animates when target changes while !reduced, and jumps immediately
// to target (stopping any in-flight motion) whenever reduced becomes true.
func newTrackedAnimated(init float32, anim ui.Animation, target func() float32, reduced func() bool) *ui.Animated {
	x := ui.NewAnimated(init, anim)
	initialized := false
	var next, prev animTargetKey
	readers.Watch(func() bool {
		t := target()
		r := reduced()
		next = animTargetKey{targetBits: math.Float32bits(t), reduced: r}
		return next == prev
	}, func() {
		prev = next
		val := math.Float32frombits(next.targetBits)
		if !initialized {
			initialized = true
			x.Jump(val)
			return
		}
		if next.reduced {
			x.Jump(val)
			return
		}
		x.Animate(val, anim)
	})
	return x
}

type nudgeWatchKey struct {
	seq     uint64
	reduced bool
	rtl     bool
}

// newRefusalNudge returns an Animated horizontal offset playing the refusal
// nudge whenever seq advances while !reduced, and immediately jumping to 0
// (marking the current seq skipped) whenever reduced becomes true.
func newRefusalNudge(seq func() uint64, reduced func() bool, rtl func() bool, playInitial bool) *ui.Animated {
	x := ui.NewAnimated(0, ui.Animation{})
	var skipped uint64
	initialized := false
	var next, prev nudgeWatchKey
	readers.Watch(func() bool {
		sq := seq()
		r := reduced()
		d := rtl()
		next = nudgeWatchKey{seq: sq, reduced: r, rtl: d}
		return next == prev
	}, func() {
		prev = next
		if !initialized {
			initialized = true
			if playInitial && !next.reduced && next.seq != 0 {
				skipped = next.seq
				if next.rtl {
					x.Play(refusalNudgeRTL)
				} else {
					x.Play(refusalNudgeLTR)
				}
				return
			}
			skipped = next.seq
			x.Jump(0)
			return
		}
		if next.reduced {
			skipped = next.seq
			x.Jump(0)
			return
		}
		if next.seq == 0 || next.seq == skipped {
			return
		}
		skipped = next.seq
		if next.rtl {
			x.Play(refusalNudgeRTL)
		} else {
			x.Play(refusalNudgeLTR)
		}
	})
	return x
}
