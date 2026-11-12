//go:build !mila_enhanced

package mila

import "github.com/egoist/mygo/ui"

func setRowMotion(_ *ui.ListState, _ bool) bool { return false }

func setTableRowSurface(_ *ui.ListState, _ ui.Color) {}
