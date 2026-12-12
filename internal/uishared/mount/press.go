package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// PressGuard rejects the click following a canceled press or a change of
// owner, focus or availability. Direct keyboard and accessibility activation
// only need the live availability check.
type PressGuard struct {
	host           *paintutil.HostProbe
	disabled       func() bool
	generation     func() uint64
	alive, blocked bool
	press          press
}

type press struct {
	active, focused, released bool
	edges, generation         uint64
}

// GuardPress observes one pointer sequence without taking over activation.
func GuardPress(btn ui.Element, host *paintutil.HostProbe, generation func() uint64, disabled func() bool) *PressGuard {
	c := ui.Current()
	g := &PressGuard{host: host, generation: generation, disabled: disabled, alive: btn.Valid()}
	if !g.alive {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })
	btn.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
			g.press.released = true
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			g.press = press{}
			if ev.Button == 0 {
				ui.Flush()
				g.blocked = false
				g.press = press{active: true, focused: ui.Untrack(btn.Focused), edges: host.DisabledEdges(), generation: g.current()}
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			ui.Flush()
			p := g.press
			g.press = press{}
			if !p.active || !p.released || p.edges != host.DisabledEdges() || p.generation != g.current() ||
				p.focused && !ui.Untrack(btn.Focused) || g.unavailable() {
				g.blocked = true
				c.Post(g.ClearBlocked)
			}
		case ui.PointerCancel:
			g.press = press{}
			g.blocked = false
		}
	})
	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})
	return g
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
	if g.blocked {
		g.blocked = false
		return false
	}
	return !g.unavailable()
}
