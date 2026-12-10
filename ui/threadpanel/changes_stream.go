package threadpanel

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderChangesStream(
	c *ui.Context,
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	filtered []ChangeFile,
	dupPaths, activeExpanded map[string]bool,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	if len(filtered) == 0 {
		ui.Column(c.Key("stream-empty")).Grow(1).FillHeight().MinWidth(0).MinHeight(0).Children(func() {
			renderEmptyPanelState(c, icons.Filter(), panelText(c, "threadPanelChangesEmpty", nil), "")
		})
		return
	}

	separateNoise := prefs.SeparateNoiseFiles()
	normalFiles, noiseFiles := splitNoiseChangeFiles(filtered, separateNoise)
	notesByKey := indexReviewNotesByFileKey(filtered, data.Notes, data.AllowStaging, dupPaths)
	tok := theme.TokensOf(c)
	headerBg := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
	statsColWidth := measureChangesStatsColumnWidth(c, tok, filtered)

	ui.Scroll(c.Key("stream-scroll")).TrackScroll(&state.Scroll).
		Grow(1).FillHeight().MinWidth(0).MinHeight(0).Children(func() {
		// Keep stream-content and file section columns unclipped so MyGo Sticky headers work.
		ui.Column(c.Key("stream-content")).FillWidth().MinWidth(0).Children(func() {
			renderedCount := 0
			for i := range normalFiles {
				file := normalFiles[i]
				if file.Path == "" {
					continue
				}
				fileKey := changeFileKey(file, data.AllowStaging, dupPaths)
				renderChangeFileSection(c, state, prefs, data, o, file, fileKey, notesByKey[fileKey], activeExpanded, renderedCount == 0, headerBg, statsColWidth, palette, diffLayout, reduced)
				renderedCount++
			}

			if separateNoise && len(noiseFiles) > 0 {
				renderNoiseGroupSection(c, state, prefs, data, o, noiseFiles, dupPaths, notesByKey, activeExpanded, renderedCount == 0, headerBg, statsColWidth, palette, diffLayout, reduced)
			}
		})
	})
}

func renderNoiseGroupSection(
	c *ui.Context,
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	noiseFiles []ChangeFile,
	dupPaths map[string]bool,
	notesByKey map[string][]indexedChangeNote,
	activeExpanded map[string]bool,
	isFirst bool,
	headerBg ui.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	groupLabel := panelText(c, "threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
	topBorder := theme.BorderWidthBase
	if isFirst {
		topBorder = 0
	}
	ui.Column(c.Key("noise-group")).FillWidth().MinWidth(0).Children(func() {
		ui.Row(c.Key("noise-header")).FillWidth().Height(changesFileHeaderHeight).MinWidth(0).
			Padding(0, theme.SpaceTight).AlignItems(ui.Center).
			Background(headerBg).
			BorderWidth(topBorder, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
			chevron := icons.ChevronRight()
			if state.NoiseGroupOpen {
				chevron = icons.ChevronDown()
			}
			button.Button(c.Key("noise-toggle"), groupLabel, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Content: func() {
					ui.Icon(c, chevron).Size(theme.IconSmall-2, theme.IconSmall-2).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, groupLabel).FontSize(tok.Typography.Caption).FontWeight(500).
						TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
				},
			}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0, theme.SpaceTight).
				Expanded(state.NoiseGroupOpen).OnClick(func() {
				state.NoiseGroupOpen = !state.NoiseGroupOpen
			})
		})
		if state.NoiseGroupOpen {
			for i := range noiseFiles {
				file := noiseFiles[i]
				fileKey := changeFileKey(file, data.AllowStaging, dupPaths)
				renderChangeFileSection(c, state, prefs, data, o, file, fileKey, notesByKey[fileKey], activeExpanded, false, headerBg, statsColWidth, palette, diffLayout, reduced)
			}
		}
	})
}

func renderChangeFileSection(
	c *ui.Context,
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey string,
	fileNotes []indexedChangeNote,
	activeExpanded map[string]bool,
	isFirst bool,
	headerBg ui.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	viewed := state.isFileViewed(file)
	expanded := state.resolveEntryExpanded(file, fileKey)

	sec := ui.Column(c.Key(threadPanelSafeKey("file-", fileKey))).FillWidth().MinWidth(0)
	sec.Bind(handlepool.Local(c, sec, "section-handle"))
	if state.pendingJumpKey != "" && state.pendingJumpKey == fileKey {
		sec.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
		state.pendingJumpKey = ""
	}

	sec.Children(func() {
		renderStickyFileHeader(c, state, data, o, file, fileKey, viewed, expanded, isFirst, headerBg, statsColWidth, palette, reduced)
		if !expanded {
			return
		}
		if file.Kind == ChangeFileBinary {
			renderFileNoticeRow(c, panelText(c, "threadPanelChangesBinaryNotice", nil), file.Path, changesOpenFileCallback(o), reduced)
			return
		}
		if file.OldText == "" && file.NewText == "" {
			renderFileNoticeRow(c, panelText(c, "threadPanelChangesEmptyDiff", nil), file.Path, changesOpenFileCallback(o), reduced)
			return
		}

		activeExpanded[fileKey] = true
		entry := state.acquireDiffEntry(fileKey)
		diffHeight := syncChangeDiffEntry(entry, file, diffLayout, state, prefs)
		configureDiffAnnotations(state, data, o, file, fileKey, entry, fileNotes, reduced)

		if sel, hasSel := entry.state.SelectedLines(); hasSel && (o.OnAttachToChat != nil || o.OnAddNote != nil || o.OnSendNoteNow != nil) {
			renderLineSelectionBar(c, state, data, o, file, fileKey, entry, sel, reduced)
		}

		diffviewer.DiffViewer(c.Key("diff"), &entry.state, diffviewer.Options{
			Title:            file.Path,
			Height:           diffHeight,
			HideHeader:       true,
			HideStatus:       true,
			Frameless:        true,
			ShowScopeContext: true,
		})

		if state.pendingScrollLine > 0 && state.pendingScrollFileKey == fileKey && !entry.state.FitContent && !entry.state.Comparing() {
			side := editor.DiffNew
			if state.pendingScrollOld {
				side = editor.DiffOld
			}
			top := entry.state.LineTop(side, state.pendingScrollLine-1)
			if top >= 0 {
				entry.state.SetScrollY(top)
				c.Invalidate()
			}
			state.pendingScrollFileKey = ""
			state.pendingScrollLine = 0
			state.pendingScrollOld = false
		}
	})
}

func renderStickyFileHeader(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey string,
	viewed, expanded, isFirst bool,
	headerBg ui.Color,
	statsColWidth float32,
	palette icons.FileTypePalette,
	reduced bool,
) {
	tok := theme.TokensOf(c)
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
	viewedTip := panelText(c, "threadPanelChangesMarkViewed", nil)
	if viewed {
		viewedTip = panelText(c, "threadPanelChangesMarkUnviewed", nil)
	}
	toggleViewed := func() {
		next := !viewed
		state.setFileViewed(capturedFile, next)
		if next {
			state.setEntryExpanded(capturedKey, capturedFile.Path, false, true)
		} else {
			state.setEntryExpanded(capturedKey, capturedFile.Path, true, false)
		}
		if o.OnViewedChange != nil {
			o.OnViewedChange(capturedFile.Path, capturedFile.Revision, next)
		}
	}

	fileMenuFlag := state.fileMenuFlag(capturedKey)
	ctxMenuFlag := state.fileCtxMenuFlag(capturedKey)

	headerRow := ui.Row(c.Key("header")).Sticky().Top(0).ZIndex(1).FillWidth().Height(changesFileHeaderHeight).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		Background(headerBg).
		BorderWidth(topBorder, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok))
	rowActionsRevealed := headerRow.Hovered() || headerRow.FocusWithin() || *fileMenuFlag || *ctxMenuFlag
	var fileMenuGroups []menu.MenuGroup
	var fileMenuAction func(string)
	if rowActionsRevealed || *ctxMenuFlag {
		fileMenuGroups, fileMenuAction = buildChangeFileMenu(c, state, data, o, capturedFile, viewedTip, toggleViewed)
	}
	headerRow.Children(func() {
		button.Button(c.Key("toggle"), file.Path, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
			Content: func() {
				ui.Icon(c, chevron).Size(theme.IconSmall-2, theme.IconSmall-2).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				palette.DrawFile(c, capturedFile.Path, theme.IconSmall, theme.Tint{})
				ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(nameColor).SingleLine().Ellipsis("…").MinWidth(0).Shrink(0)
				if dir != "" {
					ui.Text(c, dir).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
				}
			},
		}).Grow(1).MinWidth(0).Justify(ui.Start).Padding(0, theme.SpaceTight).
			KeepFocus().Tooltip(pathTooltip).Expanded(expanded).OnClick(func() {
			next := !expanded
			state.setEntryExpanded(capturedKey, capturedFile.Path, next, false)
			if next {
				state.SelectedPath = capturedFile.Path
				state.selectedStaged = capturedFile.Staged
				state.hasSelectedStaged = true
			}
		})

		ui.Row(c.Key("controls")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			if rowActionsRevealed {
				ui.Row(c.Key("row-actions")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
					if onOpen := changesOpenFileCallback(o); onOpen != nil {
						openTip := panelText(c, "threadPanelOpenInWorkspace", nil)
						isSelectedFile := state.SelectedPath == capturedFile.Path
						renderPromoteTabIconButton(c, "open-file", openTip+": "+capturedFile.Path, openTip, isSelectedFile, reduced, func() {
							onOpen(capturedFile.Path)
						})
					}

					renderFileActionsMenu(c, state, capturedFile, capturedKey, fileMenuGroups, fileMenuAction, reduced)
				})
			}

			ui.Row(c.Key("stats-slot")).MinWidth(statsColWidth).Shrink(0).
				AlignItems(ui.Center).Justify(ui.End).Children(func() {
				diffviewer.DiffStats(c.Key("stats"), changeFileStatsOptions(capturedFile)).Shrink(0)
			})

			renderChangeViewedButton(c, capturedFile.Path, viewedTip, viewed, headerBg, reduced, toggleViewed)
		})
	})

	menu.ContextMenu(c.Key("file-ctx"), headerRow, ctxMenuFlag, fileMenuGroups, menu.ContextMenuOptions{
		Title:    name,
		Label:    panelText(c, "threadPanelChangesFileMenu", nil) + ": " + capturedFile.Path,
		OnAction: fileMenuAction,
	})
}

func renderChangeViewedButton(
	c *ui.Context,
	filePath, viewedTip string,
	viewed bool,
	headerBg ui.Color,
	reduced bool,
	onToggle func(),
) {
	tok := theme.TokensOf(c)
	iconSize := button.Compact.IconSize()
	if !viewed {
		btn := button.IconButton(c.Key("viewed"), viewedTip+": "+filePath, icons.CircleCheck(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Selected(true).KeepFocus().Shrink(0).Tooltip(viewedTip).OnClick(onToggle)
		if !btn.Hovered() && !btn.FocusVisible() {
			btn.TextColor(tok.Text.Muted)
		}
		return
	}

	discFill := tok.Text.Primary
	cutoutInk := headerBg
	button.Button(c.Key("viewed"), viewedTip+": "+filePath, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			IconOnly:     true,
			ReduceMotion: reduced,
		},
		Content: func() {
			ui.Box(c.Key("viewed-disc")).Size(iconSize, iconSize).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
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
	}).Selected(true).KeepFocus().Shrink(0).Tooltip(viewedTip).OnClick(onToggle)
}

func buildChangeFileMenu(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	viewedTip string,
	toggleViewed func(),
) ([]menu.MenuGroup, func(string)) {
	var openItems []menu.Entry
	if o.OnOpenInWorkspace != nil || o.OnOpenFileInTab != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-file",
			Label: panelText(c, "threadPanelOpenInWorkspace", nil),
			Icon:  icons.SquareArrowOutUpLeft(),
		})
	}
	if o.OnOpenExternal != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-external",
			Label: panelText(c, "threadPanelChangesOpenExternal", nil),
			Icon:  icons.FolderOpen(),
		})
	}

	var contextItems []menu.Entry
	if o.OnAttachToChat != nil {
		contextItems = append(contextItems, menu.Entry{
			ID:    "attach-chat",
			Label: panelText(c, "threadPanelChangesAttachToChat", nil),
			Icon:  icons.Paperclip(),
		})
	}
	contextItems = append(contextItems, copyPathMenuEntry(c, file.Path, false))

	showFull := state.ShowFullFile[file.Path]
	viewItems := []menu.Entry{
		{
			ID:       "show-whole",
			Label:    panelText(c, "threadPanelChangesShowWholeFile", nil),
			Control:  menu.MenuControlSwitch,
			Checked:  &showFull,
			Disabled: file.Kind == ChangeFileBinary,
		},
		{
			ID:    "toggle-viewed",
			Label: viewedTip,
			Icon:  icons.Check(),
		},
	}

	var actionItems []menu.Entry
	if data.AllowStaging {
		if file.Staged && o.OnUnstageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "unstage",
				Label: panelText(c, "threadPanelChangesUnstage", nil),
				Icon:  icons.Minus(),
			})
		} else if !file.Staged && o.OnStageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "stage",
				Label: panelText(c, "threadPanelChangesStage", nil),
				Icon:  icons.Plus(),
			})
		}
	}
	if o.OnRevertFile != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:     "revert",
			Label:  panelText(c, "threadPanelChangesRevert", nil),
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

	services := c.Services()
	onAction := func(id string) {
		if handleCopyPathAction(services, id, data.RootPath, file.Path, nil) {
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
			state.setShowFullFile(file.Path, showFull)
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
	return groups, onAction
}

func renderFileActionsMenu(
	c *ui.Context,
	state *ChangesState,
	file ChangeFile,
	fileKey string,
	groups []menu.MenuGroup,
	onAction func(string),
	reduced bool,
) {
	menuTip := panelText(c, "threadPanelChangesFileMenu", nil)
	openFlag := state.fileMenuFlag(fileKey)

	menu.DropdownMenu(c.Key("file-menu"), openFlag, groups, menu.Options{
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
	}).Tooltip(menuTip)
}

func changesOpenFileCallback(o ChangesOptions) func(string) {
	if o.OnOpenFileInTab != nil {
		return o.OnOpenFileInTab
	}
	return o.OnOpenInWorkspace
}

func renderFileNoticeRow(c *ui.Context, message, filePath string, onOpen func(string), reduced bool) {
	tok := theme.TokensOf(c)
	var actions func()
	if onOpen != nil {
		actions = func() {
			openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
			button.Button(c.Key("notice-open"), openLabel, button.Options{
				Icon: icons.SquareArrowOutUpLeft(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
				onOpen(filePath)
			})
		}
	}
	surface.Banner(c.Key("notice"), surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		HideIcon:   true,
		Borderless: true,
		Message:    message,
		Actions:    actions,
	}).FillWidth().Height(changesNoticeRowHeight).Justify(ui.SpaceBetween).
		Padding(0, theme.SpaceGroup).Gap(theme.SpaceInline).
		Background(tok.Surface.Canvas)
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

func uintDigits(v uint64) int {
	n := 1
	for v >= 10 {
		v /= 10
		n++
	}
	return n
}

// measureChangesStatsColumnWidth returns a uniform right-aligned slot width for
// DiffStats across all visible rows so hover-revealed row actions stay aligned
// on one vertical rail whether a row shows "+14 −4", "+16", or a binary tag.
func measureChangesStatsColumnWidth(c *ui.Context, tok theme.Tokens, files []ChangeFile) float32 {
	if len(files) == 0 {
		return 0
	}
	var (
		hasBinary bool
		hasBoth   bool
		bestBothA uint64
		bestBothD uint64
		bestScore int
		hasOnlyA  bool
		maxOnlyA  uint64
		hasOnlyD  bool
		maxOnlyD  uint64
	)
	for i := range files {
		f := files[i]
		if f.Path == "" {
			continue
		}
		if f.Kind == ChangeFileBinary {
			hasBinary = true
			continue
		}
		showA := f.Added > 0 || f.Deleted == 0
		showD := f.Deleted > 0 || f.Added == 0
		switch {
		case showA && showD:
			score := uintDigits(f.Added) + uintDigits(f.Deleted)
			if !hasBoth || score > bestScore || (score == bestScore && f.Added+f.Deleted > bestBothA+bestBothD) {
				hasBoth = true
				bestScore = score
				bestBothA = f.Added
				bestBothD = f.Deleted
			}
		case showA:
			if !hasOnlyA || f.Added > maxOnlyA {
				hasOnlyA = true
				maxOnlyA = f.Added
			}
		case showD:
			if !hasOnlyD || f.Deleted > maxOnlyD {
				hasOnlyD = true
				maxOnlyD = f.Deleted
			}
		}
	}

	measureStat := func(text string) float32 {
		w, _ := c.MeasureText(0, ui.Span{
			Text:     text,
			Font:     tok.Typography.UIFont,
			Size:     tok.Typography.Caption,
			Features: "tnum",
		})
		return w
	}

	var maxW float32
	if hasBoth {
		addW := measureStat("+" + strconv.FormatUint(bestBothA, 10))
		delW := measureStat("−" + strconv.FormatUint(bestBothD, 10))
		maxW = max(maxW, addW+4+delW)
	}
	if hasOnlyA {
		maxW = max(maxW, measureStat("+"+strconv.FormatUint(maxOnlyA, 10)))
	}
	if hasOnlyD {
		maxW = max(maxW, measureStat("−"+strconv.FormatUint(maxOnlyD, 10)))
	}
	if hasBinary {
		binW, _ := c.MeasureText(0, ui.Span{
			Text:   panelText(c, "inlineStatsBinary", nil),
			Font:   tok.Typography.UIFont,
			Size:   tok.Typography.Micro,
			Weight: 500,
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
	ds.SetScrollY(0)
	ds.SetSelectedLines(editor.DiffLineRange{}, false)
}

func syncChangeDiffEntry(entry *changeDiffEntry, file ChangeFile, layout editor.DiffLayout, state *ChangesState, prefs *ChangesPrefs) float32 {
	ignoreWS := prefs != nil && prefs.IgnoreWhitespace
	wrapLines := prefs != nil && prefs.WrapLines
	key := makeChangesDiffKey(file, ignoreWS)
	if !entry.synced || entry.diffKey != key {
		if entry.synced && state.draftActive && state.draftFileKey == entry.key &&
			(entry.diffKey.revision != key.revision ||
				entry.diffKey.oldLen != key.oldLen ||
				entry.diffKey.newLen != key.newLen ||
				entry.diffKey.oldText != key.oldText ||
				entry.diffKey.newText != key.newText) {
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
