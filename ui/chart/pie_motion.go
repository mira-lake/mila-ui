package chart

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

const pieActiveLift = float32(5)

// Only the current angle transition is retained. Reordered topology snaps;
// ordinary value updates resume from the angles currently being painted.
type pieChartPaint struct {
	geometry      *pieChartGeometry
	from, current []chart.Slice
	started       time.Time
	enter         bool

	paths        []*ui.Path
	pathRect     ui.Rect
	pathRatio    float32
	pathsSettled bool
}

func (m *pieChartPaint) progress(now time.Time) float64 {
	if m.started.IsZero() {
		return 1
	}
	q := min(1, max(0, float64(now.Sub(m.started))/float64(lineMotionDuration)))
	return 1 - (1-q)*(1-q)*(1-q)
}

func (m *pieChartPaint) angles(q float64) []chart.Slice {
	target := m.geometry.slices
	if q >= 1 || m.enter {
		return target
	}
	for i, b := range target {
		a := m.from[i]
		m.current[i] = chart.Slice{Start: a.Start + (b.Start-a.Start)*q, End: a.End + (b.End-a.End)*q, Pad: a.Pad + (b.Pad-a.Pad)*q}
	}
	return m.current
}

func (m *pieChartPaint) prepare(now time.Time, g *pieChartGeometry, reduced bool) {
	// Each state has its own revision counter. The published geometry identifies
	// the actual snapshot even when a host swaps states under the same UI key.
	if old := m.geometry; old != g {
		switch {
		case old == nil:
			m.enter, m.started = true, now
		case old.visibility != g.visibility || !slices.Equal(old.visible, g.visible) || !slices.Equal(old.ids, g.ids):
			m.enter, m.started = false, time.Time{}
			m.from, m.current = nil, nil
		case !slices.Equal(old.slices, g.slices):
			m.from = append(m.from[:0], m.angles(m.progress(now))...)
			m.current = append(m.current[:0], g.slices...)
			m.enter, m.started = false, now
		}
		m.geometry = g
		m.paths, m.pathsSettled = nil, false
	}
	if reduced {
		m.started = time.Time{}
	}
}

func pieRadii(r ui.Rect, innerRatio float32) (inner, outer float32) {
	outer = max(float32(0), min(r.W, r.H)/2-10)
	return outer * innerRatio, outer
}

func (m *pieChartPaint) sectorPaths(q float64, r ui.Rect, innerRatio float32) []*ui.Path {
	// Entrance changes only opacity. Stable paths can also survive repaints
	// for inspection, selection, and theme changes.
	settled := q >= 1 || m.enter
	if settled && m.pathsSettled && m.pathRect == r && m.pathRatio == innerRatio {
		return m.paths
	}
	angles := m.angles(q)
	if m.paths == nil {
		m.paths = make([]*ui.Path, len(angles))
	}
	inner, outer := pieRadii(r, innerRatio)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	for i, angle := range angles {
		m.paths[i] = chart.Sector(cx, cy, inner, outer, angle)
	}
	m.pathRect, m.pathRatio, m.pathsSettled = r, innerRatio, settled
	return m.paths
}
