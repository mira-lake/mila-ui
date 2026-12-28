package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type pressGuard struct {
	alive, blocked bool
	probe          ui.Element
	spaceHeld      func() bool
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
	g.probe = paintutil.DisabledProbe(btn)
	var leaf ui.Element
	ui.OnCleanup(func() {
		g.alive = false
		g.deferred = nil
		g.pointer, g.space = press{}, press{}
		if g.probe.Valid() {
			g.probe.Remove()
		}
		g.spaceHeld = nil
		btn, g.probe, leaf = ui.Element{}, ui.Element{}, ui.Element{}
	})
	enabled := func() bool { return !DisabledSync(btn, g.probe) && (unavailable == nil || !ui.Untrack(unavailable)) }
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
	if mode == childClick || mode == childFocusClick {
		// Leave the native observer slot free. Keep the leaf in normal
		// stacking order so controls mounted on top still receive capture.
		leaf, _ = observeReleaseLeaf(c, btn, func(host ui.Element) (ui.Element, bool) {
			return paintutil.PassiveLeaf(host, childObserverStyle)
		}, observe)
	} else {
		leaf, _ = observeReleaseWithLeaf(btn, observe)
	}
	if capture != nil || unavailable != nil {
		// Pointer and Space share one native pressed bit. A second press
		// may have no OnPress edge, so follow keys while focused instead.
		g.spaceHeld = func() bool { return c.KeyDown(ui.KeySpace) }
		ui.Untrack(c.KeysDown)
		const (
			keyFocused = 1 << iota
			keySpace
		)
		readers.WatchFunc(func() int {
			if !btn.Focused() {
				return 0
			}
			if g.spaceHeld() {
				return keyFocused | keySpace
			}
			return keyFocused
		}, func(now, prev int) {
			nowFocused, prevFocused := now&keyFocused != 0, prev&keyFocused != 0
			nowSpace, prevSpace := now&keySpace != 0, prev&keySpace != 0
			g.deferred = nil
			g.blocked = false
			if !nowFocused || !prevFocused {
				// Acquiring focus while Space is already held is not a press.
				g.space = press{}
			} else if nowSpace && !prevSpace {
				g.space = begin()
			} else if !nowSpace && prevSpace {
				// Native activation follows key-up synchronously. If OnKey
				// consumed Space there is no click to consume the snapshot.
				c.Post(func() {
					if g.alive && g.space.started && !ui.Untrack(g.spaceHeld) {
						g.space = press{}
					}
				})
			} else if !nowSpace {
				g.space = press{}
			}
		}, nil) // Any key change retires the previous pointer release.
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
			g.pointer.focused = (mode == focusClick || mode == childFocusClick) && ui.Untrack(btn.Focused)
			g.pointer.active = g.pointer.active && enabled()
		case ui.PointerCancel:
			g.deferred = nil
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
			if mode != childClick && mode != childFocusClick && leaf.Valid() {
				lr := leaf.LayoutBounds()
				x, y := r.X+ev.X, r.Y+ev.Y
				expected = (p.observed || mode == rootClick) && x >= lr.X && y >= lr.Y && x < lr.X+lr.W && y < lr.Y+lr.H
			}
			// A release outside layout bounds may still click within hit slop.
			// Only check its destination if a native click actually follows.
			var deferred func() bool
			if !inBox && !p.released {
				deferred, p.valid = p.valid, nil
			}
			g.finish(c, !p.canceled && (!expected || p.released) && (!p.focused || ui.Untrack(btn.Focused)) && p.accepted(), deferred)
		}
	})
	return g
}

func (p press) accepted() bool { return p.active && (p.valid == nil || ui.Untrack(p.valid)) }

func (g *pressGuard) finish(c *ui.Context, accepted bool, deferred func() bool) {
	g.deferred = nil
	if g.space.started && !ui.Untrack(g.spaceHeld) {
		g.space = press{}
	}
	g.gen++
	g.blocked = !accepted
	if accepted {
		g.deferred = deferred
	}
	if g.blocked || g.deferred != nil {
		gen := g.gen
		c.Post(func() {
			if g.alive && g.gen == gen {
				g.blocked = false
				g.deferred = nil
			}
		})
	}
}

func (g *pressGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	check := g.deferred
	g.deferred = nil
	if g.space.started && !ui.Untrack(g.spaceHeld) {
		p := g.space
		g.space = press{}
		return !g.alive || !p.accepted()
	}
	return !g.alive || blocked || (check != nil && !ui.Untrack(check))
}
