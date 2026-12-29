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
	core          chartcore.SparklineMotionState
	unorderedBars bool

	fadePath     ui.Path
	fadeAreaPath ui.Path
	path         ui.Path
	areaPath     ui.Path
	cachedArea   *ui.Path
	gradient     [2]float32
	pathKey      chartcore.SparklinePathKey
	pathValid    bool
	peakPoints   int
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
		m.peakPoints = max(m.peakPoints, len(xs), len(m.core.GridXs))
		if m.core.Started.IsZero() {
			m.trimPaintBuffers()
		}
		return true
	}
	return false
}

func (m *sparklinePaint) syncCursor(now time.Time, selected int, reduced bool) {
	m.core.SyncCursor(now, sparklineCursorDuration, selected, reduced)
}

// Drop peak path storage only once the transition no longer needs it.
func (m *sparklinePaint) trimPaintBuffers() {
	n := len(m.core.To)
	if n == 0 || m.peakPoints > 1024 && n < m.peakPoints/4 {
		m.path, m.areaPath = ui.Path{}, ui.Path{}
		m.fadePath, m.fadeAreaPath = ui.Path{}, ui.Path{}
		m.cachedArea, m.pathValid = nil, false
		m.barMarks = nil
		m.peakPoints = n
	}
}

func (m *sparklinePaint) stopMotion() {
	m.core.StopMotion()
	m.trimPaintBuffers()
}
