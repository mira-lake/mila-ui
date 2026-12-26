package recorder

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	slot.Children(func() {
		mount.KeyedUint64(func() uint64 {
			typography := tokens.Get().Typography
			fontSize := typography.Label
			if size == SizeSmall {
				fontSize = typography.Caption
			}
			return uint64(math.Float32bits(fontSize))
		}, func(bits uint64) {
			fontSize := math.Float32frombits(uint32(bits))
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
				FontSize:   fontSize,
				SingleLine: true,
			}).Style(
				s.MinWidth(0),
				s.Overflow(s.ClipX),
			).Role(ui.RoleStatus).Label(labelFn).Busy(true)
		})
	})
}
