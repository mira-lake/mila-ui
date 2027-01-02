package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			ui.DynamicOn(func() uint64 {
				h.view.Get()
				if state.create.Open && h.opts.CreatePolicy != CreateForbidden {
					return state.createGen
				}
				return 0
			}, func(gen uint64) {
				if gen == 0 {
					return
				}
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
			content := ui.NewMemo(func() *listing { return h.view.Get().sess.listing })
			list := ui.List[string, string](
				func() []string { return content.Get().rowKeys },
				func(k string) string { return k },
				func(k string, lr ui.ListRow) {
					lr.Element().Role(ui.RoleNone)
					if gap > 0 {
						lr.Element().Style(s.PaddingBottom(gap))
					}
					renderEntryRow(h, k, kind, rowH, acts, content)
				},
			).RowHeight(rowH+gap).Role(ui.RoleListBox).Label(func() string {
				return h.view.Get().sess.parts.Dir
			}).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, side, 6, side))
			if compact {
				list.Style(s.Shrink(1), s.MaxHeight(suggestionRowsHeight(h.opts.MaxSuggestions)+pad+6))
			} else {
				list.Style(s.Grow(1))
			}

			var (
				lastDir    string
				lastQuery  string
				lastCount  int
				lastActive int
				initScroll bool
			)
			ui.Watch(h.view.Get, func(v, _ *view) {
				if v == nil || !list.Valid() {
					return
				}
				n := len(v.sess.rowKeys)
				changedFilter := initScroll && (v.sess.parts.Dir != lastDir || v.sess.parts.Query != lastQuery)
				if changedFilter {
					list.ScrollTo(0, s.Start)
				} else if initScroll && n > 0 && n < lastCount {
					if first, _ := list.Visible(); first >= n {
						list.ScrollTo(n-1, s.End)
					}
				}
				reveal := !initScroll || state.scrollToActive ||
					(changedFilter && v.sess.parts.Query != "") ||
					((state.activeRowManual || v.sess.parts.Query != "") && (v.sess.activeIdx != lastActive || v.sess.parts.Query != lastQuery))
				lastActive = v.sess.activeIdx
				lastDir = v.sess.parts.Dir
				lastQuery = v.sess.parts.Query
				lastCount = n
				initScroll = true
				if reveal && v.sess.activeIdx >= 0 && v.sess.activeIdx < n {
					// Start a new filter as close to the top as the retained
					// selection allows, even when the old list was scrolled far down.
					if changedFilter {
						list.ScrollTo(v.sess.activeIdx, s.End)
					} else {
						list.ScrollTo(v.sess.activeIdx, 0)
					}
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
					createOpen    bool
					canCreate     bool
					disabled      bool
					hiddenCount   int
					willCreate    bool
					targetPath    string
					targetName    string
					style         pathcore.Style
					loadingRadius float32
				}
				statusKey := ui.NewMemo(func() dirStatusKey {
					v := h.view.Get()
					if state.dir.Status == pathcore.LoadLoading {
						return dirStatusKey{
							status:        pathcore.LoadLoading,
							loadingRadius: h.gate.tokens.Get().Radius.Small,
						}
					}
					if v.sess.offerCreate && state.create.Open && !compact {
						// Only the path changes this card while the draft owns creation.
						return dirStatusKey{createOpen: true, fullTarget: v.sess.target.Path}
					}
					return dirStatusKey{
						status:        state.dir.Status,
						dir:           v.sess.parts.Dir,
						fullTarget:    v.sess.parts.FullTarget,
						query:         v.sess.parts.Query,
						errMsg:        state.dir.ErrorMessage,
						createErr:     state.create.Error,
						createPending: state.create.Pending,
						canCreate:     v.sess.offerCreate,
						disabled:      v.disabled,
						hiddenCount:   v.sess.hiddenCount,
						willCreate:    v.sess.target.WillCreate,
						targetPath:    v.sess.target.Path,
						targetName:    v.sess.target.Name,
						style:         v.sess.style,
					}
				})
				ui.DynamicOn(statusKey.Get, func(key dirStatusKey) {
					if key.createOpen && key.fullTarget == "" {
						return
					}
					renderDirectoryStatus(h, h.view.Peek(), compact, popupAvailable)
				})
			})
		})
	})
}

func statusToneNeutral(tok *theme.Tokens) theme.Tone { return tok.Status.Neutral }
func statusToneInfo(tok *theme.Tokens) theme.Tone    { return tok.Status.Info }
func statusToneWarning(tok *theme.Tokens) theme.Tone { return tok.Status.Warning }
func statusToneDanger(tok *theme.Tokens) theme.Tone  { return tok.Status.Danger }

func liveFormatted(c *ui.Context, key string, args map[string]any) prop.Text {
	return func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, args)
	}
}

func noMatchStatus(h *binding, v *view, compact bool) statusCardSpec {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
	query := sess.parts.Query
	if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && sess.target.WillCreate {
		targetName := sess.target.Name
		spec := statusCardSpec{
			icon:        icons.FolderPlus(),
			tone:        statusToneInfo,
			title:       i18n.Live(c, "pathPickerCanCreate"),
			detail:      i18n.Live(c, "pathPickerWillCreateHint"),
			pathPreview: sess.target.Path,
		}
		if compact {
			spec.primaryLabel = liveFormatted(c, "pathPickerCreateAndSelect", map[string]any{"name": targetName})
			spec.primaryAction = func() {
				confirmItem(h, sess.style, sess.target.Path, true, true, true)
			}
		}
		return spec
	}

	spec := statusCardSpec{
		icon:        icons.FolderX(),
		tone:        statusToneWarning,
		title:       i18n.Live(c, "pathPickerNotFound"),
		detail:      liveFormatted(c, "pathPickerEmptyFiltered", map[string]any{"query": query}),
		pathPreview: sess.parts.FullTarget,
	}
	if sess.offerCreate {
		spec.icon = icons.FolderPlus()
		spec.tone = statusToneInfo
		spec.title = i18n.Live(c, "pathPickerCanCreate")
		if !compact {
			if state.create.Open {
				spec.detail = nil
				spec.pathPreview = sess.target.Path
				return spec
			}
			spec.detail = i18n.Live(c, "pathPickerReviewNameHint")
			spec.primaryLabel = liveFormatted(c, "pathPickerCreateInlineAction", map[string]any{"name": query})
			spec.primaryAction = func() {
				if h.canCreate() {
					state.BeginCreateFolder(query)
				}
			}
		}
	}

	spec.secondLabel = i18n.Live(c, "pathPickerClearFilter")
	spec.secondAction = func() {
		next := pathcore.WithTrailingSep(sess.parts.Dir, sess.style)
		state.relativeBaseDir = relativeBaseFor(next, sess.style)
		state.inputText = next
		state.lastInputText = next
		state.setCaretToEnd(next)
		h.focus()
	}
	return spec
}

func emptyDirectoryStatus(h *binding, v *view, compact bool) statusCardSpec {
	c, state, sess := h.c, h.state, &v.sess
	spec := statusCardSpec{
		icon:  icons.FolderOpen(),
		tone:  statusToneNeutral,
		title: i18n.Live(c, "pathPickerEmptyDir"),
	}
	if sess.hiddenCount > 0 {
		spec.detail = liveFormatted(c, "pathPickerEmptyHiddenHint", map[string]any{"count": sess.hiddenCount})
		spec.primaryLabel = i18n.Live(c, "pathPickerShowHidden")
		spec.primaryAction = func() {
			state.showHidden = true
			h.focus()
		}
	} else if !compact && h.canCreate() {
		spec.primaryLabel = i18n.Live(c, "pathPickerNewFolder")
		spec.primaryAction = func() {
			if h.canCreate() {
				state.BeginCreateFolder("")
			}
		}
	}
	return spec
}

func renderDirectoryStatus(h *binding, v *view, compact bool, popupAvailable func() bool) {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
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
		detail := prop.Str(state.dir.ErrorMessage)
		if state.dir.ErrorMessage == "" {
			detail = i18n.Live(c, "pathPickerPermissionHint")
		}
		spec := statusCardSpec{
			icon:        icons.Lock(),
			tone:        statusToneDanger,
			title:       i18n.Live(c, "pathPickerPermissionDenied"),
			detail:      detail,
			pathPreview: sess.parts.Dir,
		}
		if canGoUp {
			spec.secondLabel = i18n.Live(c, "pathPickerGoParent")
			spec.secondAction = func() {
				h.jumpUp(parentPath, sess.parts.Dir, sess.style)
				h.focusAfterAction()
			}
		}
		if o.OnLoadDirectory != nil {
			spec.primaryLabel = i18n.Live(c, "pathPickerRetry")
			spec.primaryAction = func() {
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, sess.parts.Query)
				state.requestDirectory(sess.parts.Dir, sess.style, needHidden, true, o.OnLoadDirectory)
				h.focusAfterAction()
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
			tone:        statusToneWarning,
			title:       i18n.Live(c, "pathPickerNotFound"),
			detail:      i18n.Live(c, "pathPickerNotFoundHint"),
			pathPreview: sess.parts.FullTarget,
		}
		if state.dir.ErrorMessage != "" {
			spec.detail = prop.Str(state.dir.ErrorMessage)
		}
		switch {
		case sess.target.WillCreate:
			spec.icon = icons.FolderPlus()
			spec.tone = statusToneInfo
			spec.title = i18n.Live(c, "pathPickerCanCreate")
			spec.detail = i18n.Live(c, "pathPickerWillCreateHint")
			if canGoUp {
				spec.primaryLabel = i18n.Live(c, "pathPickerGoParent")
				spec.primaryAction = func() {
					h.jumpUp(parentPath, sess.parts.Dir, sess.style)
					h.focusAfterAction()
				}
			}
		case canExplicitCreate:
			spec.detail = i18n.Live(c, "pathPickerCreateExplicitHint")
			spec.errorText = state.create.Error
			spec.primaryLabel = liveFormatted(c, "pathPickerCreateInlineAction", map[string]any{"name": baseName})
			spec.primaryBusy = state.create.Pending
			spec.primaryDisabled = state.create.Pending
			spec.primaryAction = func() {
				if state.create.Pending {
					return
				}
				state.submitCreate(parentPath, baseName, sess.parts.Dir, sess.style, o.OnCreateDirectory)
				h.focusAfterAction()
			}
			spec.secondLabel = i18n.Live(c, "pathPickerGoParent")
			spec.secondDisabled = state.create.Pending
			spec.secondAction = func() {
				h.jumpUp(parentPath, sess.parts.Dir, sess.style)
				h.focusAfterAction()
			}
		default:
			if state.dir.ErrorMessage == "" && canGoUp {
				spec.detail = i18n.Live(c, "pathPickerNotFoundExistingHint")
			}
			if canGoUp {
				spec.primaryLabel = i18n.Live(c, "pathPickerGoParent")
				spec.primaryAction = func() {
					h.jumpUp(parentPath, sess.parts.Dir, sess.style)
					h.focusAfterAction()
				}
			}
		}
		showStatus(spec)
		return
	case pathcore.LoadError:
		detail := prop.Str(state.dir.ErrorMessage)
		if state.dir.ErrorMessage == "" {
			detail = i18n.Live(c, "pathPickerLoadFailed")
		}
		spec := statusCardSpec{
			icon:        icons.CircleAlert(),
			tone:        statusToneDanger,
			title:       i18n.Live(c, "pathPickerLoadFailed"),
			detail:      detail,
			pathPreview: sess.parts.Dir,
		}
		if o.OnLoadDirectory != nil {
			spec.primaryLabel = i18n.Live(c, "pathPickerRetry")
			spec.primaryAction = func() {
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, sess.parts.Query)
				state.requestDirectory(sess.parts.Dir, sess.style, needHidden, true, o.OnLoadDirectory)
				h.focusAfterAction()
			}
		}
		showStatus(spec)
		return
	}

	// Ready state with zero matching entries.
	if len(sess.items) == 0 {
		if sess.parts.Query != "" {
			showStatus(noMatchStatus(h, v, compact))
		} else {
			showStatus(emptyDirectoryStatus(h, v, compact))
		}
	}
}

func directoryRowActions(h *binding, kind listingKind, popupAvailable func() bool) rowActions {
	state := h.state
	compact := kind == completionList
	avail := popupAvailable
	if !compact {
		avail = func() bool {
			v := h.view.Peek()
			return state.canActivate() && state.dir.Status == pathcore.LoadReady && pathcore.EqualPath(state.currentDir, v.sess.parts.Dir, v.sess.style)
		}
	}
	return rowActions{
		available: avail,
		onSelect: func(item rankedItem, rowKey string) {
			sess := &h.view.Peek().sess
			if compact {
				// In PathInput's completion popover, clicking an item directly
				// commits directories (in ModeDirectory) or files (in ModeFile),
				// and drills into folders in ModeFile; Tab or the trailing
				// chevron drills into folders while keeping completion open.
				if h.opts.Mode == ModeFile && item.Entry.IsDir {
					h.jump(item.Entry.Path, sess.style)
					h.focusAfterAction()
					return
				}
				confirmItem(h, sess.style, item.Entry.Path, item.Entry.IsDir, false, true)
				h.focusAfterAction()
				return
			}
			state.activeRowPath = item.Entry.Path
			state.activeRowKey = rowKey
			state.activeListing = sess.listing
			state.activeRowManual = true
			h.focus()
		},
		onDrill: func(item rankedItem) {
			sess := &h.view.Peek().sess
			targetPath := item.Entry.Path
			beforeListing := state.listing
			h.focusAndJump(targetPath, sess.style, func() bool {
				return (avail == nil || avail()) &&
					h.dirEntryStillSelectable(targetPath, sess.style, beforeListing)
			})
		},
		onConfirm: func(item rankedItem) {
			sess := &h.view.Peek().sess
			confirmItem(h, sess.style, item.Entry.Path, item.Entry.IsDir, false, compact)
		},
	}
}
