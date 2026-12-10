package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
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
		if sess.target.NotFound {
			frame.BorderColor(tok.Status.Warning.Border)
		} else if sess.target.WillCreate {
			frame.BorderColor(tok.Status.Info.Border)
		} else if highContrast {
			frame.BorderColor(tok.Border.Strong)
		}
		oledControl(tok, frame, true, frame.FocusWithin(), tok.Radius.Control)

		frame.Children(func() {
			leadIcon := icons.FolderOpen()
			leadColor := tok.Text.Muted
			if sess.target.WillCreate {
				leadIcon = icons.FolderPlus()
				leadColor = tok.Status.Info.Mark
			} else if sess.target.NotFound {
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
			ed := input.Input(c, &state.inputText, input.Options{
				Size: button.Medium, Appearance: input.Borderless, Label: placeholder, Placeholder: placeholder, Disabled: o.Disabled,
			}).Bind(&state.omnibarHandle).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).
				SelectionColor(tok.Selection.TextSurface).Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList)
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

			// Clear only the query tail. Escape belongs to the enclosing picker.
			if sess.parts.Query != "" && !o.Disabled {
				c.Key("clear-filter")
				clearBtn := button.IconButton(c, i18n.Text(c, "pathPickerClearFilter", nil), icons.X(), button.Style{
					Variant: button.Quiet, Size: button.Mini, ReduceMotion: reduced,
				}).KeepFocus().TabStop(false)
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
		if !o.Disabled && frame.FocusWithin() && !tok.Traits.StrokeElevation {
			tok.ApplyFocusRing(frame.ZIndex(1), sess.target.NotFound)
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
						elBtn := button.IconButton(c, "…", icons.Ellipsis(), button.Style{
							Variant: button.Quiet, Size: button.Compact, Disabled: o.Disabled, ReduceMotion: reduced,
						}).Tooltip(parentTarget).KeepFocus().TabStop(false)
						onVisibleClick(elBtn, func() {
							state.navigateTo(parentTarget, sess.style, true, false, o.OnLoadDirectory)
							state.omnibarHandle.Focus(c)
						})
						ui.Icon(c, forwardChevron(c.Direction())).Size(11, 11).
							TextColor(tok.Text.Tertiary).Shrink(0).AccessHidden(true)
					}

					c.Key(formatPlaceKey("crumb", i, segCopy.Path))
					var glyph *ui.SVG
					if segCopy.IsHome {
						glyph = icons.Home()
					}
					btn := button.Button(c, segCopy.Label, button.Options{Icon: glyph, Style: button.Style{
						Variant: button.Quiet, Size: button.Compact, Disabled: o.Disabled || isLast, ReduceMotion: reduced,
					}}).Tooltip(segCopy.Path).KeepFocus().TabStop(false)
					if isLast {
						btn.Current(ui.CurrentPage).TextColor(tok.Text.Primary).FontWeight(600)
					}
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
			hBtn := renderDotfilesToggle(c, state, tok, autoRevealed, reduced, o.Disabled, false)
			onVisibleClick(hBtn, func() {
				state.showHidden = !state.showHidden
			})

			// Explicit "New Folder" button (present under CreateExplicit and CreateAuto;
			// omitted completely under CreateForbidden).
			if o.CreatePolicy != CreateForbidden {
				canNew := !o.Disabled && state.dir.Status == pathcore.LoadReady && o.OnCreateDirectory != nil
				c.Key("new-folder")
				label := i18n.Text(c, "pathPickerNewFolder", nil)
				nfBtn := button.Button(c, label, button.Options{Icon: icons.FolderPlus(), Style: button.Style{
					Variant: button.Quiet, Size: button.Compact, Selected: state.create.Open, Disabled: !canNew, ReduceMotion: reduced,
				}}).Tooltip(label).KeepFocus().TabStop(false)
				onVisibleClick(nfBtn, func() {
					if state.create.Open {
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
					Disabled:     o.Disabled || state.dir.Status == pathcore.LoadLoading,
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
		Variant:     helptip.VariantHelp,
		Trigger:     trigger,
		Placement:   placement,
		Label:       state.helpTitle,
		Tooltip:     state.helpTitle,
		Title:       state.helpTitle,
		Markdown:    state.helpSummary,
		TriggerSize: triggerSize,
		Width:       268,
		KeepFocus:   true,
		Open:        openBinding,
		Sections:    state.helpSections,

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

func renderDotfilesToggle(c *ui.Context, state *State, tok theme.Tokens, autoRevealed, reduced, disabled, compact bool) ui.Element {
	size := button.Compact
	if compact {
		size = button.Mini
	}
	hiddenIcon := icons.EyeOff()
	hiddenTip := i18n.Text(c, "pathPickerShowHidden", nil)
	if state.showHidden {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.Text(c, "pathPickerHideHidden", nil)
	} else if autoRevealed {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.Text(c, "pathPickerHiddenAuto", nil)
	}
	hBtn := button.Button(c, ".", button.Options{Icon: hiddenIcon, Style: button.Style{
		Variant: button.Quiet, Size: size, Selected: state.showHidden, Disabled: disabled, ReduceMotion: reduced,
	}}).AccessSelected(state.showHidden).Label(hiddenTip).Tooltip(hiddenTip).KeepFocus().TabStop(false)
	if autoRevealed {
		hBtn.TextColor(tok.Status.Info.Text).Background(tok.Status.Info.Surface).BorderColor(tok.Status.Info.Border)
	}
	return hBtn
}
