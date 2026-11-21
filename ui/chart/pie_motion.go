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

	paths        []pieSectorPaths
	pathGeometry *pieChartGeometry
	pathRect     ui.Rect
	pathRatio    float32
	pathProgress float64
}

type pieSectorPaths struct {
	angle                 chart.Slice
	base, lifted, painted pieSectorPath
}

type pieSectorPath struct {
	path   *ui.Path
	bounds ui.Rect
}

func boundedPieSector(r ui.Rect, innerRatio, lift float32, angle chart.Slice) pieSectorPath {
	p := pieSector(r, innerRatio, lift, angle)
	return pieSectorPath{path: p, bounds: p.Bounds()}
}

func (s pieSectorPath) contains(x, y float32) bool {
	// The control-point bounds conservatively exclude points before Contains
	// flattens the curves. The native fill still decides hits near an edge.
	b := s.bounds
	return s.path != nil && x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H &&
		s.path.Contains(x, y)
}

func (s *pieSectorPaths) paintPath(r ui.Rect, innerRatio float32, lift bool) *ui.Path {
	s.painted = s.base
	if lift {
		if s.lifted.path == nil {
			s.lifted = boundedPieSector(r, innerRatio, pieActiveLift, s.angle)
		}
		s.painted = s.lifted
	}
	return s.painted.path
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
	}
	if reduced {
		m.started = time.Time{}
	}
}

func pieSector(r ui.Rect, innerRatio, lift float32, angle chart.Slice) *ui.Path {
	outer := max(float32(0), min(r.W, r.H)/2-10)
	return chart.Sector(r.X+r.W/2, r.Y+r.H/2, outer*innerRatio, outer+lift, angle)
}

func (m *pieChartPaint) sectorPaths(q float64, r ui.Rect, innerRatio float32) []pieSectorPaths {
	// Entrance changes only opacity. Each sector retains at most one base
	// path and one lifted path for the current geometry.
	if m.enter {
		q = 1
	}
	if m.pathGeometry == m.geometry && m.pathRect == r && m.pathRatio == innerRatio && m.pathProgress == q {
		return m.paths
	}
	angles := m.angles(q)
	if len(m.paths) != len(angles) {
		m.paths = make([]pieSectorPaths, len(angles))
	}
	for i, angle := range angles {
		m.paths[i] = pieSectorPaths{angle: angle, base: boundedPieSector(r, innerRatio, 0, angle)}
	}
	m.pathGeometry, m.pathRect, m.pathRatio, m.pathProgress = m.geometry, r, innerRatio, q
	return m.paths
}

func (m *pieChartPaint) paintedSectorAt(x, y float32) string {
	// PointerPosition is box-local. Test the fills of the last painted frame,
	// including paint-only angle changes and whichever sectors were lifted.
	x, y = x+m.pathRect.X, y+m.pathRect.Y
	for i, paths := range slices.Backward(m.paths) {
		if paths.painted.contains(x, y) {
			return m.pathGeometry.ids[i]
		}
	}
	return ""
}
