package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Direction tracks the window direction and resolves a local override on el.
// Children enters an untracked construction scope, so read the window first.
func Direction(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() { dir = ui.Untrack(c.Direction) })
	}
	return dir
}

// WatchDirection provides the element's direction to bindings and painters.
func WatchDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	read := func() ui.Direction { return Direction(c, el) }
	dir := ui.NewSignal(ui.Untrack(read)).OwnedWrite()
	readers.WatchInt(func() int { return int(read()) }, func(next, _ int) { dir.Set(ui.Direction(next)) })
	return dir
}

// WatchRTL publishes the effective direction before notifying listeners.
// The initial sample seeds the signal without reporting a change.
func WatchRTL(c *ui.Context, el ui.Element, changed ...func(bool)) *ui.Signal[bool] {
	read := func() ui.Direction { return Direction(c, el) }
	rtl := ui.NewSignal(ui.Untrack(read) == ui.RightToLeft).OwnedWrite()
	ready := false
	readers.WatchInt(func() int { return int(read()) }, func(next, _ int) {
		value := ui.Direction(next) == ui.RightToLeft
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
