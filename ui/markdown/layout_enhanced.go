//go:build mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

func afterReaderLayout(c *ui.Context, s *MarkdownState) {
	services := c.Services()
	ui.AfterLayout(c, func() {
		r := s.outline.root.Bounds(c)
		changed := !s.outline.ready || r.W != s.outline.signature.W || r.H != s.outline.signature.H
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
		if changed {
			services.Invalidate()
		}
	})
}
