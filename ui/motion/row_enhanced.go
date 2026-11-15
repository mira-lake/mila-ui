//go:build mila_enhanced

package motion

import (
	"github.com/egoist/mygo/ui"
)

func setRowMotion(state *ui.ListState, reduced bool) bool {
	if state == nil {
		return false
	}
	if reduced {
		state.ReorderAnimation = nil
	} else {
		state.ReorderAnimation = &collectionReorderAnimation
	}
	return true
}

// SetTableSurfaces sets enhanced table row and sorted-column backgrounds.
// A nil state is ignored; call on the owning UI thread.
func SetTableSurfaces(state *ui.ListState, surface, sorted ui.Color) {
	if state != nil {
		state.RowBackground = surface
		state.SortColumnBackground = sorted
	}
}

// SetTableSelectionColors sets enhanced table selection fill and text colors.
// It returns true to report SDK support, even for a nil state. Transparent
// colors restore native defaults; call on the owning UI thread.
func SetTableSelectionColors(state *ui.ListState, fill, ink ui.Color) bool {
	if state != nil {
		state.SelectedBackground, state.SelectedText = fill, ink
	}
	return true
}
