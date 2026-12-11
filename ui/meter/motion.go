package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func metricText[S ui.StringValue, V ui.FloatValue](text S, value V, reduceFunc func() bool) ui.Element {
	return motion.NumericText(text, value, motion.NumericOptions{
		Tempo:            motion.NumericMetric,
		ReduceMotionFunc: reduceFunc,
	})
}
