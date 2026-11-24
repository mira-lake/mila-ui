package overlay

import "github.com/egoist/mygo/ui"

// VerticalRoom reports the nonnegative space above and below the visual anchor
// after reserving a viewport edge inset and an anchor gap on each side. Callers
// choose a side and apply their height limit or first-layout fallback.
func VerticalRoom(viewportHeight float32, anchor ui.Rect, edge, gap float32) (above, below float32) {
	above = max(0, anchor.Y-edge-gap)
	below = max(0, viewportHeight-anchor.Y-anchor.H-edge-gap)
	return above, below
}
