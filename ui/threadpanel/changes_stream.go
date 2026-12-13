package threadpanel

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderChangesStream(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	filtered []ChangeFile,
	dupPaths map[string]bool,
	activeExpanded map[threadcore.ChangeEntryKey]bool,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	if len(filtered) == 0 {
		ui.Column().Key("stream-empty").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			renderEmptyPanelState(icons.Filter(), panelText("threadPanelChangesEmpty", nil), "")
		})
		return
	}

	separateNoise := prefs.SeparateNoiseFiles()
	normalFiles, noiseFiles := splitNoiseChangeFiles(filtered, separateNoise)
	notesByKey := indexReviewNotesByFileKey(filtered, data.Notes, data.AllowStaging, dupPaths)
	tok := *theme.TokensOf().Peek()
	headerBg := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
	statsColWidth := measureChangesStatsColumnWidth(tok, filtered)

	ui.ScrollView().Key("stream-scroll").TrackScroll(scrollState(&state.Scroll)).
		Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		// Keep stream-content and file section columns unclipped so MyGo Sticky headers work.
		ui.Column().Key("stream-content").Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			renderedCount := 0
			for i := range normalFiles {
				file := normalFiles[i]
				if file.Path == "" {
					continue
				}
				fileKey := changeFileKey(file, data.AllowStaging, dupPaths)
				renderChangeFileSection(state, prefs, data, o, file, fileKey, notesByKey[fileKey], activeExpanded, renderedCount == 0, headerBg, statsColWidth, palette, diffLayout, reduced)
				renderedCount++
			}

			if separateNoise && len(noiseFiles) > 0 {
				renderNoiseGroupSection(state, prefs, data, o, noiseFiles, dupPaths, notesByKey, activeExpanded, renderedCount == 0, headerBg, statsColWidth, palette, diffLayout, reduced)
			}
		})
	})
}

func renderNoiseGroupSection(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	noiseFiles []ChangeFile,
	dupPaths map[string]bool,
	notesByKey map[threadcore.ChangeEntryKey][]threadcore.IndexedNote[ChangeReviewNote],
	activeExpanded map[threadcore.ChangeEntryKey]bool,
	isFirst bool,
	headerBg s.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	groupLabel := panelText("threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
	topBorder := theme.BorderWidthBase
	if isFirst {
		topBorder = 0
	}
	ui.Column().Key("noise-group").Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().Key("noise-header").Style(s.Width(s.Fill), s.Height(changesFileHeaderHeight), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Align(s.Center), s.Background(headerBg), s.BorderColor(seamColor(tok)), s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0)).Children(func() {
			chevron := icons.ChevronRight()
			if state.NoiseGroupOpen {
				chevron = icons.ChevronDown()
			}
			onPanelClick(button.Button(groupLabel, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Content: func() {
					ui.Icon(chevron).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(groupLabel).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				},
			}).Key("noise-toggle").Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Style(s.Padding(0, theme.SpaceTight)).
				Expanded(state.NoiseGroupOpen), func() {
				defer state.Refresh()
				state.NoiseGroupOpen = !state.NoiseGroupOpen
			})
		})
		if state.NoiseGroupOpen {
			for i := range noiseFiles {
				file := noiseFiles[i]
				fileKey := changeFileKey(file, data.AllowStaging, dupPaths)
				renderChangeFileSection(state, prefs, data, o, file, fileKey, notesByKey[fileKey], activeExpanded, false, headerBg, statsColWidth, palette, diffLayout, reduced)
			}
		}
	})
}

func renderChangeFileSection(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey threadcore.ChangeEntryKey,
	fileNotes []threadcore.IndexedNote[ChangeReviewNote],
	activeExpanded map[threadcore.ChangeEntryKey]bool,
	isFirst bool,
	headerBg s.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	viewed := state.isFileViewed(file)
	expanded := state.resolveEntryExpanded(fileKey)

	sec := ui.Column().Key(threadPanelSafeKey("file-", threadcore.ChangeFileElementKey(fileKey))).Style(s.Width(s.Fill), s.MinWidth(0))

	if state.pendingJumpKey.Path != "" && state.pendingJumpKey == fileKey {
		sec.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
		state.pendingJumpKey = threadcore.ChangeEntryKey{}
	}

	sec.Children(func() {
		renderStickyFileHeader(state, data, o, file, fileKey, viewed, expanded, isFirst, headerBg, statsColWidth, palette, reduced)
		if !expanded {
			return
		}
		if file.Kind == ChangeFileBinary {
			renderFileNoticeRow(panelText("threadPanelChangesBinaryNotice", nil), file.Path, changesOpenFileCallback(o), reduced)
			return
		}
		if file.OldText == "" && file.NewText == "" {
			renderFileNoticeRow(panelText("threadPanelChangesEmptyDiff", nil), file.Path, changesOpenFileCallback(o), reduced)
			return
		}

		activeExpanded[fileKey] = true
		entry := state.acquireDiffEntry(fileKey)
		diffHeight := syncChangeDiffEntry(entry, file, diffLayout, state, prefs)
		configureDiffAnnotations(state, data, o, file, fileKey, entry, fileNotes, reduced)

		if o.OnAttachToChat != nil || o.OnAddNote != nil || o.OnSendNoteNow != nil {
			type lineSelection struct {
				lines editor.DiffLineRange
				ok    bool
			}
			var initial lineSelection
			readers.Untrack(func() { initial.lines, initial.ok = entry.state.SelectedLines() })
			selection := ui.NewSignal(initial)
			entry.state.OnLineSelection = func(editor.DiffLineRange) {
				lines, ok := entry.state.SelectedLines()
				selection.Set(lineSelection{lines, ok})
			}
			mount.Keyed(selection.Get, func(sel lineSelection) {
				if sel.ok {
					renderLineSelectionBar(state, data, o, file, fileKey, entry, sel.lines, reduced)
				}
			})
		} else {
			entry.state.OnLineSelection = nil
		}

		diffviewer.DiffViewer(&entry.state, diffviewer.Options{
			Title:            file.Path,
			Height:           diffHeight,
			HideHeader:       true,
			HideStatus:       true,
			Frameless:        true,
			ShowScopeContext: true, ReduceMotion: reduced,
		}).Key("diff")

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
	})
}

func renderStickyFileHeader(
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey threadcore.ChangeEntryKey,
	viewed, expanded, isFirst bool,
	headerBg s.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	name, dir := pathcore.SplitDisplayPath(file.Path)
	if name == "" {
		name = file.Path
	}
	pathTooltip := file.Path
	if file.OldPath != "" && file.OldPath != file.Path {
		pathTooltip = file.OldPath + " → " + file.Path
	}

	nameColor := tok.Text.Primary
	switch file.Kind {
	case ChangeFileAdded:
		nameColor = tok.Status.Success.Text
	case ChangeFileDeleted:
		nameColor = tok.Status.Danger.Text
	}
	if viewed {
		nameColor = tok.Text.Muted
	}

	topBorder := theme.BorderWidthBase
	if isFirst {
		topBorder = 0
	}
	chevron := icons.ChevronRight()
	if expanded {
		chevron = icons.ChevronDown()
	}

	capturedFile := file
	capturedKey := fileKey
	viewedTip := panelText("threadPanelChangesMarkViewed", nil)
	if viewed {
		viewedTip = panelText("threadPanelChangesMarkUnviewed", nil)
	}
	toggleViewed := func() {
		defer state.Refresh()
		next := !viewed
		state.setFileViewed(capturedFile, next)
		if next {
			state.setEntryExpanded(capturedKey, false, true)
		} else {
			state.setEntryExpanded(capturedKey, true, false)
		}
		if o.OnViewedChange != nil {
			o.OnViewedChange(capturedFile.Path, capturedFile.Revision, next)
		}
	}

	fileMenuFlag := state.fileMenuFlag(capturedKey)
	ctxMenuFlag := state.fileCtxMenuFlag(capturedKey)

	headerRow := ui.Row().Key("header").Style(s.Position(s.Sticky), s.Top(0), s.ZIndex(1), s.Width(s.Fill), s.Height(changesFileHeaderHeight), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Background(headerBg), s.BorderColor(seamColor(tok)), s.BorderWidth(topBorder, 0, theme.BorderWidthBase, 0))
	over := hoverOf(headerRow)
	contextOpen := fieldSignal(ctxMenuFlag)
	rowActionsRevealed := func() bool { return over.Get() || headerRow.FocusWithin() || *fileMenuFlag || contextOpen.Get() }
	fileMenuGroups := func() []menu.MenuGroup {
		return buildChangeFileMenu(o, capturedFile, viewedTip, data.AllowStaging, state.ShowFullFile[capturedFile.Path])
	}
	fileMenuAction := changeFileMenuAction(state, data.RootPath, o, capturedFile, toggleViewed)
	headerRow.Children(func() {
		onPanelClick(button.Button(file.Path, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
			Content: func() {
				ui.Icon(chevron).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
				palette.DrawFile(capturedFile.Path, theme.IconSmall, theme.Tint{})
				ui.Text(name).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(nameColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true))
				if dir != "" {
					ui.Text(dir).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				}
			},
		}).Key("toggle").Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Style(s.Padding(0, theme.SpaceTight)).
			KeepFocus().Tooltip(pathTooltip).Expanded(expanded), func() {
			defer state.Refresh()
			next := !expanded
			state.setEntryExpanded(capturedKey, next, false)
			if next {
				state.SelectedPath = capturedFile.Path
				state.selectedStaged = capturedFile.Staged
				state.hasSelectedStaged = true
			}
		})

		ui.Row().Key("controls").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Show(rowActionsRevealed, func() {
				ui.Row().Key("row-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
					if onOpen := changesOpenFileCallback(o); onOpen != nil {
						openTip := panelText("threadPanelOpenInWorkspace", nil)
						isSelectedFile := state.SelectedPath == capturedFile.Path
						renderPromoteTabIconButton("open-file", openTip+": "+capturedFile.Path, openTip, isSelectedFile, o.ReduceMotion, func() {
							onOpen(capturedFile.Path)
						})
					}

					renderFileActionsMenu(state, capturedFile, capturedKey, fileMenuGroups, fileMenuAction, reduced)
				})
			})

			ui.Row().Key("stats-slot").Style(s.MinWidth(statsColWidth), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				diffviewer.DiffStats(changeFileStatsOptions(capturedFile)).Key("stats").Style(s.NoShrink(true))
			})

			renderChangeViewedButton(capturedFile.Path, viewedTip, viewed, headerBg, reduced, toggleViewed)
		})
	})

	menu.ContextMenu(headerRow, contextOpen, fileMenuGroups, menu.ContextMenuOptions{
		Title:    name,
		Label:    panelText("threadPanelChangesFileMenu", nil) + ": " + capturedFile.Path,
		OnAction: fileMenuAction,
	})
}

func renderChangeViewedButton(
	filePath, viewedTip string,
	viewed bool,
	headerBg s.Color,
	reduced bool,
	onToggle func(),
) {
	tok := *theme.TokensOf().Peek()
	iconSize := button.Compact.IconSize()
	if !viewed {
		btn := onPanelClick(button.IconButton(viewedTip+": "+filePath, icons.CircleCheck(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Key("viewed").Selected(true).KeepFocus().Style(s.NoShrink(true)).Tooltip(viewedTip), onToggle)
		btn.Style(s.TextColor(tok.Text.Muted), s.Hover(s.TextColor(tok.Text.Primary)), s.FocusVisible(s.TextColor(tok.Text.Primary)))
		return
	}

	discFill := tok.Text.Primary
	cutoutInk := headerBg
	onPanelClick(button.Button(viewedTip+": "+filePath, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			IconOnly:     true,
			ReduceMotion: reduced,
		},
		Content: func() {
			ui.Box().Key("viewed-disc").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				// Match CircleCheck's outer radius (10/12 of half-box) so toggling
				// between hollow and solid produces zero optical size jump.
				inset := r.W / 12
				disc := ui.Rect{
					X: r.X + inset,
					Y: r.Y + inset,
					W: max(0, r.W-2*inset),
					H: max(0, r.H-2*inset),
				}
				p.Fill(disc, discFill, disc.W/2)
				choiceface.PaintCheckmark(p, disc, 1, cutoutInk)
			})
		},
	}).Key("viewed").Selected(true).KeepFocus().Style(s.NoShrink(true)).Tooltip(viewedTip), onToggle)
}

func buildChangeFileMenu(
	o ChangesOptions,
	file ChangeFile,
	viewedTip string,
	allowStaging, showFull bool,
) []menu.MenuGroup {
	var openItems []menu.Entry
	if o.OnOpenInWorkspace != nil || o.OnOpenFileInTab != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-file",
			Label: panelText("threadPanelOpenInWorkspace", nil),
			Icon:  icons.SquareArrowOutUpLeft(),
		})
	}
	if o.OnOpenExternal != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-external",
			Label: panelText("threadPanelChangesOpenExternal", nil),
			Icon:  icons.FolderOpen(),
		})
	}

	var contextItems []menu.Entry
	if o.OnAttachToChat != nil {
		contextItems = append(contextItems, menu.Entry{
			ID:    "attach-chat",
			Label: panelText("threadPanelChangesAttachToChat", nil),
			Icon:  icons.Paperclip(),
		})
	}
	contextItems = append(contextItems, copyPathMenuEntry(file.Path, false))

	viewItems := []menu.Entry{
		{
			ID:       "show-whole",
			Label:    panelText("threadPanelChangesShowWholeFile", nil),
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
				Label: panelText("threadPanelChangesUnstage", nil),
				Icon:  icons.Minus(),
			})
		} else if !file.Staged && o.OnStageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "stage",
				Label: panelText("threadPanelChangesStage", nil),
				Icon:  icons.Plus(),
			})
		}
	}
	if o.OnRevertFile != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:     "revert",
			Label:  panelText("threadPanelChangesRevert", nil),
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

func changeFileMenuAction(state *ChangesState, rootPath string, o ChangesOptions, file ChangeFile, toggleViewed func()) func(string) {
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
			if o.OnStageFile != nil {
				o.OnStageFile(file.Path)
			}
		case "unstage":
			if o.OnUnstageFile != nil {
				o.OnUnstageFile(file.Path)
			}
		case "revert":
			if o.OnRevertFile != nil {
				o.OnRevertFile(file.Path)
			}
		}
	}
}

func renderFileActionsMenu(
	state *ChangesState,
	file ChangeFile,
	fileKey threadcore.ChangeEntryKey,
	groups func() []menu.MenuGroup,
	onAction func(string),
	reduced bool,
) {
	menuTip := panelText("threadPanelChangesFileMenu", nil)
	openFlag := state.fileMenuFlag(fileKey)

	menu.DropdownMenu(fieldSignal(openFlag), groups, menu.Options{
		Label:     menuTip + ": " + file.Path,
		Placement: menu.MenuBelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				IconOnly:     true,
				ReduceMotion: reduced,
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

func renderFileNoticeRow(message, filePath string, onOpen func(string), reduced bool) {
	tok := *theme.TokensOf().Peek()
	var actions func()
	if onOpen != nil {
		actions = func() {
			openLabel := panelText("threadPanelOpenInWorkspace", nil)
			onPanelClick(button.Button(openLabel, button.Options{
				Icon: icons.SquareArrowOutUpLeft(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).Key("notice-open"), func() {
				onOpen(filePath)
			})
		}
	}
	surface.Banner(surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		HideIcon:   true,
		Borderless: true,
		Message:    message,
		Actions:    actions,
	}).Key("notice").Style(s.Width(s.Fill)).Style(s.Height(changesNoticeRowHeight)).Style(s.Justify(s.SpaceBetween)).Style(s.Padding(0, theme.SpaceGroup)).Style(s.Gap(theme.SpaceInline)).Style(s.Background(tok.Surface.Canvas))
}

func changeFileStatsOptions(file ChangeFile) diffviewer.DiffStatsOptions {
	if file.Kind == ChangeFileBinary {
		return diffviewer.DiffStatsOptions{
			Status:   diffviewer.StatsBinary,
			Variant:  diffviewer.StatsNumbers,
			OmitZero: true,
		}
	}
	return diffviewer.DiffStatsOptions{
		Added:    file.Added,
		Deleted:  file.Deleted,
		Status:   diffviewer.StatsComplete,
		Variant:  diffviewer.StatsNumbers,
		OmitZero: true,
	}
}

func changeFileStatsInfo(f ChangeFile) (string, threadcore.ChangeFileKind, uint64, uint64) {
	return f.Path, threadcore.ChangeFileKind(f.Kind), f.Added, f.Deleted
}

// measureChangesStatsColumnWidth returns a uniform right-aligned slot width for
// DiffStats across all visible rows so hover-revealed row actions stay aligned
// on one vertical rail whether a row shows "+14 −4", "+16", or a binary tag.
func measureChangesStatsColumnWidth(tok theme.Tokens, files []ChangeFile) float32 {
	if len(files) == 0 {
		return 0
	}
	ext := threadcore.ComputeDiffStatsExtremes(files, changeFileStatsInfo)

	measureStat := func(text string) float32 {
		w := ui.Untrack(func() float32 {
			return textmeasure.MeasureWidth(textmeasure.Key{Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Features: "tnum"})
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
			return textmeasure.MeasureWidth(textmeasure.Key{Text: panelText("inlineStatsBinary", nil), Font: tok.Typography.UIFont, Size: tok.Typography.Micro, Weight: 500})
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
	oldBuf := editor.NewBuffer(oldText)
	newBuf := editor.NewBuffer(newText)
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

func syncChangeDiffEntry(entry *changeDiffEntry, file ChangeFile, layout editor.DiffLayout, state *ChangesState, prefs *ChangesPrefs) float32 {
	ignoreWS := prefs != nil && prefs.IgnoreWhitespace
	wrapLines := prefs != nil && prefs.WrapLines
	key := makeChangesDiffKey(file, ignoreWS)
	if !entry.synced || entry.diffKey != key {
		if entry.synced && state.draftActive && state.draftFileKey == entry.key && entry.diffKey.ContentChanged(key) {
			clearInlineDraft(state)
		}
		oldSrc, newSrc := file.OldText, file.NewText
		if ignoreWS {
			oldSrc, newSrc = textdiffcore.AlignIgnoreWhitespace(oldSrc, newSrc)
		}
		syncReadOnlyDiffBuffers(&entry.state, file.Path, file.Language, oldSrc, newSrc)
		entry.diffKey = key
		entry.synced = true
	}
	entry.state.Editable = false
	entry.state.Wrap = wrapLines
	entry.state.LineSelection = true
	entry.state.Layout = layout

	if state.ShowFullFile[file.Path] {
		entry.state.ContextLines = max(entry.state.Old.LineCount(), entry.state.New.LineCount()) + 1
	} else {
		entry.state.ContextLines = 0
	}

	if state.isEntryLarge(entry.key, file) {
		entry.state.FitContent = false
		entry.state.NoScrollbars = false
		return changesLargeDiffHeight
	}
	entry.state.FitContent = true
	entry.state.NoScrollbars = true
	return 0
}
