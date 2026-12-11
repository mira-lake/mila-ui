package expandabletext

import "unicode"

type measuredLine struct {
	y, height  float32
	start, end int
}

// previewMeasure computes the preview clamp height, bottom fade band height,
// and overflow state from native shaped line geometry. It scans only the prefix
// needed for the preview, retaining interior blank lines while omitting empty
// trailing preview lines.
func previewMeasure(runes []rune, lines []measuredLine, count int) (end, fadeHeight float32, overflow bool) {
	if len(lines) == 0 {
		return 0, 0, false
	}
	last := min(count, len(lines)) - 1
	end, fadeHeight = lines[last].y+lines[last].height, lines[last].height
	if len(lines) <= count {
		return end, fadeHeight, false
	}
	overflow = true
	nonempty := -1
	for row := 0; row < count; row++ {
		start := max(0, lines[row].start)
		stop := min(len(runes), lines[row].end)
		for i := start; i < stop; i++ {
			if !unicode.IsSpace(runes[i]) {
				nonempty = row
				break
			}
		}
	}
	if nonempty >= 0 {
		end, fadeHeight = lines[nonempty].y+lines[nonempty].height, lines[nonempty].height
	}
	return end, fadeHeight, overflow
}
