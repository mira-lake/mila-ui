package threadpanel

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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

type filesTabStripSnap struct {
	snap       *filesViewSnap
	stripW     float32
	showDirty  bool
	panelLabel string
}

type tabMiddlePress struct {
	active bool
	path   string
	tab    ui.Element
}

func (m *tabMiddlePress) clear() {
	*m = tabMiddlePress{}
}

func renderFilesRow1Header(
	state *FilesState,
	prefs *FilesPrefs,
	snapReader ui.Reader[*filesViewSnap],
	panelLabel prop.Text,
	toolsReader ui.Reader[*editorTools],
	o FilesOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	closable := canCloseFiles(o)
	dirtyTab := ui.NewMemo(func() bool {
		snap := snapReader.Get()
		return toolsReader.Get().dirty && !snap.autoSaveActive
	})

	ui.Row().Key("top-bar").Style(
		s.Width(s.Fill),
		s.Height(filesHeaderRowHeight),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		leading := ui.Row().Key("tabs-strip").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Ref(&state.tabStripHandle)
		midPress := &tabMiddlePress{}
		leading.OnHover(func(in bool) {
			if !in {
				midPress.clear()
			}
		})
		readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
			if hidden {
				midPress.clear()
			}
		})
		if leaf, ok := paintutil.PassiveLeaf(leading, paintutil.WatchDisabledStyle); ok {
			sz := leaf.Size()
			readers.WatchBool(func() bool { return sz.Get().Width > 0 }, func(dis, _ bool) {
				if dis {
					midPress.clear()
				}
			})
		}
		ui.OnCleanup(func() { midPress.clear() })
		leading.Children(func() {
			size := leading.Size()
			stripSnap := ui.NewMemo(func() *filesTabStripSnap {
				snap := snapReader.Get()
				showDirty := dirtyTab.Get()
				// Track typography, zoom, and locale so cached tab text widths invalidate accurately.
				tok := tokens.Get()
				_ = tok.Typography.UIFont
				_ = tok.Typography.Caption
				_ = c.Zoom()
				_ = c.Locale()
				labelText := panelLabel()

				showCollapse := snap.treeVisible && len(snap.data.Tree) > 0
				trailingCount := 2
				if showCollapse {
					trailingCount = 3
				}
				trailingEstW := float32(trailingCount)*button.Compact.Height() + float32(trailingCount-1)*theme.SpaceHairline + 2*theme.SpaceTight + theme.SpaceMicro
				stripW := max(0, snap.panelWidth-trailingEstW)
				if w := size.Get().Width; isFinitePositive(w) {
					stripW = w
				}
				return &filesTabStripSnap{
					snap:       snap,
					stripW:     stripW,
					showDirty:  showDirty,
					panelLabel: labelText,
				}
			})

			ui.DynamicOn(stripSnap.Get, func(ts *filesTabStripSnap) {
				snap := ts.snap
				openFiles := snap.openFiles
				if len(openFiles) == 0 {
					state.overflowMenuOpen = false
					ui.Row().Key("header-empty-title").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Icon(icons.FolderOpen()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
						ui.Text(ts.panelLabel).Style(paintutil.SecondaryCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
					})
					return
				}

				activePath := ""
				if snap.data.Document != nil {
					activePath = snap.data.Document.Path
				}
				tok := *tokens.Peek()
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
					showDirty := isActive && ts.showDirty
					widths[i] = measureFileTabWidth(state, tok, name, isActive, isPreview, showDirty, closable)
				}
				state.tabWidthCache.widths = widths

				visibleIdx, overflow := computeVisibleFileTabs(widths, activeIdx, ts.stripW, state.tabWidthCache.visibleIdx[:0])
				state.tabWidthCache.visibleIdx = visibleIdx
				if !overflow {
					state.overflowMenuOpen = false
				}

				tabsRow := ui.Row().Key("open-tabs").Style(s.Height(s.Fill), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Role(ui.RoleTabList).Label(ts.panelLabel)
				tabsRow.Children(func() {
					for _, idx := range visibleIdx {
						tabPath := openFiles[idx]
						renderFilesTabItem(state, snap.data, o, openFiles, idx, tabPath,
							tabPath == activePath,
							state.PreviewTab && state.PreviewPath == tabPath,
							tabPath == activePath && ts.showDirty,
							closable,
							widths[idx],
							len(visibleIdx) == 1,
							midPress)
					}
				})

				if overflow {
					renderFilesTabOverflow(state, o, openFiles, activePath, ts.showDirty, closable, snap.panelWidth)
				}
			})
		})
		ui.Row().Key("header-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Show(func() bool {
				snap := snapReader.Get()
				return snap.treeVisible && len(snap.data.Tree) > 0
			}, func() {
				collapseLabel := i18n.Live(c, "threadPanelFilesCollapseAll")
				bindPanelClick(button.IconButton(collapseLabel, icons.ChevronsDownUp(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Key("tree-collapse-all").Tooltip(collapseLabel), func() {
					defer state.Refresh()
					state.Tree.CollapseAll()
				})
			})
			renderFilesTreeToggleButton(state, prefs, snapReader, o.OnPrefsChange)
			renderFilesOptionsMenu(state, prefs, snapReader, o)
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
	midPress *tabMiddlePress,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	name := pathcore.LiteralBase(tabPath)
	if name == "" {
		name = tabPath
	}

	padEnd := float32(6)
	if closable {
		padEnd = 2
	}
	tabBox := ui.Row().Key(threadPanelSafeKey("file-tab-", tabPath)).
		Style(
			s.Height(26),
			s.MinWidth(0),
			s.MaxWidth(tabW),
			paintutil.ControlRadius(tokens),
			s.Padding(0, padEnd, 0, 6),
			s.Gap(0),
			s.Align(s.Center),
		).Tooltip(tabPath)
	if allowShrink {
		tabBox.Style(s.Shrink(1))
	} else {
		tabBox.Style(s.Width(tabW), s.NoShrink(true))
	}
	if isActive {
		tabBox.Style(
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
				if tok.Traits.FlatRestingSurfaces {
					return tok.Selection.Surface
				}
				return tok.Surface.Raised
			})),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(theme.Color(func(tok *theme.Tokens) s.Color {
				if tok.Traits.StrokeElevation {
					return tok.Border.Control
				}
				return tok.Border.Subtle
			})),
		)
	} else {
		tabBox.Style(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(s.Transparent))
	}

	hidden := c.WindowHidden()
	probe := paintutil.DisabledProbe(tabBox)
	tabAlive := true
	ui.OnCleanup(func() {
		tabAlive = false
		if midPress != nil && midPress.tab == tabBox {
			midPress.clear()
		}
		tabBox = ui.Element{}
		probe = ui.Element{}
	})
	tabBox.OnHover(func(in bool) {
		if !in && midPress != nil && midPress.tab == tabBox {
			midPress.clear()
		}
	})
	tabBox.ObserveInput(func(ev ui.InputEvent) {
		if midPress == nil || !tabAlive {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			midPress.clear()
			if ev.Button == 2 && closable && !hidden.Peek() && !paintutil.DisabledNow(tabBox, probe) {
				*midPress = tabMiddlePress{active: true, path: tabPath, tab: tabBox}
			}
		case ui.InputPointerUp:
			if ev.Button != 2 {
				return
			}
			match := midPress.active && midPress.path == tabPath && midPress.tab == tabBox &&
				!ev.Canceled && closable && !hidden.Peek() && !paintutil.DisabledNow(tabBox, probe)
			midPress.clear()
			if match {
				closeFilesBatch(state, o, []string{tabPath})
			}
		}
	})

	weight := 400
	ink := paintutil.SecondaryText(tokens)
	if isActive {
		weight = 600
		ink = paintutil.PrimaryText(tokens)
	}

	tabBox.Children(func() {
		tabBtn := bindPanelClick(button.Button(name, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			},
			Content: func() {
				icons.DrawFileType(tabPath, theme.IconSmall, theme.Tint{})
				txt := ui.Text(name).Style(paintutil.CaptionSize(tokens), s.FontWeight(s.Weight(weight)), ink, s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
				if isPreview {
					txt.Style(s.Italic(true))
				}
				if showDirty {
					badge.Badge(badge.Options{
						Dot:   true,
						Tone:  func() badge.Tone { return badge.Warning },
						Label: i18n.Live(c, "threadPanelFilesUnsaved"),
					}).Key("dirty-dot").Style(s.Width(6), s.Height(6))
				}
			},
		}).Key("select").Role(ui.RoleTab).Checked(isActive).Style(s.Grow(1), s.MinWidth(0), s.Shrink(1), s.Justify(s.Start), s.Padding(0, 2)).Tooltip(tabPath), func() {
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
		if midPress != nil {
			tabBtn.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerCancel:
					midPress.clear()
				case ui.PointerRelease:
					if ev.Button == 2 {
						c.Post(func() {
							if midPress.tab == tabBox {
								midPress.clear()
							}
						})
					}
				}
			})
		}
		if isPreview {
			tabBtn.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 && ev.Clicks == 2 {
					state.PreviewPath = ""
					state.Refresh()
				}
			})
		}
		if closable {
			closeLabel := i18n.Live(c, "threadPanelFilesCloseTab")
			bindPanelClick(button.IconButton(func() string { return closeLabel() + ": " + name }, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			}).Key("close").Tooltip(closeLabel).Style(s.NoShrink(true)), func() {
				closeFilesBatch(state, o, []string{tabPath})
			})
		}
	})

	rootPath := data.RootPath
	tabGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		closeGroup := menu.MenuGroup{
			ID: "tab-close",
			Items: []menu.Entry{
				{
					ID:       "close-tab",
					Label:    panelTextIn(c, "threadPanelFilesCloseTab", nil),
					Disabled: !closable,
				},
				{
					ID:       "close-others",
					Label:    panelTextIn(c, "threadPanelFilesCloseOthers", nil),
					Disabled: !closable || len(openFiles) <= 1,
				},
				{
					ID:       "close-right",
					Label:    panelTextIn(c, "threadPanelFilesCloseRight", nil),
					Disabled: !closable || tabIdx >= len(openFiles)-1,
				},
				{
					ID:       "close-all",
					Label:    panelTextIn(c, "threadPanelFilesCloseAll", nil),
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
						Label: panelTextIn(c, "threadPanelFilesOpenInTab", nil),
						Icon:  icons.SquareArrowOutUpLeft(),
					},
				},
			})
		}
		return append(groups, menu.MenuGroup{
			ID:    "tab-copy",
			Items: []menu.Entry{copyPathMenuEntry(c, tabPath, isActive)},
		})
	}

	menu.ContextMenu(tabBox, fieldBool(state.tabMenuFlag(tabPath)), tabGroups, menu.ContextMenuOptions{
		Label: prop.Str(name),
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
	panelWidth float32,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	openSig := state.bindBool(&state.overflowMenuOpen)
	readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
		if hidden {
			openSig.Set(false)
		}
	})
	overflowLabel := i18n.Live(c, "threadPanelFilesAllOpenTabs")
	anchor := bindPanelClick(button.IconButton(overflowLabel, icons.ChevronDown(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		Selected: openSig.Get,
	}).Key("tabs-overflow").Expanded(openSig.Get).Tooltip(overflowLabel).Style(s.NoShrink(true)), func() {
		openSig.Set(!openSig.Peek())
	})

	popW := min(float32(300), max(float32(200), panelWidth-24))
	surface.PopoverWith(anchor, openSig, surface.PopoverOptions{
		Placement: surface.PlacementBelowStart,
		Width:     popW,
		Padding:   theme.SpaceMicro,
		Gap:       theme.SpaceHairline,
	}, func() {
		closeLabel := i18n.Live(c, "threadPanelFilesCloseTab")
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
						if isActive {
							weight = 600
						}
						bindPanelClick(button.Button(filePath, button.Options{
							Style: button.Style{
								Variant:  button.Quiet,
								Size:     button.Compact,
								Selected: prop.Flag(isActive),
							},
							Content: func() {
								ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
									if isActive {
										ui.Icon(icons.Check()).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Brand.Primary })))
									}
								})
								icons.DrawFileType(filePath, theme.IconSmall, theme.Tint{})
								nameEl := ui.Text(name).Style(primaryCaption(tokens), s.FontWeight(s.Weight(weight)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true))
								if isPreview {
									nameEl.Style(s.Italic(true))
								}
								if dir != "" {
									ui.Text(dir).Style(mutedMicro(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
								}
								if isActive && activeDirty {
									badge.Badge(badge.Options{
										Dot:        true,
										Tone:       func() badge.Tone { return badge.Warning },
										Decorative: true,
									}).Style(s.Width(6), s.Height(6))
								}
							},
						}).Key("pick").Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Start)).Tooltip(filePath), func() {
							defer state.Refresh()
							openSig.Set(false)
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
							bindPanelClick(button.IconButton(func() string { return closeLabel() + ": " + filePath }, icons.X(), button.Style{
								Variant: button.Quiet,
								Size:    button.Mini,
							}).Key("ov-close").Tooltip(closeLabel).Style(s.NoShrink(true)), func() {
								defer state.Refresh()
								if remaining <= 1 {
									openSig.Set(false)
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
