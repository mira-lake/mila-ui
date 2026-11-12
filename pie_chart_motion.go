package mila

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui/chart"
)

// Only the current angle transition is retained. Reordered topology snaps;
// ordinary value updates resume from the angles currently being painted.
type pieChartPaint struct {
	revision, visibility uint64
	ids                  []string
	from, to, current    []chart.Slice
	started              time.Time
	enter                bool
}

func (m *pieChartPaint) progress(now time.Time) float64 {
	if m.started.IsZero() {
		return 1
	}
	q := min(1, max(0, float64(now.Sub(m.started))/float64(lineMotionDuration)))
	return 1 - (1-q)*(1-q)*(1-q)
}
func (m *pieChartPaint) angles(now time.Time) []chart.Slice {
	q := m.progress(now)
	for i, b := range m.to {
		a := m.from[i]
		m.current[i] = chart.Slice{Start: a.Start + (b.Start-a.Start)*q, End: a.End + (b.End-a.End)*q, Pad: a.Pad + (b.Pad-a.Pad)*q}
	}
	return m.current
}
func (m *pieChartPaint) prepare(now time.Time, g *pieChartGeometry, reduced bool) {
	if m.revision != g.revision || m.visibility != g.visibility {
		previous := slices.Clone(m.angles(now))
		same := slices.Equal(m.ids, g.ids)
		m.enter = m.revision == 0
		m.revision, m.visibility, m.started = g.revision, g.visibility, now
		m.ids, m.to = slices.Clone(g.ids), slices.Clone(g.slices)
		m.from = slices.Clone(g.slices)
		m.current = make([]chart.Slice, len(g.slices))
		if same && len(previous) == len(m.to) {
			m.from = previous
		} else if !m.enter {
			m.started = time.Time{}
		}
	}
	if reduced {
		m.started = time.Time{}
	}
}
