package threadpanel

import (
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func changesHeaderBg(tok *theme.Tokens) s.Color {
	return theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
}

type changeStreamItem struct {
	file    ChangeFile
	fileKey threadcore.ChangeEntryKey
	notes   []indexedReviewNote
	isFirst bool
}

type changesStreamModel struct {
	snap          *changesViewSnap
	normalKeys    []string
	noiseKeys     []string
	entries       map[string]changeStreamItem
	separateNoise bool
	noiseOpen     bool
	statsColWidth float32
}

func renderChangesStream(
	state *ChangesState,
	prefs *ChangesPrefs,
	snapReader ui.Reader[*changesViewSnap],
	filtered ui.Reader[*[]ChangeFile],
	o ChangesOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	statsColWidth := ui.NewMemo(func() float32 {
		files := *filtered.Get()
		locale := c.Locale()
		tok := *tokens.Get()
		return measureChangesStatsColumnWidth(c, tok, locale, files)
	})

	model := ui.NewMemo(func() *changesStreamModel {
		snap := snapReader.Get()
		files := *filtered.Get()
		separateNoise := prefs.SeparateNoiseFiles()
		normalFiles, noiseFiles := splitNoiseChangeFiles(files, separateNoise)
		notesByKey := indexReviewNotesByFileKey(files, snap.data.Notes, snap.data.AllowStaging, snap.dupPaths)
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
				file:    file,
				fileKey: fk,
				notes:   notesByKey[fk],
				isFirst: rendered == 0,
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
					file:    file,
					fileKey: fk,
					notes:   notesByKey[fk],
					isFirst: false,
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
			statsColWidth: 0,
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
			if state.resolveEntryExpanded(item.fileKey) && item.file.Kind != ChangeFileBinary && (item.file.OldText != "" || item.file.NewText != "") {
				activeExpanded[item.fileKey] = true
			}
		}
		if m.separateNoise && m.noiseOpen {
			for _, ek := range m.noiseKeys {
				item := m.entries[ek]
				if state.resolveEntryExpanded(item.fileKey) && item.file.Kind != ChangeFileBinary && (item.file.OldText != "" || item.file.NewText != "") {
					activeExpanded[item.fileKey] = true
				}
			}
		}
		state.pruneSnapshotState(m.snap.data.Files, m.snap.data.AllowStaging, m.snap.dupPaths, activeExpanded)
	}
	pruneNow(model.Peek())
	ui.Watch(model.Get, func(next, _ *changesStreamModel) {
		pruneNow(next)
	})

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
	state *ChangesState,
	prefs *ChangesPrefs,
	model ui.Reader[*changesStreamModel],
	statsColWidth ui.Reader[float32],
	o ChangesOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	groupLabel := func() string {
		return panelTextIn(c, "threadPanelChangesNoiseGroup", map[string]any{"count": len(model.Get().noiseKeys)})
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
			seamBorderColor(tokens),
			s.Dynamic(func() s.Attr {
				topBorder := theme.BorderWidthBase
				if isFirst.Get() {
					topBorder = 0
				}
				return s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0)
			}),
		).Children(func() {
			bindPanelClick(button.Button(groupLabel, button.Options{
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
	ok    bool
}

func renderChangeFileSection(
	state *ChangesState,
	prefs *ChangesPrefs,
	model ui.Reader[*changesStreamModel],
	statsColWidth ui.Reader[float32],
	o ChangesOptions,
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
		return a.file == b.file && a.fileKey == b.fileKey && a.isFirst == b.isFirst && slices.Equal(a.notes, b.notes)
	})

	initItem := entryData.Peek()
	if initItem == nil {
		return
	}
	fileKey := initItem.fileKey

	sec := ui.Column().Key(threadPanelSafeKey("file-", elemKey)).Style(s.Width(s.Fill), s.MinWidth(0))

	checkPendingJump := func() {
		if state.pendingJumpKey.Path != "" && state.pendingJumpKey == fileKey {
			sec.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
			state.pendingJumpKey = threadcore.ChangeEntryKey{}
		}
	}
	checkPendingJump()
	readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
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
		renderStickyFileHeader(state, model, entryData, statsColWidth, o, fileKey, expandedMemo)

		ui.Show(expandedMemo, func() {
			bodyKind := ui.NewMemo(func() int {
				cur := entryData.Get()
				if cur == nil {
					return -1
				}
				if cur.file.Kind == ChangeFileBinary {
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
				ui.OnCleanup(func() { entry.detachDiffUI(owner) })

				diffRev := ui.NewSignal(uint64(0)).OwnedWrite()
				syncEntry := func(m *changesStreamModel, item *changeStreamItem) (float32, bool) {
					h, diffChanged := syncChangeDiffEntry(entry, item.file, m.snap.diffLayout, state, prefs)
					annChanged := configureDiffAnnotations(state, m.snap.data, o, item.file, item.fileKey, entry, item.notes)
					return h, diffChanged || annChanged
				}
				diffHeight, _ := syncEntry(model.Peek(), cur)

				var syncSelection func()
				if o.OnAttachToChat != nil || o.OnAddNote != nil || o.OnSendNoteNow != nil {
					readSel := func() *diffLineSelection {
						var res *diffLineSelection
						readers.Untrack(func() {
							if lines, ok := entry.state.SelectedLines(); ok {
								res = &diffLineSelection{lines: lines, ok: true}
							}
						})
						return res
					}
					selection := ui.NewSignal(readSel())
					syncSelection = func() {
						next := readSel()
						cur := selection.Peek()
						same := (cur == nil && next == nil) || (cur != nil && next != nil && *cur == *next)
						if !same {
							selection.Set(next)
						}
					}
					entry.state.OnLineSelection = func(editor.DiffLineRange) {
						syncSelection()
					}
					ui.DynamicOn(selection.Get, func(sel *diffLineSelection) {
						if sel != nil && sel.ok {
							m := model.Peek()
							item := entryData.Peek()
							if m != nil && item != nil {
								renderLineSelectionBar(state, m.snap.data, o, item.file, item.fileKey, entry, sel.lines)
							}
						}
					})
				} else {
					entry.state.OnLineSelection = nil
				}

				readers.WatchChange(func() any {
					m := model.Get()
					item := entryData.Get()
					return struct {
						snap *changesViewSnap
						item *changeStreamItem
						rev  uint64
					}{m.snap, item, state.changes()}
				}, func() {
					m := model.Peek()
					item := entryData.Peek()
					if m == nil || item == nil {
						return
					}
					_, changed := syncEntry(m, item)
					if syncSelection != nil {
						syncSelection()
					}
					if changed {
						entry.state.Refresh()
						diffRev.Set(diffRev.Peek() + 1)
					}
				})

				diffviewer.DiffViewer(&entry.state, diffviewer.Options{
					Title:            prop.Str(cur.file.Path),
					Height:           diffHeight,
					HideHeader:       true,
					HideStatus:       true,
					Frameless:        true,
					ShowScopeContext: true,
					Revision:         diffRev.Get,
				}).Key("diff").Style(s.Width(s.Fill), s.MinWidth(0))

				schedulePendingScroll := func() {
					if state.pendingScrollLine <= 0 || state.pendingScrollFileKey != fileKey {
						return
					}
					mount.ScheduleAction(func() {
						if state.pendingScrollLine > 0 && state.pendingScrollFileKey == fileKey && !entry.state.FitContent && !entry.state.Comparing() {
							side := editor.DiffNew
							if state.pendingScrollOld {
								side = editor.DiffOld
							}
							top := entry.state.LineTop(side, state.pendingScrollLine-1)
							if top >= 0 {
								entry.state.SetScrollY(top)
							}
							state.pendingScrollFileKey = threadcore.ChangeEntryKey{}
							state.pendingScrollLine = 0
							state.pendingScrollOld = false
						}
					})
				}
				schedulePendingScroll()
				readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
					schedulePendingScroll()
				})
			})
		})
	})
}

func renderStickyFileHeader(
	state *ChangesState,
	model ui.Reader[*changesStreamModel],
	entryData ui.Reader[*changeStreamItem],
	statsColWidth ui.Reader[float32],
	o ChangesOptions,
	fileKey threadcore.ChangeEntryKey,
	expandedMemo ui.Reader[bool],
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
		return state.isFileViewed(cur.file)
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
			case ChangeFileAdded:
				return tok.Status.Success.Text
			case ChangeFileDeleted:
				return tok.Status.Danger.Text
			}
		}
		return tok.Text.Primary
	}
	viewedTip := func() string {
		if viewedMemo.Get() {
			return panelTextIn(c, "threadPanelChangesMarkUnviewed", nil)
		}
		return panelTextIn(c, "threadPanelChangesMarkViewed", nil)
	}
	toggleViewed := func() {
		cur := entryData.Peek()
		if cur == nil {
			return
		}
		defer state.Refresh()
		next := !state.isFileViewed(cur.file)
		state.setFileViewed(cur.file, next)
		if next {
			state.setEntryExpanded(fileKey, false, true)
		} else {
			state.setEntryExpanded(fileKey, true, false)
		}
		if o.OnViewedChange != nil {
			o.OnViewedChange(cur.file.Path, cur.file.Revision, next)
		}
	}

	fileMenuFlag := state.fileMenuFlag(fileKey)
	ctxMenuFlag := state.fileCtxMenuFlag(fileKey)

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
		seamBorderColor(tokens),
		s.Dynamic(func() s.Attr {
			topBorder := theme.BorderWidthBase
			if cur := entryData.Get(); cur != nil && cur.isFirst {
				topBorder = 0
			}
			return s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0)
		}),
	)
	over := hoverOf(headerRow)
	contextOpen := fieldBool(ctxMenuFlag)
	rowActionsRevealed := func() bool { return over.Get() || headerRow.FocusWithin() || *fileMenuFlag || contextOpen.Get() }
	fileMenuGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		m := model.Get()
		cur := entryData.Get()
		if m == nil || cur == nil {
			return nil
		}
		allowRevert := changesActiveScope(m.snap.data) == ChangeScopeUncommitted
		return buildChangeFileMenu(c, o, cur.file, viewedTip(), m.snap.data.AllowStaging, allowRevert, state.ShowFullFile[cur.file.Path])
	}
	fileMenuAction := func(id string) {
		m := model.Peek()
		cur := entryData.Peek()
		if m == nil || cur == nil {
			return
		}
		allowRevert := changesActiveScope(m.snap.data) == ChangeScopeUncommitted
		changeFileMenuAction(state, m.snap.data.RootPath, o, cur.file, m.snap.data.AllowStaging, allowRevert, toggleViewed)(id)
	}
	headerRow.Children(func() {
		bindPanelClick(button.Button(filePath, button.Options{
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
				ui.Text(name).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.TextColor(nameColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true))
				if dir != "" {
					ui.Text(dir).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				}
			},
		}).Key("toggle").Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, theme.SpaceTight)).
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

		ui.Row().Key("controls").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Show(rowActionsRevealed, func() {
				ui.Row().Key("row-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
					if onOpen := changesOpenFileCallback(o); onOpen != nil {
						openTip := i18n.Live(c, "threadPanelOpenInWorkspace")
						isSelectedFile := state.SelectedPath == filePath
						renderPromoteTabIconButton("open-file", func() string { return openTip() + ": " + filePath }, openTip, isSelectedFile, func() {
							onOpen(filePath)
						})
					}

					renderFileActionsMenu(state, filePath, fileKey, fileMenuGroups, fileMenuAction)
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
				renderChangeViewedButton(filePath, viewedTip, viewed, toggleViewed)
			})
		})
	})

	menu.ContextMenu(headerRow, contextOpen, fileMenuGroups, menu.ContextMenuOptions{
		Title:    prop.Str(name),
		Label:    func() string { return panelTextIn(c, "threadPanelChangesFileMenu", nil) + ": " + filePath },
		OnAction: fileMenuAction,
	})
}

func renderChangeViewedButton(
	filePath string,
	viewedTip prop.Text,
	viewed bool,
	onToggle func(),
) {
	iconSize := button.Compact.IconSize()
	btnLabel := func() string { return prop.ReadText(viewedTip) + ": " + filePath }
	if !viewed {
		btn := bindPanelClick(button.IconButton(btnLabel, icons.CircleCheck(), button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Key("viewed").Selected(true).KeepFocus().Style(s.NoShrink(true)).Tooltip(viewedTip), onToggle)
		btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			hot := s.TextColor(tok.Text.Primary)
			return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
		}))
		return
	}

	bindPanelClick(button.Button(btnLabel, button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
		Content: func() {
			discBox := ui.Box().Key("viewed-disc").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true)
			paintutil.ObserveTheme(discBox)
			discBox.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				tok := theme.TokensPtrFor(p.Theme())
				// Match CircleCheck's outer radius (10/12 of half-box) so toggling
				// between hollow and solid produces zero optical size jump.
				inset := r.W / 12
				disc := ui.Rect{
					X: r.X + inset,
					Y: r.Y + inset,
					W: max(0, r.W-2*inset),
					H: max(0, r.H-2*inset),
				}
				p.Fill(disc, tok.Text.Primary, disc.W/2)
				choiceface.PaintCheckmark(p, disc, 1, changesHeaderBg(tok))
			})
		},
	}).Key("viewed").Selected(true).KeepFocus().Style(s.NoShrink(true)).Tooltip(viewedTip), onToggle)
}

func buildChangeFileMenu(
	c *ui.Context,
	o ChangesOptions,
	file ChangeFile,
	viewedTip string,
	allowStaging, allowRevert, showFull bool,
) []menu.MenuGroup {
	var openItems []menu.Entry
	if o.OnOpenInWorkspace != nil || o.OnOpenFileInTab != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-file",
			Label: panelTextIn(c, "threadPanelOpenInWorkspace", nil),
			Icon:  icons.SquareArrowOutUpLeft(),
		})
	}
	if o.OnOpenExternal != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-external",
			Label: panelTextIn(c, "threadPanelChangesOpenExternal", nil),
			Icon:  icons.FolderOpen(),
		})
	}

	var contextItems []menu.Entry
	if o.OnAttachToChat != nil {
		contextItems = append(contextItems, menu.Entry{
			ID:    "attach-chat",
			Label: panelTextIn(c, "threadPanelChangesAttachToChat", nil),
			Icon:  icons.Paperclip(),
		})
	}
	contextItems = append(contextItems, copyPathMenuEntry(c, file.Path, false))

	viewItems := []menu.Entry{
		{
			ID:       "show-whole",
			Label:    panelTextIn(c, "threadPanelChangesShowWholeFile", nil),
			Control:  menu.MenuControlSwitch,
			Checked:  ui.NewSignal(showFull),
			Disabled: file.Kind == ChangeFileBinary,
		},
		{
			ID:    "toggle-viewed",
			Label: viewedTip,
			Icon:  icons.Check(),
		},
	}

	var actionItems []menu.Entry
	if allowStaging {
		if file.Staged && o.OnUnstageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "unstage",
				Label: panelTextIn(c, "threadPanelChangesUnstage", nil),
				Icon:  icons.Minus(),
			})
		} else if !file.Staged && o.OnStageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "stage",
				Label: panelTextIn(c, "threadPanelChangesStage", nil),
				Icon:  icons.Plus(),
			})
		}
	}
	if allowRevert && o.OnRevertFile != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:     "revert",
			Label:  panelTextIn(c, "threadPanelChangesRevert", nil),
			Icon:   icons.Undo2(),
			Danger: true,
		})
	}

	var groups []menu.MenuGroup
	if len(openItems) > 0 {
		groups = append(groups, menu.MenuGroup{ID: "open", Items: openItems})
	}
	groups = append(groups,
		menu.MenuGroup{ID: "context", Items: contextItems},
		menu.MenuGroup{ID: "view", Items: viewItems},
	)
	if len(actionItems) > 0 {
		groups = append(groups, menu.MenuGroup{ID: "actions", Items: actionItems})
	}

	return groups
}

func changeFileMenuAction(state *ChangesState, rootPath string, o ChangesOptions, file ChangeFile, allowStaging, allowRevert bool, toggleViewed func()) func(string) {
	return func(id string) {
		if handleCopyPathAction(id, rootPath, file.Path, nil) {
			return
		}
		switch id {
		case "attach-chat":
			if o.OnAttachToChat != nil {
				o.OnAttachToChat(ChangeSelectionRef{
					Path: file.Path,
					Side: editor.DiffNew,
				})
			}
		case "show-whole":
			state.setShowFullFile(file.Path, !state.ShowFullFile[file.Path])
			state.Refresh()
		case "toggle-viewed":
			toggleViewed()
		case "open-file":
			if onOpen := changesOpenFileCallback(o); onOpen != nil {
				onOpen(file.Path)
			}
		case "open-external":
			if o.OnOpenExternal != nil {
				o.OnOpenExternal(file.Path)
			}
		case "stage":
			if allowStaging && !file.Staged && o.OnStageFile != nil {
				o.OnStageFile(file.Path)
			}
		case "unstage":
			if allowStaging && file.Staged && o.OnUnstageFile != nil {
				o.OnUnstageFile(file.Path)
			}
		case "revert":
			if allowRevert && o.OnRevertFile != nil {
				o.OnRevertFile(file.Path)
			}
		}
	}
}

func renderFileActionsMenu(
	state *ChangesState,
	filePath string,
	fileKey threadcore.ChangeEntryKey,
	groups func() []menu.MenuGroup,
	onAction func(string),
) {
	c := ui.Current()
	menuTip := i18n.Live(c, "threadPanelChangesFileMenu")
	openFlag := state.fileMenuFlag(fileKey)

	menu.DropdownMenu(fieldBool(openFlag), groups, menu.Options{
		Label:     func() string { return menuTip() + ": " + filePath },
		Placement: menu.MenuBelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: onAction,
	}).Key("file-menu").Tooltip(menuTip)
}

func changesOpenFileCallback(o ChangesOptions) func(string) {
	if o.OnOpenFileInTab != nil {
		return o.OnOpenFileInTab
	}
	return o.OnOpenInWorkspace
}

func renderFileNoticeRow(message prop.Text, filePath string, onOpen func(string)) {
	c := ui.Current()
	var actions func()
	if onOpen != nil {
		actions = func() {
			openLabel := i18n.Live(c, "threadPanelOpenInWorkspace")
			bindPanelClick(button.Button(openLabel, button.Options{
				Icon: icons.SquareArrowOutUpLeft,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				},
			}).Key("notice-open"), func() {
				onOpen(filePath)
			})
		}
	}
	surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerNeutral },
		HideIcon:   true,
		Borderless: true,
		Message:    message,
		Actions:    actions,
	}).Key("notice").Style(
		s.Width(s.Fill),
		s.Height(changesNoticeRowHeight),
		s.Justify(s.SpaceBetween),
		s.Padding(0, theme.SpaceGroup),
		s.Gap(theme.SpaceInline),
		s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
	)
}

func changeFileDiffCounts(file ChangeFile) diffviewer.DiffCounts {
	if file.Kind == ChangeFileBinary {
		return diffviewer.DiffCounts{Status: diffviewer.StatsBinary}
	}
	return diffviewer.DiffCounts{
		Added:   file.Added,
		Deleted: file.Deleted,
		Status:  diffviewer.StatsComplete,
	}
}

func changeFileStatsOptions() diffviewer.DiffStatsOptions {
	return diffviewer.DiffStatsOptions{
		Variant:  diffviewer.StatsNumbers,
		OmitZero: true,
	}
}

// measureChangesStatsColumnWidth returns a uniform right-aligned slot width for
// DiffStats across all visible rows so hover-revealed row actions stay aligned
// on one vertical rail whether a row shows "+14 −4", "+16", or a binary tag.
func measureChangesStatsColumnWidth(c *ui.Context, tok theme.Tokens, locale string, files []ChangeFile) float32 {
	if len(files) == 0 {
		return 0
	}
	ext := threadcore.ComputeDiffStatsExtremes(len(files), func(i int) (string, threadcore.ChangeFileKind, uint64, uint64) {
		f := files[i]
		return f.Path, threadcore.ChangeFileKind(f.Kind), f.Added, f.Deleted
	})

	var widths *textmeasure.Table
	measureStat := func(text string) float32 {
		w := ui.Untrack(func() float32 {
			return widths.MeasureIn(c, textmeasure.Key{Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Features: "tnum"})
		})
		return w
	}

	var maxW float32
	if ext.HasBoth {
		addW := measureStat("+" + strconv.FormatUint(ext.BestBothA, 10))
		delW := measureStat("−" + strconv.FormatUint(ext.BestBothD, 10))
		maxW = max(maxW, addW+4+delW)
	}
	if ext.HasOnlyA {
		maxW = max(maxW, measureStat("+"+strconv.FormatUint(ext.MaxOnlyA, 10)))
	}
	if ext.HasOnlyD {
		maxW = max(maxW, measureStat("−"+strconv.FormatUint(ext.MaxOnlyD, 10)))
	}
	if ext.HasBinary {
		binW := ui.Untrack(func() float32 {
			return widths.MeasureIn(c, textmeasure.Key{Text: panelTextFor(locale, "inlineStatsBinary", nil), Font: tok.Typography.UIFont, Size: tok.Typography.Micro, Weight: 500})
		})
		// DiffStats renders binary tag with Padding(1, 4) and 1-DIP border on each side.
		maxW = max(maxW, binW+10)
	}
	if maxW <= 0 {
		return 0
	}
	return float32(math.Ceil(float64(maxW)))
}

func syncReadOnlyDiffBuffers(ds *editor.DiffState, filePath, language, oldText, newText string) {
	oldBuf, newBuf := newDiffBuffers(oldText, newText)
	var lang *editor.Language
	if language != "" {
		lang = editor.LanguageNamed(language)
	}
	if lang == nil && filePath != "" {
		lang = editor.LanguageFor(filePath)
	}
	if lang != nil {
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	ds.Old = oldBuf
	ds.New = newBuf
	mount.ScheduleAction(func() {
		if ds.Old == oldBuf && ds.New == newBuf {
			ds.SetScrollY(0)
			ds.SetSelectedLines(editor.DiffLineRange{}, false)
		}
	})
}

func syncChangeDiffEntry(entry *changeDiffEntry, file ChangeFile, layout editor.DiffLayout, state *ChangesState, prefs *ChangesPrefs) (float32, bool) {
	ignoreWS := prefs != nil && prefs.IgnoreWhitespace
	wrapLines := prefs != nil && prefs.WrapLines
	changed := false
	key := makeChangesDiffKey(file, ignoreWS)
	if !entry.synced || entry.diffKey != key {
		if entry.synced && state.draft != nil && state.draft.fileKey == entry.key && entry.diffKey.ContentChanged(key) {
			clearInlineDraft(state)
		}
		oldSrc, newSrc := file.OldText, file.NewText
		if ignoreWS {
			oldSrc, newSrc = textdiffcore.AlignIgnoreWhitespace(oldSrc, newSrc)
		}
		syncReadOnlyDiffBuffers(&entry.state, file.Path, file.Language, oldSrc, newSrc)
		entry.diffKey = key
		entry.synced = true
		changed = true
	}
	if entry.state.Editable {
		entry.state.Editable = false
		changed = true
	}
	if entry.state.Wrap != wrapLines {
		entry.state.Wrap = wrapLines
		changed = true
	}
	if !entry.state.LineSelection {
		entry.state.LineSelection = true
		changed = true
	}
	if entry.state.Layout != layout {
		entry.state.Layout = layout
		changed = true
	}

	wantContext := 0
	if state.ShowFullFile[file.Path] {
		wantContext = max(entry.state.Old.LineCount(), entry.state.New.LineCount()) + 1
	}
	if entry.state.ContextLines != wantContext {
		entry.state.ContextLines = wantContext
		changed = true
	}

	if state.isEntryLarge(entry.key, file) {
		if entry.state.FitContent || entry.state.NoScrollbars {
			entry.state.FitContent = false
			entry.state.NoScrollbars = false
			changed = true
		}
		return changesLargeDiffHeight, changed
	}
	if !entry.state.FitContent || !entry.state.NoScrollbars {
		entry.state.FitContent = true
		entry.state.NoScrollbars = true
		changed = true
	}
	return 0, changed
}
