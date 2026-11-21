package floatingpanel

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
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
func TextPanel(c *ui.Context, state *State, source Source, o TextPanelOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.syncSource(source)

	label := o.Label
	if label == "" {
		label = o.Title
	}
	submitLabel := o.SubmitLabel
	if submitLabel == "" {
		if o.Multiline {
			submitLabel = i18n.Text(c, "floatingPanelSubmit", nil)
		} else {
			submitLabel = i18n.Text(c, "floatingPanelSave", nil)
		}
	}
	cancelLabel := o.CancelLabel
	if cancelLabel == "" {
		if o.Multiline {
			cancelLabel = i18n.Text(c, "floatingPanelBack", nil)
		} else {
			cancelLabel = i18n.Text(c, "floatingPanelCancel", nil)
		}
	}

	minLines := o.MinLines
	if minLines <= 0 {
		minLines = 3
	}
	maxLines := o.MaxLines
	if maxLines < minLines {
		maxLines = max(6, minLines)
	}

	openGen := state.openGeneration
	current := func() bool { return state.open && state.openGeneration == openGen }

	cancel := func() {
		if !current() {
			return
		}
		state.Close()
	}

	confirm := func(val string) {
		if !current() || o.Busy {
			return
		}
		state.draft = val
		if o.OnConfirm == nil {
			state.Close()
			return
		}
		if val == source.Value && !o.ConfirmUnchanged {
			state.errorText = ""
			state.Close()
			return
		}
		err := o.OnConfirm(Change{
			ID:       source.ID,
			Revision: source.Revision,
			Value:    val,
		})
		if !current() {
			return
		}
		if err != nil {
			state.errorText = err.Error()
			state.focusInput = true
			return
		}
		state.errorText = ""
		state.Close()
	}

	return Panel(c, state, o.PanelOptions, func() {
		t := c.Theme()
		var editor ui.Element
		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			c.Key(state.epoch)
			if o.Multiline {
				editor = ui.TextAreaBase(c, &state.draft).Lines(minLines, maxLines)
			} else {
				editor = ui.TextInputBase(c, &state.draft)
			}
			composing := editor.Composing()
			borderColor := t.Border
			highContrast := t.FocusRingWidth >= 3 || c.Preferences().HighContrast
			if theme.ModeOf(t) != theme.AppearanceBlack && !highContrast {
				borderColor = t.Border.Alpha(0.85)
			}
			if state.errorText != "" {
				borderColor = t.Danger
			} else if state.open && (state.inputHandle.Focused(c) || state.focusInput) {
				borderColor = t.Focus
			}

			editor.FillWidth().MinWidth(0).
				FontSize(theme.FontBody).LineHeight(1.5).
				Label(label).Placeholder(o.Placeholder).
				ReadOnly(o.Busy).FocusRing(false).
				Radius(8).
				Background(theme.PaletteFor(t).Inset).
				Border(1, borderColor).
				Invalid(state.errorText != "").
				OnChange(func() {
					if current() && state.errorText != "" {
						state.errorText = ""
					}
				}).
				OnTextKey(func(k ui.TextKey) bool {
					if !current() {
						return false
					}
					if k.Key == ui.KeyEscape {
						if composing {
							return true
						}
						cancel()
						return true
					}
					if k.Key == ui.KeyEnter {
						if composing {
							return true
						}
						if !o.Multiline && k.Mods == 0 {
							if o.Busy {
								return true
							}
							confirm(k.Text())
							return true
						}
						if o.Multiline && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
							if o.Busy {
								return true
							}
							confirm(k.Text())
							return true
						}
					}
					return false
				})

			if state.open {
				editor.Bind(&state.inputHandle)
			}

			if o.Multiline {
				editor.Padding(9, 11)
			} else {
				editor.MinHeight(38).Padding(8, 11)
			}

			if state.open {
				if state.focusInput {
					state.inputHandle.Focus(c)
					state.focusInput = false
				}
				if state.selectAll {
					editor.SetTextSelection(utf8.RuneCountInString(state.draft), 0)
					state.selectAll = false
					state.selectOnOpen = false
					state.cursorToEnd = false
				} else if state.selectOnOpen {
					n := utf8.RuneCountInString(state.draft)
					if !o.Multiline {
						editor.SetTextSelection(n, 0)
					} else {
						editor.SetTextSelection(n, n)
					}
					state.selectOnOpen = false
					state.cursorToEnd = false
				} else if state.cursorToEnd {
					n := utf8.RuneCountInString(state.draft)
					editor.SetTextSelection(n, n)
					state.cursorToEnd = false
				}
			}

			if state.errorText != "" {
				var errMsg ui.Element
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, icons.AlertCircle()).Size(13, 13).Shrink(0).TextColor(t.Danger).AccessHidden(true)
					errMsg = ui.Text(c, state.errorText).
						Grow(1).MinWidth(0).
						FontSize(theme.FontCaption).
						TextColor(t.Danger).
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
					Color:        t.Accent,
					ReduceMotion: o.ReduceMotion,
				}).AccessHidden(true)
				ui.Text(c, o.BusyText).
					FontSize(theme.FontCaption).
					TextColor(t.TextMuted).
					SingleLine().MinWidth(0)
			})
		}

		if o.Actions != nil {
			c.Key("fp-actions")
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(o.Actions)
		}
	}, func() {
		c.Key("fp-cancel")
		button.Button(c, cancelLabel, button.ButtonOptions{
			Style: button.ButtonStyle{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: o.ReduceMotion,
			},
		}).OnClick(cancel)

		c.Key("fp-submit")
		button.LoadingButton(c, submitLabel, button.ButtonOptions{
			Style: button.ButtonStyle{
				Variant:      button.Primary,
				Size:         button.Small,
				Busy:         o.Busy,
				ReduceMotion: o.ReduceMotion,
			},
		}).OnClick(func() {
			confirm(state.draft)
		})
	})
}
