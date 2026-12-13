package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// BarValue supplies an observation and its presentation, once or reactively.
type BarValue interface {
	BarOptions | func() BarOptions | *ui.Signal[BarOptions] | *ui.Memo[BarOptions]
}

// MetricsValue supplies the observation for a round footer.
type MetricsValue interface {
	MetricsOptions | func() MetricsOptions | *ui.Signal[MetricsOptions] | *ui.Memo[MetricsOptions]
}

// StripValue supplies the selected metrics of a standalone strip.
type StripValue interface {
	MetricStripOptions | func() MetricStripOptions | *ui.Signal[MetricStripOptions] | *ui.Memo[MetricStripOptions]
}

// ActivityValue supplies the current activity variant and motion state.
type ActivityValue interface {
	ActivityOptions | func() ActivityOptions | *ui.Signal[ActivityOptions] | *ui.Memo[ActivityOptions]
}

// ParticleValue supplies the current particle size, phase and motion permission.
type ParticleValue interface {
	ParticleOrbOptions | func() ParticleOrbOptions | *ui.Signal[ParticleOrbOptions] | *ui.Memo[ParticleOrbOptions]
}

// Share one computation among the layout, paint and event bindings. A nil
// source uses the zero options just like an omitted observation.
func source[T any](v any) ui.Reader[T] {
	if r, ok := v.(ui.Reader[T]); ok && !readers.IsNil(r) {
		return r
	}
	if fn, ok := v.(func() T); ok && fn != nil {
		return readers.MemoFunc(fn, nil)
	}
	static, _ := v.(T)
	read := readers.Fixed(static)
	return readers.Pair[T]{Read: read, Sample: read}
}
