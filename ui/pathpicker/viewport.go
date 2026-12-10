package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	virtualize := state.dir.Status == pathcore.LoadReady && len(sess.items) > virtualRowThreshold
	scroll := &state.listScroll
	vpHeight := &state.viewportHeight
	rowH := entryRowHeight
	defaultVpH := float32(360)
	topPadding, bottomPadding := float32(6), float32(6)
	if compact {
		scroll = &state.popupScroll
		vpHeight = &state.popupViewportHeight
		rowH = compactRowHeight
		defaultVpH = 220
		topPadding = 4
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
				Padding(topPadding, 6, bottomPadding, 6).Gap(entryRowGap).
				Role(ui.RoleListBox).Label(sess.parts.Dir)
		} else {
			// surface.PopoverWith already owns the scrolling host container for small lists.
			container = ui.Column(c).FillWidth().MinWidth(0).Padding(topPadding, 6, bottomPadding, 6).Gap(entryRowGap).
				Role(ui.RoleListBox).Label(sess.parts.Dir)
		}
	} else {
		container = ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0).TrackScroll(scroll).
			Padding(topPadding, 8, bottomPadding, 8).Gap(entryRowGap).
			Role(ui.RoleListBox).Label(sess.parts.Dir)
	}

	if bh := container.LayoutBounds().H; bh > 0 {
		*vpHeight = bh
	}

	focusBack := func() {
		if compact {
			state.inputHandle.Focus(c)
		} else {
			state.omnibarHandle.Focus(c)
		}
	}
	container.Children(func() {
		// Inline folder creation row sits right at the top of the directory listing.
		var createPitch float32
		if !compact && state.create.Open && o.CreatePolicy != CreateForbidden {
			row := renderInlineCreateRow(c, state, o, tok, sess.style, reduced, focusBack)
			createPitch = max(row.LayoutBounds().H, createInputHeight+2*createRowPadding) + entryRowGap
		}

		if renderDirectoryStatus(c, state, o, tok, sess, reduced, compact, focusBack, popupAvailable) {
			return
		}
		// Render matched rows (virtualized window when entry count exceeds threshold).
		acts := directoryRowActions(state, o, sess, compact, popupAvailable, focusBack)
		startIdx, endIdx := 0, len(sess.items)
		pitch := rowH + entryRowGap
		if virtualize {
			visH := *vpHeight
			if visH <= 0 {
				visH = defaultVpH
			}
			innerH := max(1, visH-topPadding-bottomPadding)
			contentH := createPitch + float32(len(sess.items))*pitch - entryRowGap
			if state.scrollToActive && sess.activeIdx >= 0 {
				rowTop := createPitch + float32(sess.activeIdx)*pitch
				rowBot := rowTop + rowH
				if rowTop < scroll.Y {
					scroll.Y = rowTop
				} else if rowBot > scroll.Y+innerH {
					scroll.Y = max(0, rowBot-innerH)
				}
			}
			scroll.Y = min(max(0, scroll.Y), max(0, contentH-innerH))
			firstVis := max(0, int((scroll.Y-createPitch)/pitch))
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

		iconPalette := icons.NewFileTypePalette(tok, tok.Text.Muted)
		var hoveredPath string
		for i := startIdx; i < endIdx; i++ {
			item := sess.items[i]
			isActive := i == sess.activeIdx
			if renderEntryRow(c, state, o, tok, iconPalette, item, isActive, compact, acts) {
				hoveredPath = item.Entry.Path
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
	query := creationName(sess.parts.Query, sess.style)
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && sess.target.WillCreate {
		spec := statusCardSpec{
			icon:        icons.FolderPlus(),
			tone:        tok.Status.Info,
			title:       i18n.Text(c, "pathPickerNotFound", nil),
			detail:      i18n.Text(c, "pathPickerWillCreateHint", nil),
			pathPreview: sess.target.Path,
		}
		if compact {
			spec.primaryLabel = i18n.Text(c, "pathPickerCreateAndSelect", map[string]any{"name": sess.target.Name})
			spec.primaryAction = func() {
				confirmItem(state, o, sess.style, sess.target.Path, true, true, true)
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
		if !compact && !o.Disabled && o.OnCreateDirectory != nil && state.validateCreateName(query, sess.style) == pathcore.NameOK {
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

func renderDirectoryStatus(c *ui.Context, state *State, o Options, tok theme.Tokens, sess *pickerSession, reduced, compact bool, focusBack func(), popupAvailable func() bool) bool {
	showStatus := func(spec statusCardSpec) {
		renderStatusCard(c, tok, spec, reduced, compact, popupAvailable)
	}

	// Handle non-ready async directory states first.
	switch state.dir.Status {
	case pathcore.LoadLoading:
		renderLoadingSkeleton(c, tok, reduced, compact)
		return true
	case pathcore.LoadPermissionDenied:
		parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
		detail := state.dir.ErrorMessage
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
		return true
	case pathcore.LoadNotFound:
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
		if state.dir.ErrorMessage != "" {
			spec.detail = state.dir.ErrorMessage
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
			spec.errorText = state.create.Error
			spec.primaryLabel = i18n.Text(c, "pathPickerCreateInlineAction", map[string]any{"name": baseName})
			spec.primaryBusy = state.create.Pending
			spec.primaryDisabled = state.create.Pending
			spec.primaryAction = func() {
				if state.create.Pending {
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
			if state.dir.ErrorMessage == "" && canGoUp {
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
		return true
	case pathcore.LoadError:
		detail := state.dir.ErrorMessage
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
		return true
	}

	// Ready state with zero matching entries.
	if len(sess.items) == 0 {
		if sess.parts.Query != "" {
			showStatus(noMatchStatus(c, state, o, tok, sess, compact, focusBack))
		} else {
			showStatus(emptyDirectoryStatus(c, state, o, tok, sess, compact, focusBack))
		}
		return true
	}

	return false
}

func directoryRowActions(state *State, o Options, sess *pickerSession, compact bool, popupAvailable func() bool, focusBack func()) rowActions {
	return rowActions{
		available: popupAvailable,
		onSelect: func(item rankedItem) {
			if compact {
				// In PathInput's completion popover, clicking an item directly
				// commits directories (in ModeDirectory) or files (in ModeFile),
				// and drills into folders in ModeFile; Tab or the trailing
				// chevron drills into folders while keeping completion open.
				if o.Mode == ModeFile && item.Entry.IsDir {
					state.navigateTo(item.Entry.Path, sess.style, true, false, o.OnLoadDirectory)
					focusBack()
					return
				}
				confirmItem(state, o, sess.style, item.Entry.Path, item.Entry.IsDir, false, true)
				focusBack()
				return
			}
			state.activeRowPath = item.Entry.Path
			state.activeRowManual = true
			focusBack()
		},
		onDrill: func(item rankedItem) {
			state.navigateTo(item.Entry.Path, sess.style, true, false, o.OnLoadDirectory)
			focusBack()
		},
		onConfirm: func(item rankedItem) {
			confirmItem(state, o, sess.style, item.Entry.Path, item.Entry.IsDir, false, compact)
		},
		onFavorite: func(item rankedItem) {
			if o.OnToggleFavorite != nil {
				o.OnToggleFavorite(item.Entry.Path, !item.Favorite)
			}
		},
	}
}
