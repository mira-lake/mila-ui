package motion

import "github.com/egoist/mygo/ui"

// SetRowMotion configures finite position transitions for retained rows in
// native List, Table, Outline and OutlineTable. Use stable row keys and call on
// the owning UI thread before building the collection.
// It returns true for a non-nil state in the enhanced SDK build, even when
// reduced is true. Official MyGo keeps immediate reordering and returns false.
// Pass Reduced(c, local) to include the window policy.
// Passing reduced=true clears the animation on the next build. MyGo also
// honors system ReduceMotion and keeps scrolling, resizing and newly
// materialized virtual rows immediate.
func SetRowMotion(state *ui.ListState, reduced bool) bool {
	return setRowMotion(state, reduced)
}
