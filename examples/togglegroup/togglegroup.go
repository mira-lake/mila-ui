// Package togglegroupexamples contains canonical, compilable Mila UI toggle group usage examples.
package togglegroupexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// FormatState holds independent formatting toggle signals.
type FormatState struct {
	Bold          *ui.Signal[bool]
	Italic        *ui.Signal[bool]
	Underline     *ui.Signal[bool]
	Strikethrough *ui.Signal[bool]
}

// SearchState holds independent search flag toggle signals.
type SearchState struct {
	MatchCase *ui.Signal[bool]
	WholeWord *ui.Signal[bool]
	Regex     *ui.Signal[bool]
}

// Model holds host-owned state for toggle group examples.
type Model struct {
	FormatState
	SearchState
	Formats       [3]FormatState
	ToolbarFormat FormatState
	ToolbarSearch SearchState
}

// ToggleGroup01 demonstrates an icon-only formatting toggle group.
//
//mila:example ToggleGroup-01
func ToggleGroup01(model *Model) {
	// Initialize each *ui.Signal[bool] field on the owning model with ui.NewSignal.
	items := []button.ToggleItem{
		{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: model.Bold},
		{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: model.Italic},
		{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: model.Underline},
		{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: model.Strikethrough},
	}
	button.ToggleGroup(items, button.ToggleGroupOptions{
		Label:    prop.Str("Text formatting"),
		IconOnly: true,
	})
}

// ToggleGroup02 demonstrates an icon-and-text search filter toggle group.
//
//mila:example ToggleGroup-02
func ToggleGroup02(model *Model) {
	// Initialize each *ui.Signal[bool] field on the owning model with ui.NewSignal.
	items := []button.ToggleItem{
		{ID: "case", Label: "Match Case", Icon: icons.CaseSensitive(), On: model.MatchCase},
		{ID: "word", Label: "Whole Word", Icon: icons.WholeWord(), On: model.WholeWord},
		{ID: "regex", Label: "Regex", Icon: icons.Regex(), On: model.Regex},
	}
	button.ToggleGroup(items, button.ToggleGroupOptions{
		Label: prop.Str("Search options"),
	})
}

// ToggleGroup03 demonstrates small, medium, and large toggle groups alongside
// a compact paired toolbar strip with independent state per group.
//
//mila:example ToggleGroup-03
func ToggleGroup03(model *Model) {
	// Initialize each *ui.Signal[bool] field on model.Formats, model.ToolbarFormat,
	// and model.ToolbarSearch with ui.NewSignal on the owning model.
	for i, size := range []button.Size{button.Small, button.Medium, button.Large} {
		items := []button.ToggleItem{
			{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: model.Formats[i].Bold},
			{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: model.Formats[i].Italic},
			{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: model.Formats[i].Underline},
			{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: model.Formats[i].Strikethrough},
		}
		button.ToggleGroup(items, button.ToggleGroupOptions{
			Label:    prop.Str("Text formatting"),
			Size:     size,
			IconOnly: true,
		})
	}
	ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
		format := []button.ToggleItem{
			{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: model.ToolbarFormat.Bold},
			{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: model.ToolbarFormat.Italic},
			{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: model.ToolbarFormat.Underline},
		}
		button.ToggleGroup(format, button.ToggleGroupOptions{
			Label:    prop.Str("Text formatting"),
			Size:     button.Small,
			IconOnly: true,
		})
		search := []button.ToggleItem{
			{ID: "case", Label: "Match Case", Icon: icons.CaseSensitive(), On: model.ToolbarSearch.MatchCase},
			{ID: "word", Label: "Whole Word", Icon: icons.WholeWord(), On: model.ToolbarSearch.WholeWord},
			{ID: "regex", Label: "Regex", Icon: icons.Regex(), On: model.ToolbarSearch.Regex},
		}
		button.ToggleGroup(search, button.ToggleGroupOptions{
			Label: prop.Str("Search options"),
			Size:  button.Small,
		})
	})
}
