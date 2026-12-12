package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DisclosureReveal returns the easing for details and their attached chevron
// when both follow the same expansion progress.
func DisclosureReveal() ui.Animation {
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
}

// DisclosureTurn returns a short, non-overshooting turn for a standalone
// disclosure indicator.
func DisclosureTurn() ui.Animation {
	return ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
}

// DisclosureTurnSpring returns a reversible turn for indicators that carry
// angular velocity through successive toggles.
func DisclosureTurnSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{
		Duration: 170 * time.Millisecond, Bounce: .3, Precision: .005,
	}}
}
