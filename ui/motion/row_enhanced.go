//go:build mila_enhanced

package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func setRowMotion(state *ui.ListState, reduced bool) bool {
	if state == nil {
		return false
	}
	if reduced {
		state.ReorderAnimation = nil
	} else {
		// ReorderAnimation is a writable SDK field. Give each call its own value.
		state.ReorderAnimation = &ui.Animation{
			Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: .06},
		}
	}
	return true
}

// SetTableSurfaces sets enhanced table row and sorted-column backgrounds.
// A nil state is ignored. Call on the owning UI thread before building the table.
func SetTableSurfaces(state *ui.ListState, surface, sorted ui.Color) {
	if state != nil {
		state.RowBackground = surface
		state.SortColumnBackground = sorted
	}
}

// SetTableSelectionColors sets enhanced table selection fill and text colors.
// It returns true to report SDK support, even for a nil state. A zero-alpha
// color restores its corresponding native default. Call on the owning UI
// thread before building the table.
func SetTableSelectionColors(state *ui.ListState, fill, ink ui.Color) bool {
	if state != nil {
		// The SDK uses the exact transparent sentinel to select its defaults.
		if fill.A == 0 {
			fill = ui.Transparent
		}
		if ink.A == 0 {
			ink = ui.Transparent
		}
		state.SelectedBackground, state.SelectedText = fill, ink
	}
	return true
}

// SetTableSelectionBorder configures an inner outline for enhanced selected
// rows. A transparent color or a nonpositive or nonfinite DIP width disables
// the outline. Call on the owning UI thread before building the table.
// It returns true to report SDK support, even for a nil state.
func SetTableSelectionBorder(state *ui.ListState, border ui.Color, width float32) bool {
	if state != nil {
		state.SelectedBorder, state.SelectedBorderWidth = border, width
	}
	return true
}
