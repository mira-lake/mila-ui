package keybindings

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderAddDialog(c *ui.Context, state *State, data Data, o Options, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	tok := theme.TokensOf(c)

	c.Key("add-dialog")
	surface.Dialog(c, &state.AddOpen, surface.DialogOptions{
		Title:       kbText(c, "AddDialogTitle"),
		Description: kbText(c, "AddDialogDesc"),
		Icon:        icons.Keyboard(),
		Width:       460,
	}, func() {
		groupChoices := buildGroupOptions(data.Groups)
		effectiveGroup := effectiveAddGroup(state.AddGroup, data.Groups)
		effectiveScope := effectiveAddScope(state.AddScope, data.Scopes)

		ui.Column(c).FillWidth().MinWidth(0).Gap(14).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, kbText(c, "FieldCommand")).FontSize(tok.Typography.Caption).FontWeight(500)
				c.Key("add-title")
				ed := input.Input(c, &state.AddTitle, input.Options{
					Label:       kbText(c, "FieldCommand"),
					Placeholder: kbText(c, "FieldCommandPlaceholder"),
					Invalid:     state.AddError != "" && strings.TrimSpace(state.AddTitle) == "",
				})
				ed.AutoFocus()
				ed.OnChange(func() {
					if state.AddError != "" {
						state.AddError = ""
					}
				})
				ed.OnSubmit(func() {
					state.SubmitAdd(c, data, o)
				})
			})

			if len(groupChoices) > 0 {
				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, kbText(c, "FieldGroup")).FontSize(tok.Typography.Caption).FontWeight(500)
					c.Key("add-group")
					group := effectiveGroup
					picker.Select(c, &group, groupChoices, picker.SelectOptions{
						Label: kbText(c, "FieldGroup"),
						OnChange: func() {
							state.AddGroup = group
						},
					})
				})
			}

			if len(whenChoices) > 0 {
				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, kbText(c, "WhenLabel")).FontSize(tok.Typography.Caption).FontWeight(500)
					c.Key("add-scope")
					scope := effectiveScope
					picker.Select(c, &scope, whenChoices, picker.SelectOptions{
						Label: kbText(c, "WhenLabel"),
						OnChange: func() {
							state.changeAddScope(c, data, o, scope)
						},
					})
				})
			}

			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, kbText(c, "FieldShortcut")).FontSize(tok.Typography.Caption).FontWeight(500)
				c.Key("add-recorder")
				shortcut.Recorder(c, &state.AddChord, &state.AddRecorder, shortcut.RecorderOptions{
					BindingID:    "",
					Scope:        effectiveScope,
					Label:        kbText(c, "FieldShortcut"),
					Platform:     o.Platform,
					Clearable:    true,
					ReduceMotion: o.ReduceMotion,
					BindingIndex: bindingIndex,
					OnChange: func(detail shortcut.ChangeDetail) {
						state.clearAddConfirmation()
						if detail.Reason == shortcut.ChangeUseAnyway {
							curScope := effectiveAddScope(state.AddScope, data.Scopes)
							state.addConfirmedChord = detail.Current
							state.addConfirmedScope = curScope
							conflicts := FindConflicts(data.Items, "", curScope, detail.Current, o.ScopesOverlap)
							if len(conflicts) > 0 {
								state.addConfirmedConflicts = make(map[conflictIdentity]struct{}, len(conflicts))
								for _, cf := range conflicts {
									state.addConfirmedConflicts[conflictIdentity{id: cf.ID, scope: cf.Scope}] = struct{}{}
								}
							}
						}
						state.AddError = ""
					},
				})
				ui.Text(c, kbText(c, "ShortcutHint")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})

			addError := state.AddError
			if !state.AddRecorder.HasConflict() {
				state.addConflictBlocked = false
			} else if state.addConflictBlocked {
				addError = kbText(c, "AddErrorResolveConflict")
			}
			if addError != "" {
				ui.Text(c, addError).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
			}
		})
	}, func() {
		c.Key("cancel")
		button.Button(c, kbText(c, "DialogCancel"), button.Options{
			Style: button.Style{Variant: button.Quiet, ReduceMotion: o.ReduceMotion},
		}).OnClick(func() {
			state.AddRecorder.Cancel()
			state.AddOpen = false
		})
		c.Key("save")
		button.Button(c, kbText(c, "DialogSave"), button.Options{
			Style: button.Style{Variant: button.Primary, Disabled: o.OnAdd == nil, ReduceMotion: o.ReduceMotion},
		}).OnClick(func() {
			state.SubmitAdd(c, data, o)
		})
	}, &state.AddScroll)
}

func renderJSONDialog(c *ui.Context, state *State, data Data, o Options, modifiedCount int) {
	tok := theme.TokensOf(c)

	c.Key("json-dialog")
	var jsonText string
	if state.JSONOpen {
		formatJSON := o.FormatJSON
		if formatJSON == nil {
			formatJSON = FormatOverridesJSON
		}
		jsonText = formatJSON(data.Items)
	}
	surface.Dialog(c, &state.JSONOpen, surface.DialogOptions{
		Title:       kbText(c, "JSONDialogTitle"),
		Description: kbText(c, "JSONDialogDesc"),
		Icon:        icons.Braces(),
		Width:       520,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			if modifiedCount == 0 {
				ui.Text(c, kbText(c, "JSONEmptyHint")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			}
			ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).
				Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Base).
				Children(func() {
					ui.Text(c, jsonText).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).LineHeight(1.55)
				})
		})
	}, func() {
		if modifiedCount > 0 && o.OnResetAll != nil {
			c.Key("reset-all-json")
			onResetAll := o.OnResetAll
			button.Button(c, kbText(c, "ResetModified"), button.Options{
				Icon:  icons.RotateCcw(),
				Style: button.Style{Variant: button.Quiet, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				state.CancelAll()
				onResetAll()
				state.jsonClose.Focus(c)
			})
		}
		c.Key("copy-json")
		button.CopyButton(c, kbText(c, "CopyJSON"), jsonText, button.CopyButtonOptions{
			Style: button.Style{Variant: button.Neutral, ReduceMotion: o.ReduceMotion},
		})
		c.Key("close-json")
		button.Button(c, kbText(c, "DialogClose"), button.Options{
			Style: button.Style{Variant: button.Neutral, ReduceMotion: o.ReduceMotion},
		}).Bind(&state.jsonClose).AutoFocus().OnClick(func() {
			state.JSONOpen = false
		})
	}, &state.JSONScroll)
}
