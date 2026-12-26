package expandabletext

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type measurement struct {
	primed     bool
	overflow   bool
	preview    float32
	fadeHeight float32
	full       float32
}

func measureText(c *ui.Context, value string, attr s.Attr, width float32, count int) measurement {
	layout := c.ShapeText(value, attr, width)
	lines := layout.Lines
	m := measurement{primed: true, full: normFloat32(layout.Height), overflow: len(lines) > count}
	if len(lines) == 0 {
		return m
	}

	// Trim trailing blank lines only in a folded preview. An all-blank
	// preview keeps its line budget.
	last := min(count, len(lines)) - 1
	if m.overflow {
	search:
		for row := last; row >= 0; row-- {
			line := &lines[row]
			stop := min(len(layout.Runes), line.End)
			for i := max(0, line.Start); i < stop; i++ {
				if !unicode.IsSpace(layout.Runes[i]) {
					last = row
					break search
				}
			}
		}
	}
	m.fadeHeight = normFloat32(lines[last].Height)
	m.preview = normFloat32(lines[last].Y + lines[last].Height)
	return m
}
