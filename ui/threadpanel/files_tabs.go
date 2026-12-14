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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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
						Tone:  func() badge.Tone { return badge.BadgeWarning },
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
										Tone:       func() badge.Tone { return badge.BadgeWarning },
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

type filesRow2ActionsSnap struct {
	docPath        string
	locale         string
	kind           FileKind
	isMarkdown     bool
	editableCode   bool
	showCodeSave   bool
	showDualToggle bool
	previewMode    bool
	compactSwitch  bool
	readOnly       bool
	autoSaveActive bool
	tools          editorTools
}

func renderFilesRow2Header(
	state *FilesState,
	prefs *FilesPrefs,
	snapReader ui.Reader[*filesViewSnap],
	toolsReader ui.Reader[*editorTools],
	o FilesOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	ui.Row().Key("doc-bar").Style(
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
		ui.Row().Key("doc-leading").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
			if o.OnOpenInTab != nil {
				mount.KeyedString(func() string {
					doc := snapReader.Get().data.Document
					if doc == nil {
						return ""
					}
					return doc.Path
				}, func(docPath string) {
					if docPath == "" {
						return
					}
					renderFilesOpenInTabButton(docPath, o.OnOpenInTab)
				})
			}

			mount.KeyedString(func() string {
				snap := snapReader.Get()
				if snap.data.Document == nil {
					return ""
				}
				return threadPanelHashKey("header-path-", snap.data.RootPath, snap.data.Document.Path)
			}, func(pathKey string) {
				if pathKey == "" {
					return
				}
				snap := snapReader.Peek()
				docPath := snap.data.Document.Path
				rootPath := snap.data.RootPath
				displayPath := joinRootPath(rootPath, docPath)
				onCopy := o.OnCopyPath

				pathSlot := ui.Row().Key("header-path-slot").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center))
				over := hoverOf(pathSlot)
				pathHighlighted := func() bool { return over.Get() || pathSlot.FocusWithin() }
				receipt := ui.NewSignal(clipboard.Idle)
				var pathBtn ui.Element
				pathSlot.Children(func() {
					pathBtn = button.Button(displayPath, button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Compact,
						},
						Content: func() {
							icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
							pathInk := theme.Color(func(tok *theme.Tokens) s.Color {
								if pathHighlighted() {
									return tok.Text.Primary
								}
								return tok.Text.Secondary
							})
							ui.Text(displayPath).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.TextColor(pathInk), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
							ui.Show(func() bool {
								cur := snapReader.Get()
								return toolsReader.Get().dirty && !cur.autoSaveActive
							}, func() {
								unsavedLabel := i18n.Live(c, "threadPanelFilesUnsaved")
								badge.Badge(badge.Options{
									Dot:   true,
									Tone:  func() badge.Tone { return badge.BadgeWarning },
									Label: unsavedLabel,
								}).Key("dirty-dot").Style(s.Width(6), s.Height(6)).Tooltip(unsavedLabel)
							})
							ui.Dynamic(func() {
								switch receipt.Get() {
								case clipboard.Succeeded:
									ui.Icon(icons.Check()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Success.Text })), s.NoShrink(true)).AccessHidden(true)
								case clipboard.Failed:
									ui.Icon(icons.TriangleAlert()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Warning.Text })), s.NoShrink(true)).AccessHidden(true)
								default:
									if pathHighlighted() && displayPath != "" {
										ui.Icon(icons.Copy()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
									}
								}
							})
						},
					}).Key(pathKey).KeepFocus().Style(s.Shrink(1), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, theme.SpaceMicro))

					status := clipboard.Bind(pathBtn, func() string { return displayPath }, clipboard.Options[string]{Duration: 2 * time.Second, Allow: func() bool { return displayPath != "" }, OnCopied: onCopy})
					readers.WatchInt(func() int { return int(status.Get()) }, func(v, _ int) { receipt.Set(clipboard.Status(v)) })
					hint := func() string {
						switch status.Get() {
						case clipboard.Succeeded:
							return panelTextIn(c, "copyCopied", nil)
						case clipboard.Failed:
							return panelTextIn(c, "copyFailed", nil)
						}
						return panelTextIn(c, "threadPanelCopyPath", nil)
					}
					pathBtn.Description(hint).Tooltip(func() string {
						if status.Get() == clipboard.Idle {
							return displayPath + " — " + hint()
						}
						return hint() + ": " + displayPath
					})
				})

				pathGroups := func() []menu.MenuGroup {
					_ = c.Locale()
					groups := []menu.MenuGroup{
						{
							ID:    "path-copy",
							Items: []menu.Entry{copyPathMenuEntry(c, docPath, true)},
						},
					}
					if o.OnOpenInTab != nil && docPath != "" {
						groups = append(groups, menu.MenuGroup{
							ID: "path-open",
							Items: []menu.Entry{
								{
									ID:    "open-in-tab",
									Label: panelTextIn(c, "threadPanelFilesOpenInTab", nil),
									Icon:  icons.SquareArrowOutUpLeft(),
								},
							},
						})
					}
					return groups
				}
				pathMenuOpen := state.bindBool(&state.pathMenuOpen)
				readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
					if hidden {
						pathMenuOpen.Set(false)
					}
				})
				menu.ContextMenu(pathBtn, pathMenuOpen, pathGroups, menu.ContextMenuOptions{
					Label: prop.Str(displayPath),
					OnAction: func(id string) {
						if handleCopyPathAction(id, rootPath, docPath, onCopy) {
							return
						}
						if id == "open-in-tab" && o.OnOpenInTab != nil {
							o.OnOpenInTab(docPath)
						}
					},
				})
			})

			mount.KeyedString(func() string {
				snap := snapReader.Get()
				doc := snap.data.Document
				if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || snap.kind != FileKindMarkdown {
					return ""
				}
				return toolsReader.Get().frontmatter
			}, func(fm string) {
				if fm != "" {
					renderFilesFrontmatterTrigger(state, fm)
				}
			})
		})

		actionsSnap := ui.NewMemo(func() *filesRow2ActionsSnap {
			locale := c.Locale()
			snap := snapReader.Get()
			tools := *toolsReader.Get()
			doc := snap.data.Document
			if doc == nil {
				return &filesRow2ActionsSnap{locale: locale}
			}
			docReady := !doc.Loading && doc.Error == "" && !doc.TooLarge && snap.kind != FileKindBinary
			isMarkdown := docReady && snap.kind == FileKindMarkdown
			showDualToggle := supportsDualPreviewSource(doc, snap.kind)
			previewMode := prefs.PreviewMode()
			editableCode := showsCodeEditor(doc, snap.kind, previewMode) && !snap.readOnly
			showCodeSave := editableCode && o.OnSave != nil && !prefs.AutoSave && tools.dirty
			compactSwitch := isFinitePositive(snap.panelWidth) && snap.panelWidth < filesCompactSwitchW
			return &filesRow2ActionsSnap{
				docPath:        doc.Path,
				locale:         locale,
				kind:           snap.kind,
				isMarkdown:     isMarkdown,
				editableCode:   editableCode,
				showCodeSave:   showCodeSave,
				showDualToggle: showDualToggle,
				previewMode:    previewMode,
				compactSwitch:  compactSwitch,
				readOnly:       snap.readOnly,
				autoSaveActive: snap.autoSaveActive,
				tools:          tools,
			}
		})

		ui.Row().Key("doc-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.DynamicOn(actionsSnap.Get, func(a *filesRow2ActionsSnap) {
				if a.docPath == "" {
					return
				}
				if a.isMarkdown {
					renderFilesMarkdownRow2Actions(state, prefs, a.docPath, a.locale, o, a.readOnly, a.autoSaveActive, a.compactSwitch, a.tools)
					return
				}

				if a.editableCode {
					canUndo := a.tools.undo
					canRedo := a.tools.redo
					undoLabel := panelTextFor(a.locale, "markdownEditorUndo", nil)
					undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
					bindPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(!canUndo).Key("code-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
						KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
							state.Code.Buffer.Undo()
						}
						state.focusCode = true
					})

					redoLabel := panelTextFor(a.locale, "markdownEditorRedo", nil)
					redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
					bindPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(!canRedo).Key("code-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
						KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
							state.Code.Buffer.Redo()
						}
						state.focusCode = true
					})

					if a.showCodeSave || a.showDualToggle {
						renderFilesHeaderDivider("code-edit-divider")
					}
				}

				if a.showCodeSave {
					onSave := o.OnSave
					saveLabel := panelTextFor(a.locale, "threadPanelFilesSave", nil)
					saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
					bindPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
						Variant: button.Primary,
						Size:    button.Compact,
					}).Key("save-file").KeepFocus().Tooltip(saveTip).Description(saveTip).
						KeyShortcuts(ui.Cmd, ui.KeyS), func() {
						if state.marked == nil && state.Code.Buffer != nil {
							state.saveDocument(state.codeSyncedKey, state.Code.Buffer.String(), onSave)
							state.Refresh()
						}
					})
				}

				if a.showDualToggle {
					if a.compactSwitch {
						toggleLabel := panelTextFor(a.locale, "threadPanelFilesViewSource", nil)
						toggleIcon := icons.Code()
						if !a.previewMode {
							toggleLabel = panelTextFor(a.locale, "threadPanelFilesViewPreview", nil)
							toggleIcon = icons.Eye()
						}
						bindPanelClick(button.IconButton(toggleLabel, toggleIcon, button.Style{
							Variant:  button.Quiet,
							Size:     button.Compact,
							Selected: prop.Flag(!a.previewMode),
						}).Key("preview-toggle").KeepFocus().Tooltip(toggleLabel), func() {
							defer state.Refresh()
							prefs.DisablePreview = !prefs.DisablePreview
							notifyFilesPrefsChange(o.OnPrefsChange, prefs)
						})
					} else {
						if a.previewMode {
							state.dualModeSel = "preview"
						} else {
							state.dualModeSel = "source"
						}
						segmented.Segmented(state.bindString(&state.dualModeSel), []segmented.SegmentOption{
							{ID: "preview", Label: panelTextFor(a.locale, "threadPanelFilesViewPreview", nil)},
							{ID: "source", Label: panelTextFor(a.locale, "markdownEditorModeSource", nil)},
						}, segmented.Options{
							Label: i18n.Live(c, "markdownEditorModeLabel"),
							Size:  button.Compact,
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
	})
}

func renderFilesFrontmatterTrigger(state *FilesState, fm string) {
	if fm == "" {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	lines := readers.UntrackValue(func() markdowneditor.RoundTripInfo { return state.Markdown.Info() }).FrontmatterLines
	trimmed := strings.TrimSpace(fm)
	if lines <= 0 && trimmed != "" {
		lines = strings.Count(trimmed, "\n") + 1
	}
	pillLabel := func() string {
		_ = c.Locale()
		return panelTextIn(c, "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	}
	hintLabel := i18n.Live(c, "markdownEditorFrontmatterClickHint")

	sz := button.Compact.Height()
	btn := bindPanelClick(button.Button(pillLabel, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		},
		Content: func() {
			ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall)).AccessHidden(true)
		},
	}).Key("frontmatter-trigger").Style(s.Width(sz), s.Height(sz), s.Padding(0), s.NoShrink(true)).KeepFocus(), func() {
		defer state.Refresh()
		if readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) != markdowneditor.ModeSource {
			state.Markdown.SetMode(markdowneditor.ModeSource)
		}
	})

	hovercard.HoverCard(btn, hovercard.Options{
		Placement:   hovercard.BottomStart,
		Width:       280,
		MaxHeight:   240,
		Interactive: false,
	}, func() {
		ui.Column().Key("frontmatter-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Key("frontmatter-card-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				ui.Text(pillLabel).Style(primaryCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			})
			ui.Box().Key("frontmatter-card-body").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(theme.SpaceTight),
				s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.RestingSurface(tok.Surface.Inset) })),
				s.BorderWidth(theme.BorderWidthBase),
				paintutil.BorderHairline(tokens),
				paintutil.ControlRadius(tokens),
			).Children(func() {
				ui.Text(trimmed).Style(monoFont(tokens), paintutil.MicroSize(tokens), paintutil.SecondaryText(tokens))
			})
			ui.Text(hintLabel).Style(mutedMicro(tokens), s.SingleLine(true))
		})
	})
}

func renderFilesMarkdownRow2Actions(
	state *FilesState,
	prefs *FilesPrefs,
	docPath, locale string,
	o FilesOptions,
	readOnly, autoSaveActive, compactMode bool,
	tools editorTools,
) {
	c := ui.Current()
	isRich := tools.mode == markdowneditor.ModeRich
	fmtVisible := isRich && tools.format
	canUndo := !readOnly && tools.undo
	canRedo := !readOnly && tools.redo

	notifyMDChange := func() {
		if state.marked != nil {
			return
		}
		if state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		if autoSaveActive {
			state.scheduleAutoSave(prefs.AutoSave, docPath, FileKindMarkdown, ui.Untrack(func() bool { return state.Markdown.Dirty() }), readOnly)
		}
		if o.OnChange != nil {
			o.OnChange(docPath, state.Markdown.Markdown())
		}
	}

	undoLabel := panelTextFor(locale, "markdownEditorUndo", nil)
	undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
	bindPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Disabled(!canUndo).Key("md-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
		KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(func() bool { return state.Markdown.CanUndo() }) {
			state.Markdown.Undo()
			notifyMDChange()
		}
	})

	redoLabel := panelTextFor(locale, "markdownEditorRedo", nil)
	redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
	bindPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Disabled(!canRedo).Key("md-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
		KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(func() bool { return state.Markdown.CanRedo() }) {
			state.Markdown.Redo()
			notifyMDChange()
		}
	})

	formatLabel := panelTextFor(locale, "markdownEditorFormatToggle", nil)
	formatTip := panelTextFor(locale, "markdownEditorFormatToggleTip", nil)
	bindPanelClick(button.IconButton(formatLabel, icons.Type(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		Selected: prop.Flag(fmtVisible),
	}).Disabled(!isRich).Key("md-format-toggle").KeepFocus().Tooltip(formatTip).Expanded(fmtVisible), func() {
		defer state.Refresh()
		if readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) == markdowneditor.ModeRich {
			state.Markdown.SetFormattingOpen(!ui.Untrack(func() bool { return state.Markdown.FormattingOpen() }))
		}
	})

	renderFilesHeaderDivider("md-edit-divider")

	if o.OnSave != nil && !prefs.AutoSave && tools.dirty {
		onSave := o.OnSave
		saveLabel := panelTextFor(locale, "markdownEditorSave", nil)
		saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
		bindPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
			Variant: button.Primary,
			Size:    button.Compact,
		}).Key("md-save").KeepFocus().Tooltip(saveTip).Description(saveTip).
			KeyShortcuts(ui.Cmd, ui.KeyS), func() {
			defer state.Refresh()
			if !readOnly && state.marked == nil && ui.Untrack(func() bool { return state.Markdown.Dirty() }) {
				state.saveDocument(state.mdSyncedKey, state.Markdown.Markdown(), onSave)
			}
		})
	}

	if compactMode {
		isSource := tools.mode == markdowneditor.ModeSource
		icon := icons.CodeXml()
		label := panelTextFor(locale, "markdownEditorSwitchToSource", nil)
		nextMode := markdowneditor.ModeSource
		if isSource {
			icon = icons.BookOpen()
			label = panelTextFor(locale, "markdownEditorSwitchToRich", nil)
			nextMode = markdowneditor.ModeRich
		}
		bindPanelClick(button.IconButton(label, icon, button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: prop.Flag(isSource),
		}).Key("md-mode-switch").KeepFocus().Style(s.NoShrink(true)).Tooltip(label), func() {
			defer state.Refresh()
			if nextMode != readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) {
				state.Markdown.SetMode(nextMode)
			}
		})
		return
	}

	state.mdModeSel = string(tools.mode)
	segmented.Segmented(state.bindString(&state.mdModeSel), []segmented.SegmentOption{
		{ID: string(markdowneditor.ModeRich), Label: panelTextFor(locale, "markdownEditorModeRich", nil)},
		{ID: string(markdowneditor.ModeSource), Label: panelTextFor(locale, "markdownEditorModeSource", nil)},
	}, segmented.Options{
		Label: i18n.Live(c, "markdownEditorModeLabel"),
		Size:  button.Compact,
		OnChange: func(id string) {
			defer state.Refresh()
			next := markdowneditor.ModeRich
			if id == string(markdowneditor.ModeSource) {
				next = markdowneditor.ModeSource
			}
			if next != readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) {
				state.Markdown.SetMode(next)
			}
		},
	}).Key("md-mode-switch").Style(s.NoShrink(true))
}
