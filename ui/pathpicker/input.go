package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathInput renders a single-line form path input with an anchored
// completion popover and a joined trailing browse trigger that
// opens [PathPickerDialog].
//
// Bind value to a caller-owned *string and retain state on the window model.
// An edit writes its resolved path to *value before notifying OnChange.
// A separator that completes a directory reports the completed path once.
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
	reduced := motion.Reduced(c, o.ReduceMotion)

	state.readInput(*value)

	// Wrap OnConfirm so selecting an item writes straight back to *value and notifies host.
	inputOpts := o.Options
	inputOpts.OnConfirm = func(ev ConfirmEvent) {
		state.inputText = ev.Path
		state.lastInputText = ev.Path
		state.relativeBaseDir = ""
		state.publishInput(value, o.OnChange)
		if o.OnConfirm != nil {
			o.OnConfirm(ev)
		}
	}

	controlH := theme.ControlHeightMedium
	if o.Compact {
		controlH = theme.ControlHeightSmall
	}

	frame := ui.Row(c).FillWidth().MinWidth(0).Height(controlH).AlignItems(ui.Center).Gap(0)
	frame.Disabled(o.Disabled || c.WindowHidden() || clipped(frame)).DimDisabled(false)
	mount.Bind(c, frame, "pathinput-owner", state, (*State).dismissTransient)
	o.Disabled = frame.IsDisabled()
	inputOpts.Disabled = o.Disabled
	if o.Disabled || o.ReadOnly {
		state.inputText, state.lastInputText = *value, *value
	}
	sess := prepareSession(state, inputOpts, true)
	// A directory loader can also replace the binding during preparation.
	if !o.Disabled && !o.ReadOnly {
		state.publishEdit(value, o.OnChange)
	}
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
	oledControl(tok, frame, true, frame.FocusWithin(), tok.Radius.Control)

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
		// Promote native text only when its change notice is delivered.
		// A late ancestor disable can discard the edit before that point.
		editText := state.inputText
		ed := ui.TextInputBase(c, &editText).
			Bind(&state.inputHandle).
			Grow(1).MinWidth(0).Height(controlH-2).
			Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).
			TextColor(tok.Text.Primary).
			Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).
			SelectionColor(tok.Selection.TextSurface).
			Padding(0, 6, 0, 0).
			Disabled(o.Disabled).ReadOnly(o.ReadOnly).Invalid(isInvalid).
			FocusRing(false).
			Role(ui.RoleComboBox).
			AutoComplete(ui.AutoCompleteList).
			Expanded(state.popupOpen).
			Label(label)
		if frame.IsDisabled() {
			ed.TextColor(tok.Disabled.Text)
		}
		state.applyPendingSelection(ed)
		editorFocused = ed.Focused()
		composing = ed.Composing()
		selStart, selEnd := ed.TextSelection()
		if o.ReadOnly {
			state.compositionEnter = noEnter
			state.pendingTab = directoryShortcut{}
		} else {
			sess.applyPendingTab(ed, &editText, state, inputOpts)
			bindEditorKeys(ed, &state.compositionEnter, &state.popupOpen, func(k ui.TextKey) bool {
				return sess.handleTextKey(k, state, inputOpts, selStart, selEnd, true)
			}, func() {
				if *value == state.externalValue {
					sess.submit(state, inputOpts, true)
				}
			}, func(allowDrill bool) {
				if *value == state.externalValue && !ed.IsDisabled() && !clipped(ed) {
					state.inputText = editText
					sess.resolveEditorEdit(ed, state, inputOpts, true, allowDrill)
					state.publishEdit(value, o.OnChange)
				}
			})
		}

		// Compact inline status indicator inside the field when creating or missing.
		if !frame.IsDisabled() && *value != "" {
			if sess.target.willCreate {
				c.Key("create-pill")
				ui.Row(c).Shrink(0).Height(20).Padding(0, 6).MarginEnd(4).AlignItems(ui.Center).Gap(3).
					Radius(tok.Radius.Small).
					Background(neutralFace(tok, tok.Status.Info.Surface)).
					Border(theme.BorderWidthBase, tok.Status.Info.Border).
					Tooltip(i18n.Text(c, "pathPickerWillCreateHint", nil)).
					Children(func() {
						ui.Icon(c, icons.Plus()).Size(10, 10).TextColor(tok.Status.Info.Mark).AccessHidden(true)
						ui.Text(c, i18n.Text(c, "pathPickerCreateConfirm", nil)).
							FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tok.Status.Info.Text).SingleLine()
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
				Radius(theme.NestedRadius(tok.Radius.Control, 1)).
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
			oledControl(tok, btn, false, state.dialogOpen, tok.Radius.Small)
			btn.Children(func() {
				ui.Icon(c, icons.FolderOpen()).Size(14, 14).TextColor(ink).Shrink(0).AccessHidden(true)
				if !o.Compact {
					ui.Text(c, browseLabel).FontSize(tok.Typography.Caption).FontWeight(500).
						TextColor(ink).SingleLine().AccessHidden(true)
				}
			})
			onVisibleClick(btn, state.OpenDialog)
		}
		state.renderBrowseDialog(c, frame, *value, o, sess.style, inputOpts.OnConfirm)
	})

	if !frame.IsDisabled() && frame.FocusWithin() && tok.Mode != theme.AppearanceBlack {
		tok.ApplyFocusRing(frame.ZIndex(1), isInvalid)
	}

	// Reconcile completion popover open/dismiss lifecycle.
	canOpenPopup := !o.Disabled && !o.ReadOnly && !state.dialogOpen && (!composing || state.popupOpen) && editorFocused && frame.InView()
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
		renderPathCompletionPopover(c, frame, state, o.MaxSuggestions, inputOpts, tok, &sess, reduced, highContrast)
	}

	return frame
}
