package motion

import (
	"github.com/egoist/mygo/ui"
	"time"
)

var collectionReorderAnimation = ui.Animation{
	Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: .06},
}

// SetRowMotion enables finite position transitions on native collection rows.
// Use stable ListState.Key values and retain the state with its owning window.
// It works with List, Table, Outline and OutlineTable in the explicit enhanced
// SDK build. Official MyGo keeps immediate reordering and returns false.
// Scrolling, resizing and newly materialized virtual rows remain immediate.
// Passing reduced=true flushes motion; system ReduceMotion is also respected.
func SetRowMotion(state *ui.ListState, reduced bool) bool {
	return setRowMotion(state, reduced)
}
