//go:build mila_enhanced

package tableofcontents

import "github.com/egoist/mygo/ui"

func observeRows(c *ui.Context, s *State, items []Item) {
	services := c.Services()
	ui.AfterLayout(c, func() {
		origin := s.origin.Bounds(c)
		if s.geometry == nil {
			s.geometry = make(map[string]ui.Rect)
		}
		changed := false
		viewport := s.scroll.Bounds(c)
		if viewport.W != s.viewportSize.W || viewport.H != s.viewportSize.H {
			s.viewportSize = viewport
			s.revealPending = true
			changed = true
		}
		for _, h := range items {
			r := s.rows[h.ID].Bounds(c)
			r.X = 0
			r.Y -= origin.Y
			if s.geometry[h.ID] != r {
				s.geometry[h.ID] = r
				changed = true
			}
		}
		for id := range s.geometry {
			if s.rows[id] == nil {
				delete(s.geometry, id)
			}
		}
		if changed {
			services.Invalidate()
		}
	})
}
