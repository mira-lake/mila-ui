package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var sidebarChangeTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, Colors: true,
	Enter: &ui.Motion{Collapse: true, Opacity: 1},
	Exit:  &ui.Motion{Collapse: true},
}

// guideSelection retains identities only; geometry comes from mounted rows.
type guideSelection struct{ current, previous string }

var guideAnimation = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.23, 1, .32, 1)}
