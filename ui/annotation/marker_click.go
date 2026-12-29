package annotation

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type markerClick struct {
	point          ui.Point
	noteID, reader uint64
	revealed       bool
}

func (m markerClick) matches(btn ui.Element, x, y float32) bool {
	// Match in the same coordinate space as input dispatch to avoid a
	// second rounding step under transformed ancestors.
	lx, ly, ok := btn.WindowToLocal(m.point.X, m.point.Y)
	return ok && lx == x && ly == y
}

func (rv *reviewMount) guardMarkerRepeat() {
	st := rv.st
	// The zero-size probe sees every press as outside, after the target's
	// input observer has had a chance to consume the pending click.
	rv.disSentinel.OnPressOutside(func() { st.markerClick = markerClick{} })
	keyCount := func() int { return len(rv.c.KeysDown()) }
	readers.WatchSeeded(ui.Untrack(keyCount), keyCount, func(now, prev int) {
		if now > prev {
			st.markerClick = markerClick{}
		}
	})
}

func (rv *reviewMount) guardRemove(btn ui.Element) func() bool {
	st := rv.st
	btn.OnHover(func(in bool) {
		// Reflow can also end hover without moving the pointer.
		if !in && st.markerClick.revealed && btn.Bounds().Contains(st.markerClick.point) {
			st.markerClick = markerClick{}
		}
	})
	btn.OnPointerMove(func(x, y float32) {
		if m := st.markerClick; m.revealed && !m.matches(btn, x, y) {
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
		repeat = ev.Pointer == ui.PointerMouse && ev.Button == 0 && m.revealed &&
			m.matches(btn, ev.X, ev.Y) && rv.validMemo.Peek()
		if repeat {
			rv.c.Post(func() { repeat = false })
		}
	})
	return func() bool { return repeat }
}
