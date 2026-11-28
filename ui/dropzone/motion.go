package dropzone

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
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
	refusalNudge = []ui.Keyframe{
		{At: 0},
		{At: theme.DurationPress, Value: -theme.SpaceInline, Ease: ui.EaseOut},
		{At: theme.DurationNormal, Value: theme.SpaceHairline, Ease: ui.EaseInOut},
		{At: theme.DurationSlow, Ease: ui.EaseOut},
	}
)

func applyRefusalNudge(e ui.Element, sequence uint64, skipped *uint64, reduced, rtl bool) {
	if reduced {
		*skipped = sequence
		return
	}
	if sequence == 0 || sequence == *skipped {
		return
	}
	dx := e.Keyframes("refusal", refusalNudge, ui.KeyframeOptions{Run: sequence})
	if rtl {
		dx = -dx
	}
	if dx != 0 {
		e.Translate(dx, 0)
	}
}

func dropzoneMotion(e ui.Element, key string, target float32, animation ui.Animation, reduced bool) float32 {
	if reduced {
		return e.Jump(key, target)
	}
	return e.AnimateTo(key, target, animation)
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
