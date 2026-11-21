package notificationcenter

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func unreadBadge(c *ui.Context, tok *theme.Tokens, count int, reduced bool) {
	c.Key("unread-badge")
	display := badge.FormatBadgeCount(count, 0)
	width, _ := c.MeasureText(0, ui.Span{Text: display, Font: c.Theme().Font, Size: 10, Weight: 600})
	pill := badge.Badge(c, badge.BadgeOptions{Dot: true, Decorative: true, Tone: badge.BadgeNeutral}).Absolute().Right(-5).Top(-5).Size(max(18, width+6), 18).Radius(9).Background(tok.Text.Primary).Clip().Center().Hidden(count == 0)
	// One continuous track keeps opaque neighboring numerals together. Keyed
	// entrance/exit fades can leave an empty pill between the old and new text.
	value := float32(min(count, 100))
	if !reduced && !c.Preferences().ReduceMotion && !c.WindowHidden() && count > 0 {
		value = pill.AnimateTo("unread-count", value, ui.Animation{Duration: 160 * time.Millisecond})
	} else {
		value = pill.Jump("unread-count", value)
	}
	base := int(math.Floor(float64(value)))
	fraction := value - float32(base)
	pill.Children(func() {
		numeral := func(key string, n int, y float32) {
			c.Key(key)
			ui.Row(c).Absolute().Left(0).Right(0).Top(y).Height(18).Center().AccessHidden(true).Children(func() {
				ui.Text(c, badge.FormatBadgeCount(n, 0)).FontSize(10).FontWeight(600).LineHeight(1).TextColor(tok.Surface.Canvas).AccessHidden(true)
			})
		}
		numeral("current", base, -fraction*14)
		if fraction > 0 {
			numeral("next", base+1, (1-fraction)*14)
		}
	})
}
