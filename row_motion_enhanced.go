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

func setTableRowSurface(state *ui.ListState, surface ui.Color) {
	if state != nil {
		state.RowBackground = surface
	}
}
