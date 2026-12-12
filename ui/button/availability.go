package button

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	pressEpoch    uint64
	sentinel      ui.Element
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
	var notified bool
	notify := func() {
		if p.disSig != nil {
			p.disSig.Set(p.disabled)
		}
		if onChange != nil && notified != p.disabled {
			notified = p.disabled
			onChange(notified)
		}
	}
	inherited := func(dis bool) bool {
		return dis && (ownDisabled == nil || !ui.Untrack(ownDisabled))
	}
	if withSignal || onChange != nil {
		// Size changes notify after layout and paint but before the next
		// input event. Retire pending actions and menus in this frame.
		size := p.mountSentinel(host).Size()
		ui.Watch(size.Get, func(sz, _ ui.Size) {
			if p.alive {
				p.disabled = inherited(sz.Width > 0)
				notify()
			}
		})
	}

	var queued bool
	var latestTheme *ui.Theme
	// Repeated paints before the post runs, including a change back to
	// the original state, replace the pending sample.
	publish := func() {
		queued = false
		if p.alive {
			p.overrideTheme.Set(latestTheme)
			notify()
		}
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
		if nt == nil || (baseTok != nil && baseTok.Native != nil && *nt == *baseTok.Native) {
			latestTheme = nil
		} else if old := p.overrideTheme.Peek(); old != nil && *old == *nt {
			latestTheme = old
		} else if latestTheme == nil || *latestTheme != *nt {
			cp := *nt
			latestTheme = &cp
		}

		d := inherited(painter.Disabled())
		if d && !p.disabled {
			p.pressEpoch++
		}
		p.disabled = d
		if !queued && (latestTheme != p.overrideTheme.Peek() ||
			(p.disSig != nil && p.disSig.Peek() != d) || (onChange != nil && notified != d)) {
			queued = true
			c.Post(publish)
		}
	})
	return p
}

// The disabled pose is singular even before the next layout. The width
// change also wakes after-frame observers without affecting host geometry.
func (p *disabledProbe) mountSentinel(host ui.Element) ui.Element {
	if !p.sentinel.Valid() {
		p.sentinel, _ = tryMountPassiveCanvas(host, s.Of(
			s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
		))
	}
	return p.sentinel
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

// Peek reads the disabled state without subscribing.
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

// attachSelfReleaseGuard rejects a primary release without a matching
// press on this control. A secondary press can transfer capture before
// the primary button comes up, including between sibling controls.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return constFalse
	}
	c := ui.Current()
	sentinel := probe.mountSentinel(el)
	var pressed, awaitingUp, hadFocus, blocked bool
	var epoch, spaceEpoch uint64
	reject := func() {
		blocked = true
		// A release outside the target may have no corresponding click.
		c.Post(func() { blocked = false })
	}
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			awaitingUp = ev.Button == 0
		case ui.InputPointerUp:
			if ev.Button == 0 {
				awaitingUp = false
			}
		case ui.InputKeyDown:
			blocked = false
			if ev.Key == ui.KeySpace && !ev.Repeat {
				spaceEpoch = probe.pressEpoch
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && spaceEpoch != probe.pressEpoch {
				reject()
			}
		}
	})
	// Native disable clears the pressed state immediately. A normal
	// release has already passed through the capture phase at this point.
	el.OnPress(func(down bool) {
		if !down && awaitingUp {
			pressed = false
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed = ev.Button == 0
			hadFocus = pressed && ui.Untrack(el.Focused)
			epoch = probe.pressEpoch
			blocked = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			ui.Flush()
			if !pressed || epoch != probe.pressEpoch || (hadFocus && !ui.Untrack(el.Focused)) {
				reject()
			}
			pressed, awaitingUp = false, false
		case ui.PointerCancel:
			pressed, awaitingUp, blocked = false, false, false
		}
	})
	return func() bool {
		if blocked {
			blocked = false
			return true
		}
		_, _, ok := sentinel.WindowToLocal(0, 0)
		return !probe.alive || !ok
	}
}
