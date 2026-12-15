// Package enveditorexamples contains canonical, compilable Mila UI environment editor usage examples.
package enveditorexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for environment editor examples.
type Model struct {
	State  enveditor.State
	Values *ui.Signal[[]enveditor.Variable]
}

// EnvEditor01 demonstrates a controlled .env key-value editor bound to host-owned rows.
//
//mila:example EnvEditor-01
func EnvEditor01(model *Model) {
	// Retain model.State and model.Values on the window model so row IDs survive renames.
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(680)).Children(func() {
		enveditor.Editor(&model.State, model.Values, enveditor.Options{
			Title:       prop.Str("Environment variables"),
			Description: prop.Str("Public configuration for builds and runtime."),
			Environment: true,
			OnChange:    model.Values.Set,
		})
	})
}
