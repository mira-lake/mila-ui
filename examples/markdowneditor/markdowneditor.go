// Package markdowneditorexamples contains canonical, compilable Mila UI Markdown editor usage examples.
package markdowneditorexamples

import (
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned Markdown editor state for one window.
type Model struct {
	Editor markdowneditor.State
}

// Close releases transient editor overlays and resources on permanent retirement.
func (m *Model) Close() { m.Editor.Dismiss() }

// MarkdownEditor01 demonstrates a hybrid rich-text and raw-source Markdown editor with save callback.
//
//mila:example MarkdownEditor-01
func MarkdownEditor01(model *Model, saveDocument func(string)) {
	// Retain model.Editor (markdowneditor.State) on the window model; initialize with
	// model.Editor.SetMarkdown(raw) outside rendering and call Dismiss() to close overlays.
	markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{
		Label:       prop.Str("Markdown editor"),
		Placeholder: prop.Str("Type / to insert a block..."),
		Height:      460,
		OnSave: func(md string) {
			saveDocument(md)
			model.Editor.MarkSaved()
		},
	})
}

// MarkdownEditor02 demonstrates a frameless embedded Markdown editor with a custom pop-out action.
//
//mila:example MarkdownEditor-02
func MarkdownEditor02(model *Model, openFullEditor func()) {
	// Retain model.Editor (markdowneditor.State) on the window model and call Dismiss() to close overlays.
	markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{
		Label:      prop.Str("Inspector notes"),
		Height:     340,
		Frameless:  true,
		HideStatus: true,
		Actions: func() {
			button.IconButton("Open in window", icons.ArrowUpRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).OnClick(openFullEditor)
		},
	})
}
