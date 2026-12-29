package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type pressGuard struct {
	alive                   bool
	btn, probe              ui.Element
	unavailable, spaceHeld  func() bool
	gen                     uint64
	pointer, space, pending press
}

type press struct {
	started, active, focused, observed, released, canceled bool
	valid                                                  func() bool
}

const passiveClick clickMode = rootClick + 1

// GuardPassiveRelease guards a native control without installing OnPointer,
// which would take vertical drags away from the surrounding scroll view.
// It uses the control's input observer and consumes a rejected click once.
// An optional capture snapshots the target on pointer or Space press.
func GuardPassiveRelease(btn ui.Element, capture ...func() func() bool) func() bool {
	var snapshot func() func() bool
	if len(capture) > 0 {
		snapshot = capture[0]
	}
	guard := newPressGuard(btn, passiveClick, snapshot, nil)
	return func() bool { return guard.consumeBlocked() }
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
	g.btn, g.unavailable = btn, unavailable
	g.probe = paintutil.DisabledProbe(btn)
	var leaf ui.Element
	ui.OnCleanup(func() {
		g.alive = false
		g.pointer, g.space, g.pending = press{}, press{}, press{}
		if g.probe.Valid() {
			g.probe.Remove()
		}
		g.spaceHeld, g.unavailable = nil, nil
		btn, g.btn, g.probe, leaf = ui.Element{}, ui.Element{}, ui.Element{}, ui.Element{}
	})
	begin := func() press {
		p := press{started: true, active: g.enabled()}
		if p.active && capture != nil {
			p.valid = ui.Untrack(capture)
		}
		return p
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
			// A release listener can move focus before the native click.
			if nowFocused && prevFocused {
				g.pending = press{}
			}
			if !nowFocused || !prevFocused {
				// A new binding can inherit a held key on a focused button.
				// Reject its release without capturing the replacement target.
				g.space = press{started: nowFocused && nowSpace}
			} else if nowSpace && !prevSpace {
				g.space = begin()
				g.space.focused = true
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
		}, nil)
	}
	if mode == passiveClick {
		g.observePassive(c, begin)
		return g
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
	if mode == focusClick || mode == childFocusClick {
		// Focus can leave and return within one update batch.
		btn.OnFocus(func(focused bool) {
			if !focused && g.pointer.focused {
				g.pointer.active = false
			}
		})
	}
	btn.OnPointer(func(ev ui.PointerEvent) {
		if !g.alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			g.pending = press{}
			if ev.Button != 0 {
				g.pointer = press{}
				return
			}
			if !g.pointer.started {
				g.pointer = begin()
			}
			g.pointer.focused = (mode == focusClick || mode == childFocusClick) && ui.Untrack(btn.Focused)
			g.pointer.active = g.pointer.active && g.enabled()
		case ui.PointerCancel:
			g.pending, g.pointer = press{}, press{}
		case ui.PointerRelease:
			if ev.Button != 0 {
				g.pointer.active = false
				return
			}
			// A nested release can still be inside the host's update batch.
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
			// Other release listeners can still change the target. Only the
			// native click consumes its predicate, including within hit slop.
			p.active = p.active && !p.canceled && (!expected || p.released)
			g.finish(c, p)
		}
	})
	return g
}

func (g *pressGuard) observePassive(c *ui.Context, begin func() press) {
	ObserveInput(g.btn, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			g.pointer, g.pending = press{}, press{}
			if ev.Button == 0 {
				g.pointer = begin()
			}
		case ui.InputPointerUp:
			p := g.pointer
			g.pointer = press{}
			p.active = p.active && ev.Button == 0 && !ev.Canceled
			g.finish(c, p)
		case ui.InputKeyDown, ui.InputKeyUp:
			g.pending = press{}
		}
	})
	g.btn.OnFocus(func(in bool) {
		if !in {
			g.pointer.active = false
		}
	})
	ObservePress(g.btn, func(down bool) {
		// Native capture can end outside the control or under an overlay.
		// In either case the input observer missed the matching release.
		if !down && g.pointer.started {
			g.pointer = press{}
			g.finish(c, press{})
		}
	})
}

func (g *pressGuard) enabled() bool {
	return !DisabledSync(g.btn, g.probe) && (g.unavailable == nil || !ui.Untrack(g.unavailable))
}

// Permission and target checks can enqueue writes that retire or disable
// the control. Apply them without invoking the callback a second time.
func (g *pressGuard) afterCheck() bool {
	ui.Flush()
	return g.alive && !DisabledSync(g.btn, g.probe)
}

func (g *pressGuard) finish(c *ui.Context, p press) {
	if g.space.started && !ui.Untrack(g.spaceHeld) {
		g.space = press{}
	}
	g.gen++
	g.pending = press{}
	if p.active && !p.focused && p.valid == nil {
		return
	}
	// Even a release without a matching primary press must veto its click.
	p.started = true
	g.pending = p
	gen := g.gen
	c.Post(func() {
		if g.alive && g.gen == gen {
			g.pending = press{}
		}
	})
}

func (g *pressGuard) consumeBlocked() bool {
	p := g.pending
	g.pending = press{}
	if g.space.started && !ui.Untrack(g.spaceHeld) {
		p, g.space = g.space, press{}
	}
	if !g.alive || (p.started && !p.active) {
		return true
	}
	if p.valid != nil && (!ui.Untrack(p.valid) || !g.afterCheck()) {
		return true
	}
	return p.focused && !ui.Untrack(g.btn.Focused)
}
