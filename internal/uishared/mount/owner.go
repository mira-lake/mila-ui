package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// OwnerGeneration invalidates pending presses when the target changes,
// even if a later update restores the original target before release.
func OwnerGeneration[T comparable](read func() T) func() uint64 {
	var generation uint64
	readers.WatchSnapshot(read, func(_, _ T) { generation++ })
	return func() uint64 { return generation }
}

// ownerSlot identifies one publication of a control's action target. An update
// can replace the target and return to the same value during one press.
type ownerSlot[T comparable] struct {
	Value    T
	revision uint64
}

// trackOwner invalidates an in-flight press on every publication without
// stenciling reactive.Memo[ownerSlot[T]] per owner type.
func trackOwner[T comparable](read func() T) ui.Reader[ownerSlot[T]] {
	var revision uint64
	return readers.MemoFunc(func() ownerSlot[T] {
		revision++
		return ownerSlot[T]{Value: read(), revision: revision}
	}, nil)
}

// clickOptions separates live availability from optional visual feedback
// and focus restoration when an action target disappears.
type clickOptions struct {
	Unavailable func() bool
	Pressed     func(bool)
	Stale       func()
}

// bindOwnerClick accepts pointer activation only if the same owner is present
// at press, release and click. Keyboard and accessibility clicks use the
// current owner without requiring a preceding pointer event.
func bindOwnerClick[T comparable](el ui.Element, alive *bool, owner ui.Reader[ownerSlot[T]], valid func(T) bool, activate func(T), opts clickOptions) {
	// The binding keeps one source for its entire lifetime. Revisions start
	// at one, leaving zero for clicks that did not start with a pointer.
	sample := func() uint64 {
		current := readers.UntrackValue(owner.Get)
		if !valid(current.Value) {
			return 0
		}
		return current.revision
	}
	bindClick(el, alive, opts, sample, func(expected uint64) {
		current := readers.UntrackValue(owner.Get)
		if expected != 0 && current.revision != expected {
			return
		}
		if valid(current.Value) {
			activate(current.Value)
		} else if expected == 0 && opts.Stale != nil {
			opts.Stale()
		}
	})
}

func bindClick(el ui.Element, alive *bool, opts clickOptions, sample func() uint64, activate func(uint64)) {
	c := ui.Current()
	var down, released uint64
	var blocked bool
	visual := func(on bool) {
		if opts.Pressed != nil {
			opts.Pressed(on)
		}
	}
	el.OnKey(func(ui.KeyEvent) bool {
		blocked, released = false, 0
		return false
	})
	el.OnPointer(func(e ui.PointerEvent) {
		if !*alive {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			down = 0
			if e.Button == 0 {
				if revision := sample(); revision != 0 && !opts.Unavailable() {
					down, blocked = revision, false
				}
			}
			visual(down != 0)
		case ui.PointerRelease:
			visual(false)
			if e.Button != 0 {
				return
			}
			pressed := down
			down = 0
			if pressed != 0 && sample() == pressed && !opts.Unavailable() {
				released = pressed
				return
			}
			released, blocked = 0, true
			c.Post(func() { blocked = false })
			if pressed != 0 && opts.Stale != nil {
				opts.Stale()
			}
		case ui.PointerCancel:
			visual(false)
			down, released, blocked = 0, 0, false
		}
	})
	el.OnClick(func() {
		visual(false)
		if !*alive {
			return
		}
		expected := released
		released = 0
		if blocked {
			blocked = false
			return
		}
		if !opts.Unavailable() {
			activate(expected)
		}
	})
}
