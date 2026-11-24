package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func processingLabel(c *ui.Context, label string, reduced, paused bool, started time.Time, right bool, metrics recorderMetrics, tok *theme.Tokens) {
	// The flexible slot aligns a content-sized label beside the time. The
	// shimmer travels over those glyphs rather than the empty signal slot.
	slot := ui.Row(c).Grow(1).MinWidth(0).Justify(ui.End).AlignItems(ui.Center)
	if right {
		slot.Justify(ui.Start)
	}
	slot.Children(func() {
		motion.TextShimmer(c, label, motion.TextShimmerOptions{
			Active:         !paused,
			Period:         motion.ShimmerPeriodFast,
			Started:        started,
			BaseColor:      tok.Text.Muted,
			HighlightColor: tok.Text.Primary,
			FontSize:       metrics.busyFontSize,
			SingleLine:     true,
			ReduceMotion:   reduced,
		}).MinWidth(0).ClipX().Role(ui.RoleStatus).Busy(true)
	})
}
