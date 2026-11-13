//go:build !mila_enhanced

package motion

import (
	"github.com/egoist/mygo/ui"
)

func setRowMotion(_ *ui.ListState, _ bool) bool { return false }

// SetTableSurfaces renders or updates motion elements.
func SetTableSurfaces(_ *ui.ListState, _, _ ui.Color) {}

// SetTableSelectionColors renders or updates motion elements.
func SetTableSelectionColors(_ *ui.ListState, _, _ ui.Color) bool { return false }
