package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	sparklineMotionDuration = 240 * time.Millisecond
	sparklineCursorDuration = theme.DurationFast
)

type sparklinePaint struct {
	core       chartcore.SparklineMotionState
	movingBars bool

	fadePath     ui.Path
	fadeAreaPath ui.Path
	path         ui.Path
	areaPath     ui.Path
	cachedArea   *ui.Path
	gradient     [2]float32
	pathKey      chartcore.SparklinePathKey
	pathValid    bool
	barMarks     []chartcore.SparklineBarMark
}

func newSparklinePaint() sparklinePaint {
	return sparklinePaint{core: chartcore.NewSparklineMotionState()}
}

func (m *sparklinePaint) geometry(s *SparklineState, kind SparklineKind, includeZero bool, rng chartcore.Range, hasRange bool) ([]float32, chartcore.Linear, float32, bool) {
	return m.core.Geom.Compute(&s.core, chartcore.SparklineKind(kind), includeZero, rng, hasRange)
}

func (m *sparklinePaint) prepare(now time.Time, s *SparklineState, xs []float32, y chartcore.Linear, base float32, kind SparklineKind, curve chartcore.Curve, reduced bool) bool {
	if m.core.Prepare(now, sparklineMotionDuration, &s.core, xs, y, base, chartcore.SparklineKind(kind), curve, reduced) {
		m.pathValid = false
		return true
	}
	return false
}

func (m *sparklinePaint) syncCursor(now time.Time, selected int, reduced bool) {
	m.core.SyncCursor(now, sparklineCursorDuration, selected, reduced)
}
