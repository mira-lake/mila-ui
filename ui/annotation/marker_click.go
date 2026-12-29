package annotation

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Returning to the same point, even after a remount, may cost one extra
// click because a change in hover or layout cannot confirm deletion intent.
type markerClick struct {
	window weak.Pointer[ui.Context]
	point  ui.Point
}

func (s *State) clearMarkerClick() {
	if s.markerClick.window.Value() == ui.Current() {
		s.markerClick = markerClick{}
	}
}

func (s *State) watchMarkerScroll(el ui.Element) {
	el.OnScroll(func(ui.ScrollEvent) bool {
		s.clearMarkerClick()
		return false
	})
}

func (s *State) guardMarkerRepeat(c *ui.Context, probe ui.Element, doc *ui.Memo[*Document]) {
	// The zero-size probe sees every press as outside, after the target's
	// input observer has had a chance to match the pending click.
	probe.OnPressOutside(func() { s.clearMarkerClick() })
	keyCount := func() int { return len(c.KeysDown()) }
	readers.WatchSeeded(ui.Untrack(keyCount), keyCount, func(now, prev int) {
		if now > prev {
			s.clearMarkerClick()
		}
	})
	ui.Watch(doc.Get, func(next, _ *Document) {
		if !s.doc.same(next) {
			s.clearMarkerClick()
		}
	})
}

func (rv *reviewMount) guardRemove(btn ui.Element) func() bool {
	repeat := false
	mount.ObserveInput(btn, func(ev ui.InputEvent) {
		repeat = false
		m := rv.st.markerClick
		if ev.Kind == ui.InputPointerDown && ev.Pointer == ui.PointerMouse && ev.Button == 0 && m.window.Value() == rv.c {
			x, y, ok := btn.WindowToLocal(m.point.X, m.point.Y)
			// Native multi-clicks include platform pointer tolerance.
			// A stationary single press is guarded even after a long pause.
			repeat = ev.Clicks > 1 || (ok && x == ev.X && y == ev.Y)
		}
	})
	// GuardTargetRelease captures the rejection for this press only.
	return func() bool {
		block := repeat
		repeat = false
		return block
	}
}
