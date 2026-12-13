package threadpanel

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveOpenFiles(data FilesData) []string {
	activePath := ""
	if data.Document != nil {
		activePath = data.Document.Path
	}
	return threadcore.ResolveOpenFiles(data.OpenFiles, activePath)
}

func canCloseFiles(o FilesOptions) bool {
	return o.OnCloseFile != nil || o.OnCloseFiles != nil
}

func closeFilesBatch(state *FilesState, o FilesOptions, paths []string) {
	defer state.Refresh()
	if len(paths) == 0 {
		return
	}
	if state != nil && state.PreviewPath != "" && slices.Contains(paths, state.PreviewPath) {
		state.PreviewPath = ""
	}
	if o.OnCloseFiles != nil {
		o.OnCloseFiles(paths)
		return
	}
	if o.OnCloseFile != nil {
		for _, p := range paths {
			o.OnCloseFile(p)
		}
	}
}

func computeVisibleFileTabs(widths []float32, activeIdx int, availW float32, dst []int) ([]int, bool) {
	return threadcore.ComputeVisibleFileTabs(widths, activeIdx, availW, filesTabGap, filesTabOverflowBtnW, dst)
}

func measureFileTabTextWidth(cache *filesTabWidthCache, tok theme.Tokens, name string, isActive, isPreview bool) float32 {
	weight := 400
	if isActive {
		weight = 600
	}
	var widths *textmeasure.Table
	if cache != nil {
		widths = &cache.textWidths
	}
	return ui.Untrack(func() float32 {
		return widths.Measure(textmeasure.Key{
			Text:   name,
			Font:   tok.Typography.UIFont,
			Size:   tok.Typography.Caption,
			Weight: s.Weight(weight),
			Italic: isPreview,
		})
	})
}

func measureFileTabWidth(
	state *FilesState,
	tok theme.Tokens,
	name string,
	isActive, isPreview, showDirty, closable bool,
) float32 {
	var cache *filesTabWidthCache
	if state != nil {
		cache = &state.tabWidthCache
	}
	textW := measureFileTabTextWidth(cache, tok, name, isActive, isPreview)
	// Horizontal padding + file icon + text gap + text.
	w := float32(12) + theme.IconSmall + theme.SpaceMicro + textW + 4
	if showDirty {
		w += 6 + theme.SpaceHairline
	}
	if closable {
		w += button.Mini.Height() + theme.SpaceHairline
	}
	return min(filesTabMaxWidth, max(filesTabMinWidth, w))
}

func renderFilesRow1Header(
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	openFiles []string,
	panelLabel string,
	activeDirty, autoSaveActive, readOnly, wide, inlineNarrowTree, treeVisible, reduced bool,
	palette icons.FileTypePalette,
	panelWidth float32,
) {
	tok := *theme.TokensOf().Peek()
	activePath := ""
	if data.Document != nil {
		activePath = data.Document.Path
	}
	closable := canCloseFiles(o)
	showCollapse := treeVisible && len(data.Tree) > 0

	// Estimate trailing action width before the strip reports measured bounds.
	trailingCount := 2 // tree toggle + options menu
	if showCollapse {
		trailingCount = 3
	}
	trailingEstW := float32(trailingCount)*button.Compact.Height() + float32(trailingCount-1)*theme.SpaceHairline + 2*theme.SpaceTight + theme.SpaceMicro

	ui.Row().Key("top-bar").Style(s.Width(s.Fill), s.Height(filesHeaderRowHeight), s.NoShrink(true), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		leading := ui.Row().Key("tabs-strip").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Ref(&state.tabStripHandle)
		leading.Children(func() {
			size := leading.Size()
			ui.DynamicOn(func() float32 {
				if w := size.Get().Width; isFinitePositive(w) {
					return w
				}
				return max(0, panelWidth-trailingEstW)
			}, func(stripW float32) {
				tok := *theme.TokensOf().Peek()
				if len(openFiles) == 0 {
					state.overflowMenuOpen = false
					ui.Row().Key("header-empty-title").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Icon(icons.FolderOpen()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
						ui.Text(panelLabel).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Secondary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
					})
					return
				}

				widths := state.tabWidthCache.widths[:0]
				if cap(widths) < len(openFiles) {
					widths = make([]float32, len(openFiles))
				} else {
					widths = widths[:len(openFiles)]
				}
				activeIdx := -1
				for i, p := range openFiles {
					name := pathcore.LiteralBase(p)
					if name == "" {
						name = p
					}
					isActive := p == activePath
					if isActive {
						activeIdx = i
					}
					isPreview := state.PreviewTab && state.PreviewPath == p
					showDirty := isActive && activeDirty && !autoSaveActive
					widths[i] = measureFileTabWidth(state, tok, name, isActive, isPreview, showDirty, closable)
				}
				state.tabWidthCache.widths = widths

				visibleIdx, overflow := computeVisibleFileTabs(widths, activeIdx, stripW, state.tabWidthCache.visibleIdx[:0])
				state.tabWidthCache.visibleIdx = visibleIdx
				if !overflow {
					state.overflowMenuOpen = false
				}

				tabsRow := ui.Row().Key("open-tabs").Style(s.Height(s.Fill), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Role(ui.RoleTabList).Label(panelLabel)
				tabsRow.Children(func() {
					for _, idx := range visibleIdx {
						tabPath := openFiles[idx]
						renderFilesTabItem(state, data, o, openFiles, idx, tabPath,
							tabPath == activePath,
							state.PreviewTab && state.PreviewPath == tabPath,
							tabPath == activePath && activeDirty && !autoSaveActive,
							closable,
							widths[idx],
							len(visibleIdx) == 1,
							palette, reduced)
					}
				})

				if overflow {
					renderFilesTabOverflow(state, o, openFiles, activePath, activeDirty && !autoSaveActive, closable, palette, panelWidth, reduced)
				}
			})
		})
		ui.Row().Key("header-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			if showCollapse {
				collapseLabel := panelText("threadPanelFilesCollapseAll", nil)
				onPanelClick(button.IconButton(collapseLabel, icons.ChevronsDownUp(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Key("tree-collapse-all").Tooltip(collapseLabel), func() {
					defer state.Refresh()
					state.Tree.CollapseAll()
				})
			}
			renderFilesTreeToggleButton(state, prefs, o.OnPrefsChange, wide, inlineNarrowTree, treeVisible, reduced)
			renderFilesOptionsMenu(state, prefs, data, o, readOnly, wide, inlineNarrowTree, treeVisible, reduced)
		})
	})
}

func renderFilesTabItem(
	state *FilesState,
	data FilesData,
	o FilesOptions,
	openFiles []string,
	tabIdx int,
	tabPath string,
	isActive, isPreview, showDirty, closable bool,
	tabW float32,
	allowShrink bool,
	palette icons.FileTypePalette,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	name := pathcore.LiteralBase(tabPath)
	if name == "" {
		name = tabPath
	}

	padEnd := float32(6)
	if closable {
		padEnd = 2
	}
	tabBox := ui.Row().Key(threadPanelSafeKey("file-tab-", tabPath)).
		Style(s.Height(26), s.MinWidth(0), s.MaxWidth(tabW), s.Radius(tok.Radius.Control), s.Padding(0, padEnd, 0, 6), s.Gap(0), s.Align(s.Center)).Tooltip(tabPath)
	if allowShrink {
		tabBox.Style(s.Shrink(1))
	} else {
		tabBox.Style(s.Width(tabW)).Style(s.NoShrink(true))
	}
	if isActive {
		bg := tok.Surface.Raised
		if tok.Traits.FlatRestingSurfaces {
			bg = tok.Selection.Surface
		}
		edge := tok.Border.Subtle
		if tok.Traits.StrokeElevation {
			edge = tok.Border.Control
		}
		tabBox.Style(s.Background(bg)).Style(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge))
	} else {
		tabBox.Style(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(s.Transparent))
	}

	midArmed := new(bool)
	tabBox.ObserveInput(func(ev ui.InputEvent) {
		if !closable || ev.Button != 2 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			*midArmed = true
		case ui.InputPointerUp:
			was := *midArmed
			*midArmed = false
			if was && !ev.Canceled {
				closeFilesBatch(state, o, []string{tabPath})
			}
		}
	})

	ink := tok.Text.Secondary
	captionSize := tok.Typography.Caption
	weight := 400
	if isActive {
		ink = tok.Text.Primary
		weight = 600
	}

	tabBox.Children(func() {
		tabBtn := onPanelClick(button.Button(name, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			},
			Content: func() {
				palette.DrawFile(tabPath, theme.IconSmall, theme.Tint{})
				txt := ui.Text(name).Style(s.FontSize(captionSize), s.FontWeight(s.Weight(weight)), s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				if isPreview {
					txt.Style(s.Italic(true))
				}
				if showDirty {
					unsavedLabel := panelText("threadPanelFilesUnsaved", nil)
					badge.Badge(badge.Options{
						Dot:   true,
						Tone:  badge.BadgeWarning,
						Label: unsavedLabel,
					}).Key("dirty-dot").Style(s.Width(6), s.Height(6))
				}
			},
		}).Key("select").Role(ui.RoleTab).Checked(isActive).Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.Shrink(1)).
			Style(s.Justify(s.Start)).Style(s.Padding(0, 2)).Tooltip(tabPath), func() {
			if !isActive || state.narrowTreeView {
				defer state.Refresh()
			}
			state.SelectedPath = tabPath
			if state.narrowTreeView {
				state.narrowTreeView = false
				state.narrowTreeJustOpened = false
			}
			if o.OnSelectFile != nil {
				o.OnSelectFile(tabPath)
			}
		})
		if isPreview {
			tabBtn.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 && ev.Clicks == 2 {
					state.PreviewPath = ""
					state.Refresh()
				}
			})
		}
		if closable {
			closeLabel := panelText("threadPanelFilesCloseTab", nil)
			onPanelClick(button.IconButton(closeLabel+": "+name, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			}).Key("close").Tooltip(closeLabel).Style(s.NoShrink(true)), func() {
				closeFilesBatch(state, o, []string{tabPath})
			})
		}
	})

	// Tab right-click context menu.
	closeGroup := menu.MenuGroup{
		ID: "tab-close",
		Items: []menu.Entry{
			{
				ID:       "close-tab",
				Label:    panelText("threadPanelFilesCloseTab", nil),
				Disabled: !closable,
			},
			{
				ID:       "close-others",
				Label:    panelText("threadPanelFilesCloseOthers", nil),
				Disabled: !closable || len(openFiles) <= 1,
			},
			{
				ID:       "close-right",
				Label:    panelText("threadPanelFilesCloseRight", nil),
				Disabled: !closable || tabIdx >= len(openFiles)-1,
			},
			{
				ID:       "close-all",
				Label:    panelText("threadPanelFilesCloseAll", nil),
				Disabled: !closable,
			},
		},
	}
	groups := []menu.MenuGroup{closeGroup}
	if o.OnOpenInTab != nil {
		groups = append(groups, menu.MenuGroup{
			ID: "tab-open",
			Items: []menu.Entry{
				{
					ID:    "open-in-tab",
					Label: panelText("threadPanelFilesOpenInTab", nil),
					Icon:  icons.SquareArrowOutUpLeft(),
				},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{
		ID:    "tab-copy",
		Items: []menu.Entry{copyPathMenuEntry(tabPath, isActive)},
	})

	rootPath := data.RootPath
	menu.ContextMenu(tabBox, fieldSignal(state.tabMenuFlag(tabPath)), groups, menu.ContextMenuOptions{
		Label: name,
		OnAction: func(id string) {
			if handleCopyPathAction(id, rootPath, tabPath, o.OnCopyPath) {
				return
			}
			switch id {
			case "close-tab":
				closeFilesBatch(state, o, []string{tabPath})
			case "close-others":
				var targets []string
				for _, p := range openFiles {
					if p != tabPath {
						targets = append(targets, p)
					}
				}
				closeFilesBatch(state, o, targets)
			case "close-right":
				if tabIdx+1 < len(openFiles) {
					closeFilesBatch(state, o, slices.Clone(openFiles[tabIdx+1:]))
				}
			case "close-all":
				closeFilesBatch(state, o, slices.Clone(openFiles))
			case "open-in-tab":
				if o.OnOpenInTab != nil {
					o.OnOpenInTab(tabPath)
				}
			}
		},
	})
}

func renderFilesTabOverflow(
	state *FilesState,
	o FilesOptions,
	openFiles []string,
	activePath string,
	activeDirty, closable bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	reduced bool,
) {
	overflowLabel := panelText("threadPanelFilesAllOpenTabs", nil)
	anchor := onPanelClick(button.IconButton(overflowLabel, icons.ChevronDown(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     state.overflowMenuOpen,
		ReduceMotion: reduced,
	}).Key("tabs-overflow").Expanded(state.overflowMenuOpen).Tooltip(overflowLabel).Style(s.NoShrink(true)), func() {
		defer state.Refresh()
		state.overflowMenuOpen = !state.overflowMenuOpen
	})

	popW := min(float32(300), max(float32(200), panelWidth-24))
	surface.PopoverWith(anchor, fieldSignal(&state.overflowMenuOpen), surface.PopoverOptions{
		Placement: surface.PlacementBelowStart,
		Width:     popW,
		Padding:   theme.SpaceMicro,
		Gap:       theme.SpaceHairline,
	}, func() {
		tok := *theme.TokensOf().Peek()
		closeLabel := panelText("threadPanelFilesCloseTab", nil)
		ui.ScrollView().Key("overflow-scroll").Style(s.Width(s.Fill), s.MaxHeight(280), s.MinWidth(0)).Children(func() {
			ui.Column().Key("overflow-list").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
				for _, p := range openFiles {
					filePath := p
					name, dir := pathcore.SplitDisplayPath(filePath)
					if name == "" {
						name = filePath
					}
					isActive := filePath == activePath
					isPreview := state.PreviewTab && state.PreviewPath == filePath
					row := ui.Row().Key(threadPanelSafeKey("ov-", filePath)).Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceHairline))
					row.Children(func() {
						weight := 400
						ink := tok.Text.Primary
						if isActive {
							weight = 600
						}
						onPanelClick(button.Button(filePath, button.Options{
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Compact,
								Selected:     isActive,
								ReduceMotion: reduced,
							},
							Content: func() {
								ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
									if isActive {
										ui.Icon(icons.Check()).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(tok.Brand.Primary))
									}
								})
								palette.DrawFile(filePath, theme.IconSmall, theme.Tint{})
								nameEl := ui.Text(name).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(s.Weight(weight)), s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true))
								if isPreview {
									nameEl.Style(s.Italic(true))
								}
								if dir != "" {
									ui.Text(dir).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
								}
								if isActive && activeDirty {
									badge.Badge(badge.Options{
										Dot:        true,
										Tone:       badge.BadgeWarning,
										Decorative: true,
									}).Style(s.Width(6), s.Height(6))
								}
							},
						}).Key("pick").Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Tooltip(filePath), func() {
							defer state.Refresh()
							state.overflowMenuOpen = false
							state.SelectedPath = filePath
							if state.narrowTreeView {
								state.narrowTreeView = false
								state.narrowTreeJustOpened = false
							}
							if o.OnSelectFile != nil {
								o.OnSelectFile(filePath)
							}
						})
						if closable {
							remaining := len(openFiles) - 1
							onPanelClick(button.IconButton(closeLabel+": "+filePath, icons.X(), button.Style{
								Variant:      button.Quiet,
								Size:         button.Mini,
								ReduceMotion: reduced,
							}).Key("ov-close").Tooltip(closeLabel).Style(s.NoShrink(true)), func() {
								defer state.Refresh()
								if remaining <= 1 {
									state.overflowMenuOpen = false
								}
								closeFilesBatch(state, o, []string{filePath})
							})
						}
					})
				}
			})
		})
	})
}

func renderFilesRow2Header(
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	kind FileKind,
	readOnly bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	reduced bool,
) {
	doc := data.Document
	if doc == nil {
		return
	}
	tok := *theme.TokensOf().Peek()
	docPath := doc.Path
	dirty := ui.Untrack(func() bool { return filesDocDirty(state, prefs, doc, kind, readOnly) })
	autoSaveActive := prefs.AutoSave && !readOnly && o.OnSave != nil
	docReady := !doc.Loading && doc.Error == "" && !doc.TooLarge && kind != FileKindBinary
	isMarkdown := docReady && kind == FileKindMarkdown
	showDualToggle := supportsDualPreviewSource(doc, kind)
	previewMode := prefs.PreviewMode()
	editableCode := showsCodeEditor(doc, kind, previewMode) && !readOnly
	showCodeSave := editableCode && o.OnSave != nil && !prefs.AutoSave &&
		state.Code.Buffer != nil && state.Code.Buffer.Modified()
	compactSwitch := isFinitePositive(panelWidth) && panelWidth < filesCompactSwitchW

	ui.Row().Key("doc-bar").Style(s.Width(s.Fill), s.Height(filesHeaderRowHeight), s.NoShrink(true), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		ui.Row().Key("doc-leading").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
			renderFilesOpenInTabButton(doc, o.OnOpenInTab, o.ReduceMotion)

			displayPath := joinRootPath(data.RootPath, docPath)
			rootPath := data.RootPath
			onCopy := o.OnCopyPath

			pathSlot := ui.Row().Key("header-path-slot").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center))
			over := hoverOf(pathSlot)
			pathHighlighted := func() bool { return over.Get() || pathSlot.FocusWithin() }
			receipt := ui.NewSignal(clipboard.Idle)
			var pathBtn ui.Element
			pathSlot.Children(func() {
				pathBtn = button.Button(displayPath, button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
					Content: func() {
						palette.DrawFile(docPath, theme.IconSmall, theme.Tint{})
						pathInk := theme.Color(func(tok *theme.Tokens) s.Color {
							if pathHighlighted() {
								return tok.Text.Primary
							}
							return tok.Text.Secondary
						})
						ui.Text(displayPath).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(pathInk), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
						if dirty && !autoSaveActive {
							unsavedLabel := panelText("threadPanelFilesUnsaved", nil)
							badge.Badge(badge.Options{
								Dot:   true,
								Tone:  badge.BadgeWarning,
								Label: unsavedLabel,
							}).Key("dirty-dot").Style(s.Width(6), s.Height(6)).Tooltip(unsavedLabel)
						}
						ui.Dynamic(func() {
							switch receipt.Get() {
							case clipboard.Succeeded:
								ui.Icon(icons.Check()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Success.Text })), s.NoShrink(true)).AccessHidden(true)
							case clipboard.Failed:
								ui.Icon(icons.TriangleAlert()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Warning.Text })), s.NoShrink(true)).AccessHidden(true)
							default:
								if pathHighlighted() && displayPath != "" {
									ui.Icon(icons.Copy()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })), s.NoShrink(true)).AccessHidden(true)
								}
							}
						})
					},
				}).Key(threadPanelHashKey("header-path-", rootPath, docPath)).KeepFocus().Style(s.Shrink(1)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Style(s.Padding(0, theme.SpaceMicro))

				status := clipboard.Bind(pathBtn, func() string { return displayPath }, clipboard.Options[string]{Duration: 2 * time.Second, Allow: func() bool { return displayPath != "" }, OnCopied: onCopy})
				readers.WatchSnapshot(status.Get, func(v, _ clipboard.Status) { receipt.Set(v) })
				hint := func() string {
					switch status.Get() {
					case clipboard.Succeeded:
						return panelText("copyCopied", nil)
					case clipboard.Failed:
						return panelText("copyFailed", nil)
					}
					return panelText("threadPanelCopyPath", nil)
				}
				pathBtn.Description(hint).Tooltip(func() string {
					if status.Get() == clipboard.Idle {
						return displayPath + " — " + hint()
					}
					return hint() + ": " + displayPath
				})
			})
			var pathGroups []menu.MenuGroup
			pathGroups = append(pathGroups, menu.MenuGroup{
				ID:    "path-copy",
				Items: []menu.Entry{copyPathMenuEntry(docPath, true)},
			})
			if o.OnOpenInTab != nil && docPath != "" {
				pathGroups = append(pathGroups, menu.MenuGroup{
					ID: "path-open",
					Items: []menu.Entry{
						{
							ID:    "open-in-tab",
							Label: panelText("threadPanelFilesOpenInTab", nil),
							Icon:  icons.SquareArrowOutUpLeft(),
						},
					},
				})
			}
			menu.ContextMenu(pathBtn, fieldSignal(&state.pathMenuOpen), pathGroups, menu.ContextMenuOptions{
				Label: displayPath,
				OnAction: func(id string) {
					if handleCopyPathAction(id, rootPath, docPath, onCopy) {
						return
					}
					if id == "open-in-tab" && o.OnOpenInTab != nil {
						o.OnOpenInTab(docPath)
					}
				},
			})

			if isMarkdown {
				renderFilesFrontmatterTrigger(state, reduced)
			}
		})

		ui.Row().Key("doc-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			if isMarkdown {
				renderFilesMarkdownRow2Actions(state, prefs, docPath, o, readOnly, autoSaveActive, compactSwitch, reduced)
				return
			}

			if editableCode {
				canUndo := state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
				canRedo := state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
				undoLabel := panelText("markdownEditorUndo", nil)
				undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
				onPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canUndo,
					ReduceMotion: reduced,
				}).Key("code-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
					KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
						state.Code.Buffer.Undo()
					}
					state.focusCode = true
				})

				redoLabel := panelText("markdownEditorRedo", nil)
				redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
				onPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canRedo,
					ReduceMotion: reduced,
				}).Key("code-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
						state.Code.Buffer.Redo()
					}
					state.focusCode = true
				})

				if showCodeSave || showDualToggle {
					renderFilesHeaderDivider("code-edit-divider")
				}
			}

			if showCodeSave {
				onSave := o.OnSave
				saveLabel := panelText("threadPanelFilesSave", nil)
				saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
				onPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Key("save-file").KeepFocus().Tooltip(saveTip).Description(saveTip).
					KeyShortcuts(ui.Cmd, ui.KeyS), func() {
					if state.marked == nil && state.Code.Buffer != nil {
						state.saveDocument(state.codeSyncedKey, state.Code.Buffer.String(), onSave)
						state.Refresh()
					}
				})
			}

			if showDualToggle {
				if compactSwitch {
					toggleLabel := panelText("threadPanelFilesViewSource", nil)
					toggleIcon := icons.Code()
					if !previewMode {
						toggleLabel = panelText("threadPanelFilesViewPreview", nil)
						toggleIcon = icons.Eye()
					}
					onPanelClick(button.IconButton(toggleLabel, toggleIcon, button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						Selected:     !previewMode,
						ReduceMotion: reduced,
					}).Key("preview-toggle").KeepFocus().Tooltip(toggleLabel), func() {
						defer state.Refresh()
						prefs.DisablePreview = !prefs.DisablePreview
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					})
				} else {
					if previewMode {
						state.dualModeSel = "preview"
					} else {
						state.dualModeSel = "source"
					}
					segmented.Segmented(fieldSignal(&state.dualModeSel), []segmented.SegmentOption{
						{ID: "preview", Label: panelText("threadPanelFilesViewPreview", nil)},
						{ID: "source", Label: panelText("markdownEditorModeSource", nil)},
					}, segmented.Options{
						Label:        panelText("markdownEditorModeLabel", nil),
						Size:         button.Compact,
						ReduceMotion: reduced,
						OnChange: func(id string) {
							defer state.Refresh()
							nextDisable := id != "preview"
							if prefs.DisablePreview != nextDisable {
								prefs.DisablePreview = nextDisable
								notifyFilesPrefsChange(o.OnPrefsChange, prefs)
							}
						},
					}).Key("preview-toggle").Style(s.NoShrink(true))
				}
			}
		})
	})
}

func renderFilesFrontmatterTrigger(state *FilesState, reduced bool) {
	fm := ui.Untrack(state.Markdown.Frontmatter)
	if fm == "" {
		return
	}
	lines := readers.UntrackValue(state.Markdown.Info).FrontmatterLines
	trimmed := strings.TrimSpace(fm)
	if lines <= 0 && trimmed != "" {
		lines = strings.Count(trimmed, "\n") + 1
	}
	pillLabel := panelText("markdownEditorFrontmatterPill", map[string]any{"count": lines})
	hintLabel := panelText("markdownEditorFrontmatterClickHint", nil)

	sz := button.Compact.Height()
	btn := onPanelClick(button.Button(pillLabel, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		},
		Content: func() {
			ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall)).AccessHidden(true)
		},
	}).Key("frontmatter-trigger").Style(s.Width(sz), s.Height(sz)).Style(s.Padding(0)).KeepFocus().Style(s.NoShrink(true)), func() {
		defer state.Refresh()
		if readers.UntrackValue(state.Markdown.Mode) != markdowneditor.ModeSource {
			state.Markdown.SetMode(markdowneditor.ModeSource)
		}
	})

	hovercard.HoverCard(btn, hovercard.Options{
		Placement:    hovercard.BottomStart,
		Width:        280,
		MaxHeight:    240,
		Interactive:  false,
		ReduceMotion: reduced,
	}, func() {
		ctok := *theme.TokensOf().Peek()
		previewBg := ctok.RestingSurface(ctok.Surface.Inset)
		ui.Column().Key("frontmatter-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Key("frontmatter-card-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(ctok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
				ui.Text(pillLabel).Style(s.FontSize(ctok.Typography.Caption), s.FontWeight(600), s.TextColor(ctok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			})
			ui.Box().Key("frontmatter-card-body").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight), s.Background(previewBg), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(ctok.Border.Hairline), s.Radius(ctok.Radius.Control)).Children(func() {
				ui.Text(trimmed).Style(s.Font(ctok.Typography.MonoFont), s.FontSize(ctok.Typography.Micro), s.TextColor(ctok.Text.Secondary))
			})
			ui.Text(hintLabel).Style(s.FontSize(ctok.Typography.Micro), s.TextColor(ctok.Text.Muted), s.SingleLine(true))
		})
	})
}

func renderFilesMarkdownRow2Actions(
	state *FilesState,
	prefs *FilesPrefs,
	docPath string,
	o FilesOptions,
	readOnly, autoSaveActive, compactMode, reduced bool,
) {
	isRich := readers.UntrackValue(state.Markdown.Mode) == markdowneditor.ModeRich
	fmtVisible := isRich && ui.Untrack(state.Markdown.FormattingOpen)
	canUndo := !readOnly && ui.Untrack(state.Markdown.CanUndo)
	canRedo := !readOnly && ui.Untrack(state.Markdown.CanRedo)

	notifyMDChange := func() {
		if state.marked != nil {
			return
		}
		if state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		if autoSaveActive {
			state.scheduleAutoSave(prefs.AutoSave, docPath, FileKindMarkdown, ui.Untrack(state.Markdown.Dirty), readOnly)
		}
		if o.OnChange != nil {
			o.OnChange(docPath, state.Markdown.Markdown())
		}
	}

	undoLabel := panelText("markdownEditorUndo", nil)
	undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
	onPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canUndo,
		ReduceMotion: reduced,
	}).Key("md-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
		KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(state.Markdown.CanUndo) {
			state.Markdown.Undo()
			notifyMDChange()
		}
	})

	redoLabel := panelText("markdownEditorRedo", nil)
	redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
	onPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canRedo,
		ReduceMotion: reduced,
	}).Key("md-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
		KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(state.Markdown.CanRedo) {
			state.Markdown.Redo()
			notifyMDChange()
		}
	})

	formatLabel := panelText("markdownEditorFormatToggle", nil)
	formatTip := panelText("markdownEditorFormatToggleTip", nil)
	onPanelClick(button.IconButton(formatLabel, icons.Type(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     fmtVisible,
		Disabled:     !isRich,
		ReduceMotion: reduced,
	}).Key("md-format-toggle").KeepFocus().Tooltip(formatTip).Expanded(fmtVisible), func() {
		defer state.Refresh()
		if readers.UntrackValue(state.Markdown.Mode) == markdowneditor.ModeRich {
			state.Markdown.SetFormattingOpen(!ui.Untrack(state.Markdown.FormattingOpen))
		}
	})

	renderFilesHeaderDivider("md-edit-divider")

	dirty := !readOnly && ui.Untrack(state.Markdown.Dirty)
	if o.OnSave != nil && !prefs.AutoSave && dirty {
		onSave := o.OnSave
		saveLabel := panelText("markdownEditorSave", nil)
		saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
		onPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
			Variant:      button.Primary,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Key("md-save").KeepFocus().Tooltip(saveTip).Description(saveTip).
			KeyShortcuts(ui.Cmd, ui.KeyS), func() {
			defer state.Refresh()
			if !readOnly && state.marked == nil && ui.Untrack(state.Markdown.Dirty) {
				state.saveDocument(state.mdSyncedKey, state.Markdown.Markdown(), onSave)
			}
		})
	}

	if compactMode {
		isSource := readers.UntrackValue(state.Markdown.Mode) == markdowneditor.ModeSource
		icon := icons.CodeXml()
		label := panelText("markdownEditorSwitchToSource", nil)
		nextMode := markdowneditor.ModeSource
		if isSource {
			icon = icons.BookOpen()
			label = panelText("markdownEditorSwitchToRich", nil)
			nextMode = markdowneditor.ModeRich
		}
		onPanelClick(button.IconButton(label, icon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     isSource,
			ReduceMotion: reduced,
		}).Key("md-mode-switch").KeepFocus().Style(s.NoShrink(true)).Tooltip(label), func() {
			defer state.Refresh()
			if nextMode != readers.UntrackValue(state.Markdown.Mode) {
				state.Markdown.SetMode(nextMode)
			}
		})
		return
	}

	state.mdModeSel = string(readers.UntrackValue(state.Markdown.Mode))
	segmented.Segmented(fieldSignal(&state.mdModeSel), []segmented.SegmentOption{
		{ID: string(markdowneditor.ModeRich), Label: panelText("markdownEditorModeRich", nil)},
		{ID: string(markdowneditor.ModeSource), Label: panelText("markdownEditorModeSource", nil)},
	}, segmented.Options{
		Label:        panelText("markdownEditorModeLabel", nil),
		Size:         button.Compact,
		ReduceMotion: reduced,
		OnChange: func(id string) {
			defer state.Refresh()
			next := markdowneditor.ModeRich
			if id == string(markdowneditor.ModeSource) {
				next = markdowneditor.ModeSource
			}
			if next != readers.UntrackValue(state.Markdown.Mode) {
				state.Markdown.SetMode(next)
			}
		},
	}).Key("md-mode-switch").Style(s.NoShrink(true))
}
