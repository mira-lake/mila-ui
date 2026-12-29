package mount

import "github.com/egoist/mygo/ui"

// RowClicks belongs to one mounted list of keyed destructive actions.
type RowClicks struct {
	target   uint64
	point    ui.Point
	sequence uint64
}

// Guard wraps the click after ordinary press validation. A following click
// at the same position must not act on a different row that slid underneath.
func (g *RowClicks) Guard(button ui.Element, action func()) func() {
	c := ui.Current()
	id := button.ID()
	mounted := g.sequence
	var at ui.Point
	var repeat, released bool
	ObserveRelease(button, func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			at.X, at.Y = button.LocalToWindow(ev.X, ev.Y)
			repeat = ev.Clicks > 1
			released = false
		case ui.InputPointerUp:
			released = !ev.Canceled
			// A release outside the button may never produce a click.
			c.Post(func() { released = false })
		}
	})
	return func() {
		if released {
			released = false
			if repeat && mounted < g.sequence && g.target != id && g.point == at {
				return
			}
			g.target, g.point = id, at
			g.sequence++
		}
		action()
	}
}
