package changespanel

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func changesHeaderBg(tok *theme.Tokens) s.Color {
	return theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
}

type changeStreamItem struct {
	file     File
	identity threadcore.ChangeFileIdentity
	fileKey  threadcore.ChangeEntryKey
	notes    []indexedReviewNote
	isFirst  bool
}

type changesStreamModel struct {
	snap          *changesViewSnap
	normalKeys    []string
	noiseKeys     []string
	entries       map[string]changeStreamItem
	separateNoise bool
	noiseOpen     bool
	split         ui.Reader[bool]
	width         ui.Reader[float32]
	viewport      ui.Element
}

func renderChangesStream(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*changesViewSnap],
	filtered ui.Reader[*[]File],
	split ui.Reader[bool],
	width ui.Reader[float32],
	viewport ui.Element,
	o Options,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	statsColWidth := ui.NewMemo(func() float32 {
		files := *filtered.Get()
		locale := c.Locale()
		tok := *tokens.Get()
		return measureChangesStatsColumnWidth(c, state, tok, locale, files)
	})

	model := ui.NewMemo(func() *changesStreamModel {
		snap := snapReader.Get()
		files := *filtered.Get()
		separateNoise := prefs.SeparateNoiseFiles()
		normalFiles, noiseFiles := splitNoiseChangeFiles(files, separateNoise)
		notesByKey := snap.notesByKey
		entries := make(map[string]changeStreamItem, len(files))
		normalKeys := make([]string, 0, len(normalFiles))
		rendered := 0
		for i := range normalFiles {
			file := normalFiles[i]
			if file.Path == "" {
				continue
			}
			fk := changeFileKey(file, snap.data.AllowStaging, snap.dupPaths)
			ek := threadcore.ChangeFileElementKey(fk)
			normalKeys = append(normalKeys, ek)
			entries[ek] = changeStreamItem{
				file:     file,
				identity: snap.idByKey[fk],
				fileKey:  fk,
				notes:    notesByKey[fk],
				isFirst:  rendered == 0,
			}
			rendered++
		}
		var noiseKeys []string
		if separateNoise && len(noiseFiles) > 0 {
			noiseKeys = make([]string, 0, len(noiseFiles))
			for i := range noiseFiles {
				file := noiseFiles[i]
				if file.Path == "" {
					continue
				}
				fk := changeFileKey(file, snap.data.AllowStaging, snap.dupPaths)
				ek := threadcore.ChangeFileElementKey(fk)
				noiseKeys = append(noiseKeys, ek)
				entries[ek] = changeStreamItem{
					file:     file,
					identity: snap.idByKey[fk],
					fileKey:  fk,
					notes:    notesByKey[fk],
					isFirst:  false,
				}
			}
		}
		return &changesStreamModel{
			snap:          snap,
			normalKeys:    normalKeys,
			noiseKeys:     noiseKeys,
			entries:       entries,
			separateNoise: separateNoise,
			noiseOpen:     state.NoiseGroupOpen,
			split:         split,
			width:         width,
			viewport:      viewport,
		}
	})

	// Prune stale diff pool & review state whenever the stream snapshot changes.
	pruneNow := func(m *changesStreamModel) {
		if m == nil || m.snap == nil {
			return
		}
		activeExpanded := make(map[threadcore.ChangeEntryKey]bool)
		for _, ek := range m.normalKeys {
			item := m.entries[ek]
			if state.resolveEntryExpanded(item.fileKey) && item.file.Kind != FileBinary && (item.file.OldText != "" || item.file.NewText != "") {
				activeExpanded[item.fileKey] = true
			}
		}
		if m.separateNoise && m.noiseOpen {
			for _, ek := range m.noiseKeys {
				item := m.entries[ek]
				if state.resolveEntryExpanded(item.fileKey) && item.file.Kind != FileBinary && (item.file.OldText != "" || item.file.NewText != "") {
					activeExpanded[item.fileKey] = true
				}
			}
		}
		state.pruneSnapshotState(m.snap.data.Files, m.snap.data.AllowStaging, m.snap.dupPaths, activeExpanded)
	}

	readers.WatchChange(func() any { return model.Get() }, func() { pruneNow(model.Peek()) })

	// Keep stream-content and file section columns unclipped so MyGo Sticky headers work.
	ui.Column().Key("stream-content").Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.For(func() []string { return model.Get().normalKeys }, func(k string) string { return k }, func(elemKey string) {
			renderChangeFileSection(state, prefs, model, statsColWidth, o, elemKey)
		})

		hasNoise := ui.NewMemo(func() bool {
			m := model.Get()
			return m.separateNoise && len(m.noiseKeys) > 0
		})
		ui.Show(hasNoise, func() {
			renderNoiseGroupSection(state, prefs, model, statsColWidth, o)
		})
	})
}

func renderNoiseGroupSection(
	state *State,
	prefs *Prefs,
	model ui.Reader[*changesStreamModel],
	statsColWidth ui.Reader[float32],
	o Options,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	groupLabel := func() string {
		return panelchrome.TextIn(c, "threadPanelChangesNoiseGroup", map[string]any{"count": len(model.Get().noiseKeys)})
	}
	noiseOpen := ui.NewMemo(func() bool { return model.Get().noiseOpen })
	isFirst := ui.NewMemo(func() bool { return len(model.Get().normalKeys) == 0 })

	ui.Column().Key("noise-group").Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().Key("noise-header").Style(
			s.Width(s.Fill),
			s.Height(changesFileHeaderHeight),
			s.MinWidth(0),
			s.Padding(0, theme.SpaceTight),
			s.Align(s.Center),
			s.Background(theme.Color(changesHeaderBg)),
			panelchrome.SeamBorderColor(tokens),
			s.Dynamic(func() s.Attr {
				topBorder := theme.BorderWidthBase
				if isFirst.Get() {
					topBorder = 0
				}
				return s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0)
			}),
		).Children(func() {
			panelchrome.BindClick(button.Button(groupLabel, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
				Content: func() {
					ui.Icon(func() *ui.SVG {
						if noiseOpen.Get() {
							return icons.ChevronDown()
						}
						return icons.ChevronRight()
					}).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
					ui.Text(groupLabel).Style(paintutil.MutedCaption(tokens), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				},
			}).Key("noise-toggle").Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, theme.SpaceTight)).
				Expanded(noiseOpen.Get), func() {
				defer state.Refresh()
				state.NoiseGroupOpen = !state.NoiseGroupOpen
			})
		})
		ui.Show(noiseOpen, func() {
			ui.For(func() []string { return model.Get().noiseKeys }, func(k string) string { return k }, func(elemKey string) {
				renderChangeFileSection(state, prefs, model, statsColWidth, o, elemKey)
			})
		})
	})
}

type diffLineSelection struct {
	lines editor.DiffLineRange
	entry *changeDiffEntry
}

func renderChangeFileSection(
	state *State,
	prefs *Prefs,
	model ui.Reader[*changesStreamModel],
	statsColWidth ui.Reader[float32],
	o Options,
	elemKey string,
) {
	c := ui.Current()
	entryData := ui.NewMemoFunc(func() *changeStreamItem {
		m := model.Get()
		if item, ok := m.entries[elemKey]; ok {
			return &item
		}
		return nil
	}, func(a, b *changeStreamItem) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.file == b.file && a.identity == b.identity && a.fileKey == b.fileKey && a.isFirst == b.isFirst && slices.Equal(a.notes, b.notes)
	})

	initItem := entryData.Peek()
	if initItem == nil {
		return
	}
	fileKey := initItem.fileKey

	sec := ui.Column().Key(keyutil.SafeKey("file-", elemKey)).Style(s.Width(s.Fill), s.MinWidth(0))

	checkPendingJump := func() {
		if state.pendingJumpKey.Path != "" && state.pendingJumpKey == fileKey {
			if entry := state.diffEntries[fileKey]; state.pendingScrollLine == 0 || entry == nil || !entry.state.FitContent {
				sec.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
			}
			state.pendingJumpKey = threadcore.ChangeEntryKey{}
		}
	}
	checkPendingJump()
	readers.WatchUint64(func() uint64 { return state.updates.Changes() }, func(_, _ uint64) {
		checkPendingJump()
	})

	expandedMemo := ui.NewMemo(func() bool {
		_ = model.Get()
		if entryData.Get() == nil {
			return false
		}
		return state.resolveEntryExpanded(fileKey)
	})

	sec.Children(func() {
		selection := ui.NewSignal(diffLineSelection{}).OwnedWrite()
		renderStickyFileHeader(state, model, entryData, statsColWidth, o, fileKey, expandedMemo, selection)

		ui.Show(expandedMemo, func() {
			bodyKind := ui.NewMemo(func() int {
				cur := entryData.Get()
				if cur == nil {
					return -1
				}
				if cur.file.Kind == FileBinary {
					return 0
				}
				if cur.file.OldText == "" && cur.file.NewText == "" {
					return 1
				}
				if state.isEntryLarge(cur.fileKey, cur.file) {
					return 3
				}
				return 2
			})

			mount.KeyedInt(bodyKind.Get, func(bk int) {
				cur := entryData.Peek()
				if cur == nil {
					return
				}
				switch bk {
				case 0:
					renderFileNoticeRow(i18n.Live(c, "threadPanelChangesBinaryNotice"), cur.file.Path, changesOpenFileCallback(o))
					return
				case 1:
					renderFileNoticeRow(i18n.Live(c, "threadPanelChangesEmptyDiff"), cur.file.Path, changesOpenFileCallback(o))
					return
				case 2, 3:
				default:
					return
				}

				entry := state.acquireDiffEntry(fileKey)
				owner := new(int)
				entry.uiOwner = owner
				alive := true
				pendingFitRefresh := false
				ui.OnCleanup(func() {
					alive = false
					pendingFitRefresh = false
					entry.detachDiffUI(owner)
				})
				scheduleFitRefresh := func() {
					if entry.state.FitContent {
						pendingFitRefresh = true
					}
				}

				diffRev := ui.NewSignal(uint64(0)).OwnedWrite()
				// The viewer refreshes the native diff and its wrapped gutter on revision.
				pendingMeasure := false
				refreshDiff := func() {
					pendingMeasure = false
					diffRev.Set(diffRev.Peek() + 1)
				}
				measured := func() {
					if pendingMeasure {
						return
					}
					pendingMeasure = true
					c.Post(func() {
						if pendingMeasure && alive && entry.uiOwner == owner {
							scheduleFitRefresh()
							refreshDiff()
						}
					})
				}
				syncEntry := func(m *changesStreamModel, item *changeStreamItem) (float32, bool) {
					h, diffChanged := syncChangeDiffEntry(entry, item.file, item.identity, bk == 3, diffLayout(m.split.Peek()), state, prefs)
					annChanged := configureDiffAnnotations(state, m.snap.data, o, item.file, item.identity, item.fileKey, entry, item.notes, measured)
					return h, diffChanged || annChanged
				}
				initModel := model.Peek()
				diffHeight, _ := syncEntry(initModel, cur)
				lastModel := initModel
				viewport := initModel.viewport
				if entry.state.FitContent && entry.state.Wrap {
					scheduleFitRefresh()
				}

				var syncSelection func()
				if o.OnAttachToChat != nil || o.OnAddNote != nil || o.OnSendNoteNow != nil {
					// Native programmatic clears do not fire OnLineSelection.
					syncSelection = func() {
						if lines, ok := entry.state.SelectedLines(); ok {
							selection.Set(diffLineSelection{lines, entry})
						} else {
							selection.Set(diffLineSelection{})
						}
					}
					entry.state.OnLineSelection = func(editor.DiffLineRange) { syncSelection() }
					syncSelection()
					ui.OnCleanup(func() { selection.Set(diffLineSelection{}) })
				} else {
					entry.state.OnLineSelection = nil
				}

				readers.WatchChange(func() any {
					m := model.Get()
					return struct {
						model *changesStreamModel
						split bool
					}{m, m.split.Get()}
				}, func() {
					m, item := model.Peek(), entryData.Peek()
					if item == nil || (lastModel == m && entry.state.Layout == diffLayout(m.split.Peek())) {
						return
					}
					lastModel = m
					_, changed := syncEntry(m, item)
					if syncSelection != nil {
						syncSelection()
					}
					if changed {
						scheduleFitRefresh()
						refreshDiff()
					}
				})
				if bk == 2 {
					readers.WatchFloat32(initModel.width.Get, func(w, prev float32) {
						if w != prev && entry.state.Wrap {
							scheduleFitRefresh()
						}
					})
				}

				wrapHeight := ui.NewSignal(float32(0)).OwnedWrite()
				diffEl := diffviewer.DiffViewer(&entry.state, diffviewer.Options{
					Title:            prop.Str(cur.file.Path),
					Height:           diffHeight,
					HideHeader:       true,
					HideStatus:       true,
					Frameless:        true,
					ShowScopeContext: true,
					Revision:         diffRev.Get,
				}).Key("diff").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(wrapHeight.Get))
				// FitContent height runs before the embedded editor applies option
				// updates during Place; refresh once after paint so wrapped heights
				// settle without clipping deleted or trailing lines.
				diffEl.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					if !pendingFitRefresh {
						return
					}
					pendingFitRefresh = false
					c.Post(func() {
						if alive && entry.uiOwner == owner && entry.state.FitContent {
							d := &entry.state
							// The stream can still reserve the pre-layout height
							// of a split file first measured outside the viewport.
							var height float32
							if d.Wrap && d.Layout == editor.DiffSplit {
								height = float32(max(d.LineTop(editor.DiffOld, d.Old.LineCount()), d.LineTop(editor.DiffNew, d.New.LineCount())))
							}
							wrapHeight.Set(height)
							d.Refresh()
						}
					})
				})

				readers.WatchChange(func() any {
					return struct {
						revision  uint64
						comparing bool
					}{state.updates.Changes(), entry.state.Comparing()}
				}, func() {
					if state.pendingScrollLine > 0 && state.pendingScrollFileKey == fileKey && !entry.state.Comparing() {
						state.followNoteLine(entry, viewport, diffEl, diffRev)
					}
				})
			})
		})
	})
}

// The native scroller anchors a line across block measurements. With FitContent
// the outer stream owns scrolling, so follow the destination until a layout
// leaves both its position and the annotation revision unchanged.
func (state *State) followNoteLine(entry *changeDiffEntry, viewport, diff ui.Element, revision ui.Reader[uint64]) {
	if !state.pendingScrollSource.SameContent(entry.source, false, false) {
		state.cancelJump()
		return
	}
	d := &entry.state
	start := d.ScrollY()
	var previous float32 = -1
	var rev uint64
	var align, cancel func()
	align = func() {
		if state.pendingScrollLine <= 0 || state.pendingScrollFileKey != entry.key || d.Comparing() {
			return
		}
		if !state.pendingScrollSource.SameContent(entry.source, false, false) {
			state.cancelJump()
			return
		}
		side := editor.DiffNew
		if state.pendingScrollOld {
			side = editor.DiffOld
		}
		top := d.LineTop(side, state.pendingScrollLine-1)
		if top >= 0 && d.FitContent {
			y := state.Scroll.Y() + diff.Bounds().Y - viewport.Bounds().Y + float32(top) - changesFileHeaderHeight
			y = min(max(y, 0), state.Scroll.MaxY())
			if y != previous || rev != revision.Peek() {
				previous, rev = y, revision.Peek()
				viewport.ScrollTo(0, y)
				cancel = mount.AfterFirstLayout(align)
				return
			}
		} else if top >= 0 && d.ScrollY() == start {
			d.SetScrollY(top)
		}
		state.cancelJump()
	}
	cancel = mount.AfterFirstLayout(align)
	// Later confirmations are scheduled from a callback outside this watch.
	ui.OnCleanup(func() { cancel() })
}

func renderStickyFileHeader(
	state *State,
	model ui.Reader[*changesStreamModel],
	entryData ui.Reader[*changeStreamItem],
	statsColWidth ui.Reader[float32],
	o Options,
	fileKey threadcore.ChangeEntryKey,
	expandedMemo ui.Reader[bool],
	selection ui.Reader[diffLineSelection],
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	filePath := fileKey.Path
	name, dir := pathcore.SplitDisplayPath(filePath)
	if name == "" {
		name = filePath
	}

	viewedMemo := ui.NewMemo(func() bool {
		_ = model.Get()
		cur := entryData.Get()
		if cur == nil {
			return false
		}
		return state.isFileViewed(cur.file, cur.identity.AllowStaging)
	})
	pathTooltip := func() string {
		cur := entryData.Get()
		if cur != nil && cur.file.OldPath != "" && cur.file.OldPath != cur.file.Path {
			return cur.file.OldPath + " → " + cur.file.Path
		}
		return filePath
	}
	nameColor := func() s.Color {
		tok := tokens.Get()
		if viewedMemo.Get() {
			return tok.Text.Muted
		}
		if cur := entryData.Get(); cur != nil {
			switch cur.file.Kind {
			case FileAdded:
				return tok.Status.Success.Text
			case FileDeleted:
				return tok.Status.Danger.Text
			}
		}
		return tok.Text.Primary
	}
	viewedTip := func() string {
		if viewedMemo.Get() {
			return panelchrome.TextIn(c, "threadPanelChangesMarkUnviewed", nil)
		}
		return panelchrome.TextIn(c, "threadPanelChangesMarkViewed", nil)
	}
	var source threadcore.ChangeFileIdentity
	var version, menuVersion uint64
	current := func() bool {
		return fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), source)
	}
	toggleViewed := func() {
		cur := entryData.Peek()
		if cur == nil {
			return
		}
		defer state.Refresh()
		next := !state.isFileViewed(cur.file, cur.identity.AllowStaging)
		state.setFileViewed(cur.file, cur.identity.AllowStaging, next)
		if next {
			state.setEntryExpanded(fileKey, false, true)
		} else {
			state.setEntryExpanded(fileKey, true, false)
		}
		if o.OnViewedChange != nil {
			o.OnViewedChange(cur.file.Path, cur.file.Revision, next)
		}
	}

	headerRow := ui.Row().Key("header").Style(
		s.Position(s.Sticky),
		s.Top(0),
		s.ZIndex(1),
		s.Width(s.Fill),
		s.Height(changesFileHeaderHeight),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		s.Background(theme.Color(changesHeaderBg)),
		panelchrome.SeamBorderColor(tokens),
		s.Dynamic(func() s.Attr {
			topBorder := theme.BorderWidthBase
			if cur := entryData.Get(); cur != nil && cur.isFirst {
				topBorder = 0
			}
			return s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0)
		}),
	)
	over := panelchrome.HoverOf(headerRow)
	fileMenuOpen := ui.NewSignal(false)
	contextOpen := ui.NewSignal(false)
	// Keep the row mounted, but retire actions targeting an earlier source.
	readers.WatchChange(func() any { return entryData.Get() }, func() {
		var next threadcore.ChangeFileIdentity
		if item := entryData.Peek(); item != nil {
			next = item.identity
		}
		if source == next {
			return
		}
		source = next
		version++
		fileMenuOpen.Set(false)
		contextOpen.Set(false)
	})
	readers.WatchBool(func() bool { return fileMenuOpen.Get() || contextOpen.Get() }, func(open, _ bool) {
		if open {
			menuVersion = version
		}
	})
	bindAction := func(btn ui.Element, action func()) {
		blocked := mount.GuardTargetRelease(btn, func() func() bool {
			pressed := version
			return func() bool { return pressed == version }
		})
		btn.OnClick(func() {
			if !blocked() && !c.WindowHidden().Peek() && current() {
				action()
			}
		})
	}
	rowActionsRevealed := func() bool {
		return over.Get() || headerRow.FocusWithin() || fileMenuOpen.Get() || contextOpen.Get()
	}
	fileMenuGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		m := model.Get()
		cur := entryData.Get()
		if m == nil || cur == nil {
			return nil
		}
		allowRevert := m.snap.activeScope == ScopeUncommitted
		return buildChangeFileMenu(c, o, cur.file, viewedTip(), m.snap.data.AllowStaging, allowRevert, state.ShowFullFile[cur.file.Path])
	}
	fileMenuAction := func(id string) {
		m := model.Peek()
		cur := entryData.Peek()
		if m == nil || cur == nil || menuVersion != version || !current() {
			return
		}
		allowRevert := m.snap.activeScope == ScopeUncommitted
		changeFileMenuAction(state, m.snap.data.RootPath, o, cur.file, m.snap.data.AllowStaging, allowRevert, toggleViewed)(id)
	}
	headerRow.Children(func() {
		toggle := panelchrome.BindClick(button.Button(filePath, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			},
			Content: func() {
				ui.Icon(func() *ui.SVG {
					if expandedMemo.Get() {
						return icons.ChevronDown()
					}
					return icons.ChevronRight()
				}).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				icons.DrawFileType(filePath, theme.IconSmall, theme.Tint{})
				ui.Text(name).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.TextColor(nameColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				if dir != "" {
					ui.Text(dir).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				}
			},
		}).Key("toggle").Style(s.Basis(0), s.Grow(1), s.MinWidth(changesFileHeaderHeight), s.Justify(s.Start), s.Padding(0, theme.SpaceTight)).
			KeepFocus().Tooltip(pathTooltip).Expanded(expandedMemo.Get), func() {
			cur := entryData.Peek()
			if cur == nil {
				return
			}
			defer state.Refresh()
			next := !state.resolveEntryExpanded(fileKey)
			state.setEntryExpanded(fileKey, next, false)
			if next {
				state.SelectedPath = cur.file.Path
				state.selectedStaged = cur.file.Staged
				state.hasSelectedStaged = true
			}
		})

		handoff := &mount.HandoffOnRemoval{PreventScroll: true}
		handoff.Bind(toggle)
		renderControls := func() {
			ui.Row().Key("controls").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
				ui.Show(rowActionsRevealed, func() {
					ui.Row().Key("row-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
						if onOpen := changesOpenFileCallback(o); onOpen != nil {
							openTip := i18n.Live(c, "threadPanelOpenInWorkspace")
							mount.KeyedBool(func() bool {
								m, cur := model.Get(), entryData.Get()
								return cur != nil && state.selected(cur.file, m.snap.data.AllowStaging)
							}, func(isSelectedFile bool) {
								btn := panelchrome.RenderPromoteTabIconButton("open-file", func() string { return openTip() + ": " + filePath }, openTip, isSelectedFile, nil)
								bindAction(btn, func() {
									onOpen(filePath)
								})
							})
						}

						renderFileActionsMenu(fileMenuOpen, filePath, fileMenuGroups, fileMenuAction)
					})
				})

				ui.Row().Key("stats-slot").Style(s.MinWidth(statsColWidth.Get), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
					diffviewer.DiffStats(func() diffviewer.DiffCounts {
						if cur := entryData.Get(); cur != nil {
							return changeFileDiffCounts(cur.file)
						}
						return diffviewer.DiffCounts{}
					}, changeFileStatsOptions()).Key("stats").Style(s.NoShrink(true))
				})

				mount.KeyedBool(viewedMemo.Get, func(viewed bool) {
					bindAction(renderChangeViewedButton(filePath, viewedTip, viewed), toggleViewed)
				})
			})
		}
		ui.DynamicOn(func() *changeDiffEntry { return selection.Get().entry }, func(entry *changeDiffEntry) {
			if item := entryData.Peek(); entry != nil && item != nil {
				renderLineSelectionBar(state, model, o, item.file, item.identity, fileKey, entry, selection, handoff)
				return
			}
			renderControls()
		})
	})

	menu.ContextMenu(headerRow, contextOpen, fileMenuGroups, menu.ContextMenuOptions{
		Title:    prop.Str(name),
		Label:    func() string { return panelchrome.TextIn(c, "threadPanelChangesFileMenu", nil) + ": " + filePath },
		OnAction: fileMenuAction,
	})
}
