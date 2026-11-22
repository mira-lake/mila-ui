//go:build !mila_enhanced

package motion

import (
	"github.com/egoist/mygo/ui"
)

func setRowMotion(_ *ui.ListState, _ bool) bool { return false }

// SetTableSurfaces is a no-op with the official SDK, which has no per-table
// row and sorted-column surface fields.
func SetTableSurfaces(_ *ui.ListState, _, _ ui.Color) {}

// SetTableSelectionColors leaves native selection colors unchanged and returns
// false because the official SDK has no per-table selection color fields.
func SetTableSelectionColors(_ *ui.ListState, _, _ ui.Color) bool { return false }

// SetTableSelectionBorder leaves native selection styling unchanged and returns
// false because the official SDK has no selected-row border override.
func SetTableSelectionBorder(_ *ui.ListState, _ ui.Color, _ float32) bool { return false }
