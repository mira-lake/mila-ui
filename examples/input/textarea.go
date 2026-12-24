package inputexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

// TextArea01 demonstrates a fixed-height multiline text area.
//
//mila:example TextArea-01
func TextArea01(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	textarea.TextArea(model.Value, textarea.Options{
		Label:       prop.Str("Body text"),
		Placeholder: prop.Str("Write release notes…"),
		MinLines:    4,
		MaxLines:    4,
	})
}

// TextArea02 demonstrates a multiline text area that grows between MinLines and MaxLines.
//
//mila:example TextArea-02
func TextArea02(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	textarea.TextArea(model.Value, textarea.Options{
		Label:       prop.Str("Body text"),
		Placeholder: prop.Str("Write release notes…"),
		MinLines:    3,
		MaxLines:    8,
	})
}
