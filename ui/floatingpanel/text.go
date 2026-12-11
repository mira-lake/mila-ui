package floatingpanel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TextPanelOptions configures a focused text-editing floating panel suitable
// for renaming sessions or projects, adding quick notes, and hosting auxiliary
// helper actions such as prefix insertion or AI-assisted title generation.
type TextPanelOptions struct {
	PanelOptions
	Label            string
	Placeholder      string
	Multiline        bool
	MinLines         int
	MaxLines         int
	SubmitLabel      string
	CancelLabel      string
	ConfirmUnchanged bool
	Busy             bool
	BusyText         string
	Actions          func()
	OnConfirm        func(Change) error
}

// TextPanel builds a floating text editor panel anchored to state's active
// handle. Call on every build with a stable key and a caller-retained State.
//
// Opening a TextPanel (via OpenDraft or a fresh Open) initializes the draft
// from source and clears stale validation errors. Single-line mode selects all
// text on open and confirms on Enter; multiline mode places the caret at the
// end on open, inserts newlines on Enter, and confirms on Ctrl+Enter or
// Command+Enter. Explicit State.SelectDraft selects the entire draft in both
// single-line and multiline modes. Active IME composition guards both Escape
// and submit keys so candidate selection or cancellation never submits or
// closes the panel prematurely.
//
// Returning an error from OnConfirm keeps the panel open, displays the inline
// message with ui.RoleAlert, and refocuses the input without invoking OnClose.
// Returning nil closes the panel, invokes OnClose once, and restores focus to
// the anchor.
//
// Use o.Actions to place auxiliary helper controls (such as prefix insertion or
// context-based AI renaming) below the editor. Synchronous in-panel helpers may
// call state.ReplaceDraft(source.ID, next); asynchronous helpers should capture
// state.DraftToken() before starting work and apply the result on the UI thread
// (for example via Window.Update) with state.ReplaceDraftForToken(token, next).
// Passing a nil state returns an empty element.
func TextPanel(c *ui.Context, state *State, source Source, o TextPanelOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.core.SyncSource(toCoreSource(source))

	spec := floatingpanelcore.ResolveTextSpec(floatingpanelcore.TextSpecInput{
		Title:       o.Title,
		Label:       o.Label,
		SubmitLabel: o.SubmitLabel,
		CancelLabel: o.CancelLabel,
		Multiline:   o.Multiline,
		MinLines:    o.MinLines,
		MaxLines:    o.MaxLines,
	})
	submitLabel := spec.SubmitLabel
	if submitLabel == "" {
		submitLabel = i18n.Text(c, spec.SubmitLocaleKey, nil)
	}
	cancelLabel := spec.CancelLabel
	if cancelLabel == "" {
		cancelLabel = i18n.Text(c, spec.CancelLocaleKey, nil)
	}

	actions := draftActions{
		state:      state,
		source:     source,
		options:    o,
		generation: state.core.OpenGeneration(),
		epoch:      state.core.Epoch(),
	}
	return buildPanel(c, state, o.PanelOptions, func() {
		tok := theme.TokensOf(c)
		var editor ui.Element
		errText := state.core.Error()
		open := state.core.IsOpen()
		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			focused := open && (state.inputHandle.Focused(c) || state.core.HasFocusInput())
			ui.Box(c).FillWidth().MinWidth(0).Children(func() {
				c.Key(actions.epoch)
				if o.Multiline {
					editor = textarea.TextArea(c, &state.core.Draft, textarea.Options{
						Label:       spec.Label,
						Placeholder: o.Placeholder,
						MinLines:    spec.MinLines,
						MaxLines:    spec.MaxLines,
						ReadOnly:    o.Busy,
						Invalid:     errText != "",
					})
				} else {
					editor = input.Input(c, &state.core.Draft, input.Options{
						Label:       spec.Label,
						Placeholder: o.Placeholder,
						ReadOnly:    o.Busy,
						Invalid:     errText != "",
					})
				}

				editor.OnChange(func() {
					state.core.ClearErrorForSession(actions.generation, actions.epoch)
				})
				actions.bindEditor(c, editor)

				if open {
					editor.Bind(&state.inputHandle)
				}

				// Restore the native placeholder color on every build so blurring
				// or starting composition never leaves the editor stuck transparent;
				// override to transparent only while the shifted overlay is active.
				editor.PlaceholderColor(tok.Text.Muted)
				if floatingpanelcore.ShowShiftedPlaceholder(o.Placeholder, state.core.Draft, editor.Composing(), focused, o.Busy) {
					editor.PlaceholderColor(ui.Transparent)
					var phBox ui.Element
					if o.Multiline {
						phBox = ui.Box(c).Absolute().Fill().ZIndex(2).PassThrough().IgnoreInput(true).AccessHidden(true).
							Padding(9, 13, 9, 13).PaddingStart(18)
					} else {
						phBox = ui.Row(c).Absolute().Fill().ZIndex(2).PassThrough().IgnoreInput(true).AccessHidden(true).
							AlignItems(ui.Center).Padding(0, 13, 0, 13).PaddingStart(18)
					}
					phBox.Children(func() {
						ph := ui.Text(c, o.Placeholder).FontSize(tok.Typography.Body).LineHeight(1.5).
							TextColor(tok.Text.Muted).FillWidth().MinWidth(0)
						if !o.Multiline {
							ph.SingleLine()
						}
					})
				}
			})

			if state.core.ConsumeFocusInput() {
				state.inputHandle.Focus(c)
			}
			if start, end, apply := state.core.ConsumeTextSelection(o.Multiline); apply {
				editor.SetTextSelection(start, end)
			}

			if errText != "" {
				var errMsg ui.Element
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, icons.AlertCircle()).Size(13, 13).Shrink(0).TextColor(tok.Status.Danger.Text).AccessHidden(true)
					errMsg = ui.Text(c, errText).
						Grow(1).MinWidth(0).
						FontSize(tok.Typography.Caption).
						TextColor(tok.Status.Danger.Text).
						LineHeight(1.4).
						Role(ui.RoleAlert)
				})
				editor.ErrorMessage(errMsg)
			}
		})

		if o.Busy && o.BusyText != "" {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				spinner.Spinner(c, spinner.Options{
					Size:         spinner.XSmall,
					Color:        tok.Action.Primary,
					ReduceMotion: o.ReduceMotion,
				}).AccessHidden(true)
				ui.Text(c, o.BusyText).
					FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).
					SingleLine().MinWidth(0)
			})
		}

		if o.Actions != nil {
			c.Key("fp-actions")
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(o.Actions)
		}
	}, func() {
		c.Key("fp-cancel-" + strconv.FormatUint(actions.epoch, 10))
		button.Button(c, cancelLabel, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: o.ReduceMotion,
			},
		}).OnClick(actions.cancel)

		c.Key("fp-submit-" + strconv.FormatUint(actions.epoch, 10) + "-" + strconv.FormatBool(o.Busy))
		button.LoadingButton(c, submitLabel, button.Options{
			Style: button.Style{
				Variant:      button.Primary,
				Size:         button.Small,
				Busy:         o.Busy,
				ReduceMotion: o.ReduceMotion,
			},
		}).OnClick(actions.submit)
	}, &actions)
}
