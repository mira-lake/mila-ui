package speechbubble

import (
	"unicode"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
)

// textPreview caches only the current plain-text preview measurement. Native
// slots keep their own geometry; no content is reordered to expose a thumbnail.
type textPreview struct {
	value  string
	font   ui.Font
	width  float32
	lines  int
	height float32
}

func (p *textPreview) end(value string, font ui.Font, width float32, count int) float32 {
	if p.value == value && p.font == font && p.width == width && p.lines == count {
		return p.height
	}
	*p = textPreview{value: value, font: font, width: width, lines: count}
	rows := ui.ShapeText(value, font, width).Lines()
	if len(rows) < count {
		return 0 // Short text may already reveal an attachment inside the budget.
	}
	// Native line offsets are UTF-16. Scan only the preview prefix, preserving
	// internal paragraph gaps while excluding whitespace-only trailing rows.
	offset, row, last := 0, 0, -1
	for _, r := range value {
		for row < count && offset >= rows[row].End {
			row++
		}
		if row == count {
			break
		}
		if offset >= rows[row].Start && !unicode.IsSpace(r) {
			last = row
		}
		offset += utf16.RuneLen(r)
	}
	if last >= 0 && last < count-1 {
		p.height = rows[last].Rect.Y + rows[last].Rect.H
	}
	return p.height
}
