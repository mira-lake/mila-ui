package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	disabledLayoutStyle = s.Of(
		s.Position(s.Absolute),
		s.Size(0),
		s.Disabled(s.Width(1)),
	)
)

// disabledButtonBase builds a non-focusable button root with disabled
// accessibility semantics and an internal pointer shield, leaving the root's
// native Disabled binding free for caller chaining.
func disabledButtonBase(role ui.AccessRole) ui.Element {
	b := ui.Row().BaseStyle(buttonRowBase).Role(role).AccessDisabled(true)
	b.Children(func() {
		ui.ButtonBase().
			Style(busyShieldStyle).
			Disabled(true).
			AccessHidden(true)
	})
	return b
}

// observeDisabled mirrors host's effective disabled state (direct or inherited
// from an ancestor) as a reactive reader with polarity true = disabled. It
// converges on layout without modifying host's own Disabled binding or Draw
// slot, and treats invalid or disposed hosts as disabled.
func observeDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
	if !ok {
		return paintutil.EffectiveDisabled(host)
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !host.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !host.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
}

// bindLockout wires busy and/or internal lockout semantics onto el without
// installing a reactive el.Disabled binding.
func bindLockout(el ui.Element, locked, busy, tabStop prop.Bool, extraKeys ...ui.Key) {
	mount.BindLockout(el, locked, busy, tabStop, extraKeys...)
}

// bindClickFocusCheck records whether a primary pointer press acquired focus on
// el and rejects the matching click if a non-primary button stole capture, if
// native press state was canceled mid-press (for example when an ancestor became
// disabled under KeepFocus), or if focus was lost before release. Keyboard and
// non-pointer activations pass through.
func bindClickFocusCheck(el ui.Element) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		pressedFocused  bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				pressedFocused = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	mount.ObservePress(el, func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressedFocused = primaryDown && ui.Untrack(el.Focused)
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			pressedFocused = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease) && (!pressedFocused || ui.Untrack(el.Focused))
		primaryDown = false
		pressedFocused = false
		awaitingRelease = false
		return ok
	}
}
