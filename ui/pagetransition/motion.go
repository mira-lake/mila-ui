package pagetransition

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Motion baselines. Entering pages decelerate into place; leaving pages
// accelerate away. Both stay shorter than a web page transition because
// desktop panes switch more often. The 32 DIP enter step keeps travel
// restrained; the leaving page travels less so the arriving page
// reads as the one in front.
const (
	fadeEnter = 160 * time.Millisecond
	fadeExit  = 90 * time.Millisecond

	slideEnter      = 240 * time.Millisecond
	slideExit       = 160 * time.Millisecond
	slideEnterShift = 32
	slideExitShift  = 20

	riseEnter = theme.DurationNormal
	riseExit  = 90 * time.Millisecond
	riseShift = 10
)

var (
	settle     = ui.CubicBezier(.23, 1, .32, 1)
	instant    = ui.ElementTransition{Duration: -1, ExitDuration: -1}
	fadeMotion = ui.ElementTransition{
		Duration:     fadeEnter,
		Ease:         settle,
		ExitDuration: fadeExit,
		ExitEase:     ui.EaseIn,
		Position:     true,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
		AfterExits:   true,
	}
	riseMotion = ui.ElementTransition{
		Duration:     riseEnter,
		Ease:         settle,
		ExitDuration: riseExit,
		ExitEase:     ui.EaseIn,
		Position:     true,
		Enter:        &ui.Motion{Opacity: 0, Y: riseShift},
		Exit:         &ui.Motion{Opacity: 0},
		AfterExits:   true,
	}
	slideRight = slideMotion(1)
	slideLeft  = slideMotion(-1)
)

// Slide keeps page surfaces opaque, avoiding a full-page opacity layer
// and keeping text from the two pages from blending together.
func slideMotion(sign float32) ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     slideEnter,
		Ease:         settle,
		ExitDuration: slideExit,
		ExitEase:     ui.EaseIn,
		Position:     true,
		Enter:        &ui.Motion{Opacity: 1, X: slideEnterShift * sign},
		Exit:         &ui.Motion{Opacity: 1, X: -slideExitShift * sign},
	}
}

func transition(effect Effect, direction Direction, layout ui.Direction) ui.ElementTransition {
	switch effect {
	case None:
		return instant
	case Slide:
		if (direction == Back) != (layout == ui.RightToLeft) {
			return slideLeft
		}
		return slideRight
	case Rise:
		return riseMotion
	default: // Fade
		return fadeMotion
	}
}
