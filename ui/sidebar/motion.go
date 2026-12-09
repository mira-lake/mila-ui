package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sidebarChangeTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, Colors: true,
	Enter: &ui.Motion{Collapse: true, Opacity: 1},
	Exit:  &ui.Motion{Collapse: true},
}

var guideAnimation = ui.Animation{Duration: theme.DurationSlow, Ease: ui.CubicBezier(.23, 1, .32, 1)}

type guideTarget struct {
	childID string
	stop    float32
}

type activeGuideTrunk struct {
	target guideTarget
	pass   uint64
}

func animateGuideScalar(row ui.Element, key string, target float32, reduced bool, active *map[uint64]uint64, pass uint64) float32 {
	id := row.ID()
	_, wasActive := (*active)[id]
	if target == 0 && !wasActive {
		return 0
	}
	if reduced {
		row.Jump(key, target)
	} else if !wasActive && row.LayoutBounds().H > 0 {
		row.Jump(key, 0)
	}
	v := row.AnimateTo(key, target, guideAnimation)
	if target == 0 && v == 0 {
		delete(*active, id)
	} else {
		if *active == nil {
			*active = make(map[uint64]uint64, 8)
		}
		(*active)[id] = pass
	}
	return v
}

func animateGuideTrunk(row ui.Element, target guideTarget, reduced bool, active *map[uint64]activeGuideTrunk, pass uint64) float32 {
	id := row.ID()
	prev, wasActive := (*active)[id]
	if target.stop == 0 && target.childID == "" && !wasActive {
		return 0
	}
	if reduced || (wasActive && prev.target.childID == target.childID && prev.target.stop != target.stop) {
		// The same destination moved within its group. Follow its native row
		// transition without animating to an unrelated sibling's junction.
		row.Jump("guide-trunk", target.stop)
	} else if !wasActive && row.LayoutBounds().H > 0 {
		row.Jump("guide-trunk", 0)
	}
	v := row.AnimateTo("guide-trunk", target.stop, guideAnimation)
	if target.stop == 0 && v == 0 {
		delete(*active, id)
	} else {
		if *active == nil {
			*active = make(map[uint64]activeGuideTrunk, 8)
		}
		(*active)[id] = activeGuideTrunk{target: target, pass: pass}
	}
	return v
}
