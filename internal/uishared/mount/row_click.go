package mount

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The system interval isn't exposed. Cap repeats at MyGo's 500 ms
// default so slower system settings favor allowing a fresh action.
const rowClickWindow = time.Second / 2

// RowClicks belongs to one mounted list of destructive actions keyed by item and operation.
type RowClicks[T comparable] struct {
	target T
	at     time.Time
}

// Guard runs after ordinary press validation. Only an accepted pointer action
// can suppress a subsequent native repeat on a different target.
func (g *RowClicks[T]) Guard(button ui.Element, target T, action func() bool) func() {
	c := ui.Current()
	type press struct{ blocked, released bool }
	var current *press
	ObserveInput(button, func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			current = &press{blocked: ev.Clicks > 1 && !g.at.IsZero() &&
				g.target != target && c.Now().Sub(g.at) <= rowClickWindow}
		case ui.InputPointerUp:
			if current == nil || ev.Canceled {
				current = nil
				return
			}
			p := current
			p.released = true
			// A release outside the button may never produce a click.
			c.Post(func() {
				if current == p {
					current = nil
				}
			})
		}
	})
	return func() {
		p := current
		if p == nil || !p.released {
			action()
			return
		}
		current = nil
		if p.blocked {
			return
		}
		now := c.Now()
		if action() {
			g.target, g.at = target, now
		}
	}
}
