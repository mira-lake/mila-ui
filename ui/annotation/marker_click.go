package annotation

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type markerClick struct {
	marker ui.Element
	point  ui.Point
	noteID uint64
}

func (m markerClick) near(x, y float32) bool {
	return math.Hypot(float64(m.point.X-x), float64(m.point.Y-y)) <= 2
}

// A marker reveal can scroll a remove button under a stationary mouse.
// Capture the next press before focus moves from the quote to the button.
func (rv *reviewMount) guardMarkerRepeat() {
	st, root := rv.st, rv.root
	clearClick := func() { st.markerClick = markerClick{} }
	root.OnHover(func(in bool) {
		if !in {
			clearClick()
		}
	})
	root.OnPointerMove(func(x, y float32) {
		if st.markerClick.noteID != 0 && !st.markerClick.near(root.LocalToWindow(x, y)) {
			clearClick()
		}
	})
	root.OnScroll(func(ui.ScrollEvent) bool { clearClick(); return false })
	mount.ObserveInput(root, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp {
			if rv.repeatPress {
				rv.c.Post(func() { rv.repeatPress = false })
			}
			return
		}
		m := st.markerClick
		clearClick()
		rv.repeatPress = ev.Kind == ui.InputPointerDown && ev.Button == 0 && ev.Pointer == ui.PointerMouse &&
			m.marker.Valid() && m.near(root.LocalToWindow(ev.X, ev.Y)) && !m.marker.Bounds().Contains(m.point)
	})
}
