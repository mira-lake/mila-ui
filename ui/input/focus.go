package input

import "github.com/egoist/mygo/ui"

// A full-size canvas sits inside the border. Translate the frame's outer
// layout box into paint coordinates before any ancestor pose is applied.
func outerFocusRect(frame, canvas ui.Element, r ui.Rect) (ui.Rect, bool) {
	if !frame.Valid() || !canvas.Valid() {
		return ui.Rect{}, false
	}
	outer, inner := frame.LayoutBounds(), canvas.LayoutBounds()
	r.X += outer.X - inner.X
	r.Y += outer.Y - inner.Y
	r.W, r.H = outer.W, outer.H
	return r, r.W > 0 && r.H > 0
}
