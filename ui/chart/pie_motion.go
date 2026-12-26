package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

const pieActiveLift = float32(5)

// Only the current angle transition is retained. Reordered topology snaps;
// ordinary value updates resume from the angles currently being painted.
type pieChartPaint struct {
	core  chartcore.PieMotionState
	empty pieSectorPath

	paths        []pieSectorPaths
	pathGeometry *chartcore.PieGeometry
	pathRect     ui.Rect
	pathRatio    float32
	pathProgress float64
}

type pieSectorPaths struct {
	liftedValid           bool
	angle                 chartcore.Slice
	base, lifted, painted pieSectorPath
}

type pieSectorPath struct {
	path   *ui.Path
	bounds ui.Rect
}

func (s *pieSectorPath) reset(r ui.Rect, innerRatio, lift float32, angle chartcore.Slice) {
	if s.path == nil {
		s.path = &ui.Path{}
	} else {
		s.path.Reset()
	}
	outer := chartcore.PieOuterRadius(coreRect(r))
	chartcore.BuildSectorPath(uiPathSink{s.path}, r.X+r.W/2, r.Y+r.H/2, outer*innerRatio, outer+lift, angle)
	s.bounds = s.path.Bounds()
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
		if !s.liftedValid {
			s.lifted.reset(r, innerRatio, pieActiveLift, s.angle)
			s.liftedValid = true
		}
		s.painted = s.lifted
	}
	return s.painted.path
}

func (m *pieChartPaint) progress(now time.Time) float64 {
	return m.core.Progress(now, lineMotionDuration)
}

func (m *pieChartPaint) prepare(now time.Time, g *chartcore.PieGeometry, reduced bool) bool {
	return m.core.Prepare(now, lineMotionDuration, g, reduced)
}

func (m *pieChartPaint) sectorPaths(q float64, r ui.Rect, innerRatio float32) []pieSectorPaths {
	// Entrance changes only opacity. Each sector retains at most one base
	// path and one lifted path for the current geometry.
	if m.core.Enter {
		q = 1
	}
	if m.pathGeometry == m.core.Geometry && m.pathRect == r && m.pathRatio == innerRatio && m.pathProgress == q {
		return m.paths
	}
	angles := m.core.Angles(q)
	n := len(angles)
	if cap(m.paths) > 64 && n < cap(m.paths)/4 {
		m.paths = nil
	}
	if n > cap(m.paths) {
		m.paths = append(m.paths[:cap(m.paths)], make([]pieSectorPaths, n-cap(m.paths))...)
	} else {
		m.paths = m.paths[:n]
	}
	for i, angle := range angles {
		entry := &m.paths[i]
		entry.angle, entry.liftedValid = angle, false
		entry.painted = pieSectorPath{}
		entry.base.reset(r, innerRatio, 0, angle)
	}
	m.pathGeometry, m.pathRect, m.pathRatio, m.pathProgress = m.core.Geometry, r, innerRatio, q
	return m.paths
}

func (m *pieChartPaint) paintedSectorAt(x, y float32) string {
	// PointerPosition is box-local. Test the fills of the last painted frame,
	// including paint-only angle changes and whichever sectors were lifted.
	x, y = x+m.pathRect.X, y+m.pathRect.Y
	for i := len(m.paths) - 1; i >= 0; i-- {
		if m.paths[i].painted.contains(x, y) {
			return m.pathGeometry.IDs[i]
		}
	}
	return ""
}
