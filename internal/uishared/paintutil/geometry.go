package paintutil

import "github.com/egoist/mygo/ui"

const maxPointerCoord float32 = 1e6

func validPointerCoord(v float32) bool {
	return finite32(v) && v >= -maxPointerCoord && v <= maxPointerCoord
}

// PointerLocal converts ev's window coordinates into el's local coordinate
// space and rejects non-finite or extreme synthetic coordinates (>1e6 DIP).
func PointerLocal(el ui.Element, ev ui.PointerEvent) (ui.Point, bool) {
	if !el.Valid() || !validPointerCoord(ev.Window.X) || !validPointerCoord(ev.Window.Y) {
		return ui.Point{}, false
	}
	x, y, ok := el.WindowToLocal(ev.Window.X, ev.Window.Y)
	if !ok || !validPointerCoord(x) || !validPointerCoord(y) {
		return ui.Point{}, false
	}
	return ui.Point{X: x, Y: y}, true
}

// LocalPoint transforms window coordinates (wx, wy) into el's local space and
// returns el's layout box size alongside transform validity.
func LocalPoint(el ui.Element, wx, wy float32) (x, y, w, h float32, ok bool) {
	if !el.Valid() || !finite32(wx) || !finite32(wy) {
		return 0, 0, 0, 0, false
	}
	lx, ly, valid := el.WindowToLocal(wx, wy)
	if !valid || !finite32(lx) || !finite32(ly) {
		return 0, 0, 0, 0, false
	}
	b := el.LayoutBounds()
	if !finite32(b.W) || !finite32(b.H) {
		return 0, 0, 0, 0, false
	}
	return lx, ly, b.W, b.H, true
}

// Inside reports whether local point (x, y) lies inside the half-open box
// [0, w) x [0, h).
func Inside(x, y, w, h float32) bool {
	return w > 0 && h > 0 && x >= 0 && y >= 0 && x < w && y < h
}
