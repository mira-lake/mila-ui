package metertrack

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func MetricText(text func() string, value func() float64) ui.Element {
	return motion.NumericText(text, value, motion.NumericOptions{
		Tempo: motion.NumericMetric,
	})
}
