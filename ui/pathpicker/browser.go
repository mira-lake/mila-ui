package pathpicker

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type resolvedTarget struct {
	path        string
	name        string
	isDir       bool
	canConfirm  bool
	willCreate  bool
	notFound    bool
	enterDrills bool
	drillPath   string
}

type pickerSession struct {
	style       pathcore.Style
	parts       pathcore.InputParts
	items       []rankedItem
	hiddenCount int
	activeIdx   int
	target      resolvedTarget
	buildText   string
}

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
	sess := prepareSession(state, o, false)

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

	var root ui.Element
	if inDialog {
		root = ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Gap(0).
			Disabled(o.Disabled).DimDisabled(false)
	} else {
		root = ui.Column(c).FillWidth().MinWidth(0).Height(height).Gap(0).
			Disabled(o.Disabled).DimDisabled(false).Clip()
		if width > 0 {
			root.MaxWidth(width)
		}
		tok.ApplyPanel(root)
		if highContrast && tok.Mode != theme.AppearanceBlack {
			root.BorderColor(tok.Border.Base)
		}
	}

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
				renderBrowserTitleRow(c, o, tok, inDialog, reduced, onDismiss)
				renderOmnibar(c, state, o, tok, &sess, autoFocusOmnibar, reduced, onDismiss)
				renderBreadcrumbAndTools(c, state, o, tok, &sess, reduced)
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
			renderDirectoryViewport(c, state, o, tok, &sess, reduced, false, nil, nil)
		})

		// 4. Footer commit bar (always present in Dialog; shown by default in Browser unless HideFooter).
		if inDialog || !o.HideFooter {
			renderFooterBar(c, state, o, tok, &sess, inDialog, narrow, reduced, highContrast, onDismiss)
		}
	})

	return root
}

func renderBrowserTitleRow(
	c *ui.Context,
	o Options,
	tok theme.Tokens,
	inDialog bool,
	reduced bool,
	onDismiss func(),
) {
	title := o.Title
	if title == "" && inDialog {
		if o.Mode == ModeFile {
			title = i18n.Text(c, "pathPickerTitleFile", nil)
		} else {
			title = i18n.Text(c, "pathPickerTitleDir", nil)
		}
	}
	if title == "" && o.ContextSubtitle == "" && !inDialog {
		return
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
		if inDialog && onDismiss != nil {
			c.Key("dialog-close")
			button.IconButton(c, i18n.Text(c, "dialogClose", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: reduced,
			}).Size(26, 26).OnClick(onDismiss)
		}
	})
}

func renderDirectoryViewport(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	compact bool,
	popupAvailable func() bool,
	onPathSync func(string),
) {
	c.Key("entry-viewport")
	var container ui.Element
	if compact {
		// surface.PopoverWith already owns the scrolling host container.
		container = ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6, 6, 6).Gap(2).
			Role(ui.RoleListBox).Label(sess.parts.Dir)
	} else {
		container = ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0).TrackScroll(&state.listScroll).
			Padding(6, 8).Gap(2).
			Role(ui.RoleListBox).Label(sess.parts.Dir)
	}

	focusBack := func() {
		if compact {
			state.inputHandle.Focus(c)
		} else {
			state.omnibarHandle.Focus(c)
		}
	}
	syncPath := func(next string) {
		if onPathSync != nil {
			onPathSync(next)
		}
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
					state.navigateTo(parentPath, sess.style, true, false, o.OnLoadDirectory)
					syncPath(state.inputText)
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
			renderStatusCard(c, tok, spec, reduced, compact)
			return
		case LoadNotFound:
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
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
			if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto {
				spec.icon = icons.FolderPlus()
				spec.tone = tok.Status.Info
				spec.detail = i18n.Text(c, "pathPickerWillCreateHint", nil)
			} else if o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit {
				spec.detail = i18n.Text(c, "pathPickerCreateExplicitHint", nil)
			}
			if canGoUp {
				spec.primaryLabel = i18n.Text(c, "pathPickerGoParent", nil)
				spec.primaryAction = func() {
					state.navigateTo(parentPath, sess.style, true, false, o.OnLoadDirectory)
					syncPath(state.inputText)
					focusBack()
				}
			}
			renderStatusCard(c, tok, spec, reduced, compact)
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
			renderStatusCard(c, tok, spec, reduced, compact)
			return
		}

		// Ready state with zero matching entries.
		if len(sess.items) == 0 {
			if sess.parts.Query != "" {
				renderNoMatchState(c, state, o, tok, sess, reduced, compact, focusBack, syncPath)
			} else {
				renderEmptyDirectoryState(c, state, o, tok, sess, reduced, compact, focusBack)
			}
			return
		}

		// Render matched rows.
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
						syncPath(state.inputText)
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
				syncPath(state.inputText)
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

		var hoveredPath string
		for i, item := range sess.items {
			isActive := i == sess.activeIdx
			if renderEntryRow(c, state, o, tok, item, isActive, compact, acts) {
				hoveredPath = item.entry.Path
				if compact && hoveredPath != state.lastHoverPath && !isActive {
					state.activeRowPath = hoveredPath
					state.activeRowManual = true
				}
			}
		}
		state.lastHoverPath = hoveredPath
		state.scrollToActive = false
	})
}

func renderNoMatchState(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	compact bool,
	focusBack func(),
	syncPath func(string),
) {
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
		renderStatusCard(c, tok, spec, reduced, compact)
		return
	}

	spec := statusCardSpec{
		icon:        icons.FolderX(),
		tone:        tok.Status.Warning,
		title:       i18n.Text(c, "pathPickerNotFound", nil),
		detail:      i18n.Text(c, "pathPickerEmptyFiltered", map[string]any{"query": query}),
		pathPreview: sess.parts.FullTarget,
	}
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit {
		spec.detail = i18n.Text(c, "pathPickerCreateExplicitHint", nil)
		if !compact && o.OnCreateDirectory != nil && pathcore.ValidateEntryName(query, state.existingEntryNames(), sess.style) == pathcore.NameOK {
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
			state.inputText = next
			state.lastInputText = next
			state.setCaretToEnd(next)
			syncPath(next)
			focusBack()
		}
	}
	renderStatusCard(c, tok, spec, reduced, compact)
}

func renderEmptyDirectoryState(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	compact bool,
	focusBack func(),
) {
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
	renderStatusCard(c, tok, spec, reduced, compact)
}

func renderFooterBar(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	inDialog bool,
	narrow bool,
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
		// Row 1: Resolved target readout on the left + Cancel & Primary CTA on the right.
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
					button.Button(c, i18n.Text(c, "pathPickerCancel", nil), button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							Disabled:     o.Disabled,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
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
				confirmBtn.OnClick(func() {
					if sess.target.canConfirm {
						confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, false)
					}
				})
			})
		})

		// Row 2 (wide viewports): Quiet keyboard shortcut legend matching Composer muscle memory.
		if !narrow {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Wrap().AccessHidden(true).Children(func() {
				legendPair(c, tok, []string{"↑", "↓"}, i18n.Text(c, "pathPickerHintNav", nil))
				legendPair(c, tok, []string{"Tab"}, i18n.Text(c, "pathPickerHintDrill", nil))
				legendPair(c, tok, []string{"⌫"}, i18n.Text(c, "pathPickerHintUp", nil))
				legendPair(c, tok, []string{"↵"}, i18n.Text(c, "pathPickerHintConfirm", nil))
			})
		}
	})
}

func legendPair(c *ui.Context, tok theme.Tokens, keys []string, label string) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
		for _, k := range keys {
			shortcut.Kbd(c, k, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
		}
		ui.Text(c, label).FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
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

func prepareSession(state *State, o Options, isInlineInput bool) pickerSession {
	style := state.ensureInitialized(o)

	// Detect character-level slash drill-down (e.g. typing '/' after filtering a folder).
	if state.inputText != state.lastInputText {
		sep := pathcore.Separator(style)
		typedSep := strings.HasSuffix(state.inputText, "/") || (style == pathcore.StyleWindows && strings.HasSuffix(state.inputText, `\`))
		if typedSep && len(state.inputText) == len(state.lastInputText)+1 &&
			strings.HasPrefix(state.inputText, state.lastInputText) &&
			state.lastActiveFolderPath != "" &&
			(state.lastQuery != "" || state.lastHadManualActive) {
			next := pathcore.WithTrailingSep(state.lastActiveFolderPath, style)
			state.inputText = next
			state.lastInputText = next
			state.setCaretToEnd(next)
			state.navigateTo(state.lastActiveFolderPath, style, false, false, o.OnLoadDirectory)
		} else {
			state.lastInputText = state.inputText
			if isInlineInput {
				state.popupDismissed = false
				state.dismissedText = ""
			}
		}
		_ = sep
	}

	parts := pathcore.SplitInput(state.inputText, state.currentDir, style)
	if parts.Style != style {
		style = parts.Style
		state.style = style
	}

	// Keep state.currentDir aligned with the parsed base directory and load it if changed.
	if parts.Dir != "" && !pathcore.EqualPath(parts.Dir, state.currentDir, style) {
		state.currentDir = parts.Dir
		state.activeRowPath = ""
		state.activeRowManual = false
		state.creatingOpen = false
		state.createError = ""
		state.createPending = false
		state.listScroll = ui.ScrollState{}
		state.popupScroll = ui.ScrollState{}
	}
	if parts.Dir != "" && o.OnLoadDirectory != nil && !pathcore.EqualPath(parts.Dir, state.requestedDir, style) {
		if !pathcore.EqualPath(parts.Dir, state.loadedDir, style) || state.status == LoadIdle {
			reveal := pathcore.ShouldRevealHidden(state.showHidden, parts.Query)
			state.requestDirectory(parts.Dir, style, reveal, false, o.OnLoadDirectory)
		}
	}

	var items []rankedItem
	hiddenCount := 0
	if state.status == LoadReady && pathcore.EqualPath(state.loadedDir, parts.Dir, style) {
		items, hiddenCount = state.filterEntries(parts.Query, o, style)
	}

	// Resolve active highlight index deterministically:
	// 1. Keep manual selection if still present and selectable.
	// 2. When filtering with a non-empty query, auto-highlight the top selectable match
	//    so Tab drills into it and Enter confirms it immediately.
	// 3. When query is empty and nothing is manually highlighted, leave activeIdx = -1
	//    in ModeDirectory so Enter targets the current directory itself.
	activeIdx := -1
	if idx := findItemByPath(items, state.activeRowPath, style); idx >= 0 && items[idx].selectable {
		activeIdx = idx
	} else {
		state.activeRowPath = ""
		state.activeRowManual = false
		if parts.Query != "" {
			if first := firstSelectableIndex(items); first >= 0 {
				activeIdx = first
				state.activeRowPath = items[first].entry.Path
			}
		}
	}

	// Snapshot active folder for character-typed '/' drill-down on the next input delta.
	state.lastQuery = parts.Query
	state.lastHadManualActive = state.activeRowManual
	if activeIdx >= 0 && items[activeIdx].entry.IsDir {
		state.lastActiveFolderPath = items[activeIdx].entry.Path
	} else {
		state.lastActiveFolderPath = ""
	}

	target := resolveTarget(state, o, style, parts, items, activeIdx)
	return pickerSession{
		style:       style,
		parts:       parts,
		items:       items,
		hiddenCount: hiddenCount,
		activeIdx:   activeIdx,
		target:      target,
		buildText:   state.inputText,
	}
}

func resolveTarget(
	state *State,
	o Options,
	style pathcore.Style,
	parts pathcore.InputParts,
	items []rankedItem,
	activeIdx int,
) resolvedTarget {
	// Blocked while loading or on permission/load errors.
	switch state.status {
	case LoadLoading, LoadPermissionDenied, LoadError:
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       pathcore.BaseName(parts.FullTarget, style),
			isDir:      o.Mode == ModeDirectory,
			canConfirm: false,
		}
	case LoadNotFound:
		name := pathcore.BaseName(parts.FullTarget, style)
		if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && parts.FullTarget != "" &&
			pathcore.ValidateEntryName(name, nil, style) == pathcore.NameOK {
			return resolvedTarget{
				path:       parts.FullTarget,
				name:       name,
				isDir:      true,
				canConfirm: true,
				willCreate: true,
			}
		}
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       name,
			isDir:      o.Mode == ModeDirectory,
			canConfirm: false,
			notFound:   true,
		}
	}

	// Active highlighted row takes priority.
	if activeIdx >= 0 && activeIdx < len(items) {
		it := items[activeIdx]
		if o.Mode == ModeDirectory {
			return resolvedTarget{
				path:       it.entry.Path,
				name:       it.entry.Name,
				isDir:      true,
				canConfirm: it.selectable,
			}
		}
		// ModeFile: files confirm directly; folders drill in on Enter/Tab.
		if it.entry.IsDir {
			return resolvedTarget{
				path:        it.entry.Path,
				name:        it.entry.Name,
				isDir:       true,
				canConfirm:  false,
				enterDrills: true,
				drillPath:   it.entry.Path,
			}
		}
		return resolvedTarget{
			path:       it.entry.Path,
			name:       it.entry.Name,
			isDir:      false,
			canConfirm: it.selectable,
		}
	}

	// Empty query with no child highlighted targets the current directory in ModeDirectory.
	if parts.Query == "" {
		if o.Mode == ModeDirectory && parts.Dir != "" {
			return resolvedTarget{
				path:       parts.Dir,
				name:       pathcore.BaseName(parts.Dir, style),
				isDir:      true,
				canConfirm: state.status == LoadReady || state.status == LoadIdle,
			}
		}
		return resolvedTarget{
			path:       parts.Dir,
			name:       pathcore.BaseName(parts.Dir, style),
			isDir:      false,
			canConfirm: false,
		}
	}

	// Non-empty query with zero matching entries => typed path does not exist.
	query := strings.TrimSpace(parts.Query)
	validName := pathcore.ValidateEntryName(query, nil, style) == pathcore.NameOK
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && validName {
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       query,
			isDir:      true,
			canConfirm: true,
			willCreate: true,
		}
	}
	return resolvedTarget{
		path:       parts.FullTarget,
		name:       query,
		isDir:      o.Mode == ModeDirectory,
		canConfirm: false,
		notFound:   true,
	}
}

func (sess *pickerSession) handleTextKey(
	c *ui.Context,
	k ui.TextKey,
	state *State,
	o Options,
	selStart, selEnd int,
	isInlineInput bool,
	onEscape func(),
) bool {
	// Never intercept Left/Right arrows — native text caret editing always stays intact.
	if k.Key == ui.KeyLeft || k.Key == ui.KeyRight {
		return false
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if isInlineInput {
			if state.popupOpen {
				state.popupOpen = false
				state.popupWasOpen = false
				state.popupDismissed = true
				state.dismissedText = k.Text()
				return true
			}
			return false
		}
		if state.creatingOpen {
			state.CancelCreateFolder()
			return true
		}
		if onEscape != nil {
			onEscape()
			return true
		}
		return false
	}

	// Up / Down navigate selectable rows (and reopen a dismissed inline completion popover).
	if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		if isInlineInput && !state.popupOpen {
			state.popupDismissed = false
			state.dismissedText = ""
			state.popupOpen = true
			state.popupWasOpen = true
		}
		if len(sess.items) == 0 {
			return true
		}
		delta := 1
		if k.Key == ui.KeyUp {
			delta = -1
		}
		next := stepSelectableIndex(sess.items, sess.activeIdx, delta)
		if next >= 0 {
			state.activeRowPath = sess.items[next].entry.Path
			state.activeRowManual = true
			state.scrollToActive = true
		}
		return true
	}

	// Tab drills into the highlighted directory while keeping browsing/completion open.
	if k.Key == ui.KeyTab && k.Mods == 0 {
		if isInlineInput && !state.popupOpen {
			return false
		}
		if sess.activeIdx >= 0 && sess.activeIdx < len(sess.items) && sess.items[sess.activeIdx].entry.IsDir {
			targetDir := sess.items[sess.activeIdx].entry.Path
			nextText := pathcore.WithTrailingSep(targetDir, sess.style)
			state.navigateTo(targetDir, sess.style, false, false, o.OnLoadDirectory)
			state.inputText = nextText
			state.lastInputText = nextText
			k.SetText(nextText)
			state.setCaretToEnd(nextText)
			if isInlineInput {
				state.popupOpen = true
				state.popupWasOpen = true
				state.popupDismissed = false
			}
			return true
		}
		// In Browser/Dialog, consume Tab when no folder is highlighted if there is a single folder
		// match; otherwise let Tab move focus naturally across controls.
		return false
	}

	// Typing '/' (or '\' in Windows mode) at the end of the text drills into the highlighted directory.
	isSepKey := k.Mods == 0 && (k.Key == ui.KeySlash || (sess.style == pathcore.StyleWindows && k.Key == ui.KeyBackslash))
	if isSepKey && sess.activeIdx >= 0 && sess.activeIdx < len(sess.items) && sess.items[sess.activeIdx].entry.IsDir {
		liveText := k.Text()
		runeLen := utf8.RuneCountInString(liveText)
		caretAtEnd := selStart == selEnd && selEnd == runeLen
		if caretAtEnd && (sess.parts.Query != "" || state.activeRowManual) {
			targetDir := sess.items[sess.activeIdx].entry.Path
			nextText := pathcore.WithTrailingSep(targetDir, sess.style)
			state.navigateTo(targetDir, sess.style, false, false, o.OnLoadDirectory)
			state.inputText = nextText
			state.lastInputText = nextText
			k.SetText(nextText)
			state.setCaretToEnd(nextText)
			if isInlineInput {
				state.popupOpen = true
				state.popupWasOpen = true
				state.popupDismissed = false
			}
			return true
		}
	}

	// Backspace when the filter segment is empty smoothly steps up to the parent directory.
	if k.Key == ui.KeyBackspace && k.Mods == 0 {
		liveText := k.Text()
		runeLen := utf8.RuneCountInString(liveText)
		caretAtEnd := selStart == selEnd && selEnd == runeLen
		if caretAtEnd && sess.parts.Query == "" && liveText == sess.buildText {
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
			if canGoUp {
				nextText := pathcore.WithTrailingSep(parentPath, sess.style)
				state.navigateTo(parentPath, sess.style, false, false, o.OnLoadDirectory)
				state.inputText = nextText
				state.lastInputText = nextText
				k.SetText(nextText)
				state.setCaretToEnd(nextText)
				if isInlineInput {
					state.popupOpen = true
					state.popupWasOpen = true
					state.popupDismissed = false
				}
				return true
			}
		}
	}

	// Enter confirms the resolved target directly (or drills into a highlighted folder in ModeFile).
	if k.Key == ui.KeyEnter && k.Mods == 0 {
		if k.Text() != sess.buildText {
			return false
		}
		if sess.handleEnter(state, o, isInlineInput) {
			if isInlineInput && state.inputText != k.Text() {
				k.SetText(state.inputText)
				state.setCaretToEnd(state.inputText)
			}
			return true
		}
		return false
	}

	return false
}

func (sess *pickerSession) handleEnter(state *State, o Options, isInlineInput bool) bool {
	if sess.target.enterDrills && sess.target.drillPath != "" {
		nextText := pathcore.WithTrailingSep(sess.target.drillPath, sess.style)
		state.navigateTo(sess.target.drillPath, sess.style, false, false, o.OnLoadDirectory)
		state.inputText = nextText
		state.lastInputText = nextText
		state.setCaretToEnd(nextText)
		if isInlineInput {
			state.popupOpen = true
			state.popupWasOpen = true
		}
		return true
	}
	if !sess.target.canConfirm {
		return false
	}
	confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, isInlineInput)
	return true
}

func confirmItem(state *State, o Options, style pathcore.Style, targetPath string, isDir bool, willCreate bool, isInlineInput bool) {
	norm := pathcore.Normalize(targetPath, style)
	if norm == "" {
		return
	}
	if isInlineInput {
		state.inputText = norm
		state.lastInputText = norm
		state.popupOpen = false
		state.popupWasOpen = false
		state.popupDismissed = true
		state.dismissedText = norm
	} else if state.currentDir != "" {
		next := pathcore.WithTrailingSep(state.currentDir, style)
		state.inputText = next
		state.lastInputText = next
		state.setCaretToEnd(next)
	}
	if o.OnConfirm != nil {
		o.OnConfirm(ConfirmEvent{
			Path:       norm,
			Name:       pathcore.BaseName(norm, style),
			IsDir:      isDir,
			WillCreate: willCreate,
		})
	}
}
