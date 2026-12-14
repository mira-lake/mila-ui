package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricText(text func() string, value func() float64, reduced ui.Reader[bool]) ui.Element {
	if reduced == nil {
		return motion.NumericText(text, value, motion.NumericOptions{
			Tempo: motion.NumericMetric,
		})
	}
	var el ui.Element
	theme.WithReducedMotion(reduced, func() {
		el = motion.NumericText(text, value, motion.NumericOptions{
			Tempo: motion.NumericMetric,
		})
	}).Style(s.NoShrink(true))
	return el
}
