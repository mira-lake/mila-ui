package mount

import "github.com/egoist/mygo/ui"

// pressGuard rejects the click following a canceled press or a change of
// owner, focus or target. Instant keyboard and accessibility activation rely
// on native disabled gating and caller availability checks.
type pressGuard struct {
	disabled       func() bool
	capture        func() func() bool
	blocked        bool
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
	g := &pressGuard{disabled: disabled}
	if !btn.Valid() {
		return g
	}
	observeInput(c, btn, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				// Capture the target before focusing the button. Native blur can
				// commit edits or cancel a pending input-method composition.
				g.blocked = false
				g.pointer = g.begin(btn)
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
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			g.blocked = false
			if ev.Button != 0 {
				g.pointer = press{}
				return
			}
			if !g.pointer.started {
				g.pointer = g.begin(btn)
			}
			g.pointer.focused = ui.Untrack(btn.Focused)
			g.pointer.active = g.pointer.active && (g.disabled == nil || !g.disabled())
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
		started: true,
		active:  g.disabled == nil || !g.disabled(),
		focused: ui.Untrack(btn.Focused),
	}
	if p.active && g.capture != nil {
		p.valid = ui.Untrack(g.capture)
	}
	return p
}

func (g *pressGuard) finish(c *ui.Context, btn ui.Element, p press, released bool) {
	g.blocked = !p.active || !released ||
		p.focused && !ui.Untrack(btn.Focused) ||
		p.valid != nil && !ui.Untrack(p.valid)
	if g.blocked {
		c.Post(func() { g.clearBlocked() })
	}
}

func (g *pressGuard) clearBlocked() { g.blocked = false }

func (g *pressGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	return blocked
}
