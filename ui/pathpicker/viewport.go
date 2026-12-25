package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	state := h.state
	rowH, gap, pad, side := entryRowHeight, entryRowGap, float32(6), float32(8)
	if compact {
		rowH, pad, side = compactRowHeight, 4, 6
	} else if kind == browserList {
		rowH, gap, side = 36, 0, 6
	}
	wrapper := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	if compact {
		wrapper.Style(s.Width(s.Fill), s.Grow(0), s.Shrink(1))
	}
	wrapper.Children(func() {
		if !compact {
			ui.Show(func() bool {
				h.view.Get()
				return state.create.Open && h.opts.CreatePolicy != CreateForbidden
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Shrink(0), s.Padding(pad, side, 0, side)).Children(func() {
					renderInlineCreateRow(h)
				})
			})
		}

		hasItems := ui.NewMemo(func() bool {
			v := h.view.Get()
			return state.dir.Status == pathcore.LoadReady && len(v.sess.rowKeys) > 0
		})
		acts := directoryRowActions(h, kind, popupAvailable)

		ui.Show(hasItems, func() {
			list := ui.List[string, string](
				func() []string { return h.view.Get().sess.rowKeys },
				func(k string) string { return k },
				func(k string, lr ui.ListRow) {
					lr.Element().Role(ui.RoleNone)
					if gap > 0 {
						lr.Element().Style(s.PaddingBottom(gap))
					}
					renderEntryRow(h, k, kind, rowH, acts)
				},
			).RowHeight(rowH+gap).Role(ui.RoleListBox).Label(func() string {
				return h.view.Get().sess.parts.Dir
			}).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, side, 6, side))
			if compact {
				list.Style(s.Shrink(1))
			} else {
				list.Style(s.Grow(1))
			}

			var (
				lastDir    string
				lastQuery  string
				lastCount  int
				initScroll bool
			)
			ui.Watch(h.view.Get, func(v, _ *view) {
				if v == nil || !list.Valid() {
					return
				}
				n := len(v.sess.rowKeys)
				if initScroll && (v.sess.parts.Dir != lastDir || v.sess.parts.Query != lastQuery) {
					list.ScrollTo(0, s.Start)
				} else if initScroll && n > 0 && n < lastCount {
					if first, _ := list.Visible(); first >= n {
						list.ScrollTo(n-1, s.End)
					}
				}
				lastDir = v.sess.parts.Dir
				lastQuery = v.sess.parts.Query
				lastCount = n
				initScroll = true
				if state.scrollToActive && v.sess.activeIdx >= 0 && v.sess.activeIdx < n {
					list.ScrollTo(v.sess.activeIdx, 0)
					state.scrollToActive = false
				}
			})
		}, func() {
			statusBox := ui.ScrollView().Style(
				s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, side, 6, side),
			).Role(ui.RoleListBox).Label(func() string {
				return h.view.Get().sess.parts.Dir
			})
			if compact {
				statusBox.Style(s.Shrink(1))
			} else {
				statusBox.Style(s.Grow(1))
			}
			statusBox.Children(func() {
				type dirStatusKey struct {
					status        pathcore.LoadStatus
					dir           string
					fullTarget    string
					query         string
					errMsg        string
					createErr     string
					createPending bool
					canCreate     bool
					disabled      bool
					hiddenCount   int
					willCreate    bool
					targetPath    string
					targetName    string
					style         pathcore.Style
					locale        string
					tokens        *theme.Tokens
				}
				statusKey := ui.NewMemo(func() dirStatusKey {
					v := h.view.Get()
					if state.dir.Status == pathcore.LoadLoading {
						return dirStatusKey{
							status: pathcore.LoadLoading,
							tokens: h.gate.tokens.Get(),
						}
					}
					return dirStatusKey{
						status:        state.dir.Status,
						dir:           v.sess.parts.Dir,
						fullTarget:    v.sess.parts.FullTarget,
						query:         v.sess.parts.Query,
						errMsg:        state.dir.ErrorMessage,
						createErr:     state.create.Error,
						createPending: state.create.Pending,
						canCreate:     state.validateCreateName(creationName(v.sess.parts.Query, v.sess.style), v.sess.style) == pathcore.NameOK,
						disabled:      v.disabled,
						hiddenCount:   v.sess.hiddenCount,
						willCreate:    v.sess.target.WillCreate,
						targetPath:    v.sess.target.Path,
						targetName:    v.sess.target.Name,
						style:         v.sess.style,
						locale:        i18n.ResolveLocaleIn(h.c),
						tokens:        h.gate.tokens.Get(),
					}
				})
				ui.DynamicOn(statusKey.Get, func(dirStatusKey) {
					renderDirectoryStatus(h, h.view.Peek(), compact, popupAvailable)
				})
			})
		})
	})
}

func noMatchStatus(h *binding, v *view, tok *theme.Tokens, compact bool) statusCardSpec {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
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
				confirmItem(h, sess.style, sess.target.Path, true, true, true)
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
		if !compact && !v.disabled && o.OnCreateDirectory != nil && state.validateCreateName(query, sess.style) == pathcore.NameOK {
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
			h.focus()
		}
	}
	return spec
}

func emptyDirectoryStatus(h *binding, v *view, tok *theme.Tokens, compact bool) statusCardSpec {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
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
			h.focus()
		}
	} else if !compact && o.CreatePolicy != CreateForbidden && o.OnCreateDirectory != nil && !v.disabled {
		spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNewFolder", nil)
		spec.primaryAction = func() {
			state.BeginCreateFolder("")
		}
	}
	return spec
}

func renderDirectoryStatus(h *binding, v *view, compact bool, popupAvailable func() bool) {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
	tok := h.gate.tokens.Peek()
	showStatus := func(spec statusCardSpec) {
		renderStatusCard(h, spec, compact, popupAvailable)
	}

	// Handle non-ready async directory states first.
	switch state.dir.Status {
	case pathcore.LoadLoading:
		renderLoadingSkeleton(h, compact)
		return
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
				h.focus()
			}
		}
		if o.OnLoadDirectory != nil {
			spec.secondLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRetry", nil)
			spec.secondAction = func() {
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, sess.parts.Query)
				state.requestDirectory(sess.parts.Dir, sess.style, needHidden, true, o.OnLoadDirectory)
				h.focus()
			}
		}
		showStatus(spec)
		return
	case pathcore.LoadNotFound:
		parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
		baseName := pathcore.BaseName(sess.parts.Dir, sess.style)
		canExplicitCreate := o.Mode == ModeDirectory && o.CreatePolicy == CreateExplicit &&
			!v.disabled && o.OnCreateDirectory != nil && canGoUp &&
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
					h.focus()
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
				h.focus()
			}
			spec.secondLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
			spec.secondAction = func() {
				state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
				h.focus()
			}
		default:
			if state.dir.ErrorMessage == "" && canGoUp {
				spec.detail = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFoundExistingHint", nil)
			}
			if canGoUp {
				spec.primaryLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerGoParent", nil)
				spec.primaryAction = func() {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
					h.focus()
				}
			}
		}
		showStatus(spec)
		return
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
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, sess.parts.Query)
				state.requestDirectory(sess.parts.Dir, sess.style, needHidden, true, o.OnLoadDirectory)
				h.focus()
			}
		}
		showStatus(spec)
		return
	}

	// Ready state with zero matching entries.
	if len(sess.items) == 0 {
		if sess.parts.Query != "" {
			showStatus(noMatchStatus(h, v, tok, compact))
		} else {
			showStatus(emptyDirectoryStatus(h, v, tok, compact))
		}
	}
}

func directoryRowActions(h *binding, kind listingKind, popupAvailable func() bool) rowActions {
	state := h.state
	o := h.opts.Options
	compact := kind == completionList
	avail := popupAvailable
	if kind == browserList {
		avail = func() bool {
			v := h.view.Peek()
			return !state.create.Pending && state.dir.Status == pathcore.LoadReady && pathcore.EqualPath(state.currentDir, v.sess.parts.Dir, v.sess.style)
		}
	}
	return rowActions{
		available: avail,
		onSelect: func(item rankedItem) {
			sess := &h.view.Peek().sess
			if compact {
				// In PathInput's completion popover, clicking an item directly
				// commits directories (in ModeDirectory) or files (in ModeFile),
				// and drills into folders in ModeFile; Tab or the trailing
				// chevron drills into folders while keeping completion open.
				if o.Mode == ModeFile && item.Entry.IsDir {
					state.navigateTo(item.Entry.Path, sess.style, true, false, o.OnLoadDirectory)
					h.focus()
					return
				}
				confirmItem(h, sess.style, item.Entry.Path, item.Entry.IsDir, false, true)
				h.focus()
				return
			}
			state.activeRowPath = item.Entry.Path
			state.activeRowManual = true
			h.focus()
		},
		onDrill: func(item rankedItem) {
			sess := &h.view.Peek().sess
			state.navigateTo(item.Entry.Path, sess.style, true, false, o.OnLoadDirectory)
			h.focus()
		},
		onConfirm: func(item rankedItem) {
			sess := &h.view.Peek().sess
			confirmItem(h, sess.style, item.Entry.Path, item.Entry.IsDir, false, compact)
		},
		onFavorite: func(item rankedItem) {
			if o.OnToggleFavorite != nil {
				o.OnToggleFavorite(item.Entry.Path, !item.Favorite)
			}
		},
	}
}
