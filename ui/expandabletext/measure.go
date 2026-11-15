package expandabletext

import (
	"unicode"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
)

// previewMeasure uses native row geometry throughout. It scans only the prefix
// needed for the preview, retaining interior gaps but omitting empty tail rows.
func previewMeasure(layout *ui.TextLayout, value string, count int) (end, fadeHeight float32, overflow bool) {
	rows := layout.Lines()
	if len(rows) == 0 {
		return 0, 0, false
	}
	last := min(count, len(rows)) - 1
	end, fadeHeight = rows[last].Rect.Y+rows[last].Rect.H, rows[last].Rect.H
	if len(rows) <= count {
		return end, fadeHeight, false
	}
	overflow = true
	offset, row, nonempty := 0, 0, -1
	for _, r := range value {
		for row < count && offset >= rows[row].End {
			row++
		}
		if row == count {
			break
		}
		if offset >= rows[row].Start && !unicode.IsSpace(r) {
			nonempty = row
		}
		offset += utf16.RuneLen(r)
	}
	if nonempty >= 0 {
		end, fadeHeight = rows[nonempty].Rect.Y+rows[nonempty].Rect.H, rows[nonempty].Rect.H
	}
	return end, fadeHeight, overflow
}
