//go:build !mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

func afterReaderLayout(c *ui.Context, s *MarkdownState) {
	if !s.outline.ready {
		// Newly bound markers need one more view to read their committed bounds.
		s.outline.ready = true
		c.AnimationFrame()
	}
}
