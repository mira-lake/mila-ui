// Package dragmotion provides shared spring and timing values for drag reordering.
package dragmotion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// DropGlowHold is how long the completed-drop glow remains visible.
	DropGlowHold = 150 * time.Millisecond
	// AutoScrollMaxDelta caps one drag auto-scroll timing delta.
	AutoScrollMaxDelta = 40 * time.Millisecond
	// TimerTickPad compensates for timer scheduling overhead.
	TimerTickPad = 1 * time.Millisecond

	neighborSpringDuration = 220 * time.Millisecond
	settleSpringDuration   = 195 * time.Millisecond
	declineSpringDuration  = 250 * time.Millisecond
)

// NeighborSpring returns the spring used by neighbors making room for a drag.
func NeighborSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: neighborSpringDuration, Bounce: .03}}
}

// SettleSpring returns the spring used when a dragged item settles into its slot.
func SettleSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: settleSpringDuration, Bounce: .02}}
}

// DeclineSpring returns the spring used when a proposed reorder is declined.
func DeclineSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: declineSpringDuration, Bounce: .14}}
}
