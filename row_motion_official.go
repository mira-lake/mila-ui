//go:build !mila_enhanced

package mila

import "github.com/egoist/mygo/ui"

func setRowMotion(_ *ui.ListState, _ bool) bool { return false }

func setTableSurfaces(_ *ui.ListState, _, _ ui.Color) {}

func setTableSelectionColors(_ *ui.ListState, _, _ ui.Color) bool { return false }
