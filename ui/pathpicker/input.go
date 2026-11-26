package pathpicker

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathInput renders a single-line form path input with an anchored
// Composer-style completion popover and a joined trailing browse trigger that
// opens [PathPickerDialog].
//
// Bind value to a caller-owned *string and retain state on the window model.
// Key before calling. Returned element is the build-scoped outer input frame.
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
		if *value != "" {
			style := pathcore.ResolveStyle(o.PathStyle.toCore(), *value, o.HomePath)
			parts := pathcore.SplitInput(*value, state.currentDir, style)
			if parts.Dir != "" {
				state.currentDir = parts.Dir
			}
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
		if o.OnChange != nil {
			o.OnChange(ev.Path)
		}
		if origConfirm != nil {
			origConfirm(ev)
		}
	}

	sess := prepareSession(state, inputOpts, true)

	// Propagate any text transformation performed during session prep (e.g. '/' drill-down) back to *value.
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
			if overlay.TextKeyComposing(k, composing) {
				state.compositionEnter = overlay.Preedit(composing).Enter(k)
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
				state.popupOpen = false
				state.popupWasOpen = false
				// Ensure dialog starts cleanly at the current browsed directory or typed path.
				if *value != "" {
					style := pathcore.ResolveStyle(o.PathStyle.toCore(), *value, o.HomePath)
					parts := pathcore.SplitInput(*value, state.currentDir, style)
					if parts.Dir != "" {
						state.currentDir = parts.Dir
					}
					state.inputText = *value
					state.lastInputText = *value
				}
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

	// Render Composer-style anchored completion popover.
	if state.popupOpen {
		renderPathCompletionPopover(c, frame, value, state, o, inputOpts, tok, &sess, reduced, highContrast)
	}

	// Render attached full PathPickerDialog when triggered from the trailing browse button.
	dialogOpts := DialogOptions{
		Options: inputOpts,
	}
	if o.DialogTitle != "" {
		dialogOpts.Title = o.DialogTitle
	}
	c.Key("browse-dialog")
	PathPickerDialog(c, &state.dialogOpen, state, dialogOpts)

	return frame
}

func renderPathCompletionPopover(
	c *ui.Context,
	anchor ui.Element,
	value *string,
	state *State,
	o InputOptions,
	inputOpts Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	highContrast bool,
) {
	popupAvailable := overlay.WatchAnchor(c, anchor, &state.popupOpen, nil)
	if popupAvailable == nil {
		return
	}

	maxVis := o.MaxSuggestions
	if maxVis <= 0 {
		maxVis = defaultMaxSuggest
	}
	estH := float32(42) + float32(maxVis)*34 + 34
	if estH > popoverMaxHeight {
		estH = popoverMaxHeight
	}

	popupW := anchor.Bounds().W
	if popupW < popoverMinWidth {
		winW, _ := c.Size()
		popupW = min(popoverMinWidth, max(0, winW-24))
	}

	c.Key(&state.popupOpen)
	panel := surface.PopoverWith(c, anchor, &state.popupOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAuto,
		Width:      popupW,
		MaxHeight:  estH,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			// Compact scope header inside popover: current directory + dotfiles indicator + key hint.
			c.Key("popup-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
				Padding(7, 10).
				BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
				Children(func() {
					ui.Icon(c, icons.FolderOpen()).Size(12.5, 12.5).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					displayDir := pathcore.CompactHome(sess.parts.Dir, o.HomePath, sess.style)
					ui.Text(c, displayDir).Font("monospace").FontSize(theme.FontMicro).FontWeight(600).
						TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Grow(1).Ellipsis("…")

					// Dotfiles quick toggle inside popover (unified icon + dot pill grammar).
					autoDot := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
					dotIcon := icons.EyeOff()
					dotTip := i18n.Text(c, "pathPickerShowHidden", nil)
					if state.showHidden {
						dotIcon = icons.Eye()
						dotTip = i18n.Text(c, "pathPickerHideHidden", nil)
					} else if autoDot {
						dotIcon = icons.Eye()
						dotTip = i18n.Text(c, "pathPickerHiddenAuto", nil)
					}
					c.Key("popup-dotfiles")
					dotBtn := ui.ButtonBase(c).Height(20).Padding(0, 6).Radius(theme.RadiusSmall).Shrink(0).
						AlignItems(ui.Center).Gap(3).
						Label(dotTip).Tooltip(dotTip).
						AccessSelected(state.showHidden).KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
					dotInk := tok.Text.Muted
					if state.showHidden {
						dotBtn.Background(neutralFace(tok, tok.Selection.Surface)).Border(theme.BorderWidthBase, tok.Selection.Border)
						dotInk = tok.Selection.Text
					} else if autoDot {
						dotBtn.Background(neutralFace(tok, tok.Status.Info.Surface)).Border(theme.BorderWidthBase, tok.Status.Info.Border)
						dotInk = tok.Status.Info.Text
					} else if dotBtn.Hovered() {
						dotBtn.Background(neutralFace(tok, tok.Surface.Hover)).Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
						dotInk = tok.Text.Primary
					} else {
						dotBtn.Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
					}
					oledControl(tok, dotBtn, true, state.showHidden || autoDot, theme.RadiusSmall)
					dotBtn.Children(func() {
						ui.Icon(c, dotIcon).Size(11, 11).TextColor(dotInk).Shrink(0).AccessHidden(true)
						ui.Text(c, ".").Font("monospace").FontSize(theme.FontMicro).FontWeight(700).
							TextColor(dotInk).SingleLine().AccessHidden(true)
					})
					dotBtn.OnClick(func() {
						if !popupAvailable() {
							return
						}
						state.showHidden = !state.showHidden
						state.inputHandle.Focus(c)
					})
				})

			// Quick-jump Favorites / Recent strip when query is empty and places exist.
			if sess.parts.Query == "" && (len(o.Favorites) > 0 || len(o.Recent) > 0) {
				renderPopoverQuickPlaces(c, value, state, o, tok, sess, popupAvailable, highContrast)
			}

			// Directory entry rows (reusing the exact shared viewport renderer).
			renderDirectoryViewport(c, state, inputOpts, tok, sess, reduced, true, popupAvailable, func(next string) {
				*value = next
				state.externalValue = next
				if o.OnChange != nil {
					o.OnChange(next)
				}
			})

			// Compact footer hint bar inside popover.
			c.Key("popup-footer")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).
				Padding(6, 10).
				BorderWidth(1, 0, 0, 0).BorderColor(dividerColor(tok, highContrast)).
				AccessHidden(true).Children(func() {
				legendPair(c, tok, []string{"Tab"}, i18n.Text(c, "pathPickerHintDrill", nil))
				legendPair(c, tok, []string{"⌫"}, i18n.Text(c, "pathPickerHintUp", nil))
				legendPair(c, tok, []string{"↵"}, i18n.Text(c, "pathPickerHintConfirm", nil))
			})
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RolePopup).Label(i18n.Text(c, "pathPickerPopupLabel", nil)).KeepFocus()
	}
}

func renderPopoverQuickPlaces(
	c *ui.Context,
	value *string,
	state *State,
	o InputOptions,
	tok theme.Tokens,
	sess *pickerSession,
	popupAvailable func() bool,
	highContrast bool,
) {
	type quickEntry struct {
		place Place
		isFav bool
	}
	var quick []quickEntry
	for _, f := range o.Favorites {
		quick = append(quick, quickEntry{f, true})
		if len(quick) >= 4 {
			break
		}
	}
	for _, r := range o.Recent {
		if len(quick) >= 6 {
			break
		}
		dup := false
		for _, q := range quick {
			if pathcore.EqualPath(q.place.Path, r.Path, sess.style) {
				dup = true
				break
			}
		}
		if !dup {
			quick = append(quick, quickEntry{r, false})
		}
	}
	if len(quick) == 0 {
		return
	}
	c.Key("popup-quick-places")
	ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Scrollbars(false).
		Padding(5, 8).BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
		Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				for i, q := range quick {
					place := q.place
					label := place.Label
					if label == "" {
						label = pathcore.BaseName(place.Path, sess.style)
					}
					c.Key(fmt.Sprintf("qp-%d-%s", i, place.Path))
					chip := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(theme.RadiusSmall).Shrink(0).
						AlignItems(ui.Center).Gap(4).Label(label).Tooltip(place.Path).
						KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
					if chip.Hovered() {
						chip.Background(neutralFace(tok, tok.Surface.Hover)).
							Border(theme.BorderWidthBase, tok.Border.Control)
					} else {
						chip.Background(neutralFace(tok, tok.Surface.Base)).
							Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
					}
					oledControl(tok, chip, true, false, theme.RadiusSmall)
					chip.Children(func() {
						glyph := icons.Clock()
						ink := tok.Text.Muted
						if q.isFav {
							glyph = icons.Star()
							ink = tok.Accent.Amber.Mark
						}
						if place.Icon != nil {
							glyph = place.Icon
						}
						ui.Icon(c, glyph).Size(11, 11).TextColor(ink).Shrink(0).AccessHidden(true)
						ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(500).
							TextColor(tok.Text.Secondary).SingleLine().AccessHidden(true)
					})
					chip.OnClick(func() {
						if !popupAvailable() {
							return
						}
						next := pathcore.WithTrailingSep(place.Path, sess.style)
						state.navigateTo(place.Path, sess.style, false, false, o.OnLoadDirectory)
						state.inputText = next
						state.lastInputText = next
						*value = next
						state.externalValue = next
						state.setCaretToEnd(next)
						if o.OnChange != nil {
							o.OnChange(next)
						}
						state.inputHandle.Focus(c)
					})
				}
			})
		})
}
