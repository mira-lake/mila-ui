package notificationcenter

import "github.com/egoist/mygo/ui"

// revealExpanded follows only the owning list's accepted geometry. Generic
// ScrollIntoView would also scroll the gallery/application ancestors.
func revealExpanded(c *ui.Context, s *State, row *rowState, moving bool) {
	viewport, bounds := s.viewport.Bounds(c), row.root.Bounds(c)
	if viewport.H > 0 && bounds.H > 0 {
		delta := float32(0)
		switch {
		case bounds.H > viewport.H, bounds.Y < viewport.Y:
			delta = bounds.Y - viewport.Y
		case bounds.Y+bounds.H > viewport.Y+viewport.H:
			delta = bounds.Y + bounds.H - viewport.Y - viewport.H
		}
		next := max(0, min(s.scroll.MaxY, s.scroll.Y+delta))
		if next != s.scroll.Y {
			s.scroll.Y = next
			c.Invalidate()
		}
	}
	if moving {
		s.revealFinal = false
		return
	}
	// Bounds describe the preceding committed frame; give the final height one
	// commit before releasing the one-shot request, including reduced motion.
	if !s.revealFinal {
		s.revealFinal = true
		c.Invalidate()
		return
	}
	s.revealID = ""
	s.revealFinal = false
}
