// Package taginputexamples contains canonical, compilable Mila UI tag input usage examples.
package taginputexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

// Model holds host-owned state for tag input examples.
type Model struct {
	State taginput.State
	Tags  *ui.Signal[[]string]
}

// TagInput01 demonstrates a free-text tag input with comma confirmation.
//
//mila:example TagInput-01
func TagInput01(model *Model) {
	// Retain model.State and initialize model.Tags with ui.NewSignalFunc([]string{"release", "web"}, nil).
	taginput.Input(&model.State, model.Tags, taginput.Options{
		Label:       prop.Str("Project tags"),
		Placeholder: prop.Str("Add a tag…"),
		Description: prop.Str("Enter or comma to add. Backspace twice to remove."),
		Comma:       true,
	}).Style(style.MaxWidth(460))
}

// TagInput02 demonstrates a tag input with local completion suggestions.
//
//mila:example TagInput-02
func TagInput02(model *Model) {
	// Retain model.State and initialize model.Tags with ui.NewSignalFunc([]string{"release", "web"}, nil).
	suggestions := []string{"design-system", "design-review", "release"}
	taginput.Input(&model.State, model.Tags, taginput.Options{
		Label:       prop.Str("Project tags"),
		Placeholder: prop.Str("Add a tag…"),
		Description: prop.Str("Choose a tag or Create. Escape closes suggestions."),
		Suggestions: func() []string { return suggestions },
		Comma:       true,
	}).Style(style.MaxWidth(460))
}
