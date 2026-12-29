package annotation

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type markerClick struct {
	point     ui.Point
	noteID    uint64
	bounds    ui.Rect
	revealing bool
}

func (m markerClick) near(x, y float32) bool {
	return math.Hypot(float64(m.point.X-x), float64(m.point.Y-y)) <= 2
}

// Only the reveal frame may move a remove button beneath the mouse.
// Later scrolls and layout changes end the guard without taking scroll input.
func (rv *reviewMount) guardMarkerRepeat() {
	st := rv.st
	ui.AfterFrame(func() {
		m := &st.markerClick
		if m.noteID == 0 {
			return
		}
		now := rv.root.Bounds()
		if m.revealing && now.Y != m.bounds.Y {
			m.bounds, m.revealing = now, false
		} else if m.revealing || now != m.bounds {
			*m = markerClick{}
		}
	})
}

func (rv *reviewMount) guardRemove(btn ui.Element) func() bool {
	st := rv.st
	btn.OnHover(func(in bool) {
		if !in {
			st.markerClick = markerClick{}
		}
	})
	btn.OnPointerMove(func(x, y float32) {
		if !st.markerClick.near(btn.LocalToWindow(x, y)) {
			st.markerClick = markerClick{}
		}
	})
	// The shared press guard snapshots availability before focus moves.
	// Reject just this press, even when its release lands outside the review.
	repeat := false
	mount.ObserveInput(btn, func(ev ui.InputEvent) {
		if ev.Kind != ui.InputPointerDown {
			return
		}
		m := st.markerClick
		st.markerClick = markerClick{}
		repeat = ev.Pointer == ui.PointerMouse && ev.Button == 0 && m.noteID != 0 && !m.revealing &&
			m.bounds == rv.root.Bounds() && m.near(btn.LocalToWindow(ev.X, ev.Y))
		if repeat {
			rv.c.Post(func() { repeat = false })
		}
	})
	return func() bool { return repeat }
}
