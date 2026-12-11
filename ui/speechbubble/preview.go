package speechbubble

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type preview struct {
	width, full, limit, line float32
	overflow, trimmed        bool
}

// Native line offsets count runes. Drop only whitespace-only tail rows in
// the preview, leaving the complete text and attachment order intact.
func (p *preview) trim(c *ui.Context, text string, style s.Attr, count int) {
	layout := c.ShapeText(text, style, p.width)
	if len(layout.Lines) < count {
		return
	}
	for i := count - 1; i >= 0; i-- {
		line := layout.Lines[i]
		for _, r := range layout.Runes[line.Start:line.End] {
			if !unicode.IsSpace(r) {
				if end := line.Y + line.Height; i < count-1 && end < p.limit-.5 {
					p.limit = end
					p.trimmed = true
				}
				return
			}
		}
	}
}
