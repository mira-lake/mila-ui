package notificationcenter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var unreadPillTransition = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .14}}

func unreadBadge(c *ui.Context, tok *theme.Tokens, count int, reduced bool) {
	c.Key("unread-badge")
	display := badge.FormatBadgeCount(count, 0)
	width, _ := c.MeasureText(0, ui.Span{Text: display, Font: c.Theme().Font, Size: theme.FontMicro, Weight: 600, Features: "tnum"})
	pill := badge.Badge(c, badge.Options{Dot: true, Decorative: true, Tone: badge.BadgeNeutral}).
		Absolute().End(-5).Top(-5).Size(max(18, width+6), 18).Radius(9).
		Background(tok.Text.Primary).Clip().Center().Hidden(count == 0)
	still := reduced || c.Preferences().ReduceMotion || pill.IsDisabled() || c.WindowHidden() || count == 0
	if !still {
		pill.Transition(ui.ElementTransition{Position: true, Width: true, Animation: &unreadPillTransition})
	}
	pill.Children(func() {
		c.Key("count")
		motion.NumericText(c, display, float64(count), motion.NumericOptions{
			Tempo:        motion.NumericCompact,
			ReduceMotion: still,
		}).FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).TextColor(tok.Surface.Canvas).SingleLine().AccessHidden(true)
	})
}
