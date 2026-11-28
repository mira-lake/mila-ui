package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Browser renders the complete interactive directory and file browser surface
// inline inside the current layout. Retain state on the window model and key
// before calling. Use [PathPickerDialog] to present the same browser inside a
// native modal dialog.
func Browser(c *ui.Context, state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return renderBrowserSurface(c, state, o, false, false, nil)
}

func renderBrowserSurface(
	c *ui.Context,
	state *State,
	o Options,
	inDialog bool,
	autoFocusOmnibar bool,
	onDismiss func(),
) ui.Element {
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	winW, _ := c.Size()
	width := o.Width
	if width > 0 {
		width = finitePositive(width, defaultDialogWidth)
	}
	effectiveW := winW
	if width > 0 && (effectiveW <= 0 || width < effectiveW) {
		effectiveW = width
	}
	narrow := effectiveW > 0 && effectiveW < narrowBreakpoint

	height := finitePositive(o.Height, defaultBrowserHeight)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	root.Disabled(o.Disabled || c.WindowHidden() || clipped(root)).DimDisabled(false)
	if inDialog {
		root.Grow(1).MinHeight(0)
	} else {
		root.Height(height).Clip()
		if width > 0 {
			root.MaxWidth(width)
		}
		mount.Bind(c, root, "browser-owner", state, (*State).dismissTransient)
		if state.creatingOpen || state.createPending || state.helpOpen || state.dialogOpen {
			overlay.WatchAnchor(c, root, nil, state.dismissTransient)
		}
		tok.ApplyPanel(root)
		if highContrast && tok.Mode != theme.AppearanceBlack {
			root.BorderColor(tok.Border.Base)
		}
	}

	o.Disabled = root.IsDisabled()
	sess := prepareSession(state, o, false)
	root.Children(func() {
		// 1. Header zone: Title + optional read-only ContextSubtitle + Omnibar + Breadcrumb ribbon.
		c.Key("browser-header")
		headerBg := neutralFace(tok, tok.Surface.Subtle)
		if inDialog && tok.Mode != theme.AppearanceBlack {
			headerBg = tok.Surface.Overlay
		}
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
			Padding(12, 14, 8, 14).Gap(8).
			Background(headerBg).
			BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
			Children(func() {
				hasTitleRow := renderBrowserTitleRow(c, state, o, tok, inDialog, reduced, onDismiss)
				renderOmnibar(c, state, o, tok, &sess, autoFocusOmnibar, reduced)
				renderBreadcrumbAndTools(c, state, o, tok, &sess, reduced, !hasTitleRow)
			})

		// 2. Narrow places strip when viewport cannot accommodate a side rail.
		if narrow && hasPlaces(o) {
			renderPlacesStrip(c, state, o, tok, &sess, highContrast)
		}

		// 3. Main split body: quiet Places Rail (desktop) + breathable Entry List.
		c.Key("browser-body")
		ui.Row(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Gap(0).Children(func() {
			if !narrow && hasPlaces(o) {
				renderPlacesRail(c, state, o, tok, &sess, highContrast)
			}
			renderDirectoryViewport(c, state, o, tok, &sess, reduced, false, 0, nil)
		})

		// 4. Footer commit bar (always present in Dialog; shown by default in Browser unless HideFooter).
		if inDialog || !o.HideFooter {
			renderFooterBar(c, state, o, tok, &sess, inDialog, reduced, highContrast, onDismiss)
		}
	})

	return root
}

func renderBrowserTitleRow(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	inDialog bool,
	reduced bool,
	onDismiss func(),
) bool {
	title := o.Title
	if title == "" && inDialog {
		if o.Mode == ModeFile {
			title = i18n.Text(c, "pathPickerTitleFile", nil)
		} else {
			title = i18n.Text(c, "pathPickerTitleDir", nil)
		}
	}
	if title == "" && o.ContextSubtitle == "" && !inDialog {
		return false
	}
	c.Key("title-row")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(theme.FontSubheading).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
		}
		if o.ContextSubtitle != "" {
			c.Key("context-subtitle")
			ui.Row(c).Shrink(1).MinWidth(0).Height(22).Padding(0, 8).AlignItems(ui.Center).
				Radius(theme.RadiusPill).
				Background(neutralFace(tok, tok.Surface.Base)).
				Border(theme.BorderWidthBase, tok.Border.Subtle).
				Children(func() {
					ui.Text(c, o.ContextSubtitle).FontSize(theme.FontMicro).FontWeight(500).
						TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
				})
		}
		ui.Spacer(c).MinWidth(4)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
			renderPathPickerHelpTip(c, state, o, reduced, 26, helptip.TriggerClick, helptip.PlacementBelowEnd)
			if inDialog && onDismiss != nil {
				c.Key("dialog-close")
				closeButton := button.IconButton(c, i18n.Text(c, "dialogClose", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: reduced,
				}).Size(26, 26)
				onVisibleClick(closeButton, onDismiss)
			}
		})
	})
	return true
}

func renderDirectoryViewport(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	compact bool,
	compactMaxHeight float32,
	popupAvailable func() bool,
) {
	virtualize := state.status == LoadReady && len(sess.items) > virtualRowThreshold
	scroll := &state.listScroll
	vpHeight := &state.viewportHeight
	rowH := entryRowHeight
	defaultVpH := float32(360)
	if compact {
		scroll = &state.popupScroll
		vpHeight = &state.popupViewportHeight
		rowH = compactRowHeight
		defaultVpH = 220
		if compactMaxHeight > 0 {
			defaultVpH = compactMaxHeight
		}
	}

	c.Key("entry-viewport")
	var container ui.Element
	if compact {
		if virtualize {
			maxH := compactMaxHeight
			if maxH <= 0 {
				maxH = defaultVpH
			}
			container = ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(maxH).TrackScroll(scroll).
				Padding(4, 6, 6, 6).Gap(entryRowGap).
				Role(ui.RoleListBox).Label(sess.parts.Dir)
		} else {
			// surface.PopoverWith already owns the scrolling host container for small lists.
			container = ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6, 6, 6).Gap(entryRowGap).
				Role(ui.RoleListBox).Label(sess.parts.Dir)
		}
	} else {
		container = ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0).TrackScroll(scroll).
			Padding(6, 8).Gap(entryRowGap).
			Role(ui.RoleListBox).Label(sess.parts.Dir)
	}

	if bh := container.Bounds().H; bh > 0 {
		*vpHeight = bh
	}

	focusBack := func() {
		if compact {
			state.inputHandle.Focus(c)
		} else {
			state.omnibarHandle.Focus(c)
		}
	}
	showStatus := func(spec statusCardSpec) {
		renderStatusCard(c, tok, spec, reduced, compact, popupAvailable)
	}

	container.Children(func() {
		// Inline folder creation row sits right at the top of the directory listing.
		if !compact && state.creatingOpen && o.CreatePolicy != CreateForbidden {
			renderInlineCreateRow(c, state, o, tok, sess.style, reduced, focusBack)
		}

		// Handle non-ready async directory states first.
		switch state.status {
		case LoadLoading:
			renderLoadingSkeleton(c, tok, reduced, compact)
			return
		case LoadPermissionDenied:
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
			detail := state.errorMessage
			if detail == "" {
				detail = i18n.Text(c, "pathPickerPermissionHint", nil)
			}
			spec := statusCardSpec{
				icon:        icons.Lock(),
				tone:        tok.Status.Danger,
				title:       i18n.Text(c, "pathPickerPermissionDenied", nil),
				detail:      detail,
				pathPreview: sess.parts.Dir,
			}
			if canGoUp {
				spec.primaryLabel = i18n.Text(c, "pathPickerGoParent", nil)
				spec.primaryAction = func() {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
					focusBack()
				}
			}
			if o.OnLoadDirectory != nil {
				spec.secondLabel = i18n.Text(c, "pathPickerRetry", nil)
				spec.secondAction = func() {
					state.requestDirectory(sess.parts.Dir, sess.style, state.showHidden, true, o.OnLoadDirectory)
					focusBack()
				}
			}
			showStatus(spec)
			return
		case LoadNotFound:
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
			baseName := pathcore.BaseName(sess.parts.Dir, sess.style)
			canExplicitCreate := o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit &&
				!o.Disabled && o.OnCreateDirectory != nil && canGoUp &&
				pathcore.ValidateEntryName(baseName, nil, sess.style) == pathcore.NameOK
			spec := statusCardSpec{
				icon:        icons.FolderX(),
				tone:        tok.Status.Warning,
				title:       i18n.Text(c, "pathPickerNotFound", nil),
				detail:      i18n.Text(c, "pathPickerNotFoundHint", nil),
				pathPreview: sess.parts.FullTarget,
			}
			if state.errorMessage != "" {
				spec.detail = state.errorMessage
			}
			switch {
			case o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto:
				spec.icon = icons.FolderPlus()
				spec.tone = tok.Status.Info
				spec.detail = i18n.Text(c, "pathPickerWillCreateHint", nil)
				if canGoUp {
					spec.primaryLabel = i18n.Text(c, "pathPickerGoParent", nil)
					spec.primaryAction = func() {
						state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
						focusBack()
					}
				}
			case canExplicitCreate:
				spec.detail = i18n.Text(c, "pathPickerCreateExplicitHint", nil)
				spec.errorText = state.createError
				spec.primaryLabel = i18n.Text(c, "pathPickerCreateInlineAction", map[string]any{"name": baseName})
				spec.primaryBusy = state.createPending
				spec.primaryDisabled = state.createPending
				spec.primaryAction = func() {
					if state.createPending {
						return
					}
					state.submitCreate(parentPath, baseName, sess.parts.Dir, sess.style, o.OnCreateDirectory)
					focusBack()
				}
				spec.secondLabel = i18n.Text(c, "pathPickerGoParent", nil)
				spec.secondAction = func() {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
					focusBack()
				}
			default:
				if state.errorMessage == "" && canGoUp {
					spec.detail = i18n.Text(c, "pathPickerNotFoundExistingHint", nil)
				}
				if canGoUp {
					spec.primaryLabel = i18n.Text(c, "pathPickerGoParent", nil)
					spec.primaryAction = func() {
						state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
						focusBack()
					}
				}
			}
			showStatus(spec)
			return
		case LoadError:
			detail := state.errorMessage
			if detail == "" {
				detail = i18n.Text(c, "pathPickerLoadFailed", nil)
			}
			spec := statusCardSpec{
				icon:        icons.CircleAlert(),
				tone:        tok.Status.Danger,
				title:       i18n.Text(c, "pathPickerLoadFailed", nil),
				detail:      detail,
				pathPreview: sess.parts.Dir,
			}
			if o.OnLoadDirectory != nil {
				spec.primaryLabel = i18n.Text(c, "pathPickerRetry", nil)
				spec.primaryAction = func() {
					state.requestDirectory(sess.parts.Dir, sess.style, state.showHidden, true, o.OnLoadDirectory)
					focusBack()
				}
			}
			showStatus(spec)
			return
		}

		// Ready state with zero matching entries.
		if len(sess.items) == 0 {
			if sess.parts.Query != "" {
				showStatus(noMatchStatus(c, state, o, tok, sess, compact, focusBack))
			} else {
				showStatus(emptyDirectoryStatus(c, state, o, tok, sess, compact, focusBack))
			}
			return
		}

		// Render matched rows (virtualized window when entry count exceeds threshold).
		acts := rowActions{
			available: popupAvailable,
			onSelect: func(item rankedItem) {
				if compact {
					// In PathInput's completion popover, clicking an item directly
					// commits directories (in ModeDirectory) or files (in ModeFile),
					// and drills into folders in ModeFile; Tab or the trailing
					// chevron drills into folders while keeping completion open.
					if o.Mode == ModeFile && item.entry.IsDir {
						state.navigateTo(item.entry.Path, sess.style, true, false, o.OnLoadDirectory)
						focusBack()
						return
					}
					confirmItem(state, o, sess.style, item.entry.Path, item.entry.IsDir, false, true)
					focusBack()
					return
				}
				state.activeRowPath = item.entry.Path
				state.activeRowManual = true
				focusBack()
			},
			onDrill: func(item rankedItem) {
				state.navigateTo(item.entry.Path, sess.style, true, false, o.OnLoadDirectory)
				focusBack()
			},
			onConfirm: func(item rankedItem) {
				confirmItem(state, o, sess.style, item.entry.Path, item.entry.IsDir, false, compact)
			},
			onFavorite: func(item rankedItem) {
				if o.OnToggleFavorite != nil {
					o.OnToggleFavorite(item.entry.Path, !item.favorite)
				}
			},
		}

		startIdx, endIdx := 0, len(sess.items)
		pitch := rowH + entryRowGap
		if virtualize {
			visH := *vpHeight
			if visH <= 0 {
				visH = defaultVpH
			}
			innerH := max(pitch, visH-12)
			if state.scrollToActive && sess.activeIdx >= 0 {
				rowTop := float32(sess.activeIdx) * pitch
				rowBot := rowTop + rowH
				if rowTop < scroll.Y {
					scroll.Y = rowTop
				} else if rowBot > scroll.Y+innerH {
					scroll.Y = max(0, rowBot-innerH)
				}
			}
			firstVis := max(0, int(scroll.Y/pitch))
			visCount := int(visH/pitch) + 2
			startIdx = max(0, firstVis-virtualOverscan)
			endIdx = min(len(sess.items), firstVis+visCount+virtualOverscan)

			if startIdx > 0 {
				topH := float32(startIdx)*pitch - entryRowGap
				if topH > 0 {
					c.Key("virt-top")
					ui.Box(c).FillWidth().Height(topH).Shrink(0).AccessHidden(true)
				}
			}
		}

		var hoveredPath string
		for i := startIdx; i < endIdx; i++ {
			item := sess.items[i]
			isActive := i == sess.activeIdx
			if renderEntryRow(c, state, o, tok, item, isActive, compact, acts) {
				hoveredPath = item.entry.Path
				if compact && hoveredPath != state.lastHoverPath && !isActive {
					state.activeRowPath = hoveredPath
					state.activeRowManual = true
				}
			}
		}

		if virtualize && endIdx < len(sess.items) {
			rem := len(sess.items) - endIdx
			botH := float32(rem)*pitch - entryRowGap
			if botH > 0 {
				c.Key("virt-bottom")
				ui.Box(c).FillWidth().Height(botH).Shrink(0).AccessHidden(true)
			}
		}

		state.lastHoverPath = hoveredPath
		state.scrollToActive = false
	})
}

func noMatchStatus(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	compact bool,
	focusBack func(),
) statusCardSpec {
	query := strings.TrimSpace(sess.parts.Query)
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && sess.target.willCreate {
		spec := statusCardSpec{
			icon:        icons.FolderPlus(),
			tone:        tok.Status.Info,
			title:       i18n.Text(c, "pathPickerNotFound", nil),
			detail:      i18n.Text(c, "pathPickerWillCreateHint", nil),
			pathPreview: sess.target.path,
		}
		if compact {
			spec.primaryLabel = i18n.Text(c, "pathPickerCreateAndSelect", map[string]any{"name": sess.target.name})
			spec.primaryAction = func() {
				confirmItem(state, o, sess.style, sess.target.path, true, true, true)
			}
		}
		return spec
	}

	spec := statusCardSpec{
		icon:        icons.FolderX(),
		tone:        tok.Status.Warning,
		title:       i18n.Text(c, "pathPickerNotFound", nil),
		detail:      i18n.Text(c, "pathPickerEmptyFiltered", map[string]any{"query": query}),
		pathPreview: sess.parts.FullTarget,
	}
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit {
		if !compact && !o.Disabled && o.OnCreateDirectory != nil && pathcore.ValidateEntryName(query, state.entryNames, sess.style) == pathcore.NameOK {
			spec.detail = i18n.Text(c, "pathPickerCreateExplicitHint", nil)
			spec.primaryLabel = i18n.Text(c, "pathPickerCreateInlineAction", map[string]any{"name": query})
			spec.primaryAction = func() {
				state.BeginCreateFolder(query)
			}
		}
	}
	if spec.secondAction == nil {
		spec.secondLabel = i18n.Text(c, "pathPickerClearFilter", nil)
		spec.secondAction = func() {
			next := pathcore.WithTrailingSep(sess.parts.Dir, sess.style)
			state.relativeBaseDir = ""
			state.inputText = next
			state.lastInputText = next
			state.setCaretToEnd(next)
			focusBack()
		}
	}
	return spec
}

func emptyDirectoryStatus(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	compact bool,
	focusBack func(),
) statusCardSpec {
	spec := statusCardSpec{
		icon:  icons.FolderOpen(),
		tone:  tok.Status.Neutral,
		title: i18n.Text(c, "pathPickerEmptyDir", nil),
	}
	if sess.hiddenCount > 0 {
		spec.detail = i18n.Text(c, "pathPickerEmptyHiddenHint", map[string]any{"count": sess.hiddenCount})
		spec.primaryLabel = i18n.Text(c, "pathPickerShowHidden", nil)
		spec.primaryAction = func() {
			state.showHidden = true
			focusBack()
		}
	} else if !compact && o.CreatePolicy != CreateForbidden && o.OnCreateDirectory != nil && !o.Disabled {
		spec.primaryLabel = i18n.Text(c, "pathPickerNewFolder", nil)
		spec.primaryAction = func() {
			state.BeginCreateFolder("")
		}
	}
	return spec
}

func renderFooterBar(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	inDialog bool,
	reduced bool,
	highContrast bool,
	onDismiss func(),
) {
	c.Key("browser-footer")
	footerBg := neutralFace(tok, tok.Surface.Subtle)
	ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
		Background(footerBg).
		BorderWidth(1, 0, 0, 0).BorderColor(dividerColor(tok, highContrast)).
		Padding(10, 14).Gap(8).Children(func() {
		// Resolved target readout on the left + Cancel & Primary CTA on the right.
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
			ui.Column(c).Grow(1).MinWidth(140).Gap(2).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					label := i18n.Text(c, "pathPickerTargetLabel", nil)
					ink := tok.Text.Muted
					if sess.target.willCreate {
						ink = tok.Status.Info.Text
						ui.Icon(c, icons.FolderPlus()).Size(12, 12).TextColor(tok.Status.Info.Mark).Shrink(0).AccessHidden(true)
					} else if sess.target.notFound {
						ink = tok.Status.Warning.Text
						ui.Icon(c, icons.TriangleAlert()).Size(12, 12).TextColor(tok.Status.Warning.Mark).Shrink(0).AccessHidden(true)
					}
					ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(600).TextColor(ink).SingleLine()

					if sess.target.willCreate {
						ui.Text(c, "· "+i18n.Text(c, "pathPickerWillCreateHint", nil)).
							FontSize(theme.FontMicro).TextColor(tok.Status.Info.Text).
							SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
					} else if sess.target.notFound {
						ui.Text(c, "· "+i18n.Text(c, "pathPickerNotFound", nil)).
							FontSize(theme.FontMicro).TextColor(tok.Status.Warning.Text).
							SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
					}
				})

				targetPath := sess.target.path
				if targetPath == "" {
					targetPath = sess.parts.FullTarget
				}
				pathInk := tok.Text.Primary
				if !sess.target.canConfirm {
					pathInk = tok.Text.Muted
				}
				ui.Text(c, targetPath).Font("monospace").FontSize(theme.FontCaption).FontWeight(500).
					TextColor(pathInk).SingleLine().MinWidth(0).Ellipsis("…")
			})

			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).Children(func() {
				if inDialog || o.OnCancel != nil {
					c.Key("footer-cancel")
					cancelButton := button.Button(c, i18n.Text(c, "pathPickerCancel", nil), button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							Disabled:     o.Disabled,
							ReduceMotion: reduced,
						},
					})
					onVisibleClick(cancelButton, func() {
						if onDismiss != nil {
							onDismiss()
						} else if o.OnCancel != nil {
							o.OnCancel()
						}
					})
				}

				confirmLabel := resolveConfirmButtonLabel(c, o, sess.target)
				c.Key("footer-confirm")
				confirmBtn := ui.ButtonBase(c).Height(theme.ControlHeightSmall).Padding(0, 12).
					Radius(theme.RadiusControl).AlignItems(ui.Center).Justify(ui.Center).Gap(6).
					Label(confirmLabel).Disabled(o.Disabled || !sess.target.canConfirm).Shrink(0)
				styleConfirmCTA(tok, confirmBtn, sess.target.willCreate, o.Disabled || !sess.target.canConfirm)
				confirmBtn.Children(func() {
					btnInk := tok.Action.OnPrimary
					if tok.Mode == theme.AppearanceBlack {
						btnInk = tok.Text.Primary
					}
					if o.Disabled || !sess.target.canConfirm {
						btnInk = tok.Disabled.Text
					}
					if sess.target.willCreate {
						ui.Icon(c, icons.FolderPlus()).Size(13.5, 13.5).TextColor(btnInk).Shrink(0).AccessHidden(true)
					} else {
						ui.Icon(c, icons.Check()).Size(13.5, 13.5).TextColor(btnInk).Shrink(0).AccessHidden(true)
					}
					c.Key("cta-swap")
					motion.TextSwap(c, confirmLabel, motion.TextSwapOptions{
						Duration:     theme.DurationFast,
						Shift:        5,
						Color:        btnInk,
						ReduceMotion: reduced,
						AccessHidden: true,
						Build: func(text string, color ui.Color, _ bool) ui.Element {
							return ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(600).
								TextColor(color).SingleLine()
						},
					})
				})
				onVisibleClick(confirmBtn, func() {
					if sess.target.canConfirm {
						confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, false)
					}
				})
			})
		})
	})
}

func styleConfirmCTA(tok theme.Tokens, btn ui.Element, willCreate, disabled bool) {
	if disabled {
		tok.ApplyDisabled(btn)
		btn.Cursor(ui.CursorDefault)
		return
	}
	btn.Cursor(ui.CursorPointer)
	if tok.Mode == theme.AppearanceBlack {
		edge := tok.Selection.Border
		if willCreate {
			edge = tok.Status.Info.Border
		}
		if btn.Pressed() {
			edge = tok.Text.Primary
		} else if btn.Hovered() {
			edge = tok.Border.Strong
		}
		btn.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, edge)
		return
	}
	if willCreate {
		fill := tok.Status.Info.Fill
		switch {
		case btn.Pressed():
			fill = tok.Status.Info.FillPressed
		case btn.Hovered():
			fill = tok.Status.Info.FillHover
		}
		btn.Background(fill).Border(theme.BorderWidthBase, fill)
		return
	}
	fill := tok.Action.Primary
	switch {
	case btn.Pressed():
		fill = tok.Action.PrimaryPressed
	case btn.Hovered():
		fill = tok.Action.PrimaryHover
	}
	btn.Background(fill).Border(theme.BorderWidthBase, fill)
}

func resolveConfirmButtonLabel(c *ui.Context, o Options, target resolvedTarget) string {
	name := truncateLabel(target.name, 22)
	if target.willCreate {
		if name != "" {
			return i18n.Text(c, "pathPickerCreateAndSelect", map[string]any{"name": name})
		}
		return i18n.Text(c, "pathPickerCreateAndSelectGeneric", nil)
	}
	if o.ConfirmLabel != "" {
		return o.ConfirmLabel
	}
	if name != "" {
		return i18n.Text(c, "pathPickerConfirmNamed", map[string]any{"name": name})
	}
	return i18n.Text(c, "pathPickerConfirmDir", nil)
}

func truncateLabel(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-1]) + "…"
}
