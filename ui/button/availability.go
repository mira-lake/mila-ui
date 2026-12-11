package button

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	buttonRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	busyShieldStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(100),
	)
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	hoverProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
	)
)

// motionButtonBase builds a button root element. When statically busy without a
// dynamic busy reader, it omits focusability so assistive technology sees a
// non-focusable busy target while preserving host Disabled inheritance.
func motionButtonBase(role ui.AccessRole, staticBusy bool) ui.Element {
	if staticBusy {
		return ui.Row().BaseStyle(buttonRowBase).Role(role)
	}
	b := ui.ButtonBase()
	if role != ui.RoleButton && role != 0 {
		b.Role(role)
	}
	return b
}

// blurElement clears focus when el or a descendant currently holds it, without
// installing any reactive binding or leaving IgnoreInput enabled.
func blurElement(el ui.Element) {
	if !el.Valid() || !ui.Untrack(el.FocusWithin) {
		return
	}
	el.IgnoreInput(true)
	el.IgnoreInput(false)
}

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without touching host Draw or DrawOver slots.
type disabledProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachDisabledProbe(host ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		// Read the active subtree theme via probeBox's Children scope rather
		// than painter.Theme() so window-inactive accent dimming (e.dim) is
		// never mistaken for a dynamic ui.Themed(signal) subtree switch.
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if p.alive {
						p.overrideTheme.Set(&cp)
					}
				})
			}
		} else if p.overrideTheme.Peek() != nil {
			c.Post(func() {
				if p.alive {
					p.overrideTheme.Set(nil)
				}
			})
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d == p.disabled {
			return
		}
		p.disabled = d
		if p.disSig != nil {
			p.disSig.Set(d)
		}
		if onChange != nil {
			onChange(d)
		}
	})
	return p
}

func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// attachHoverProbe mounts an internal full-bleed background child that reports
// pointer hover and optional pointer motion while letting clicks propagate to
// host and keeping host.OnHover / host.OnPointerMove / host.Draw slots free.
func attachHoverProbe(host ui.Element, onHover func(bool), onMove func(x, y float32)) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var probe ui.Element
	host.Children(func() {
		probe = ui.Box().
			Style(hoverProbeStyle).
			AccessHidden(true).
			DimDisabled(false)
		if onHover != nil {
			probe.OnHover(onHover)
		}
		if onMove != nil {
			probe.OnPointerMove(onMove)
		}
	})
	return probe
}

// attachBusyControl configures busy accessibility semantics, a disabled shield
// blocking click-through to clickable parents, focus removal, and keyboard
// suppression while busy without modifying host's own Disabled state.
// externalElement must be true when b was created by the caller (and may already
// be focusable even for staticBusy).
func attachBusyControl(b ui.Element, readBusy func() bool, busyDyn, staticBusy, externalElement bool, extraKeys ...ui.Key) {
	if !b.Valid() {
		return
	}
	if staticBusy {
		b.Busy(true).AccessDisabled(true)
		if externalElement {
			b.TabStop(false)
			blurElement(b)
			b.OnKey(func(ev ui.KeyEvent) bool {
				return ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter || slices.Contains(extraKeys, ev.Key))
			})
		}
		b.Children(func() {
			ui.ButtonBase().
				Style(busyShieldStyle).
				Disabled(true).
				AccessHidden(true)
		})
		return
	}
	if !busyDyn {
		b.Busy(false)
		return
	}
	b.Busy(readBusy).AccessDisabled(readBusy)
	b.Children(func() {
		ui.ButtonBase().
			Style(busyShieldStyle).
			Disabled(true).
			AccessHidden(true).
			Hidden(func() bool { return !readBusy() })
	})
	c := ui.Current()
	hidden := c.WindowHidden()
	ui.Watch(func() bool {
		_ = hidden.Get()
		return readBusy()
	}, func(busy, _ bool) {
		if !b.Valid() {
			return
		}
		b.TabStop(!busy)
		if busy {
			blurElement(b)
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(readBusy) {
			return false
		}
		if ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter || slices.Contains(extraKeys, ev.Key)) {
			return true
		}
		return false
	})
}

// attachBusyReleaseGuard blocks native pointer-up click dispatch when a
// dynamic BusyFunc becomes true between PointerPress and PointerRelease on a
// button that is not already disabled, without ever unlocking a caller-disabled
// element.
func attachBusyReleaseGuard(b ui.Element, disOwned bool, suppressSig *ui.Signal[bool], readBusy func() bool, probe *disabledProbe) {
	if !b.Valid() || readBusy == nil {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var pointerPressed bool
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			becameBusy := ui.Untrack(readBusy)
			alreadyDis := probe != nil && probe.disabled
			if pointerPressed && becameBusy && !alreadyDis {
				if disOwned && suppressSig != nil {
					suppressSig.Set(true)
					c.Post(func() {
						if alive {
							suppressSig.Set(false)
						}
					})
				} else if !disOwned {
					b.Disabled(true)
					c.Post(func() {
						if alive && b.Valid() && (probe == nil || !probe.disabled) {
							b.Disabled(false)
						}
					})
				}
			}
			pointerPressed = false
		case ui.PointerCancel:
			pointerPressed = false
		}
	})
}

// attachSelfReleaseGuard tracks whether an ancestor disabled el between
// PointerPress and PointerRelease for controls that handle their own clicks
// without touching el.Disabled.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return constFalse
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var pointerPressed, hadFocus, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocus = ui.Untrack(el.Focused)
				blocked = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if pointerPressed && ((hadFocus && !ui.Untrack(el.Focused)) || (probe != nil && probe.disabled)) {
				blocked = true
				c.Post(func() {
					if alive {
						blocked = false
					}
				})
			}
			pointerPressed = false
			hadFocus = false
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			blocked = false
		}
	})
	return func() bool { return blocked }
}
