package expandabletext

import (
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
)

// previewEnd keeps the line-box budget, but does not leave blank line boxes
// between the last visible text and its action. Interior paragraph gaps remain.
func previewEnd(layout *ui.TextLayout, value string, count int, fallback float32) float32 {
	rows := layout.Lines()
	if len(rows) <= count {
		return fallback
	}
	units := utf16.Encode([]rune(value))
	for i := min(count, len(rows)) - 1; i >= 0; i-- {
		row := rows[i]
		if strings.TrimSpace(string(utf16.Decode(units[row.Start:row.End]))) != "" {
			return row.Rect.Y + row.Rect.H
		}
	}
	// An intentionally blank prefix still occupies its requested line boxes.
	return fallback
}
