package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// pressGuard rejects the click following a canceled press or a change of
// owner, focus or availability. Instant keyboard and accessibility activation
// only need the live availability check.
type pressGuard struct {
	disabled       func() bool
	capture        func() func() bool
	alive, blocked bool
	pointer, space press
}

type press struct {
	started, active, focused, released bool
	valid                              func() bool
}

// newPressGuard tracks pointer and Space gestures independently. Both can be
// active when a keyboard press starts before the pointer has been released.
func newPressGuard(btn ui.Element, disabled func() bool) *pressGuard {
	c := ui.Current()
	g := &pressGuard{disabled: disabled, alive: btn.Valid()}
	if !g.alive {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })
	if leaf, ok := paintutil.PassiveLeaf(btn, paintutil.WatchDisabledStyle); ok {
		sz := leaf.Size()
		ui.Watch(func() bool { return sz.Get().Width > 0 }, func(dis, _ bool) {
			if g.alive && dis {
				g.pointer.active = false
				g.space.active = false
			}
		})
	}
	observeInput(c, btn, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.blocked = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				g.pointer.released = true
			}
		case ui.InputKeyDown:
			g.blocked = false
			if ev.Key == ui.KeySpace && !ev.Repeat && ui.Untrack(btn.Focused) {
				g.space = g.begin(btn)
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				// Space activates on release, even after a canceled pointer click.
				g.blocked = false
				if g.space.started {
					g.finish(c, btn, g.space, true)
				}
				g.space = press{}
			}
		}
	})
	observePress(c, btn, func(down bool) {
		if !g.alive {
			return
		}
		if !down && g.pointer.active && !g.pointer.released {
			g.pointer.active = false
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			g.blocked = false
			g.pointer = press{}
			if ev.Button == 0 {
				g.pointer = g.begin(btn)
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				g.finish(c, btn, g.pointer, g.pointer.released)
				g.pointer = press{}
			} else {
				g.pointer.active = false
			}
		case ui.PointerCancel:
			g.pointer = press{}
			g.blocked = false
		}
	})
	return g
}

func (g *pressGuard) begin(btn ui.Element) press {
	p := press{
		started: true, active: !g.unavailable(), focused: ui.Untrack(btn.Focused),
	}
	if p.active && g.capture != nil {
		p.valid = g.capture()
	}
	return p
}

func (g *pressGuard) finish(c *ui.Context, btn ui.Element, p press, released bool) {
	g.blocked = !p.active || !released ||
		p.focused && !ui.Untrack(btn.Focused) ||
		g.unavailable() || p.valid != nil && !p.valid()
	if g.blocked {
		c.Post(func() { g.clearBlocked() })
	}
}

func (g *pressGuard) unavailable() bool {
	return g.disabled != nil && g.disabled()
}

func (g *pressGuard) clearBlocked() { g.blocked = false }

func (g *pressGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	return blocked
}
