//go:build !mila_enhanced

package markdown

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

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
		motion.RequestLayoutFrame(c)
	}
}

func afterFocusRailLayout(c *ui.Context, s *FocusRailState) {
	if s.rail.tracking && !s.rail.ready {
		s.rail.ready = true
		motion.RequestLayoutFrame(c)
	}
}
