// Package dragmotion provides shared spring and timing values for drag reordering.
package dragmotion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// DropGlowHold is how long the completed-drop glow remains visible.
	DropGlowHold = theme.DurationNormal - theme.DurationPress/2
	// AutoScrollMaxDelta caps one drag auto-scroll timing delta.
	AutoScrollMaxDelta = theme.DurationFast / 3
	// TimerTickPad compensates for timer scheduling overhead.
	TimerTickPad = theme.DurationPress / 60
)

// NeighborSpring returns the spring used by neighbors making room for a drag.
func NeighborSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: (theme.DurationNormal + theme.DurationSlow) / 2, Bounce: .03}}
}

// SettleSpring returns the spring used when a dragged item settles into its slot.
func SettleSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationNormal + theme.DurationPress/4, Bounce: .02}}
}

// DeclineSpring returns the spring used when a proposed reorder is declined.
func DeclineSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow - theme.DurationPress/6, Bounce: .14}}
}
