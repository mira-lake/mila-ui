package button

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

// AttachLeaf avoids recomputing hover while a button is being built.
func observeButton(host ui.Element, track bool, ownDisabled func() bool, changed func(bool)) *paintutil.HostProbe {
	p := paintutil.NewHostProbe(track, ownDisabled, changed)
	p.AttachLeaf(host)
	return p
}

// Some controls must retire actions after layout, before the next input
// event can reach them. Paint posts alone run a frame later.
func disabledAfterLayout(host ui.Element) func() bool {
	leaf, ok := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.False
	}
	size := leaf.Size()
	return func() bool { return size.Get().Width > 0 }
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
			Style(paintutil.UnderlayStyle).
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
			mount.Blur(b)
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
			mount.Blur(b)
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
func attachBusyReleaseGuard(b ui.Element, disOwned bool, suppressSig *ui.Signal[bool], readBusy func() bool, probe *paintutil.HostProbe) {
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
			alreadyDis := probe.Peek()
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
						if alive && b.Valid() && !probe.Peek() {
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
