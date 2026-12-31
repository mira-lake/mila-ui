package list

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const clipTolerance = 0.5

func navigatesRows(k ui.KeyEvent) bool {
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyHome, ui.KeyEnd, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
		return true
	}
	return false
}

type outerViewport struct {
	scrolled    bool
	first, last int
	top, height float32
}

// Navigation counts intersecting rows. Reveal waits for the entire
// row, or all the space available when the viewport is shorter.
func rowRevealed(v *outerViewport, index, first, last int) bool {
	if !v.scrolled {
		return index >= first && index < last
	}
	top := float32(index) * rowHeight
	overlap := min(top+rowHeight, v.top+v.height) - max(top, v.top)
	return overlap > 0 && overlap+clipTolerance >= min(rowHeight, v.height)
}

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
