package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderOmnibar(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	autoFocus bool,
	reduced bool,
) {
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
	hasHome := o.HomePath != "" && !pathcore.EqualPath(sess.parts.Dir, o.HomePath, sess.style)

	c.Key("omnibar-row")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
		// Up to parent directory.
		c.Key("nav-up")
		up := button.IconButton(c, i18n.Text(c, "pathPickerUp", nil), icons.ArrowUp(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			Disabled:     o.Disabled || !canGoUp,
			ReduceMotion: reduced,
		}).Tooltip(i18n.Text(c, "pathPickerUp", nil))
		onVisibleClick(up, func() {
			if canGoUp {
				state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
				state.omnibarHandle.Focus(c)
			}
		})

		// Home shortcut when configured.
		if o.HomePath != "" {
			c.Key("nav-home")
			home := button.IconButton(c, i18n.Text(c, "pathPickerHome", nil), icons.Home(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     o.Disabled || !hasHome,
				ReduceMotion: reduced,
			}).Tooltip(i18n.Text(c, "pathPickerHome", nil))
			onVisibleClick(home, func() {
				state.navigateTo(o.HomePath, sess.style, true, false, o.OnLoadDirectory)
				state.omnibarHandle.Focus(c)
			})
		}

		// Editable path & filter omnibar frame.
		c.Key("omnibar-frame")
		frame := ui.Row(c).Grow(1).MinWidth(0).Height(theme.ControlHeightMedium).
			Padding(0, 6, 0, 10).AlignItems(ui.Center).Gap(8)
		tok.ApplyControl(frame)
		if sess.target.notFound {
			frame.BorderColor(tok.Status.Warning.Border)
		} else if sess.target.willCreate {
			frame.BorderColor(tok.Status.Info.Border)
		} else if highContrast {
			frame.BorderColor(tok.Border.Strong)
		}
		oledControl(tok, frame, true, frame.FocusWithin(), tok.Radius.Control)

		frame.Children(func() {
			leadIcon := icons.FolderOpen()
			leadColor := tok.Text.Muted
			if sess.target.willCreate {
				leadIcon = icons.FolderPlus()
				leadColor = tok.Status.Info.Mark
			} else if sess.target.notFound {
				leadIcon = icons.FolderX()
				leadColor = tok.Status.Warning.Mark
			} else if sess.parts.Query != "" {
				leadIcon = icons.Search()
				leadColor = tok.Selection.Mark
			}
			ui.Icon(c, leadIcon).Size(15, 15).TextColor(leadColor).Shrink(0).AccessHidden(true)

			placeholder := o.Placeholder
			if placeholder == "" {
				if o.Mode == ModeFile {
					placeholder = i18n.Text(c, "pathPickerInputPlaceholderFile", nil)
				} else {
					placeholder = i18n.Text(c, "pathPickerInputPlaceholderDir", nil)
				}
			}

			c.Key("omnibar-input")
			ed := ui.TextInputBase(c, &state.inputText).
				Bind(&state.omnibarHandle).
				Grow(1).MinWidth(0).Height(theme.ControlHeightMedium - 2).
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).
				TextColor(tok.Text.Primary).
				Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).
				SelectionColor(tok.Selection.TextSurface).
				Disabled(o.Disabled).
				FocusRing(false).
				Role(ui.RoleComboBox).
				AutoComplete(ui.AutoCompleteList).
				Label(placeholder)
			if autoFocus {
				ed.AutoFocus()
			}
			state.applyPendingSelection(ed)
			sess.applyPendingTab(ed, &state.inputText, state, o)
			selStart, selEnd := ed.TextSelection()
			bindEditorKeys(ed, &state.compositionEnter, nil, func(k ui.TextKey) bool {
				return sess.handleTextKey(k, state, o, selStart, selEnd, false)
			}, func() { sess.submit(state, o, false) }, func(allowDrill bool) {
				sess.resolveEditorEdit(ed, state, o, false, allowDrill)
			})

			// Quick clear filter button when a query tail is active.
			if sess.parts.Query != "" && !o.Disabled {
				c.Key("clear-filter")
				clearBtn := ui.ButtonBase(c).Size(22, 22).Radius(tok.Radius.Small).Shrink(0).
					AlignItems(ui.Center).Justify(ui.Center).
					Label(i18n.Text(c, "pathPickerClearFilter", nil)).
					Tooltip(i18n.Text(c, "pathPickerClearFilter", nil)).
					KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
				if clearBtn.Hovered() {
					clearBtn.Background(neutralFace(tok, tok.Surface.Hover))
				}
				oledControl(tok, clearBtn, false, false, tok.Radius.Small)
				clearBtn.Children(func() {
					ui.Icon(c, icons.X()).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
				})
				onVisibleClick(clearBtn, func() {
					next := pathcore.WithTrailingSep(sess.parts.Dir, sess.style)
					state.relativeBaseDir = ""
					state.inputText = next
					state.lastInputText = next
					state.activeRowPath = ""
					state.activeRowManual = false
					state.setCaretToEnd(next)
					state.omnibarHandle.Focus(c)
				})
			}
		})
		if !o.Disabled && frame.FocusWithin() && tok.Mode != theme.AppearanceBlack {
			tok.ApplyFocusRing(frame.ZIndex(1), sess.target.notFound)
		}
	})
}

func renderBreadcrumbAndTools(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	showTrailingHelp bool,
) {
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	segs := pathcore.Breadcrumbs(sess.parts.Dir, o.HomePath, sess.style)
	autoRevealed := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)

	c.Key("breadcrumb-toolbar")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(4, 0, 2, 0).Children(func() {
		// Horizontal scrollable interactive breadcrumb trail.
		c.Key("breadcrumb-scroll")
		sc := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Scrollbars(false).TrackScroll(&state.crumbScroll)
		sc.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(2).
				Role(ui.RoleNavigation).Label(i18n.Text(c, "pathPickerBreadcrumbLabel", nil)).Children(func() {
				// Fold very deep paths (> 5 segments) keeping root/home + last 3 segments.
				display := segs
				folded := false
				if len(segs) > 5 {
					display = append([]pathcore.Segment{segs[0]}, segs[len(segs)-3:]...)
					folded = true
				}
				for i, seg := range display {
					segCopy := seg
					isLast := i == len(display)-1
					if i > 0 {
						ui.Icon(c, forwardChevron(c.Direction())).Size(11, 11).
							TextColor(tok.Text.Tertiary).Shrink(0).AccessHidden(true)
					}
					if folded && i == 1 {
						c.Key("crumb-ellipsis")
						parentTarget := segs[len(segs)-4].Path
						elBtn := ui.ButtonBase(c).Height(22).Padding(0, 5).Radius(tok.Radius.Small).
							AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
							Label("…").Tooltip(parentTarget).Disabled(o.Disabled).
							KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
						if elBtn.Hovered() {
							elBtn.Background(neutralFace(tok, tok.Surface.Hover))
						}
						oledControl(tok, elBtn, false, false, tok.Radius.Small)
						elBtn.Children(func() {
							ui.Icon(c, icons.Ellipsis()).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
						})
						onVisibleClick(elBtn, func() {
							state.navigateTo(parentTarget, sess.style, true, false, o.OnLoadDirectory)
							state.omnibarHandle.Focus(c)
						})
						ui.Icon(c, forwardChevron(c.Direction())).Size(11, 11).
							TextColor(tok.Text.Tertiary).Shrink(0).AccessHidden(true)
					}

					c.Key(placeKey{"crumb", i, segCopy.Path})
					btn := ui.ButtonBase(c).Height(22).Padding(0, 6).Radius(tok.Radius.Small).
						AlignItems(ui.Center).Gap(4).Shrink(0).
						Label(segCopy.Label).Tooltip(segCopy.Path).
						Disabled(o.Disabled || isLast).DimDisabled(false).
						KeepFocus().TabStop(false)
					if !isLast && !o.Disabled {
						btn.Cursor(ui.CursorPointer)
						if btn.Pressed() {
							btn.Background(neutralFace(tok, tok.Surface.Pressed))
						} else if btn.Hovered() {
							btn.Background(neutralFace(tok, tok.Surface.Hover))
						}
					}
					if isLast {
						btn.Current(ui.CurrentPage)
					}
					oledControl(tok, btn, false, false, tok.Radius.Small)
					btn.Children(func() {
						ink := tok.Text.Secondary
						weight := 400
						if isLast {
							ink = tok.Text.Primary
							weight = 600
						} else if btn.Hovered() {
							ink = tok.Text.Primary
						}
						if segCopy.IsHome {
							ui.Icon(c, icons.Home()).Size(11.5, 11.5).TextColor(ink).Shrink(0).AccessHidden(true)
						}
						ui.Text(c, segCopy.Label).FontSize(tok.Typography.Caption).FontWeight(weight).
							TextColor(ink).SingleLine().AccessHidden(true)
					})
					if !isLast {
						onVisibleClick(btn, func() {
							state.navigateTo(segCopy.Path, sess.style, true, false, o.OnLoadDirectory)
							state.omnibarHandle.Focus(c)
						})
					}
				}
			})
		})

		// Trailing compact tool pills: Dotfiles toggle, New Folder, Refresh.
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
			// Dotfiles visibility toggle.
			c.Key("toggle-hidden")
			hBtn := renderDotfilesToggle(c, state, tok, autoRevealed, highContrast, o.Disabled, false)
			onVisibleClick(hBtn, func() {
				state.showHidden = !state.showHidden
			})

			// Explicit "New Folder" button (present under CreateExplicit and CreateAuto;
			// omitted completely under CreateForbidden).
			if o.CreatePolicy != CreateForbidden {
				canNew := !o.Disabled && state.status == LoadReady && o.OnCreateDirectory != nil
				c.Key("new-folder")
				nfBtn := ui.ButtonBase(c).Height(24).Padding(0, 8).Radius(tok.Radius.Control).Shrink(0).
					AlignItems(ui.Center).Gap(5).
					Label(i18n.Text(c, "pathPickerNewFolder", nil)).
					Tooltip(i18n.Text(c, "pathPickerNewFolder", nil)).
					Disabled(!canNew).KeepFocus().TabStop(false)
				if canNew {
					nfBtn.Cursor(ui.CursorPointer)
				}
				nfInk := tok.Text.Secondary
				if !canNew {
					nfInk = tok.Disabled.Text
				}
				if state.creatingOpen {
					nfBtn.Background(neutralFace(tok, tok.Selection.Surface)).
						Border(theme.BorderWidthBase, tok.Selection.Border)
					nfInk = tok.Selection.Text
				} else if canNew && nfBtn.Hovered() {
					nfBtn.Background(neutralFace(tok, tok.Surface.Hover)).
						Border(theme.BorderWidthBase, tok.Border.Control)
					nfInk = tok.Text.Primary
				} else {
					nfBtn.Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
				}
				oledControl(tok, nfBtn, true, state.creatingOpen, tok.Radius.Control)
				nfBtn.Children(func() {
					ui.Icon(c, icons.FolderPlus()).Size(12.5, 12.5).TextColor(nfInk).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "pathPickerNewFolder", nil)).
						FontSize(tok.Typography.Caption).FontWeight(500).TextColor(nfInk).SingleLine().AccessHidden(true)
				})
				onVisibleClick(nfBtn, func() {
					if state.creatingOpen {
						state.CancelCreateFolder()
						state.omnibarHandle.Focus(c)
					} else {
						state.BeginCreateFolder("")
					}
				})
			}

			// Refresh button when host provides a loader.
			if o.OnLoadDirectory != nil {
				c.Key("refresh-dir")
				refresh := button.IconButton(c, i18n.Text(c, "pathPickerRefresh", nil), icons.RefreshCw(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     o.Disabled || state.status == LoadLoading,
					ReduceMotion: reduced,
				}).Size(24, 24).Tooltip(i18n.Text(c, "pathPickerRefresh", nil))
				onVisibleClick(refresh, func() {
					state.requestDirectory(sess.parts.Dir, sess.style, state.showHidden, true, o.OnLoadDirectory)
				})
			}

			// Fallback help button placement when Browser omits the title row.
			if showTrailingHelp {
				renderPathPickerHelpTip(c, state, o, reduced, 24, helptip.TriggerClick, helptip.PlacementBelowEnd)
			}
		})
	})
}

func renderPathPickerHelpTip(
	c *ui.Context,
	state *State,
	o Options,
	reduced bool,
	triggerSize float32,
	trigger helptip.TriggerMode,
	placement helptip.Placement,
) ui.Element {
	state.ensureHelpContent(c)
	var openBinding *bool
	if trigger == helptip.TriggerClick {
		openBinding = &state.helpOpen
	}
	c.Key("pathpicker-help")
	return helptip.HelpTip(c, helptip.Options{
		Variant:      helptip.VariantHelp,
		Trigger:      trigger,
		Placement:    placement,
		Label:        state.helpTitle,
		Tooltip:      state.helpTitle,
		Title:        state.helpTitle,
		Markdown:     state.helpSummary,
		TriggerSize:  triggerSize,
		Width:        268,
		KeepFocus:    true,
		Open:         openBinding,
		Sections:     state.helpSections,
		Appearance:   o.Appearance,
		Disabled:     o.Disabled || (trigger == helptip.TriggerHover && state.keyboardHelpOpen),
		ReduceMotion: reduced,
		OnOpenChange: func(open bool) {
			if trigger == helptip.TriggerHover && state.keyboardHelpOpen {
				return
			}
			state.helpOpen = open
		},
	})
}

func renderDotfilesToggle(c *ui.Context, state *State, tok theme.Tokens, autoRevealed, highContrast, disabled, compact bool) ui.Element {
	height, pad, radius, gap, iconSize, fontSize := float32(24), float32(7), tok.Radius.Control, float32(4), float32(12), tok.Typography.Caption
	if compact {
		height, pad, radius, gap, iconSize, fontSize = 20, 6, tok.Radius.Small, 3, 11, tok.Typography.Micro
	}
	hiddenActive := state.showHidden || autoRevealed
	hiddenIcon := icons.EyeOff()
	hiddenTip := i18n.Text(c, "pathPickerShowHidden", nil)
	if state.showHidden {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.Text(c, "pathPickerHideHidden", nil)
	} else if autoRevealed {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.Text(c, "pathPickerHiddenAuto", nil)
	}
	hBtn := ui.ButtonBase(c).Height(height).Padding(0, pad).Radius(radius).Shrink(0).
		AlignItems(ui.Center).Gap(gap).
		Label(hiddenTip).Tooltip(hiddenTip).
		AccessSelected(state.showHidden).Disabled(disabled).
		KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
	hInk := tok.Text.Muted
	switch {
	case state.showHidden:
		hBtn.Background(neutralFace(tok, tok.Selection.Surface)).
			Border(theme.BorderWidthBase, tok.Selection.Border)
		hInk = tok.Selection.Text
	case autoRevealed:
		hBtn.Background(neutralFace(tok, tok.Status.Info.Surface)).
			Border(theme.BorderWidthBase, tok.Status.Info.Border)
		hInk = tok.Status.Info.Text
	case hBtn.Hovered():
		hBtn.Background(neutralFace(tok, tok.Surface.Hover)).
			Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
		hInk = tok.Text.Primary
	default:
		hBtn.Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
	}
	oledControl(tok, hBtn, true, hiddenActive, radius)
	hBtn.Children(func() {
		ui.Icon(c, hiddenIcon).Size(iconSize, iconSize).TextColor(hInk).Shrink(0).AccessHidden(true)
		ui.Text(c, ".").Font(tok.Typography.MonoFont).FontSize(fontSize).FontWeight(700).
			TextColor(hInk).SingleLine().AccessHidden(true)
	})
	return hBtn
}
