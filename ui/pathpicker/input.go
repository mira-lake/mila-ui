package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathInput renders a single-line form path input with an anchored
// completion popover and a joined trailing browse trigger that
// opens [PathPickerDialog].
//
// Bind value to a caller-owned *string and retain state on the window model.
// Mounting with an empty *value leaves the form field untouched while keeping
// the default browse directory ready for completion or the modal dialog.
// Navigating inside the browse dialog operates on an isolated draft state so
// cancelling never mutates *value; only explicit confirmation writes back.
func PathInput(c *ui.Context, value *string, state *State, o InputOptions) ui.Element {
	if value == nil || state == nil {
		return ui.Element{}
	}
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	// Synchronize external host *string mutations into state before building.
	if !state.hasSyncedValue || *value != state.externalValue {
		state.hasSyncedValue = true
		state.externalValue = *value
		state.inputText = *value
		state.lastInputText = *value
		if strings.TrimSpace(*value) != "" {
			style := pathcore.ResolveStyle(o.PathStyle.toCore(), *value, state.currentDir, o.HomePath)
			if pathcore.IsAbsolute(*value, style) {
				state.relativeBaseDir = ""
			} else if state.relativeBaseDir == "" && state.currentDir != "" {
				state.relativeBaseDir = state.currentDir
			}
			baseDir := state.currentDir
			if state.relativeBaseDir != "" {
				baseDir = state.relativeBaseDir
			}
			parts := pathcore.SplitInput(*value, baseDir, style)
			if parts.Dir != "" {
				state.currentDir = parts.Dir
			}
		} else {
			state.relativeBaseDir = ""
		}
	}

	// Wrap OnConfirm so selecting an item writes straight back to *value and notifies host.
	origConfirm := o.OnConfirm
	inputOpts := o.Options
	inputOpts.OnConfirm = func(ev ConfirmEvent) {
		*value = ev.Path
		state.externalValue = ev.Path
		state.inputText = ev.Path
		state.lastInputText = ev.Path
		state.relativeBaseDir = ""
		if o.OnChange != nil {
			o.OnChange(ev.Path)
		}
		if origConfirm != nil {
			origConfirm(ev)
		}
	}

	sess := prepareSession(state, inputOpts, true)

	// Propagate any explicit input text transformation performed during session prep
	// (such as character-typed '/' drill-down) back to *value. Mounting with an empty
	// *value never populates state.inputText and therefore never pollutes the form.
	if state.inputText != *value {
		*value = state.inputText
		state.externalValue = state.inputText
		if o.OnChange != nil {
			o.OnChange(*value)
		}
	}

	controlH := theme.ControlHeightMedium
	if o.Compact {
		controlH = theme.ControlHeightSmall
	}

	frame := ui.Row(c).FillWidth().MinWidth(0).Height(controlH).AlignItems(ui.Center).Gap(0).
		Disabled(o.Disabled).DimDisabled(false)
	mount.Bind(c, frame, "pathinput-owner", state, (*State).dismissTransient)
	tok.ApplyControl(frame)

	if o.ReadOnly {
		frame.Background(ui.Transparent)
	}
	isInvalid := o.Invalid || (sess.target.notFound && *value != "")
	edge := tok.Border.Control
	switch {
	case frame.IsDisabled():
		edge = tok.Disabled.Border
		if !o.ReadOnly {
			frame.Background(tok.Disabled.Surface)
		}
	case o.Invalid:
		edge = tok.Status.Danger.Mark
	case sess.target.notFound && *value != "":
		edge = tok.Status.Warning.Border
	case sess.target.willCreate && *value != "":
		edge = tok.Status.Info.Border
	case highContrast:
		edge = tok.Border.Strong
	}
	frame.BorderColor(edge)
	oledControl(tok, frame, true, frame.FocusWithin(), theme.RadiusControl)

	var editorFocused bool
	var composing bool

	frame.Children(func() {
		// Leading semantic icon.
		leadIcon := icons.FolderOpen()
		leadColor := tok.Text.Muted
		if frame.IsDisabled() {
			leadColor = tok.Disabled.Icon
		} else if sess.target.willCreate && *value != "" {
			leadIcon = icons.FolderPlus()
			leadColor = tok.Status.Info.Mark
		} else if sess.target.notFound && *value != "" {
			leadIcon = icons.FolderX()
			leadColor = tok.Status.Warning.Mark
		} else if o.Mode == ModeFile {
			leadIcon = icons.File()
		}
		ui.Box(c).PaddingStart(10).PaddingEnd(6).Shrink(0).Center().AccessHidden(true).Children(func() {
			ui.Icon(c, leadIcon).Size(15, 15).TextColor(leadColor)
		})

		placeholder := o.Placeholder
		if placeholder == "" {
			if o.Mode == ModeFile {
				placeholder = i18n.Text(c, "pathPickerPathInputPlaceholderFile", nil)
			} else {
				placeholder = i18n.Text(c, "pathPickerPathInputPlaceholderDir", nil)
			}
		}
		label := o.Label
		if label == "" {
			label = placeholder
		}

		c.Key("path-field")
		suppressSubmit := overlay.TakePreeditSubmit(&state.compositionEnter)
		ed := ui.TextInputBase(c, &state.inputText).
			Bind(&state.inputHandle).
			Grow(1).MinWidth(0).Height(controlH-2).
			Font("monospace").FontSize(theme.FontLabel).
			TextColor(tok.Text.Primary).
			Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).
			SelectionColor(tok.Selection.TextSurface).
			Padding(0, 6, 0, 0).
			Disabled(o.Disabled).ReadOnly(o.ReadOnly).Invalid(isInvalid).
			FocusRing(false).
			Role(ui.RoleComboBox).
			AutoComplete(ui.AutoCompleteList).
			Expanded(state.popupOpen).
			Label(label).
			OnChange(func() {
				*value = state.inputText
				state.externalValue = state.inputText
				state.popupDismissed = false
				state.dismissedText = ""
				if o.OnChange != nil {
					o.OnChange(state.inputText)
				}
			}).
			OnSubmit(func() {
				if suppressSubmit {
					return
				}
				sess.handleEnter(state, inputOpts, true)
			})
		if frame.IsDisabled() {
			ed.TextColor(tok.Disabled.Text)
		}
		state.applyPendingSelection(ed)
		editorFocused = ed.Focused()
		composing = ed.Composing()
		selStart, selEnd := ed.TextSelection()
		ed.OnTextKey(func(k ui.TextKey) bool {
			if trackPreeditKey(k, composing, &state.compositionEnter) {
				return false
			}
			handled := sess.handleTextKey(c, k, state, inputOpts, selStart, selEnd, true, nil)
			if handled && state.inputText != *value {
				*value = state.inputText
				state.externalValue = state.inputText
				if o.OnChange != nil {
					o.OnChange(*value)
				}
			}
			return handled
		})

		// Compact inline status indicator inside the field when creating or missing.
		if !frame.IsDisabled() && *value != "" {
			if sess.target.willCreate {
				c.Key("create-pill")
				ui.Row(c).Shrink(0).Height(20).Padding(0, 6).MarginEnd(4).AlignItems(ui.Center).Gap(3).
					Radius(theme.RadiusSmall).
					Background(neutralFace(tok, tok.Status.Info.Surface)).
					Border(theme.BorderWidthBase, tok.Status.Info.Border).
					Tooltip(i18n.Text(c, "pathPickerWillCreateHint", nil)).
					Children(func() {
						ui.Icon(c, icons.Plus()).Size(10, 10).TextColor(tok.Status.Info.Mark).AccessHidden(true)
						ui.Text(c, i18n.Text(c, "pathPickerCreateConfirm", nil)).
							FontSize(theme.FontMicro).FontWeight(600).TextColor(tok.Status.Info.Text).SingleLine()
					})
			} else if sess.target.notFound {
				c.Key("missing-pill")
				ui.Box(c).Size(20, 20).MarginEnd(4).Shrink(0).Center().
					Tooltip(i18n.Text(c, "pathPickerNotFound", nil)).Children(func() {
					ui.Icon(c, icons.TriangleAlert()).Size(13, 13).TextColor(tok.Status.Warning.Mark).AccessHidden(true)
				})
			}
		}

		// Joined trailing browse button launching PathPickerDialog.
		if !o.HideBrowseButton {
			ui.Box(c).Width(1).Height(controlH - 12).Shrink(0).
				Background(dividerColor(tok, highContrast)).AccessHidden(true)
			c.Key("browse-trigger")
			browseLabel := i18n.Text(c, "pathPickerBrowse", nil)
			btn := ui.ButtonBase(c).Height(controlH-2).Padding(0, 10).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Gap(5).
				Radius(theme.NestedRadius(theme.RadiusControl, 1)).
				Label(browseLabel).Tooltip(browseLabel).
				Disabled(o.Disabled)
			if !o.Disabled {
				btn.Cursor(ui.CursorPointer)
			}
			ink := tok.Text.Secondary
			switch {
			case o.Disabled:
				ink = tok.Disabled.Text
			case btn.Pressed():
				btn.Background(neutralFace(tok, tok.Surface.Pressed))
				ink = tok.Text.Primary
			case btn.Hovered() || state.dialogOpen:
				btn.Background(neutralFace(tok, tok.Surface.Hover))
				ink = tok.Text.Primary
			}
			oledControl(tok, btn, false, state.dialogOpen, theme.RadiusSmall)
			btn.Children(func() {
				ui.Icon(c, icons.FolderOpen()).Size(14, 14).TextColor(ink).Shrink(0).AccessHidden(true)
				if !o.Compact {
					ui.Text(c, browseLabel).FontSize(theme.FontCaption).FontWeight(500).
						TextColor(ink).SingleLine().AccessHidden(true)
				}
			})
			btn.OnClick(func() {
				state.OpenDialog()
			})
		}
	})

	if !frame.IsDisabled() && frame.FocusWithin() && tok.Mode != theme.AppearanceBlack {
		tok.ApplyFocusRing(frame.ZIndex(1), isInvalid)
	}

	// Reconcile completion popover open/dismiss lifecycle.
	canOpenPopup := !o.Disabled && !o.ReadOnly && !state.dialogOpen && !composing && editorFocused && !c.WindowHidden()
	if !canOpenPopup {
		state.popupOpen = false
		state.popupWasOpen = false
		state.helpOpen = false
		state.keyboardHelpOpen = false
	} else {
		// Detect outside-click dismissal from native PopoverBase.
		if state.popupWasOpen && !state.popupOpen && state.inputText == state.lastInputText {
			state.popupDismissed = true
			state.dismissedText = state.inputText
		}
		if state.popupDismissed && state.dismissedText == state.inputText {
			state.popupOpen = false
			state.popupWasOpen = false
		} else {
			state.popupOpen = true
			state.popupWasOpen = true
		}
	}

	// Render anchored completion popover.
	if state.popupOpen {
		renderPathCompletionPopover(c, frame, value, state, o, inputOpts, tok, &sess, reduced, highContrast)
	}

	// Render attached full PathPickerDialog on an isolated draft state so
	// browsing and cancelling inside the dialog never mutate *value.
	if state.dialogDraft == nil {
		state.dialogDraft = &State{parent: state}
	}
	if state.dialogOpen {
		state.ensureDialogDraft(*value, o.Options, sess.style)
	} else if state.dialogSeeded {
		state.dialogSeeded = false
		state.dialogDraft.Close()
	}

	dialogOpts := DialogOptions{
		Options: o.Options,
	}
	if o.DialogTitle != "" {
		dialogOpts.Title = o.DialogTitle
	}
	origCancel := o.OnCancel
	dialogOpts.OnCancel = func() {
		state.dialogSeeded = false
		state.dialogDraft.Close()
		if origCancel != nil {
			origCancel()
		}
	}
	dialogOpts.OnConfirm = func(ev ConfirmEvent) {
		state.dialogSeeded = false
		state.dialogDraft.Close()
		state.showHidden = state.dialogDraft.showHidden
		*value = ev.Path
		state.externalValue = ev.Path
		state.inputText = ev.Path
		state.lastInputText = ev.Path
		state.relativeBaseDir = ""
		if ev.IsDir {
			state.currentDir = ev.Path
		} else if parent, ok := pathcore.Parent(ev.Path, sess.style); ok {
			state.currentDir = parent
		}
		state.popupOpen = false
		state.popupWasOpen = false
		state.popupDismissed = true
		state.dismissedText = ev.Path
		if o.OnChange != nil {
			o.OnChange(ev.Path)
		}
		if origConfirm != nil {
			origConfirm(ev)
		}
	}
	c.Key("browse-dialog")
	PathPickerDialog(c, &state.dialogOpen, state.dialogDraft, dialogOpts)

	return frame
}

// trackPreeditKey leaves composing keys to the editor and records whether its
// next submit should be suppressed. A later Enter can arrive before the build
// that consumes the flag.
func trackPreeditKey(k ui.TextKey, snapshot bool, suppressSubmit *bool) bool {
	composing := overlay.TextKeyComposing(k, snapshot)
	if k.Key == ui.KeyEnter {
		*suppressSubmit = composing
	} else if composing {
		*suppressSubmit = false
	}
	return composing
}
