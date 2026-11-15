package notificationcenter

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
)

type counterState struct {
	count     int
	direction float32
}

func unreadBadge(c *ui.Context, count int, reduced bool) {
	c.Key("unread-badge")
	// Reuse the shared badge's semantic fill; its dot face accepts our clipped
	// rolling numeral while keeping animation copy out of the access tree.
	pill := badge.Badge(c, badge.BadgeOptions{Dot: true, Decorative: true, Tone: badge.BadgeNeutral}).Absolute().Right(-5).Top(-5).Size(18, 18).Radius(9).Background(c.Theme().Text).Clip().Center()
	local := ui.Local(pill, "count", func() counterState { return counterState{count: count, direction: 12} })
	if count != local.count {
		local.direction = 12
		if count < local.count {
			local.direction = -12
		}
		local.count = count
	}
	pill.Hidden(count == 0).Children(func() {
		c.Key(fmt.Sprint(count))
		text := ui.Text(c, badge.FormatBadgeCount(count, 0)).FontSize(10).FontWeight(600).TextColor(c.Theme().Background).AccessHidden(true)
		if !reduced && !c.Preferences().ReduceMotion {
			text.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Enter: &ui.Motion{Y: local.direction, Opacity: 0}, Exit: &ui.Motion{Y: -local.direction, Opacity: 0}})
		}
	})
}
