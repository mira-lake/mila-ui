package paintutil

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type disabledHandleKey struct{}

// DisabledWatch samples a control's inherited disabled state in a draw callback.
// A watch uses the window in which it was bound and holds no frame elements.
type DisabledWatch struct {
	handle   *ui.Handle
	services ui.Services
}

// BindDisabledWatch binds a shared, mount-scoped handle to e during build.
// The element returns the handle to its window's pool on unmount.
func BindDisabledWatch(c *ui.Context, e ui.Element) DisabledWatch {
	h := handlepool.Local(c, e, disabledHandleKey{})
	e.Bind(h)
	return WatchDisabledHandle(c, h)
}

// WatchDisabledHandle creates a watch during build for an already bound
// handle. The caller retains ownership of h for the lifetime of the watch.
func WatchDisabledHandle(c *ui.Context, h *ui.Handle) DisabledWatch {
	return DisabledWatch{handle: h, services: c.Services()}
}

func (w DisabledWatch) read(c *ui.Context) (disabled, found bool) {
	if w.handle != nil {
		if target := c.Resolve(*w.handle); target.Valid() {
			return target.IsDisabled(), true
		}
	}
	return false, false
}

// Disabled reports whether the primary target or any supplied nonzero watch is
// disabled or missing from the completed tree. It does not request a rebuild.
func (w DisabledWatch) Disabled(c *ui.Context, others ...DisabledWatch) bool {
	disabled, found := w.readAll(c, others)
	return !found || disabled
}

func (w DisabledWatch) readAll(c *ui.Context, others []DisabledWatch) (disabled, found bool) {
	disabled, found = w.read(c)
	if !found {
		return false, false
	}
	for _, other := range others {
		if other.handle == nil || other.handle == w.handle {
			continue
		}
		d, ok := other.read(c)
		if !ok {
			return false, false
		}
		disabled = disabled || d
	}
	return disabled, true
}

// Sample reports whether to suppress motion and whether the completed tree
// changed last. A change requests one rebuild. If the primary or any supplied
// nonzero watch has lost its target, Sample returns (true, false) so an
// exiting draw can rest without changing the owner's state. All watches
// must belong to the same window.
func (w DisabledWatch) Sample(c *ui.Context, last *bool, others ...DisabledWatch) (disabled, changed bool) {
	disabled, found := w.readAll(c, others)
	if !found {
		return true, false
	}
	if *last == disabled {
		return disabled, false
	}
	*last = disabled
	w.services.Invalidate()
	return disabled, true
}

// PaintActive reports whether the window is active and visible with a
// positive-area overlap. Callers apply their disabled and reduced-motion policies.
// Use VisibleOverlap for static content that remains visible in an inactive window.
func PaintActive(c *ui.Context, r, clip ui.Rect) bool {
	return !c.WindowHidden() && c.WindowActive() && VisibleOverlap(r, clip)
}
