package mount

import (
	"weak"

	"github.com/egoist/mygo/ui"
)

type selectionDrag struct {
	root  *ui.Signal[ui.Element]
	users int
}

// SelectionDrag shares the active text selection owner across independently
// mounted rows and their enclosing scroll tracks in one window. Repeating
// the same root signals that its contents are about to change.
func SelectionDrag() *ui.Signal[ui.Element] {
	c := ui.Current()
	wp := weak.Make(c)
	windowsMu.Lock()
	wo := getOrCreateWindowOwnersLocked(c, wp)
	if wo.selection == nil {
		wo.selection = &selectionDrag{root: ui.NewSignalFunc(ui.Element{}, nil).OwnedWrite()}
	}
	drag := wo.selection
	drag.users++
	windowsMu.Unlock()
	ui.OnCleanup(func() {
		windowsMu.Lock()
		drag.users--
		if drag.users == 0 {
			wo.selection = nil
		}
		cleanup := pruneWindowOwnersLocked(wp, wo)
		windowsMu.Unlock()
		cleanup.Stop()
	})
	return drag.root
}
