package pagetransition

import (
	"time"

	"github.com/egoist/mygo/ui"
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

	riseEnter = 180 * time.Millisecond
	riseExit  = 90 * time.Millisecond
	riseShift = 10
)

// settle decelerates an entering page without overshoot. It is the curve the
// library already uses for settled popovers and navigation rails.
var settle = ui.CubicBezier(.23, 1, .32, 1)

// slideSign maps a navigation direction to a physical horizontal offset.
func slideSign(d Direction, layout ui.Direction) float32 {
	if (d == Back) != (layout == ui.RightToLeft) {
		return -1
	}
	return 1
}

// transition returns the complete transition for a page of effect e.
func transition(e Effect, sign float32) ui.ElementTransition {
	switch e {
	case None:
		return ui.ElementTransition{Duration: -1, ExitDuration: -1}
	case Slide:
		return ui.ElementTransition{
			Duration:     slideEnter,
			Ease:         settle,
			ExitDuration: slideExit,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, X: slideEnterShift * sign},
			Exit:         &ui.Motion{Opacity: 0, X: -slideExitShift * sign},
		}
	case Rise:
		return ui.ElementTransition{
			Duration:     riseEnter,
			Ease:         settle,
			ExitDuration: riseExit,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, Y: riseShift},
			Exit:         &ui.Motion{Opacity: 0},
			AfterExits:   true,
		}
	default: // Fade
		return ui.ElementTransition{
			Duration:     fadeEnter,
			Ease:         settle,
			ExitDuration: fadeExit,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
			AfterExits:   true,
		}
	}
}
