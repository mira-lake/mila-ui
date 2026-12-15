package codeeditorexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TabbedModel holds host-owned state for tabbed multi-document editing.
type TabbedModel struct {
	SelectedID *ui.Signal[string]
	MainView   *editor.State
	ConfigView *editor.State
}

// CodeEditor08 demonstrates host-supplied completion candidates wired through view.OnCompletion.
//
//mila:example CodeEditor-08
func CodeEditor08(view *editor.State, items func() []editor.Completion) {
	// Outside View: retain view (*editor.State). If the caller has not already bound
	// view.OnCompletion, attach a mount-scoped handler that queries the current
	// host candidate provider and clears itself on unmount so reused states stay fresh.
	if view.OnCompletion == nil {
		view.OnCompletion = func(request editor.CompletionRequest) {
			view.ShowCompletions(request.Offset-len(request.Prefix), items())
		}
		ui.OnCleanup(func() { view.OnCompletion = nil })
	}
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("greet.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor09 demonstrates scoping syntax languages, themes, and color modes on an editor.
//
//mila:example CodeEditor-09
func CodeEditor09(view *editor.State) {
	// Outside View: retain view (*editor.State); call view.Buffer.SetLanguage and view.Refresh
	// when changing languages without resetting user edits or undo history.
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("playground.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor10 demonstrates switching independent retained editor states inside Tabs.
//
//mila:example CodeEditor-10
func CodeEditor10(model *TabbedModel) {
	// Retain model.SelectedID (ui.NewSignal("main")), model.MainView, and model.ConfigView
	// outside View so hidden tabs preserve native selection, scroll, and undo history.
	items := []tabs.Item{
		{
			ID:    "main",
			Label: "main.go",
			Content: func() {
				codeeditor.CodeEditor(model.MainView, codeeditor.Options{
					Title:    prop.Str("main.go"),
					Controls: true,
					Copy:     true,
				})
			},
		},
		{
			ID:    "config",
			Label: "config.json",
			Content: func() {
				codeeditor.CodeEditor(model.ConfigView, codeeditor.Options{
					Title:    prop.Str("config.json"),
					Controls: true,
					Copy:     true,
				})
			},
		},
	}
	tabs.Tabs(model.SelectedID, items, tabs.Options{
		Label: prop.Str("Documents"),
	})
}

// CodeEditor11 demonstrates two independent editor views sharing one editor.Buffer.
//
//mila:example CodeEditor-11
func CodeEditor11(left, right *editor.State) {
	// Outside View: share one *editor.Buffer between left and right for synchronized text/undo
	// while keeping carets, folding, and scrolling independent.
	ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		codeeditor.CodeEditor(left, codeeditor.Options{
			Title:    prop.Str("shared-1.go"),
			Controls: true,
			Copy:     true,
			Height:   200,
		}).Key("shared-1")
		codeeditor.CodeEditor(right, codeeditor.Options{
			Title:    prop.Str("shared-2.go"),
			Controls: true,
			Copy:     true,
			Height:   200,
		}).Key("shared-2")
	})
}

// CodeEditor12 demonstrates versioned host-coordinated saves with codeeditor.FileDocument.
//
//mila:example CodeEditor-12
func CodeEditor12(doc *codeeditor.FileDocument, hostSave func(codeeditor.FileSave, func(codeeditor.FileSaveReply))) {
	// Retain doc (*codeeditor.FileDocument) with an authoritative host-read snapshot,
	// and call doc.Close() on permanent disposal.
	codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
		Title:    prop.Str("main.go"),
		Controls: true,
		Revision: doc.Revision,
		Modified: doc.Dirty,
		ReadOnly: func() bool { return !doc.Editable() },
		SaveDisabled: func() bool {
			doc.Revision()
			return doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil
		},
		OnSave: func() {
			window := ui.Current()
			frozen, ok := doc.BeginSave()
			if !ok {
				return
			}
			hostSave(frozen, func(reply codeeditor.FileSaveReply) {
				// Dispatch back to the original window; never look up the selected file.
				window.Post(func() { doc.ApplySave(frozen, reply) })
			})
		},
	})
	// Confirmation requires a new authoritative version; newer typing and undo remain.
	// Unknown results keep PendingSave for explicit host reconciliation.
}

// CodeEditor13 demonstrates a large virtualized editor buffer with an explicit GoTo action.
//
//mila:example CodeEditor-13
func CodeEditor13(view *editor.State) {
	// Outside View: construct the large buffer once on the owning model with LanguageNamed("typescript").
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		codeeditor.CodeEditor(view, codeeditor.Options{
			Title:     prop.Str("report.tsx"),
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
			Controls:  true,
			Copy:      true,
			Height:    320,
		})
		button.Button("Jump to line 10,000", button.Options{}).OnClick(func() {
			view.GoTo(editor.Pos{Line: 9999})
			view.Refresh()
		})
	})
}
