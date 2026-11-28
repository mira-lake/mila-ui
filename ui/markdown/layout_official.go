//go:build !mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

func afterReaderLayout(c *ui.Context, s *State) {
	needFrame := false
	if s.outline.tracking && !s.outline.ready {
		// Newly bound markers need one more view to read their committed bounds.
		s.outline.ready = true
		needFrame = true
	}
	if s.focusRail.tracking && !s.focusRail.ready {
		s.focusRail.ready = true
		needFrame = true
	}
	if needFrame {
		c.AnimationFrame()
	}
}

func afterFocusRailLayout(c *ui.Context, s *FocusRailState) {
	if s.rail.tracking && !s.rail.ready {
		s.rail.ready = true
		c.AnimationFrame()
	}
}
