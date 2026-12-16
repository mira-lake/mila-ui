// Package floatingpanelexamples contains canonical, compilable Mila UI floating panel usage examples.
package floatingpanelexamples

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Window schedules UI-thread callbacks from background work.
type Window interface {
	Update(func())
}

// Row holds the anchor handle for an anchored list row.
type Row struct {
	Anchor floatingpanel.Anchor
}

// Model holds host-owned state for floating panel examples.
// Call Close when retiring the owning window or view model.
type Model struct {
	Source *ui.Signal[floatingpanel.Source]

	Rename        floatingpanel.State
	AIBusy        *ui.Signal[bool]
	SuggestTitle  func(deliver func(string))
	ConfirmRename func(floatingpanel.Change) error

	Note       floatingpanel.State
	AppendNote func(floatingpanel.Change) error

	Form         floatingpanel.State
	DraftName    *ui.Signal[string]
	DraftPrefix  *ui.Signal[string]
	DraftSummary *ui.Signal[string]
	ResetDraft   func()
	Apply        func()
}

// Close releases retained floating panel states.
func (m *Model) Close() {
	m.Rename.Dismiss()
	m.Note.Dismiss()
	m.Form.Dismiss()
}

// FloatingPanel01 demonstrates an anchored single-line rename panel with helper and async AI actions.
//
//mila:example FloatingPanel-01
func FloatingPanel01(model *Model, row *Row, win Window) {
	// Keep model.Source as a *ui.Signal[floatingpanel.Source], advance Revision on edits,
	// and call model.Rename.Dismiss() to close the panel and return focus.
	smallQuiet := button.Style{Variant: button.Quiet, Size: button.Small}
	smallNeutral := button.Style{Variant: button.Neutral, Size: button.Small}
	aiStyle := button.Style{Variant: button.Neutral, Size: button.Small, Busy: model.AIBusy.Get}

	row.Anchor.Bind(ui.Row().Focusable()).Children(func() {
		ui.Text(func() string { return model.Source.Get().Value })
		button.IconButton("Rename", icons.Pencil(), smallQuiet).OnClick(func() {
			model.Rename.OpenDraft(&row.Anchor, model.Source.Peek())
		})
	})
	floatingpanel.TextPanel(&model.Rename, model.Source.Get, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:     prop.Str("Rename session"),
			Subtitle:  prop.Str("Atlas Workspace"),
			Placement: floatingpanel.PlacementEnd,
			Backdrop:  floatingpanel.BackdropScrim,
		},
		Actions: func() {
			button.Button("+ atlas-", button.Options{Style: smallNeutral}).OnClick(func() {
				model.Rename.ReplaceDraft(model.Source.Peek().ID, "atlas-"+model.Rename.Draft())
			})
			button.LoadingButton("AI rename", button.Options{Style: aiStyle}).KeepFocus().OnClick(func() {
				tok := model.Rename.DraftToken()
				go model.SuggestTitle(func(title string) {
					win.Update(func() {
						if model.Rename.ReplaceDraftForToken(tok, title) {
							model.Rename.SelectDraft()
						}
					})
				})
			})
		},
		// ConfirmRename checks the current ID and revision, then adopts the change or returns an error.
		OnConfirm: model.ConfirmRename,
	})
}

// FloatingPanel02 demonstrates a multiline floating text panel with checklist insertion and validation.
//
//mila:example FloatingPanel-02
func FloatingPanel02(model *Model) {
	// Keep the current note source in model.Source, a *ui.Signal[floatingpanel.Source],
	// and call model.Note.Dismiss() to close the panel. Press Cmd+Enter or Ctrl+Enter to submit.
	smallNeutral := button.Style{Variant: button.Neutral, Size: button.Small}

	floatingpanel.Trigger(&model.Note, "Add note", floatingpanel.TriggerOptions{
		OnOpen: func() { model.Note.OpenDraft(model.Note.Anchor(), model.Source.Peek()) },
	})
	floatingpanel.TextPanel(&model.Note, model.Source.Get, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:     prop.Str("Add note"),
			Placement: floatingpanel.PlacementAuto,
			Backdrop:  floatingpanel.BackdropScrim,
		},
		Multiline:        true,
		MinLines:         3,
		MaxLines:         6,
		ConfirmUnchanged: true, // route blank submission through OnConfirm validation
		Actions: func() {
			button.Button("Add checklist item", button.Options{Style: smallNeutral}).OnClick(func() {
				draft := model.Note.Draft()
				if draft != "" && !strings.HasSuffix(draft, "\n") {
					draft += "\n"
				}
				model.Note.ReplaceDraft(model.Source.Peek().ID, draft+"- [ ] ")
			})
		},
		OnConfirm: model.AppendNote,
	})
}

// FloatingPanel03 demonstrates a composable floating panel for compact multi-field editing.
//
//mila:example FloatingPanel-03
func FloatingPanel03(model *Model) {
	// Composable floating panel opened via Trigger for compact multi-field editing.
	// Retain model.Form on the owning model and call model.Form.Dismiss() to close the panel.
	quietSmall := button.Style{Variant: button.Quiet, Size: button.Small}
	primarySmall := button.Style{Variant: button.Primary, Size: button.Small}

	floatingpanel.Trigger(&model.Form, "Edit project", floatingpanel.TriggerOptions{
		OnOpen: func() {
			model.ResetDraft()
			model.Form.Open(model.Form.Anchor())
		},
	})
	floatingpanel.Panel(&model.Form, floatingpanel.PanelOptions{
		Title:           prop.Str("Edit project"),
		ShowCloseButton: true,
		Placement:       floatingpanel.PlacementAuto,
		Backdrop:        floatingpanel.BackdropScrim,
	}, func() {
		ui.TextInputBase(model.DraftName).Label("Project name").AutoFocus()
		ui.TextInputBase(model.DraftPrefix).Label("Session prefix")
		ui.TextAreaBase(model.DraftSummary).Lines(2, 3).Label("Summary")
	}, func() {
		button.Button("Cancel", button.Options{Style: quietSmall}).OnClick(model.Form.Dismiss)
		button.Button("Apply", button.Options{Style: primarySmall}).OnClick(model.Apply)
	})
}
