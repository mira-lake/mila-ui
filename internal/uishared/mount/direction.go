package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Direction tracks the element's direction in a binding, watch or memo.
func Direction(c *ui.Context, el ui.Element) ui.Direction {
	return readDirection(el, c.Direction)
}

// PeekDirection samples direction once during setup, input or drawing.
func PeekDirection(c *ui.Context, el ui.Element) ui.Direction {
	// Children enters a new construction scope, so untrack inside it.
	return readDirection(el, func() ui.Direction { return ui.Untrack(c.Direction) })
}

func readDirection(el ui.Element, read func() ui.Direction) ui.Direction {
	if !el.Valid() {
		return read()
	}
	var dir ui.Direction
	el.Children(func() { dir = read() })
	return dir
}

func watchDirection(c *ui.Context, el ui.Element, apply func(ui.Direction)) {
	readers.WatchInt(func() int {
		return int(Direction(c, el))
	}, func(next, _ int) { apply(ui.Direction(next)) })
}

// WatchDirection provides the element's direction to bindings and painters.
func WatchDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	dir := ui.NewSignal(ui.LeftToRight).OwnedWrite()
	watchDirection(c, el, dir.Set)
	return dir
}

// WatchRTL publishes the effective direction before notifying listeners.
// The initial sample seeds the signal without reporting a change.
func WatchRTL(c *ui.Context, el ui.Element, changed ...func(bool)) *ui.Signal[bool] {
	rtl := ui.NewSignal(false).OwnedWrite()
	ready := false
	watchDirection(c, el, func(next ui.Direction) {
		value := next == ui.RightToLeft
		rtl.Set(value)
		if ready {
			for _, notify := range changed {
				if notify != nil {
					notify(value)
				}
			}
		}
		ready = true
	})
	return rtl
}

// MirrorDirection mirrors dir onto el using a non-generic scalar watch,
// seeding el synchronously from dir.Peek() on mount.
func MirrorDirection(el ui.Element, dir ui.Reader[ui.Direction]) {
	if !el.Valid() || readers.IsNil(dir) {
		return
	}
	el.Direction(dir.Peek())
	readers.WatchInt(func() int {
		return int(dir.Get())
	}, func(next, _ int) {
		if el.Valid() {
			el.Direction(ui.Direction(next))
		}
	})
}
