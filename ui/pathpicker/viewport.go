package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type listingKind uint8

const (
	completionList listingKind = iota
	draftList
	browserList
)

func renderDirectoryViewport(h *binding, compact bool, popupAvailable func() bool) {
	kind := draftList
	if compact {
		kind = completionList
	}
	renderListing(h, kind, popupAvailable)
}

func renderListing(h *binding, kind listingKind, popupAvailable func() bool) {
	compact := kind == completionList
	c, state := h.c, h.state
	rowH, gap, pad, side := entryRowHeight, entryRowGap, float32(6), float32(8)
	if compact {
		rowH, pad, side = compactRowHeight, 4, 6
	} else if kind == browserList {
		rowH, gap, side = 36, 0, 6
	}
	container := ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, side, 6, side), s.Gap(gap)).TrackScroll(h.list).Role(ui.RoleListBox).Label(func() string { return h.view.Get().sess.parts.Dir })
	if compact {
		container.Style(s.Width(s.Fill), s.Grow(0), s.Shrink(1))
	}
	size := container.Size()
	container.Children(func() {
		if !compact {
			ui.Show(func() bool { v := h.view.Get(); return state.create.Open && v.CreatePolicy != CreateForbidden }, func() { renderInlineCreateRow(h) })
		}
		// The filter cache replaces its rows only when their contents change.
		// Keep the native press target mounted across selection-only changes so
		// the system click count survives the first click.
		type window struct {
			status                    *view
			first                     *rankedItem
			tok                       *theme.Tokens
			disabled, reduce, pending bool
			tint                      theme.Tint
			dir                       ui.Direction
			start, end                int
		}
		pitch := rowH + gap
		mount.Keyed(func() window {
			v := h.view.Get()
			sess := &v.sess
			start, end := 0, len(sess.items)

			if end > virtualRowThreshold {
				height := size.Get().Height
				if height <= 0 {
					height = defaultBrowserHeight
				}
				extra := float32(0)
				if state.create.Open && !compact {
					extra = createInputHeight + 2*createRowPadding + gap + 2
				}
				inner := max(1, height-pad-6)
				y := min(h.list.Y(), max(0, extra+float32(end)*pitch-gap-inner))
				if state.scrollToActive && sess.activeIdx >= 0 {
					top := extra + float32(sess.activeIdx)*pitch
					y = min(top, max(y, top+rowH-inner))
					h.list.ScrollTo(0, y)
				}
				first := max(0, int((y-extra)/pitch))
				start = max(0, first-virtualOverscan)
				end = min(end, first+int(height/pitch)+2+virtualOverscan)
			}
			if len(sess.items) == 0 {
				return window{status: v}
			}
			return window{pending: kind == browserList && state.create.Pending, first: &sess.items[0], tok: v.tok, disabled: v.Disabled, reduce: v.reduced, tint: v.IconTint, dir: c.Direction(), start: start, end: end}
		}, func(w window) {
			v, start, end := h.view.Peek(), w.start, w.end
			o, tok, sess := v.Options, *v.tok, &v.sess
			if renderDirectoryStatus(c, state, o, tok, sess, v.reduced, compact, h.focus, popupAvailable) {
				return
			}
			acts := directoryRowActions(state, o, sess, compact, popupAvailable, h.focus)
			if kind == browserList {
				acts.available = func() bool {
					return !state.create.Pending && state.dir.Status == pathcore.LoadReady && pathcore.EqualPath(state.currentDir, sess.parts.Dir, sess.style)
				}
			}
			if start > 0 {
				ui.Box().Style(s.Height(float32(start)*pitch-gap), s.Shrink(0)).AccessHidden(true)
			}
			palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
			for i := start; i < end; i++ {
				renderEntryRow(v, palette, i, kind, rowH, acts)
			}
			if rem := len(sess.items) - end; rem > 0 {
				ui.Box().Style(s.Height(float32(rem)*pitch-gap), s.Shrink(0)).AccessHidden(true)
			}
		})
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
			title:       i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil),
			detail:      i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerWillCreateHint", nil),
			pathPreview: sess.target.Path,
		}
		if compact {
			spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateAndSelect", map[string]any{"name": sess.target.Name})
			spec.primaryAction = func() {
				confirmItem(state, o, sess.style, sess.target.Path, true, true, true)
			}
		}
		return spec
	}

	spec := statusCardSpec{
		icon:        icons.FolderX(),
		tone:        tok.Status.Warning,
		title:       i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil),
		detail:      i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerEmptyFiltered", map[string]any{"query": query}),
		pathPreview: sess.parts.FullTarget,
	}
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit {
		if !compact && !o.Disabled && o.OnCreateDirectory != nil && state.validateCreateName(query, sess.style) == pathcore.NameOK {
			spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateExplicitHint", nil)
			spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateInlineAction", map[string]any{"name": query})
			spec.primaryAction = func() {
				state.BeginCreateFolder(query)
			}
		}
	}
	if spec.secondAction == nil {
		spec.secondLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerClearFilter", nil)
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
		title: i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerEmptyDir", nil),
	}
	if sess.hiddenCount > 0 {
		spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerEmptyHiddenHint", map[string]any{"count": sess.hiddenCount})
		spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerShowHidden", nil)
		spec.primaryAction = func() {
			state.showHidden = true
			focusBack()
		}
	} else if !compact && o.CreatePolicy != CreateForbidden && o.OnCreateDirectory != nil && !o.Disabled {
		spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNewFolder", nil)
		spec.primaryAction = func() {
			state.BeginCreateFolder("")
		}
	}
	return spec
}

func renderDirectoryStatus(c *ui.Context, state *State, o Options, tok theme.Tokens, sess *pickerSession, reduced, compact bool, focusBack func(), popupAvailable func() bool) bool {
	showStatus := func(spec statusCardSpec) {
		renderStatusCard(o, c, tok, spec, reduced, compact, popupAvailable)
	}

	// Handle non-ready async directory states first.
	switch state.dir.Status {
	case pathcore.LoadLoading:
		renderLoadingSkeleton(o.host, tok, compact)
		return true
	case pathcore.LoadPermissionDenied:
		parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
		detail := state.dir.ErrorMessage
		if detail == "" {
			detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerPermissionHint", nil)
		}
		spec := statusCardSpec{
			icon:        icons.Lock(),
			tone:        tok.Status.Danger,
			title:       i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerPermissionDenied", nil),
			detail:      detail,
			pathPreview: sess.parts.Dir,
		}
		if canGoUp {
			spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
			spec.primaryAction = func() {
				state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
				focusBack()
			}
		}
		if o.OnLoadDirectory != nil {
			spec.secondLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRetry", nil)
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
			title:       i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil),
			detail:      i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFoundHint", nil),
			pathPreview: sess.parts.FullTarget,
		}
		if state.dir.ErrorMessage != "" {
			spec.detail = state.dir.ErrorMessage
		}
		switch {
		case o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto:
			spec.icon = icons.FolderPlus()
			spec.tone = tok.Status.Info
			spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerWillCreateHint", nil)
			if canGoUp {
				spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
				spec.primaryAction = func() {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
					focusBack()
				}
			}
		case canExplicitCreate:
			spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateExplicitHint", nil)
			spec.errorText = state.create.Error
			spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateInlineAction", map[string]any{"name": baseName})
			spec.primaryBusy = state.create.Pending
			spec.primaryDisabled = state.create.Pending
			spec.primaryAction = func() {
				if state.create.Pending {
					return
				}
				state.submitCreate(parentPath, baseName, sess.parts.Dir, sess.style, o.OnCreateDirectory)
				focusBack()
			}
			spec.secondLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
			spec.secondAction = func() {
				state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
				focusBack()
			}
		default:
			if state.dir.ErrorMessage == "" && canGoUp {
				spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFoundExistingHint", nil)
			}
			if canGoUp {
				spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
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
			detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerLoadFailed", nil)
		}
		spec := statusCardSpec{
			icon:        icons.CircleAlert(),
			tone:        tok.Status.Danger,
			title:       i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerLoadFailed", nil),
			detail:      detail,
			pathPreview: sess.parts.Dir,
		}
		if o.OnLoadDirectory != nil {
			spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRetry", nil)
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
