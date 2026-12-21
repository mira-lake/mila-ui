package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

type pressGuard struct {
	alive, blocked bool
	gen            uint64
	deferred       func() bool
	pointer, space press
}

type press struct {
	started, active, focused, observed, released, canceled bool
	valid                                                  func() bool
}

// Pointer and Space may be held independently. The observer runs before
// focus changes, which can themselves commit edits and change the target.
func newPressGuard(btn ui.Element, mode clickMode, capture func() func() bool, unavailable func() bool) *pressGuard {
	c := ui.Current()
	g := &pressGuard{}
	if c == nil || !btn.Valid() {
		return g
	}
	g.alive = true
	probe := paintutil.DisabledProbe(btn)
	var leaf ui.Element
	ui.OnCleanup(func() {
		g.alive = false
		g.deferred = nil
		g.pointer, g.space = press{}, press{}
		btn, probe, leaf = ui.Element{}, ui.Element{}, ui.Element{}
	})
	enabled := func() bool { return !DisabledSync(btn, probe) && (unavailable == nil || !ui.Untrack(unavailable)) }
	begin := func() press {
		p := press{started: true, active: enabled()}
		if p.active && capture != nil {
			p.valid = ui.Untrack(capture)
		}
		return p
	}
	observe := func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			g.pointer = begin()
			g.pointer.observed = true
		case ui.InputPointerUp:
			g.pointer.released = !ev.Canceled
			g.pointer.canceled = ev.Canceled
		}
	}
	if mode == childClick {
		observeInput(c, btn, observe)
	} else {
		leaf, _ = observeReleaseWithLeaf(btn, observe)
	}
	if capture != nil {
		// Keyboard input goes to the focused host, never to its passive leaf.
		ui.Watch(btn.Focused, func(focused, _ bool) {
			if !focused {
				g.space = press{}
			}
		})
		// Track the native Space gesture only. An OnKey handler may have
		// consumed Space itself before the engine starts a press.
		spaceHeld := func() bool { return c.KeyDown(ui.KeySpace) }
		ui.Untrack(spaceHeld)
		ObservePress(btn, func(down bool) {
			if down {
				if ui.Untrack(spaceHeld) && ui.Untrack(btn.Focused) {
					g.space = begin()
				}
			} else if g.space.started && !ui.Untrack(spaceHeld) {
				p := g.space
				g.space = press{}
				if ui.Untrack(btn.Focused) {
					g.finish(c, p.accepted())
				}
			}
		})
	}
	btn.OnPointer(func(ev ui.PointerEvent) {
		if !g.alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			g.deferred = nil
			g.blocked = false
			if ev.Button != 0 {
				g.pointer = press{}
				return
			}
			if !g.pointer.started {
				g.pointer = begin()
			}
			g.pointer.focused = mode == focusClick && ui.Untrack(btn.Focused)
			g.pointer.active = g.pointer.active && enabled()
		case ui.PointerCancel:
			g.pointer = press{}
			g.blocked = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				g.pointer.active = false
				return
			}
			ui.Flush()
			if !g.alive {
				return
			}
			p := g.pointer
			g.pointer = press{}
			r := btn.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			// A sibling can own both observations while native capture still
			// belongs to the button. Hit slop can also extend beyond the leaf.
			expected := inBox && p.observed
			if mode != childClick && leaf.Valid() {
				lr := leaf.LayoutBounds()
				x, y := r.X+ev.X, r.Y+ev.Y
				expected = (p.observed || mode == rootClick) && x >= lr.X && y >= lr.Y && x < lr.X+lr.W && y < lr.Y+lr.H
			}
			// A release outside layout bounds may still click within hit slop.
			// Only check its destination if a native click actually follows.
			if !inBox && !p.released && p.valid != nil {
				g.deferred, p.valid = p.valid, nil
				gen := g.gen + 1
				c.Post(func() {
					if g.alive && g.gen == gen {
						g.deferred = nil
					}
				})
			}
			g.finish(c, !p.canceled && (!expected || p.released) && (!p.focused || ui.Untrack(btn.Focused)) && p.accepted())
		}
	})
	return g
}

func (p press) accepted() bool { return p.active && (p.valid == nil || ui.Untrack(p.valid)) }

func (g *pressGuard) finish(c *ui.Context, accepted bool) {
	g.gen++
	g.blocked = !accepted
	if g.blocked {
		gen := g.gen
		c.Post(func() {
			if g.alive && g.gen == gen {
				g.blocked = false
			}
		})
	}
}

func (g *pressGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	check := g.deferred
	g.deferred = nil
	return !g.alive || blocked || (check != nil && !ui.Untrack(check))
}
