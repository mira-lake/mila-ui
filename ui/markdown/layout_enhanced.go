//go:build mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

func afterReaderLayout(c *ui.Context, s *State) {
	services := c.Services()
	ui.AfterLayout(c, func() {
		r := s.outline.root.Bounds(c)
		changed := false
		if s.outline.tracking {
			if !s.outline.ready || r.W != s.outline.signature.W || r.H != s.outline.signature.H {
				changed = true
			}
			s.outline.signature = r
			s.outline.ready = true
			for i := range s.outline.markers {
				m := &s.outline.markers[i]
				y := m.handle.Bounds(c).Y - r.Y
				if y != m.heading.Position {
					m.heading.Position = y
					changed = true
				}
			}
		}
		if s.focusRail.tracking {
			if s.focusRail.geometryDrifted(c, r) {
				changed = true
			}
			s.focusRail.signature = r
			s.focusRail.ready = true
		}
		if changed {
			services.Invalidate()
		}
	})
}

func afterFocusRailLayout(c *ui.Context, s *FocusRailState) {
	services := c.Services()
	ui.AfterLayout(c, func() {
		if !s.rail.tracking {
			return
		}
		r := s.root.Bounds(c)
		changed := s.rail.geometryDrifted(c, r)
		s.rail.signature = r
		s.rail.ready = true
		if changed {
			services.Invalidate()
		}
	})
}
