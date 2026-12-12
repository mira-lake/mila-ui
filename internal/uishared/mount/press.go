package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// PressGuard rejects the click following a canceled press or a change of
// owner, focus or availability. Instant keyboard and accessibility activation
// only need the live availability check.
type PressGuard struct {
	host           *paintutil.HostProbe
	disabled       func() bool
	generation     func() uint64
	alive, blocked bool
	pointer, space press
}

type press struct {
	active, focused, released bool
	edges, generation         uint64
}

// GuardPress tracks pointer and Space gestures independently. Both can be
// active when a keyboard press starts before the pointer has been released.
func GuardPress(btn ui.Element, host *paintutil.HostProbe, generation func() uint64, disabled func() bool) *PressGuard {
	c := ui.Current()
	g := &PressGuard{host: host, generation: generation, disabled: disabled, alive: btn.Valid()}
	if !g.alive {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })
	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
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
				if g.space.active {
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
			g.pointer = press{}
			if ev.Button == 0 {
				g.pointer = g.begin(btn)
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				g.finish(c, btn, g.pointer, g.pointer.released)
			}
			g.pointer = press{}
		case ui.PointerCancel:
			g.pointer = press{}
			g.blocked = false
		}
	})
	return g
}

func (g *PressGuard) begin(btn ui.Element) press {
	ui.Flush()
	return press{
		active: true, focused: ui.Untrack(btn.Focused),
		edges: g.host.DisabledEdges(), generation: g.current(),
	}
}

func (g *PressGuard) finish(c *ui.Context, btn ui.Element, p press, released bool) {
	ui.Flush()
	g.blocked = !p.active || !released || p.edges != g.host.DisabledEdges() ||
		p.generation != g.current() || p.focused && !ui.Untrack(btn.Focused) || g.unavailable()
	if g.blocked {
		c.Post(g.ClearBlocked)
	}
}

func (g *PressGuard) current() uint64 {
	if g.generation == nil {
		return 0
	}
	return g.generation()
}

func (g *PressGuard) unavailable() bool {
	return g.host.IsDisabledSync() || g.disabled != nil && g.disabled()
}

// ClearBlocked drops a rejection once its release has been handled.
func (g *PressGuard) ClearBlocked() { g.blocked = false }

// AllowClick consumes a pending rejection once, then checks live state.
func (g *PressGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	return !g.consumeBlocked() && !g.unavailable()
}

func (g *PressGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	return blocked
}
