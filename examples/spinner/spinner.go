// Package spinnerexamples contains canonical, compilable Mila UI spinner usage examples.
package spinnerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/spinner"
)

// Spinner01 demonstrates an indeterminate arc spinner with explicit size and color.
//
//mila:example Spinner-01
func Spinner01() {
	spinner.Spinner(spinner.Options{
		Size:  spinner.Small,
		Color: func() style.Color { return style.Palette.Text },
	})
}
