package buttonface

import (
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
	disabledLayoutStyle = s.Of(
		s.Position(s.Absolute),
		s.Size(0),
		s.Disabled(s.Width(1)),
	)
)

// DisabledBase builds a non-focusable button root with disabled semantics and
// an internal pointer shield. Its static Disabled(true) flag propagates to
// child observers and progress canvases while still allowing callers to chain
// their own Disabled binding on the returned root.
func DisabledBase(role ui.AccessRole) ui.Element {
	b := ui.Row().BaseStyle(buttonRowBase).Role(role).AccessDisabled(true).Disabled(true)
	b.Children(func() {
		ui.ButtonBase().
			Style(busyShieldStyle).
			Disabled(true).
			AccessHidden(true)
	})
	return b
}

// ObserveDisabled mirrors host's effective disabled state (direct or inherited
// from an ancestor) as a reactive reader with polarity true = disabled. It
// converges on layout without modifying host's own Disabled binding or Draw
// slot, and treats invalid or disposed hosts as disabled.
func ObserveDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
	if !ok {
		return paintutil.EffectiveDisabled(host)
	}
	ui.OnCleanup(leaf.Remove)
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

// IsNilBoolReader reports whether r is nil or holds an incomplete readers.Pair.
func IsNilBoolReader(r ui.Reader[bool]) bool {
	switch x := r.(type) {
	case readers.Pair[bool]:
		return x.Read == nil || x.Sample == nil
	case *readers.Pair[bool]:
		return x == nil || x.Read == nil || x.Sample == nil
	}
	return readers.IsNil(r)
}
