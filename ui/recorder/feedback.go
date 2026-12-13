package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func processingLabel(
	c *ui.Context,
	readBusyLabel func() string,
	reduced ui.Reader[bool],
	readActive func() bool,
	started time.Time,
	readRight func() bool,
	readMetrics func() recorderMetrics,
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
		return recorderLabelFor(i18n.ResolveLocaleIn(c), readBusyLabel(), "recorderBusy")
	}
	initMetrics := sampleMetrics(readMetrics)
	slot.Children(func() {
		motion.TextShimmer(labelFn, motion.TextShimmerOptions{
			ActiveFunc: readActive,
			Period:     motion.ShimmerPeriodFast,
			Started:    started,
			BaseColorFunc: func() s.Color {
				return tokens.Get().Text.Muted
			},
			HighlightColorFunc: func() s.Color {
				return tokens.Get().Text.Primary
			},
			FontSize:         initMetrics.busyFontSize,
			SingleLine:       true,
			ReduceMotionFunc: reduced.Get,
		}).Style(
			s.MinWidth(0),
			s.Overflow(s.ClipX),
		).Role(ui.RoleStatus).Label(labelFn).Busy(true)
	})
}
