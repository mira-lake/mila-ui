package threadpanel

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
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
	if len(data.OpenFiles) == 0 {
		if data.Document != nil && data.Document.Path != "" {
			return []string{data.Document.Path}
		}
		return nil
	}
	seen := make(map[string]bool, len(data.OpenFiles)+1)
	out := make([]string, 0, len(data.OpenFiles)+1)
	for _, p := range data.OpenFiles {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if data.Document != nil && data.Document.Path != "" && !seen[data.Document.Path] {
		out = append(out, data.Document.Path)
	}
	return out
}

func canCloseFiles(o FilesOptions) bool {
	return o.OnCloseFile != nil || o.OnCloseFiles != nil
}

func closeFilesBatch(state *FilesState, o FilesOptions, paths []string) {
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
	n := len(widths)
	if n == 0 {
		return dst[:0], false
	}
	dst = dst[:0]
	if !isFinitePositive(availW) {
		for i := range n {
			dst = append(dst, i)
		}
		return dst, false
	}
	totalW := float32(0)
	for i, w := range widths {
		totalW += w
		if i > 0 {
			totalW += filesTabGap
		}
	}
	if totalW <= availW+0.5 {
		for i := range n {
			dst = append(dst, i)
		}
		return dst, false
	}

	budget := max(float32(0), availW-filesTabOverflowBtnW)
	if activeIdx < 0 || activeIdx >= n {
		activeIdx = 0
	}

	// Fill left-to-right greedily when the active tab fits inside the prefix.
	used := float32(0)
	activeInPrefix := false
	for i := range n {
		need := widths[i]
		if len(dst) > 0 {
			need += filesTabGap
		}
		if len(dst) > 0 && used+need > budget+0.5 {
			break
		}
		dst = append(dst, i)
		used += need
		if i == activeIdx {
			activeInPrefix = true
		}
	}
	if activeInPrefix {
		return dst, len(dst) < n
	}

	// Ensure the active tab stays visible by anchoring a contiguous window at activeIdx.
	start := activeIdx
	used = widths[activeIdx]
	for start > 0 {
		need := widths[start-1] + filesTabGap
		if used+need > budget+0.5 {
			break
		}
		start--
		used += need
	}
	end := activeIdx
	for end+1 < n {
		need := widths[end+1] + filesTabGap
		if used+need > budget+0.5 {
			break
		}
		end++
		used += need
	}
	dst = dst[:0]
	for i := start; i <= end; i++ {
		dst = append(dst, i)
	}
	return dst, len(dst) < n
}

func measureFileTabTextWidth(c *ui.Context, cache *filesTabWidthCache, tok theme.Tokens, name string, isActive, isPreview bool) float32 {
	font := tok.Typography.UIFont
	size := tok.Typography.Caption
	locale := c.Locale()
	zoom := c.Zoom()
	if cache != nil {
		if cache.font != font || cache.size != size || cache.locale != locale || cache.zoom != zoom {
			cache.font = font
			cache.size = size
			cache.locale = locale
			cache.zoom = zoom
			clear(cache.textWidths)
		}
		key := filesTabTextKey{name: name, bold: isActive, italic: isPreview}
		if w, ok := cache.textWidths[key]; ok {
			return w
		}
		if cache.textWidths == nil {
			cache.textWidths = make(map[filesTabTextKey]float32, 32)
		} else if len(cache.textWidths) >= maxTextWidthCacheEntries {
			clear(cache.textWidths)
		}
		weight := 400
		if isActive {
			weight = 600
		}
		textW, _ := c.MeasureText(0, ui.Span{
			Text:   name,
			Font:   font,
			Size:   size,
			Weight: weight,
			Italic: isPreview,
		})
		cache.textWidths[key] = textW
		return textW
	}
	weight := 400
	if isActive {
		weight = 600
	}
	textW, _ := c.MeasureText(0, ui.Span{
		Text:   name,
		Font:   font,
		Size:   size,
		Weight: weight,
		Italic: isPreview,
	})
	return textW
}

func measureFileTabWidth(
	c *ui.Context,
	state *FilesState,
	tok theme.Tokens,
	name string,
	isActive, isPreview, showDirty, closable bool,
) float32 {
	var cache *filesTabWidthCache
	if state != nil {
		cache = &state.tabWidthCache
	}
	textW := measureFileTabTextWidth(c, cache, tok, name, isActive, isPreview)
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
	c *ui.Context,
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
	tok := theme.TokensOf(c)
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

	stripW := state.tabStripHandle.Bounds(c).W
	if !isFinitePositive(stripW) {
		if isFinitePositive(state.lastTabStripW) {
			stripW = state.lastTabStripW
		} else if isFinitePositive(panelWidth) {
			stripW = max(0, panelWidth-trailingEstW)
		}
	}

	ui.Row(c.Key("top-bar")).FillWidth().Height(filesHeaderRowHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		leading := ui.Row(c.Key("tabs-strip")).Grow(1).FillHeight().MinWidth(0).
			AlignItems(ui.Center).Gap(filesTabGap).Bind(&state.tabStripHandle)
		services := c.Services()
		leading.Draw(func(_ *ui.Painter, r ui.Rect) {
			if isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastTabStripW)) > 0.5 {
				state.lastTabStripW = r.W
				services.Invalidate()
			}
		})

		leading.Children(func() {
			if len(openFiles) == 0 {
				state.overflowMenuOpen = false
				ui.Row(c.Key("header-empty-title")).Shrink(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.FolderOpen()).Size(theme.IconSmall, theme.IconSmall).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, panelLabel).FontSize(tok.Typography.Caption).FontWeight(600).
						TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…").MinWidth(0)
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
				widths[i] = measureFileTabWidth(c, state, tok, name, isActive, isPreview, showDirty, closable)
			}
			state.tabWidthCache.widths = widths

			visibleIdx, overflow := computeVisibleFileTabs(widths, activeIdx, stripW, state.tabWidthCache.visibleIdx[:0])
			state.tabWidthCache.visibleIdx = visibleIdx
			if !overflow {
				state.overflowMenuOpen = false
			}

			tabsRow := ui.Row(c.Key("open-tabs")).FillHeight().Shrink(1).MinWidth(0).
				AlignItems(ui.Center).Gap(filesTabGap).Role(ui.RoleTabList).Label(panelLabel)
			tabsRow.Children(func() {
				for _, idx := range visibleIdx {
					tabPath := openFiles[idx]
					renderFilesTabItem(c, state, data, o, openFiles, idx, tabPath,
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
				renderFilesTabOverflow(c, state, o, openFiles, activePath, activeDirty && !autoSaveActive, closable, palette, panelWidth, reduced)
			}
		})

		ui.Row(c.Key("header-actions")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			if showCollapse {
				collapseLabel := panelText(c, "threadPanelFilesCollapseAll", nil)
				button.IconButton(c.Key("tree-collapse-all"), collapseLabel, icons.ChevronsDownUp(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(collapseLabel).OnClick(func() {
					state.Tree.CollapseAll()
				})
			}
			renderFilesTreeToggleButton(c, state, prefs, o.OnPrefsChange, wide, inlineNarrowTree, treeVisible, reduced)
			renderFilesOptionsMenu(c, state, prefs, data, o, readOnly, wide, inlineNarrowTree, treeVisible, reduced)
		})
	})
}

func renderFilesTabItem(
	c *ui.Context,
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
	tok := theme.TokensOf(c)
	name := pathcore.LiteralBase(tabPath)
	if name == "" {
		name = tabPath
	}

	padEnd := float32(6)
	if closable {
		padEnd = 2
	}
	tabBox := ui.Row(c.Key(threadPanelSafeKey("file-tab-", tabPath))).
		Height(26).MinWidth(0).MaxWidth(tabW).Radius(tok.Radius.Control).
		Padding(0, padEnd, 0, 6).Gap(0).AlignItems(ui.Center).Tooltip(tabPath)
	if allowShrink {
		tabBox.Shrink(1)
	} else {
		tabBox.Width(tabW).Shrink(0)
	}
	if isActive {
		if tok.Mode == theme.AppearanceBlack {
			tabBox.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Border.Control)
		} else {
			tabBox.Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Subtle)
		}
	} else {
		tabBox.Border(theme.BorderWidthBase, ui.Transparent)
	}

	midArmed := ui.Local(tabBox, "mid-armed", func() bool { return false })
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
		tabBtn := button.Button(c.Key("select"), name, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			},
			Content: func() {
				palette.DrawFile(c, tabPath, theme.IconSmall, theme.Tint{})
				txt := ui.Text(c, name).FontSize(captionSize).FontWeight(weight).
					TextColor(ink).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
				if isPreview {
					txt.Italic()
				}
				if showDirty {
					unsavedLabel := panelText(c, "threadPanelFilesUnsaved", nil)
					badge.Badge(c.Key("dirty-dot"), badge.Options{
						Dot:   true,
						Tone:  badge.BadgeWarning,
						Label: unsavedLabel,
					}).Size(6, 6)
				}
			},
		}).Role(ui.RoleTab).Checked(isActive).Grow(1).MinWidth(0).Shrink(1).
			Justify(ui.Start).Padding(0, 2).Tooltip(tabPath).OnClick(func() {
			state.SelectedPath = tabPath
			if state.narrowTreeView {
				state.narrowTreeView = false
				state.narrowTreeJustOpened = false
			}
			if o.OnSelectFile != nil {
				o.OnSelectFile(tabPath)
			}
		})
		if tabBtn.DoubleClicked() && isPreview {
			state.PreviewPath = ""
		}

		if closable {
			closeLabel := panelText(c, "threadPanelFilesCloseTab", nil)
			button.IconButton(c.Key("close"), closeLabel+": "+name, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			}).Tooltip(closeLabel).Shrink(0).OnClick(func() {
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
				Label:    panelText(c, "threadPanelFilesCloseTab", nil),
				Disabled: !closable,
			},
			{
				ID:       "close-others",
				Label:    panelText(c, "threadPanelFilesCloseOthers", nil),
				Disabled: !closable || len(openFiles) <= 1,
			},
			{
				ID:       "close-right",
				Label:    panelText(c, "threadPanelFilesCloseRight", nil),
				Disabled: !closable || tabIdx >= len(openFiles)-1,
			},
			{
				ID:       "close-all",
				Label:    panelText(c, "threadPanelFilesCloseAll", nil),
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
					Label: panelText(c, "threadPanelFilesOpenInTab", nil),
					Icon:  icons.SquareArrowOutUpLeft(),
				},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{
		ID:    "tab-copy",
		Items: []menu.Entry{copyPathMenuEntry(c, tabPath, isActive)},
	})

	services := c.Services()
	rootPath := data.RootPath
	menu.ContextMenu(c.Key(threadPanelSafeKey("tab-ctx-", tabPath)), tabBox, state.tabMenuFlag(tabPath), groups, menu.ContextMenuOptions{
		Label: name,
		OnAction: func(id string) {
			if handleCopyPathAction(services, id, rootPath, tabPath, o.OnCopyPath) {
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
	c *ui.Context,
	state *FilesState,
	o FilesOptions,
	openFiles []string,
	activePath string,
	activeDirty, closable bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	reduced bool,
) {
	overflowLabel := panelText(c, "threadPanelFilesAllOpenTabs", nil)
	anchor := button.IconButton(c.Key("tabs-overflow"), overflowLabel, icons.ChevronDown(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     state.overflowMenuOpen,
		ReduceMotion: reduced,
	}).Expanded(state.overflowMenuOpen).Tooltip(overflowLabel).Shrink(0).OnClick(func() {
		state.overflowMenuOpen = !state.overflowMenuOpen
	})

	popW := min(float32(300), max(float32(200), panelWidth-24))
	surface.PopoverWith(c.Key("tabs-overflow-popover"), anchor, &state.overflowMenuOpen, surface.PopoverOptions{
		Placement: surface.PlacementBelowStart,
		Width:     popW,
		Padding:   theme.SpaceMicro,
		Gap:       theme.SpaceHairline,
	}, func() {
		tok := theme.TokensOf(c)
		closeLabel := panelText(c, "threadPanelFilesCloseTab", nil)
		ui.Scroll(c.Key("overflow-scroll")).FillWidth().MaxHeight(280).MinWidth(0).Children(func() {
			ui.Column(c.Key("overflow-list")).FillWidth().MinWidth(0).Gap(2).Children(func() {
				for _, p := range openFiles {
					filePath := p
					name, dir := pathcore.SplitDisplayPath(filePath)
					if name == "" {
						name = filePath
					}
					isActive := filePath == activePath
					isPreview := state.PreviewTab && state.PreviewPath == filePath
					row := ui.Row(c.Key(threadPanelSafeKey("ov-", filePath))).FillWidth().MinWidth(0).
						AlignItems(ui.Center).Gap(theme.SpaceHairline)
					row.Children(func() {
						weight := 400
						ink := tok.Text.Primary
						if isActive {
							weight = 600
						}
						button.Button(c.Key("pick"), filePath, button.Options{
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Compact,
								Selected:     isActive,
								ReduceMotion: reduced,
							},
							Content: func() {
								ui.Box(c).Size(14, 14).Shrink(0).Center().AccessHidden(true).Children(func() {
									if isActive {
										ui.Icon(c, icons.Check()).Size(theme.IconSmall-2, theme.IconSmall-2).
											TextColor(tok.Brand.Primary)
									}
								})
								palette.DrawFile(c, filePath, theme.IconSmall, theme.Tint{})
								nameEl := ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(weight).
									TextColor(ink).SingleLine().Ellipsis("…").MinWidth(0).Shrink(0)
								if isPreview {
									nameEl.Italic()
								}
								if dir != "" {
									ui.Text(c, dir).FontSize(tok.Typography.Micro).
										TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
								}
								if isActive && activeDirty {
									badge.Badge(c, badge.Options{
										Dot:        true,
										Tone:       badge.BadgeWarning,
										Decorative: true,
									}).Size(6, 6)
								}
							},
						}).Grow(1).MinWidth(0).Justify(ui.Start).Tooltip(filePath).OnClick(func() {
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
							button.IconButton(c.Key("ov-close"), closeLabel+": "+filePath, icons.X(), button.Style{
								Variant:      button.Quiet,
								Size:         button.Mini,
								ReduceMotion: reduced,
							}).Tooltip(closeLabel).Shrink(0).OnClick(func() {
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
	c *ui.Context,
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
	tok := theme.TokensOf(c)
	docPath := doc.Path
	dirty := filesDocDirty(state, prefs, doc, kind, readOnly)
	autoSaveActive := prefs.AutoSave && !readOnly && o.OnSave != nil
	docReady := !doc.Loading && doc.Error == "" && !doc.TooLarge && kind != FileKindBinary
	isMarkdown := docReady && kind == FileKindMarkdown
	showDualToggle := supportsDualPreviewSource(doc, kind)
	previewMode := prefs.PreviewMode()
	editableCode := showsCodeEditor(doc, kind, previewMode) && !readOnly
	showCodeSave := editableCode && o.OnSave != nil && !prefs.AutoSave &&
		state.Code.Buffer != nil && state.Code.Buffer.Modified()
	compactSwitch := isFinitePositive(panelWidth) && panelWidth < filesCompactSwitchW

	ui.Row(c.Key("doc-bar")).FillWidth().Height(filesHeaderRowHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		ui.Row(c.Key("doc-leading")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			renderFilesOpenInTabButton(c, doc, o.OnOpenInTab, reduced)

			displayPath := joinRootPath(data.RootPath, docPath)
			services := c.Services()
			rootPath := data.RootPath
			onCopy := o.OnCopyPath

			type headerPathIdentity struct {
				root string
				doc  string
			}
			pathID := headerPathIdentity{root: rootPath, doc: docPath}
			type headerPathCopyCache struct {
				id     headerPathIdentity
				status clipboard.Status
			}
			pathSlot := ui.Row(c.Key("header-path-slot")).Shrink(1).MinWidth(0).AlignItems(ui.Center)
			copyCache := ui.Local(pathSlot, "header-path-copy-status", func() headerPathCopyCache { return headerPathCopyCache{} })
			if copyCache.id != pathID {
				copyCache.id = pathID
				copyCache.status = clipboard.Idle
			}
			pathHighlighted := pathSlot.Hovered() || pathSlot.FocusWithin()
			renderedStatus := copyCache.status

			var pathBtn ui.Element
			pathSlot.Children(func() {
				pathBtn = button.Button(c.Key(threadPanelHashKey("header-path-", rootPath, docPath)), displayPath, button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
					Content: func() {
						palette.DrawFile(c, docPath, theme.IconSmall, theme.Tint{})
						pathInk := tok.Text.Secondary
						if pathHighlighted {
							pathInk = tok.Text.Primary
						}
						ui.Text(c, displayPath).FontSize(tok.Typography.Caption).FontWeight(500).
							TextColor(pathInk).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
						if dirty && !autoSaveActive {
							unsavedLabel := panelText(c, "threadPanelFilesUnsaved", nil)
							badge.Badge(c.Key("dirty-dot"), badge.Options{
								Dot:   true,
								Tone:  badge.BadgeWarning,
								Label: unsavedLabel,
							}).Size(6, 6).Tooltip(unsavedLabel)
						}
						switch renderedStatus {
						case clipboard.Succeeded:
							ui.Icon(c, icons.Check()).Size(theme.IconMicro, theme.IconMicro).
								TextColor(tok.Status.Success.Text).Shrink(0).AccessHidden(true)
						case clipboard.Failed:
							ui.Icon(c, icons.TriangleAlert()).Size(theme.IconMicro, theme.IconMicro).
								TextColor(tok.Status.Warning.Text).Shrink(0).AccessHidden(true)
						default:
							if pathHighlighted && displayPath != "" {
								ui.Icon(c, icons.Copy()).Size(theme.IconMicro, theme.IconMicro).
									TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
							}
						}
					},
				}).KeepFocus().Shrink(1).MinWidth(0).Justify(ui.Start).Padding(0, theme.SpaceMicro)

				nextStatus := clipboard.BindWhenNotify(c, pathBtn, pathID, func() string {
					return displayPath
				}, 2*time.Second, func() bool {
					return displayPath != ""
				}, onCopy)
				if nextStatus != copyCache.status {
					copyCache.status = nextStatus
					services.Invalidate()
				}
				copyTip := displayPath
				if copyTip != "" {
					switch nextStatus {
					case clipboard.Succeeded:
						copiedText := panelText(c, "copyCopied", nil)
						copyTip = copiedText + ": " + displayPath
						pathBtn.Description(copiedText)
					case clipboard.Failed:
						failedText := panelText(c, "copyFailed", nil)
						copyTip = failedText + ": " + displayPath
						pathBtn.Description(failedText)
					default:
						hint := panelText(c, "threadPanelCopyPath", nil)
						copyTip = displayPath + " — " + hint
						pathBtn.Description(hint)
					}
				}
				pathBtn.Tooltip(copyTip)
			})

			var pathGroups []menu.MenuGroup
			pathGroups = append(pathGroups, menu.MenuGroup{
				ID:    "path-copy",
				Items: []menu.Entry{copyPathMenuEntry(c, docPath, true)},
			})
			if o.OnOpenInTab != nil && docPath != "" {
				pathGroups = append(pathGroups, menu.MenuGroup{
					ID: "path-open",
					Items: []menu.Entry{
						{
							ID:    "open-in-tab",
							Label: panelText(c, "threadPanelFilesOpenInTab", nil),
							Icon:  icons.SquareArrowOutUpLeft(),
						},
					},
				})
			}
			menu.ContextMenu(c.Key("path-ctx"), pathBtn, &state.pathMenuOpen, pathGroups, menu.ContextMenuOptions{
				Label: displayPath,
				OnAction: func(id string) {
					if handleCopyPathAction(services, id, rootPath, docPath, onCopy) {
						return
					}
					if id == "open-in-tab" && o.OnOpenInTab != nil {
						o.OnOpenInTab(docPath)
					}
				},
			})

			if isMarkdown {
				renderFilesFrontmatterTrigger(c, state, reduced)
			}
		})

		ui.Row(c.Key("doc-actions")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			if isMarkdown {
				renderFilesMarkdownRow2Actions(c, state, prefs, docPath, o, readOnly, autoSaveActive, compactSwitch, reduced)
				return
			}

			if editableCode {
				canUndo := state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
				canRedo := state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
				undoLabel := panelText(c, "markdownEditorUndo", nil)
				undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
				button.IconButton(c.Key("code-undo"), undoLabel, icons.Undo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canUndo,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(undoTip).Description(undoTip).
					KeyShortcuts(ui.Cmd, ui.KeyZ).
					OnClick(func() {
						if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
							state.Code.Buffer.Undo()
						}
					})

				redoLabel := panelText(c, "markdownEditorRedo", nil)
				redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
				button.IconButton(c.Key("code-redo"), redoLabel, icons.Redo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canRedo,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(redoTip).Description(redoTip).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ).
					OnClick(func() {
						if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
							state.Code.Buffer.Redo()
						}
					})

				if showCodeSave || showDualToggle {
					renderFilesHeaderDivider(c, "code-edit-divider")
				}
			}

			if showCodeSave {
				onSave := o.OnSave
				saveLabel := panelText(c, "threadPanelFilesSave", nil)
				saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
				button.IconButton(c.Key("save-file"), saveLabel, icons.Save(), button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(saveTip).Description(saveTip).
					KeyShortcuts(ui.Cmd, ui.KeyS).
					OnClick(func() {
						if state.Code.Buffer != nil {
							state.cancelAutoSave()
							onSave(docPath, state.Code.Buffer.String())
						}
					})
			}

			if showDualToggle {
				if compactSwitch {
					toggleLabel := panelText(c, "threadPanelFilesViewSource", nil)
					toggleIcon := icons.Code()
					if !previewMode {
						toggleLabel = panelText(c, "threadPanelFilesViewPreview", nil)
						toggleIcon = icons.Eye()
					}
					button.IconButton(c.Key("preview-toggle"), toggleLabel, toggleIcon, button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						Selected:     !previewMode,
						ReduceMotion: reduced,
					}).KeepFocus().Tooltip(toggleLabel).OnClick(func() {
						prefs.DisablePreview = !prefs.DisablePreview
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					})
				} else {
					if previewMode {
						state.dualModeSel = "preview"
					} else {
						state.dualModeSel = "source"
					}
					segmented.Segmented(c.Key("preview-toggle"), &state.dualModeSel, []segmented.SegmentOption{
						{ID: "preview", Label: panelText(c, "threadPanelFilesViewPreview", nil)},
						{ID: "source", Label: panelText(c, "markdownEditorModeSource", nil)},
					}, segmented.Options{
						Label:        panelText(c, "markdownEditorModeLabel", nil),
						Size:         button.Compact,
						ReduceMotion: reduced,
						OnChange: func(id string) {
							nextDisable := id != "preview"
							if prefs.DisablePreview != nextDisable {
								prefs.DisablePreview = nextDisable
								notifyFilesPrefsChange(o.OnPrefsChange, prefs)
							}
						},
					}).Shrink(0)
				}
			}
		})
	})
}

func renderFilesFrontmatterTrigger(c *ui.Context, state *FilesState, reduced bool) {
	fm := state.Markdown.Frontmatter()
	if fm == "" {
		return
	}
	lines := state.Markdown.Info().FrontmatterLines
	trimmed := strings.TrimSpace(fm)
	if lines <= 0 && trimmed != "" {
		lines = strings.Count(trimmed, "\n") + 1
	}
	pillLabel := panelText(c, "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	hintLabel := panelText(c, "markdownEditorFrontmatterClickHint", nil)

	sz := button.Compact.Height()
	btn := button.Button(c.Key("frontmatter-trigger"), pillLabel, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		},
		Content: func() {
			ui.Icon(c, icons.Braces()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
		},
	}).Size(sz, sz).Padding(0).KeepFocus().Shrink(0).OnClick(func() {
		if state.Markdown.Mode() != markdowneditor.ModeSource {
			state.Markdown.SetMode(markdowneditor.ModeSource)
		}
	})

	hovercard.HoverCard(c, btn, hovercard.Options{
		Placement:    hovercard.BottomStart,
		Width:        280,
		MaxHeight:    240,
		Interactive:  false,
		ReduceMotion: reduced,
	}, func() {
		ctok := theme.TokensOf(c)
		previewBg := ctok.Surface.Inset
		if ctok.Mode == theme.AppearanceBlack {
			previewBg = ctok.Surface.Canvas
		}
		ui.Column(c.Key("frontmatter-card")).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			ui.Row(c.Key("frontmatter-card-header")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				ui.Icon(c, icons.Braces()).Size(theme.IconSmall, theme.IconSmall).
					TextColor(ctok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, pillLabel).FontSize(ctok.Typography.Caption).FontWeight(600).
					TextColor(ctok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
			})
			ui.Box(c.Key("frontmatter-card-body")).FillWidth().MinWidth(0).
				Padding(theme.SpaceTight).Background(previewBg).
				Border(theme.BorderWidthBase, ctok.Border.Hairline).
				Radius(ctok.Radius.Control).Children(func() {
				ui.Text(c, trimmed).Font(ctok.Typography.MonoFont).
					FontSize(ctok.Typography.Micro).TextColor(ctok.Text.Secondary)
			})
			ui.Text(c, hintLabel).FontSize(ctok.Typography.Micro).
				TextColor(ctok.Text.Muted).SingleLine()
		})
	})
}

func renderFilesMarkdownRow2Actions(
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	docPath string,
	o FilesOptions,
	readOnly, autoSaveActive, compactMode, reduced bool,
) {
	isRich := state.Markdown.Mode() == markdowneditor.ModeRich
	fmtVisible := isRich && state.Markdown.FormattingOpen()
	canUndo := !readOnly && state.Markdown.CanUndo()
	canRedo := !readOnly && state.Markdown.CanRedo()

	notifyMDChange := func() {
		if state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		if autoSaveActive {
			state.scheduleAutoSave(c, prefs.AutoSave, docPath, FileKindMarkdown, state.Markdown.Dirty(), readOnly)
		}
		if o.OnChange != nil {
			o.OnChange(docPath, state.Markdown.Markdown())
		}
	}

	undoLabel := panelText(c, "markdownEditorUndo", nil)
	undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
	button.IconButton(c.Key("md-undo"), undoLabel, icons.Undo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canUndo,
		ReduceMotion: reduced,
	}).KeepFocus().Tooltip(undoTip).Description(undoTip).
		KeyShortcuts(ui.Cmd, ui.KeyZ).
		OnClick(func() {
			if !readOnly && state.Markdown.CanUndo() {
				state.Markdown.Undo()
				notifyMDChange()
			}
		})

	redoLabel := panelText(c, "markdownEditorRedo", nil)
	redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
	button.IconButton(c.Key("md-redo"), redoLabel, icons.Redo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canRedo,
		ReduceMotion: reduced,
	}).KeepFocus().Tooltip(redoTip).Description(redoTip).
		KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ).
		OnClick(func() {
			if !readOnly && state.Markdown.CanRedo() {
				state.Markdown.Redo()
				notifyMDChange()
			}
		})

	formatLabel := panelText(c, "markdownEditorFormatToggle", nil)
	formatTip := panelText(c, "markdownEditorFormatToggleTip", nil)
	button.IconButton(c.Key("md-format-toggle"), formatLabel, icons.Type(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     fmtVisible,
		Disabled:     !isRich,
		ReduceMotion: reduced,
	}).KeepFocus().Tooltip(formatTip).Expanded(fmtVisible).OnClick(func() {
		if state.Markdown.Mode() == markdowneditor.ModeRich {
			state.Markdown.SetFormattingOpen(!state.Markdown.FormattingOpen())
		}
	})

	renderFilesHeaderDivider(c, "md-edit-divider")

	dirty := !readOnly && state.Markdown.Dirty()
	if o.OnSave != nil && !prefs.AutoSave && dirty {
		onSave := o.OnSave
		saveLabel := panelText(c, "markdownEditorSave", nil)
		saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
		button.IconButton(c.Key("md-save"), saveLabel, icons.Save(), button.Style{
			Variant:      button.Primary,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).KeepFocus().Tooltip(saveTip).Description(saveTip).
			KeyShortcuts(ui.Cmd, ui.KeyS).
			OnClick(func() {
				if !readOnly && state.Markdown.Dirty() {
					state.cancelAutoSave()
					onSave(docPath, state.Markdown.Markdown())
				}
			})
	}

	if compactMode {
		isSource := state.Markdown.Mode() == markdowneditor.ModeSource
		icon := icons.CodeXml()
		label := panelText(c, "markdownEditorSwitchToSource", nil)
		nextMode := markdowneditor.ModeSource
		if isSource {
			icon = icons.BookOpen()
			label = panelText(c, "markdownEditorSwitchToRich", nil)
			nextMode = markdowneditor.ModeRich
		}
		button.IconButton(c.Key("md-mode-switch"), label, icon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     isSource,
			ReduceMotion: reduced,
		}).KeepFocus().Shrink(0).Tooltip(label).OnClick(func() {
			if nextMode != state.Markdown.Mode() {
				state.Markdown.SetMode(nextMode)
			}
		})
		return
	}

	state.mdModeSel = string(state.Markdown.Mode())
	segmented.Segmented(c.Key("md-mode-switch"), &state.mdModeSel, []segmented.SegmentOption{
		{ID: string(markdowneditor.ModeRich), Label: panelText(c, "markdownEditorModeRich", nil)},
		{ID: string(markdowneditor.ModeSource), Label: panelText(c, "markdownEditorModeSource", nil)},
	}, segmented.Options{
		Label:        panelText(c, "markdownEditorModeLabel", nil),
		Size:         button.Compact,
		ReduceMotion: reduced,
		OnChange: func(id string) {
			next := markdowneditor.ModeRich
			if id == string(markdowneditor.ModeSource) {
				next = markdowneditor.ModeSource
			}
			if next != state.Markdown.Mode() {
				state.Markdown.SetMode(next)
			}
		},
	}).Shrink(0)
}
