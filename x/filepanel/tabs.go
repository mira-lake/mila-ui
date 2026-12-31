package filepanel

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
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

func resolveOpenFiles(data Data) []string {
	activePath := ""
	if data.Document != nil {
		activePath = data.Document.Path
	}
	return threadcore.ResolveOpenFiles(data.OpenFiles, activePath)
}

func canCloseFiles(o Options) bool {
	return o.OnCloseFile != nil || o.OnCloseFiles != nil
}

func closeFile(state *State, o Options, path string) {
	if state.PreviewPath == path {
		state.PreviewPath = ""
	}
	if state.pendingPreview == path {
		state.pendingPreview = ""
	}
	if o.OnCloseFile != nil {
		o.OnCloseFile(path)
	} else if o.OnCloseFiles != nil {
		o.OnCloseFiles([]string{path})
	}
}

func closeFilesBatch(state *State, o Options, paths []string, currentRoot func(string) bool) {
	defer state.Refresh()
	if len(paths) == 0 {
		return
	}
	if o.OnCloseFiles != nil {
		o.OnCloseFiles(paths)
		return
	}
	if o.OnCloseFile != nil {
		root, generation := state.documentRoot, state.rootGeneration
		for _, p := range paths {
			if generation != state.rootGeneration || !currentRoot(root) {
				return
			}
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
	state *State,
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
	openFiles    []string
	visiblePaths []string
	widths       map[string]float32
	overflow     bool
	activePath   string
	previewPath  string
	dirtyPaths   map[string]bool
	rootPath     string
	panelLabel   string
}

func sameFilesTabStripSnap(a, b *filesTabStripSnap) bool {
	return a.overflow == b.overflow &&
		a.activePath == b.activePath &&
		a.previewPath == b.previewPath &&
		maps.Equal(a.dirtyPaths, b.dirtyPaths) &&
		a.rootPath == b.rootPath &&
		a.panelLabel == b.panelLabel &&
		slices.Equal(a.openFiles, b.openFiles) &&
		slices.Equal(a.visiblePaths, b.visiblePaths) &&
		maps.Equal(a.widths, b.widths)
}

type tabMiddlePress struct {
	active bool
	path   string
	tab    ui.Element
}

func (m *tabMiddlePress) clear() {
	*m = tabMiddlePress{}
}

// An uncommitted mark protects the document against external replacement,
// but only committed text belongs in the tab's dirty indicator.
func (s *State) tabDirty(path string, autoSave bool) bool {
	q := s.save.paths[path]
	if autoSave {
		return s.save.needsManualSave(q)
	}
	return q != nil && !q.reload && (q.committedDirty() || q.pendingOverwrite())
}

func renderFilesRow1Header(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	panelLabel prop.Text,
	toolsReader ui.Reader[*editorTools],
	gate *overlay.AvailabilityGate,
	o Options,
	currentRoot func(string) bool,
	tabButtons map[string]ui.Element,
	tabHandoff *mount.HandoffOnRemoval,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	closable := canCloseFiles(o)
	type tabState struct {
		preview string
		dirty   map[string]bool
	}
	tabStatus := ui.NewMemoFunc(func() tabState {
		snap := snapReader.Get()
		_ = toolsReader.Get()
		var dirty map[string]bool
		for _, path := range snap.openFiles {
			if state.tabDirty(path, prefs.AutoSave) {
				if dirty == nil {
					dirty = make(map[string]bool)
				}
				dirty[path] = true
			}
		}
		// Committing an edit also promotes a preview, even when autosave
		// keeps the set of dirty indicators unchanged.
		var preview string
		if state.PreviewTab {
			preview = state.PreviewPath
		}
		return tabState{preview, dirty}
	}, func(a, b tabState) bool { return a.preview == b.preview && maps.Equal(a.dirty, b.dirty) })
	ui.Row().Key("top-bar").Style(
		s.Width(s.Fill),
		s.Height(filesHeaderRowHeight),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		panelchrome.SeamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		leading := ui.Row().Key("tabs-strip").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Ref(&state.tabStripHandle)
		ui.OnCleanup(func() {
			if state.tabStripHandle == leading {
				state.tabStripHandle = ui.Element{}
			}
		})
		midPress := &tabMiddlePress{}
		leading.OnHover(func(in bool) {
			if !in {
				midPress.clear()
			}
		})
		stripGate := overlay.TrackAvailability(leading, nil, nil)
		readers.WatchBool(func() bool {
			a := stripGate.Get()
			return a.Hidden || a.Disabled
		}, func(blocked, _ bool) {
			if blocked {
				midPress.clear()
			}
		})
		ui.OnCleanup(func() { midPress.clear() })
		leading.Children(func() {
			size := leading.Size()
			// Each document snapshot owns its normalized file list. A resize
			// reuses that list and only changes the visible range.
			type measureKey struct {
				first                         *string
				active, preview, locale, font string
				size, zoom                    float32
			}
			type layoutKey struct {
				root, locale, font string
				size, zoom, width  float32
			}
			var layout layoutKey
			var previous *filesTabStripSnap
			var measured measureKey
			var measuredDirty map[string]bool
			activeIdx := -1
			stripSnap := ui.NewMemoFunc(func() *filesTabStripSnap {
				snap := snapReader.Get()
				status := tabStatus.Get()
				dirty := status.dirty
				// Track typography, zoom, and locale so cached tab text widths invalidate accurately.
				tok := tokens.Get()
				labelText := panelLabel()

				openFiles := snap.openFiles
				if len(openFiles) == 0 {
					previous = nil
					return &filesTabStripSnap{
						panelLabel: labelText,
					}
				}

				showCollapse := snap.treeVisible && len(snap.data.Tree) > 0
				trailingCount := 2
				if showCollapse {
					trailingCount = 3
				}
				trailingEstW := float32(trailingCount)*button.Compact.Height() + float32(trailingCount-1)*theme.SpaceHairline + 2*theme.SpaceTight + theme.SpaceMicro
				stripW := max(0, snap.panelWidth-trailingEstW)
				if w := size.Get().Width; threadcore.IsFinitePositive(w) {
					stripW = w
				}

				activePath := ""
				if snap.data.Document != nil {
					activePath = snap.data.Document.Path
				}
				previewPath := status.preview
				key := measureKey{&openFiles[0], activePath, previewPath, c.Locale(), tok.Typography.UIFont, tok.Typography.Caption, c.Zoom()}
				widths := state.tabWidthCache.widths
				if measured != key || !maps.Equal(measuredDirty, dirty) {
					measuredDirty = dirty
					measured = key
					if cap(widths) < len(openFiles) {
						widths = make([]float32, len(openFiles))
					} else {
						widths = widths[:len(openFiles)]
					}
					activeIdx = -1
					for i, p := range openFiles {
						name := pathcore.LiteralBase(p)
						if name == "" {
							name = p
						}
						isActive := p == activePath
						if isActive {
							activeIdx = i
						}
						isPreview := previewPath != "" && previewPath == p
						tabDirty := dirty[p]
						widths[i] = measureFileTabWidth(state, *tok, name, isActive, isPreview, tabDirty, closable)
					}
					state.tabWidthCache.widths = widths
				}

				visibleIdx, overflow := computeVisibleFileTabs(widths, activeIdx, stripW, state.tabWidthCache.visibleIdx[:0])
				state.tabWidthCache.visibleIdx = visibleIdx

				next := &filesTabStripSnap{
					openFiles: openFiles, activePath: activePath, previewPath: previewPath,
					dirtyPaths: dirty, rootPath: snap.data.RootPath, panelLabel: labelText,
				}
				// Preserve the visible group during overflow and keep close
				// buttons in place when a dirty dot appears. Once hidden
				// tabs fit again, let the whole strip reclaim its space.
				geometry := layoutKey{next.rootPath, key.locale, key.font, key.size, key.zoom, stripW}
				if previous != nil && geometry == layout && previous.widths[activePath] > 0 &&
					(overflow || closable && !previous.overflow && dirty[activePath]) && slices.Equal(previous.openFiles, openFiles) {
					next.visiblePaths, next.widths, next.overflow = previous.visiblePaths, previous.widths, previous.overflow
				} else {
					next.visiblePaths = make([]string, len(visibleIdx))
					next.widths = make(map[string]float32, len(visibleIdx))
					next.overflow = overflow
					for i, idx := range visibleIdx {
						p := openFiles[idx]
						next.visiblePaths[i] = p
						next.widths[p] = widths[idx]
					}
				}
				layout, previous = geometry, next
				return next
			}, sameFilesTabStripSnap)

			hasTabs := ui.NewMemo(func() bool { return len(stripSnap.Get().openFiles) > 0 })
			hasOverflow := ui.NewMemo(func() bool { return stripSnap.Get().overflow })
			ui.Watch(hasOverflow.Get, func(ov, _ bool) {
				if !ov {
					state.overflowMenuOpen = false
				}
			})
			visiblePathsMemo := ui.NewMemoFunc(func() []string { return stripSnap.Get().visiblePaths }, slices.Equal)
			rootPathMemo := ui.NewMemo(func() string { return stripSnap.Get().rootPath })

			ui.Show(hasTabs, func() {
				mount.KeyedString(rootPathMemo.Get, func(string) {
					tabsRow := ui.Row().Key("open-tabs").Style(s.Height(s.Fill), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(filesTabGap)).Role(ui.RoleTabList).Label(func() string {
						return stripSnap.Get().panelLabel
					})
					tabsRow.Children(func() {
						ui.For(visiblePathsMemo.Get, func(p string) string { return p }, func(tabPath string) {
							renderFilesTabItem(state, o, stripSnap, tabPath, closable, midPress, currentRoot, tabButtons, tabHandoff)
						})
					})

					ui.Show(hasOverflow, func() {
						renderFilesTabOverflow(state, o, stripSnap, stripGate, closable)
					})
				})
			}, func() {
				state.overflowMenuOpen = false
				ui.Row().Key("header-empty-title").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.FolderOpen()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
					ui.Text(func() string { return stripSnap.Get().panelLabel }).Style(paintutil.SecondaryCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
				})
			})
		})
		ui.Row().Key("header-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Show(func() bool {
				snap := snapReader.Get()
				return snap.treeVisible && len(snap.data.Tree) > 0
			}, func() {
				collapseLabel := i18n.Live(c, "threadPanelFilesCollapseAll")
				panelchrome.BindClick(button.IconButton(collapseLabel, icons.ChevronsDownUp(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Key("tree-collapse-all").Tooltip(collapseLabel), func() {
					defer state.Refresh()
					state.Tree.CollapseAll()
				})
			})
			renderFilesTreeToggleButton(state, prefs, snapReader, o.OnPrefsChange)
			renderFilesOptionsMenu(state, prefs, snapReader, gate, o)
		})
	})
}

func renderFilesTabItem(
	state *State,
	o Options,
	stripSnap ui.Reader[*filesTabStripSnap],
	tabPath string,
	closable bool,
	midPress *tabMiddlePress,
	currentRoot func(string) bool,
	tabButtons map[string]ui.Element,
	tabHandoff *mount.HandoffOnRemoval,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	name := pathcore.LiteralBase(tabPath)
	if name == "" {
		name = tabPath
	}

	isActive := ui.NewMemo(func() bool { return stripSnap.Get().activePath == tabPath })
	isPreview := ui.NewMemo(func() bool { return stripSnap.Get().previewPath == tabPath })
	isDirty := ui.NewMemo(func() bool {
		ts := stripSnap.Get()
		return ts.dirtyPaths[tabPath]
	})
	tabW := ui.NewMemo(func() float32 {
		if w, ok := stripSnap.Get().widths[tabPath]; ok && w > 0 {
			return w
		}
		return filesTabMinWidth
	})
	allowShrink := ui.NewMemo(func() bool { return len(stripSnap.Get().visiblePaths) == 1 })

	padEnd := float32(6)
	if closable {
		padEnd = 2
	}
	tabBox := ui.Row().Key(keyutil.SafeKey("file-tab-", tabPath)).
		Style(
			s.Height(26),
			s.MinWidth(0),
			paintutil.ControlRadius(tokens),
			s.Padding(0, padEnd, 0, 6),
			s.Gap(0),
			s.Align(s.Center),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				w := tabW.Get()
				sizeAttr := s.Of(s.MaxWidth(w), s.Width(w), s.NoShrink(true))
				if allowShrink.Get() {
					sizeAttr = s.Of(s.MaxWidth(w), s.Shrink(1))
				}
				if isActive.Get() {
					tok := tokens.Get()
					return s.Of(sizeAttr, s.Background(tok.Surface.ActivePill), s.BorderColor(tok.Border.ControlInset))
				}
				return s.Of(sizeAttr, s.Background(s.Transparent), s.BorderColor(s.Transparent))
			}),
		).Tooltip(tabPath)

	_, disabledNow := mount.ObserveHostDisabled(tabBox)
	gate := overlay.TrackAvailability(tabBox, readers.FlagOf(disabledNow), nil)
	blocked := func() bool {
		a := gate.Peek()
		return a.Hidden || a.Disabled
	}
	tabAlive := true
	ui.OnCleanup(func() {
		tabAlive = false
		if midPress != nil && midPress.tab == tabBox {
			midPress.clear()
		}

		tabBox = ui.Element{}

	})
	tabBox.OnHover(func(in bool) {
		if !in && midPress != nil && midPress.tab == tabBox {
			midPress.clear()
		}
	})
	mount.ObserveInput(tabBox, func(ev ui.InputEvent) {
		if midPress == nil || !tabAlive {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			midPress.clear()
			if ev.Button == 2 && closable && !blocked() {
				*midPress = tabMiddlePress{active: true, path: tabPath, tab: tabBox}
			}
		case ui.InputPointerUp:
			if ev.Button != 2 {
				return
			}
			match := midPress.active && midPress.path == tabPath && midPress.tab == tabBox &&
				!ev.Canceled && closable && !blocked()
			midPress.clear()
			if match {
				defer state.Refresh()
				closeFile(state, o, tabPath)
			}
		}
	})

	tabBox.Children(func() {
		tabBtn := panelchrome.BindClick(button.Button(name, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			},
			Content: func() {
				icons.DrawFileType(tabPath, theme.IconSmall, theme.Tint{})
				ui.Text(name).Style(
					paintutil.CaptionSize(tokens),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(1),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						weight := s.Weight(400)
						ink := tok.Text.Secondary
						if isActive.Get() {
							weight = s.Weight(600)
							ink = tok.Text.Primary
						}
						return s.Of(s.FontWeight(weight), s.TextColor(ink), s.Italic(isPreview.Get()))
					}),
				)
				ui.Show(isDirty, func() {
					badge.Badge(badge.Options{
						Dot:   true,
						Tone:  func() badge.Tone { return badge.Warning },
						Label: i18n.Live(c, "threadPanelFilesUnsaved"),
					}).Key("dirty-dot").Style(s.Width(6), s.Height(6))
				})
			},
		}).Key("select").Role(ui.RoleTab).Checked(isActive.Get).Style(s.Grow(1), s.MinWidth(0), s.Shrink(1), s.Justify(s.Start), s.Padding(0, 2)).Tooltip(tabPath), func() {
			if !isActive.Peek() || state.narrowTreeView {
				defer state.Refresh()
			}
			state.pendingPreview = ""
			state.SelectedPath = tabPath
			if state.narrowTreeView {
				state.narrowTreeView = false
				state.narrowTreeJustOpened = false
			}
			if o.OnSelectFile != nil {
				o.OnSelectFile(tabPath)
			}
		})
		if tabButtons != nil {
			tabButtons[tabPath] = tabBtn
			ui.OnCleanup(func() {
				if tabButtons[tabPath] == tabBtn {
					delete(tabButtons, tabPath)
				}
			})
		}
		mount.IgnoreInheritedRepeat(tabBtn)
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
		tabBtn.OnPointer(func(ev ui.PointerEvent) {
			if !tabAlive || !isPreview.Peek() || blocked() {
				return
			}
			if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
				state.PreviewPath = ""
				state.Refresh()
			}
		})
		if closable {
			closeLabel := i18n.Live(c, "threadPanelFilesCloseTab")
			panelchrome.BindClick(button.IconButton(func() string { return closeLabel() + ": " + name }, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			}).Key("close").Tooltip(closeLabel).Style(s.NoShrink(true)).OnKey(mount.RepeatActivation), func() {
				defer state.Refresh()
				closeFile(state, o, tabPath)
			})
		}
		if tabHandoff != nil {
			tabHandoff.WatchWithin(tabBox)
		}
	})

	tabGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		ts := stripSnap.Get()
		openFiles := ts.openFiles
		tabIdx := slices.Index(openFiles, tabPath)
		closeGroup := menu.MenuGroup{
			ID: "tab-close",
			Items: []menu.Entry{
				{
					ID:       "close-tab",
					Label:    panelchrome.TextIn(c, "threadPanelFilesCloseTab", nil),
					Disabled: !closable,
				},
				{
					ID:       "close-others",
					Label:    panelchrome.TextIn(c, "threadPanelFilesCloseOthers", nil),
					Disabled: !closable || len(openFiles) <= 1,
				},
				{
					ID:       "close-right",
					Label:    panelchrome.TextIn(c, "threadPanelFilesCloseRight", nil),
					Disabled: !closable || tabIdx < 0 || tabIdx >= len(openFiles)-1,
				},
				{
					ID:       "close-all",
					Label:    panelchrome.TextIn(c, "threadPanelFilesCloseAll", nil),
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
						Label: panelchrome.TextIn(c, "threadPanelFilesOpenInTab", nil),
						Icon:  icons.SquareArrowOutUpLeft(),
					},
				},
			})
		}
		return append(groups, menu.MenuGroup{
			ID:    "tab-copy",
			Items: []menu.Entry{panelchrome.CopyPathMenuEntry(c, tabPath, ts.activePath == tabPath)},
		})
	}

	menu.ContextMenu(tabBox, state.bindMenuOpen(state.tabMenuFlag(tabPath), gate), tabGroups, menu.ContextMenuOptions{
		Label: prop.Str(name),
		OnAction: func(id string) {
			ts := stripSnap.Peek()
			if panelchrome.HandleCopyPathAction(id, ts.rootPath, tabPath, o.OnCopyPath) {
				return
			}
			openFiles := ts.openFiles
			tabIdx := slices.Index(openFiles, tabPath)
			switch id {
			case "close-tab":
				defer state.Refresh()
				closeFile(state, o, tabPath)
			case "close-others":
				var targets []string
				for _, p := range openFiles {
					if p != tabPath {
						targets = append(targets, p)
					}
				}
				closeFilesBatch(state, o, targets, currentRoot)
			case "close-right":
				if tabIdx >= 0 && tabIdx+1 < len(openFiles) {
					closeFilesBatch(state, o, slices.Clone(openFiles[tabIdx+1:]), currentRoot)
				}
			case "close-all":
				closeFilesBatch(state, o, slices.Clone(openFiles), currentRoot)
			case "open-in-tab":
				if o.OnOpenInTab != nil {
					o.OnOpenInTab(tabPath)
				}
			}
		},
	})
}

func renderFilesTabOverflow(
	state *State,
	o Options,
	stripSnap ui.Reader[*filesTabStripSnap],
	gate *overlay.AvailabilityGate,
	closable bool,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	openSig := state.bindMenuOpen(&state.overflowMenuOpen, gate)
	overflowLabel := i18n.Live(c, "threadPanelFilesAllOpenTabs")
	anchor := panelchrome.BindClick(button.IconButton(overflowLabel, icons.ChevronDown(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		Selected: openSig.Get,
	}).Key("tabs-overflow").Expanded(openSig.Get).Tooltip(overflowLabel).Style(s.NoShrink(true)), func() {
		openSig.Set(!openSig.Peek())
	})

	surface.PopoverWith(anchor, openSig, surface.PopoverOptions{
		Placement: surface.PlacementBelowStart,
		Width:     300,
		Label:     overflowLabel,
		Padding:   theme.SpaceMicro,
		Gap:       theme.SpaceHairline,
	}, func() {
		closeLabel := i18n.Live(c, "threadPanelFilesCloseTab")
		ui.ScrollView().Key("overflow-scroll").Style(s.Width(s.Fill), s.MaxHeight(280), s.MinWidth(0)).Children(func() {
			ui.Column().Key("overflow-list").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.DynamicOn(stripSnap.Get, func(ts *filesTabStripSnap) {
					openFiles := ts.openFiles
					activePath := ts.activePath

					for _, p := range openFiles {
						filePath := p
						name, dir := pathcore.SplitDisplayPath(filePath)
						if name == "" {
							name = filePath
						}
						isActive := filePath == activePath
						isPreview := ts.previewPath != "" && ts.previewPath == filePath
						row := ui.Row().Key(keyutil.SafeKey("ov-", filePath)).Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceHairline))
						row.Children(func() {
							weight := 400
							if isActive {
								weight = 600
							}
							panelchrome.BindClick(button.Button(filePath, button.Options{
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
									nameEl := ui.Text(name).Style(panelchrome.PrimaryCaption(tokens), s.FontWeight(s.Weight(weight)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true))
									if isPreview {
										nameEl.Style(s.Italic(true))
									}
									if dir != "" {
										ui.Text(dir).Style(panelchrome.MutedMicro(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
									}
									if ts.dirtyPaths[filePath] {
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
								state.pendingPreview = ""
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
								panelchrome.BindClick(button.IconButton(func() string { return closeLabel() + ": " + filePath }, icons.X(), button.Style{
									Variant: button.Quiet,
									Size:    button.Mini,
								}).Key("ov-close").Tooltip(closeLabel).Style(s.NoShrink(true)), func() {
									defer state.Refresh()
									if remaining <= 1 {
										openSig.Set(false)
									}
									closeFile(state, o, filePath)
								})
							}
						})
					}
				})
			})
		})
	})
}
