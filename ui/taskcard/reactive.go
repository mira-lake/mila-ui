package taskcard

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func cardLabels(c *ui.Context, o Options) *ui.Memo[*Labels] {
	return ui.NewMemoFunc(func() *Labels {
		return new(resolveLabels(c, readers.Resolve(o.Labels, o.LabelsFunc)))
	}, func(a, b *Labels) bool { return *a == *b })
}

func readCardAttempt(o Options) func() Attempt {
	if o.AttemptFunc == nil {
		return readers.Fixed(o.Attempt)
	}
	read := o.AttemptFunc
	m := ui.NewMemoFunc(func() *Attempt { return new(read()) }, func(a, b *Attempt) bool { return *a == *b })
	return func() Attempt { return *m.Get() }
}

func cardActions(o Options) *ui.Memo[*Actions] {
	read := readers.Live(o.Actions, o.ActionsFunc)
	return ui.NewMemoFunc(func() *Actions { return new(read()) }, nil)
}

func cardObservation(o Options) func() Observation {
	if o.ObservationFunc == nil {
		return readers.Fixed(o.Observation)
	}
	read := o.ObservationFunc
	m := ui.NewMemoFunc(func() *Observation { return new(read()) }, func(a, b *Observation) bool { return *a == *b })
	return func() Observation { return *m.Get() }
}

func sanitizePositive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
