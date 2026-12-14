package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func processingLabel(
	c *ui.Context,
	busyLabel prop.Text,
	readActive func() bool,
	started time.Time,
	readRight func() bool,
	size Size,
	tokens ui.Reader[*theme.Tokens],
) {
	// The flexible slot aligns a content-sized label beside the time. The
	// shimmer travels over those glyphs rather than the empty signal slot.
	slot := ui.Row().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Justify(func() s.Alignment {
			if readRight() {
				return s.Start
			}
			return s.End
		}),
	)
	labelFn := func() string {
		return recorderLabelFor(i18n.ResolveLocaleIn(c), prop.ReadText(busyLabel), "recorderBusy")
	}
	initMetrics := metricsFor(size, tokens.Peek().Typography)
	slot.Children(func() {
		motion.TextShimmer(labelFn, motion.TextShimmerOptions{
			Active:  readActive,
			Period:  motion.ShimmerPeriodFast,
			Started: started,
			BaseColor: func() s.Color {
				return tokens.Get().Text.Muted
			},
			HighlightColor: func() s.Color {
				return tokens.Get().Text.Primary
			},
			FontSize:   initMetrics.busyFontSize,
			SingleLine: true,
		}).Style(
			s.MinWidth(0),
			s.Overflow(s.ClipX),
		).Role(ui.RoleStatus).Label(labelFn).Busy(true)
	})
}
