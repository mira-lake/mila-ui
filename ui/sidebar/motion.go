package sidebar

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
)

var sidebarChangeTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, Colors: true,
	Enter: &ui.Motion{Collapse: true, Opacity: 1},
	Exit:  &ui.Motion{Collapse: true},
}

var guideAnimation = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.23, 1, .32, 1)}

type guideTarget struct {
	childID string
	stop    float32
}

func animateGuideTrunk(c *ui.Context, row ui.Element, target guideTarget) float32 {
	previous := ui.Local(row, "guide-target", func() guideTarget { return target })
	if motion.Reduced(c, false) || previous.childID == target.childID && previous.stop != target.stop {
		// The same destination moved within its group. Follow its native row
		// transition without animating to an unrelated sibling's junction.
		row.Jump("guide-trunk", target.stop)
	}
	*previous = target
	return row.AnimateTo("guide-trunk", target.stop, guideAnimation)
}
