package list

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// outerTarget mirrors native single selection, using the parent viewport
// instead of the larger range of rows mounted for scrolling.
func outerTarget(key ui.Key, current, count, first, last int, height float32) int {
	switch key {
	case ui.KeyHome:
		return 0
	case ui.KeyEnd:
		return count - 1
	case ui.KeyDown:
		return min(count-1, current+1)
	case ui.KeyUp:
		return max(0, current-1)
	case ui.KeyPageUp:
		if current > first && current < last {
			return first
		}
		return max(0, current-max(1, int(math.Ceil(float64(height)/float64(rowHeight)))))
	case ui.KeyPageDown:
		if current < 0 {
			return 0
		}
		if current >= first && current < last-1 {
			return last - 1
		}
		return min(count-1, current+max(1, int(height/rowHeight)))
	}
	return -1
}
