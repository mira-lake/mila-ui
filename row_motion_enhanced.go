//go:build mila_enhanced

package mila

import "github.com/egoist/mygo/ui"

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

func setTableSurfaces(state *ui.ListState, surface, sorted ui.Color) {
	if state != nil {
		state.RowBackground = surface
		state.SortColumnBackground = sorted
	}
}

func setTableSelectionColors(state *ui.ListState, fill, ink ui.Color) bool {
	if state != nil {
		state.SelectedBackground, state.SelectedText = fill, ink
	}
	return true
}
