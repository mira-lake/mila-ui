// Package backdropexamples contains canonical, compilable Mila UI backdrop usage examples.
package backdropexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
)

// Model holds host-owned state for backdrop examples.
type Model struct {
	Dismissed *ui.Signal[bool]
}

// Backdrop01 demonstrates a dismissible interactive hexagon backdrop behind foreground content.
//
//mila:example Backdrop-01
func Backdrop01(model *Model, welcomeContent func()) {
	// Call model.Dismissed.Set(true) when content takes over and false to restore.
	backdrop.Hexagon(backdrop.HexagonOptions{
		CellSize:  72,
		CellGap:   3,
		Dismissed: model.Dismissed.Get,
	}, func() {
		welcomeContent()
	}).Style(style.Grow(1), style.MinHeight(0))
}
