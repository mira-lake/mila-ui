package colorpicker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func swatchesOpt(static []s.Color, fn func() []s.Color) (read func() []s.Color, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []s.Color {
			return slices.Clone(fn())
		}, slices.Equal)
		return m.Get, true
	}
	cloned := slices.Clone(static)
	return func() []s.Color { return cloned }, false
}
