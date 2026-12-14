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
	capture        func() func() bool
	alive, blocked bool
	pointer, space press
}

type press struct {
	started, active, focused, released bool
	edges, generation                  uint64
	valid                              func() bool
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

func (g *PressGuard) begin(btn ui.Element) press {
	owner := g.current()
	p := press{
		started: true, active: !g.unavailable(), focused: ui.Untrack(btn.Focused),
		edges: g.host.DisabledEdges(), generation: owner,
	}
	if p.active && g.capture != nil {
		p.valid = g.capture()
	}
	return p
}

func (g *PressGuard) finish(c *ui.Context, btn ui.Element, p press, released bool) {
	g.blocked = !p.active || !released || p.generation != g.current() ||
		p.edges != g.host.DisabledEdges() || p.focused && !ui.Untrack(btn.Focused) ||
		g.unavailable() || p.valid != nil && !p.valid()
	if g.blocked {
		c.Post(func() { g.ClearBlocked() })
	}
}

func (g *PressGuard) current() uint64 {
	if g.generation == nil {
		return 0
	}
	// Only watched owners need pending publications. Flushing a direct
	// target mid-event can reorder the row under the pointer.
	ui.Flush()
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
