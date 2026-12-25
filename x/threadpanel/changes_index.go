package threadpanel

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderChangesJumpPopover(
	anchor ui.Element,
	jumpOpen *ui.Signal[bool],
	state *ChangesState,
	prefs *ChangesPrefs,
	snapReader ui.Reader[*changesViewSnap],
	o ChangesOptions,
) {
	c := ui.Current()
	popW := min(float32(320), max(float32(220), snapReader.Peek().panelWidth-24))
	surface.PopoverWith(anchor, jumpOpen, surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     popW,
		Padding:   theme.SpaceTight,
		Gap:       theme.SpaceMicro,
	}, func() {
		query := state.bindString(&state.jumpQuery)
		var submit func()
		searchEl := input.SearchInput(query, input.SearchOptions{
			Label:       i18n.Live(c, "threadPanelChangesJumpToFile"),
			Placeholder: i18n.Live(c, "threadPanelChangesJumpPlaceholder"),
			Size:        button.Compact,
		})
		searchEl.Key("jump-search").Ref(&state.jumpInputHandle)
		ui.OnCleanup(func() {
			if state.jumpInputHandle == searchEl.Element {
				state.jumpInputHandle = ui.Element{}
			}
		})
		searchEl.OnSubmit(func() {
			if submit != nil {
				submit()
			}
		})
		if state.jumpJustOpened {
			focusWhenMounted(searchEl.Element)
			state.jumpJustOpened = false
		}

		var jumpRev uint64
		ui.DynamicOn(func() uint64 {
			_ = query.Get()
			_ = c.Locale()
			_ = snapReader.Get()
			jumpRev++
			return jumpRev
		}, func(uint64) {
			snap := snapReader.Peek()
			data := snap.data
			dupPaths := snap.dupPaths
			q := query.Peek()
			matches := filterChangeFiles(data.Files, prefs.HideTests, q)
			items := make([]list.Item, 0, len(matches))
			fileByID := make(map[string]ChangeFile, len(matches))
			seen := make(map[string]bool, len(matches))
			for _, f := range matches {
				if f.Path == "" {
					continue
				}
				id := threadPanelSafeKey("jump-", threadcore.ChangeFileElementKey(changeFileKey(f, data.AllowStaging, dupPaths)))
				if seen[id] {
					continue
				}
				seen[id] = true
				file := f
				fileByID[id] = file
				name, dir := pathcore.SplitDisplayPath(file.Path)
				if name == "" {
					name = file.Path
				}
				viewed := state.isFileViewed(file)
				items = append(items, list.Item{
					ID:      id,
					Title:   name,
					Context: dir,
					Leading: func() {
						icons.DrawFileType(file.Path, theme.IconSmall, theme.Tint{})
					},
					Trailing: func() {
						renderIndexTrailing(file, viewed)
					},
				})
			}

			jumpTo := func(id string) {
				if file, ok := fileByID[id]; ok {
					defer state.Refresh()
					jumpOpen.Set(false)
					state.jumpOpen = false
					jumpToChangeFile(state, prefs, file, data.AllowStaging, dupPaths, o.OnSelectFile)
				}
			}

			submit = func() {
				if len(items) == 0 {
					return
				}
				targetID := items[0].ID
				if state.jumpSelectedID != "" {
					if _, ok := fileByID[state.jumpSelectedID]; ok {
						targetID = state.jumpSelectedID
					}
				}
				jumpTo(targetID)
			}
			selectedID := state.jumpSelectedID
			if _, ok := fileByID[selectedID]; !ok && len(items) > 0 {
				selectedID = items[0].ID
			}
			listEl := list.List(&state.jumpList, items, list.Options{
				Label:         panelTextLive("threadPanelChangesJumpToFile", nil),
				SelectedID:    prop.Str(selectedID),
				EmptyMessage:  panelTextLive("threadPanelChangesEmpty", nil),
				TrailingWidth: changesJumpStatsSlotWidth,
				OnSelect: func(id string) {
					state.jumpSelectedID = id
				},
				OnActivate: jumpTo,
			}).Key("jump-list")
			listEl.Style(s.MaxHeight(changesJumpListMaxHeight))
		})
	})
}

type changesIndexBodySnap struct {
	snap     *changesViewSnap
	filtered *[]ChangeFile
	locale   string
}

func renderChangesIndexPane(
	state *ChangesState,
	prefs *ChangesPrefs,
	snapReader ui.Reader[*changesViewSnap],
	o ChangesOptions,
	query *ui.Signal[string],
	matches ui.Reader[*[]ChangeFile],
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	filterLabel := i18n.Live(c, "threadPanelChangesFilter")
	modeLabel := func() string {
		_ = c.Locale()
		_ = snapReader.Get()
		if prefs.ListMode {
			return panelTextIn(c, "threadPanelChangesTreeMode", nil)
		}
		return panelTextIn(c, "threadPanelChangesListMode", nil)
	}
	modeIcon := func() *ui.SVG {
		_ = snapReader.Get()
		if prefs.ListMode {
			return icons.FolderTree()
		}
		return icons.List()
	}

	ui.Row().Key("index-header").Style(
		s.Width(s.Fill),
		s.Height(changesIndexHeaderHeight),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceMicro),
		s.Gap(theme.SpaceHairline),
		s.Align(s.Center),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		input.SearchInput(query, input.SearchOptions{
			Label:       filterLabel,
			Placeholder: filterLabel,
			Size:        button.Compact,
		}).Key("index-filter").Style(s.Grow(1), s.MinWidth(0))
		bindPanelClick(button.Button(modeLabel, button.Options{
			Icon: modeIcon,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		}).Key("index-mode"), func() {
			defer state.Refresh()
			prefs.ListMode = !prefs.ListMode
			notifyChangesPrefsChange(o.OnPrefsChange, prefs)
		})
	})

	hasFiltered := ui.NewMemo(func() bool { return len(*matches.Get()) > 0 })
	bodySnap := ui.NewMemo(func() *changesIndexBodySnap {
		return &changesIndexBodySnap{
			snap:     snapReader.Get(),
			filtered: matches.Get(),
			locale:   c.Locale(),
		}
	})

	ui.Show(hasFiltered, func() {
		ui.ScrollView().Key("index-scroll").TrackScroll(scrollState(&state.ListScroll)).
			Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(bodySnap.Get, func(bs *changesIndexBodySnap) {
				snap := bs.snap
				data := snap.data
				dupPaths := snap.dupPaths
				filtered := *bs.filtered
				if len(filtered) == 0 {
					return
				}

				separateNoise := prefs.SeparateNoiseFiles()
				normalFiles, noiseFiles := splitNoiseChangeFiles(filtered, separateNoise)
				staged, unstaged := partitionChangeFiles(normalFiles)
				hasNoise := separateNoise && len(noiseFiles) > 0

				ui.Column().Key("index-content").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, 0)).Children(func() {
					if data.AllowStaging && len(staged) > 0 {
						renderIndexGroup(state, prefs, data, o, "staged", panelTextFor(bs.locale, "threadPanelChangesStaged", nil),
							state.StagedOpen, staged, &state.stagedTree, &state.stagedList, dupPaths, len(unstaged) == 0 && !hasNoise)
						if len(unstaged) > 0 {
							renderIndexGroup(state, prefs, data, o, "unstaged", panelTextFor(bs.locale, "threadPanelChangesUnstaged", nil),
								state.UnstagedOpen, unstaged, &state.unstagedTree, &state.unstagedList, dupPaths, !hasNoise)
						}
					} else {
						if state.stagedTree.initialized && len(state.stagedTree.snapshot) > 0 {
							state.stagedTree.sync("staged", nil)
						}
						if len(normalFiles) > 0 {
							renderIndexCollection(state, prefs, data, o, "unstaged", panelTextFor(bs.locale, "threadPanelChangesIndexLabel", nil),
								normalFiles, &state.unstagedTree, &state.unstagedList, dupPaths, false)
						}
					}

					if hasNoise {
						noiseTitle := panelTextFor(bs.locale, "threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
						renderIndexGroup(state, prefs, data, o, "noise", noiseTitle,
							&state.NoiseGroupOpen, noiseFiles, &state.noiseTree, &state.noiseList, dupPaths, true)
					} else if state.noiseTree.initialized && len(state.noiseTree.snapshot) > 0 {
						state.noiseTree.sync("noise", nil)
					}
				})
			})
		})
	}, func() {
		ui.Column().Key("index-empty").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			renderEmptyPanelState(icons.Filter(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
		})
	})
}

func renderIndexGroup(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	groupID, title string,
	open *bool,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	dupPaths map[string]bool,
	isLast bool,
) {
	tokens := theme.TokensOf()
	countText := strconv.Itoa(len(files))
	section := card.ExpandableCard(state.bindBool(open), card.ExpandableCardOptions{
		Title:             prop.Str(title),
		Flat:              true,
		LeadingDisclosure: true,
		Summary: func() {
			if groupID != "noise" {
				ui.Text(countText).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"))
			}
		},
	}, func() {
		ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceTight)).Children(func() {
			renderIndexCollection(state, prefs, data, o, groupID, title, files, tree, listState, dupPaths, true)
		})
	}).Key("idx-group-"+groupID).Style(s.Width(s.Fill), s.MinWidth(0))
	if isLast {
		section.Style(s.BorderWidth(0))
	}
}

func renderIndexCollection(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	dupPaths map[string]bool,
	inGroup bool,
) {
	if prefs.ListMode {
		renderIndexFlatList(state, prefs, data, o, groupID, label, files, listState, dupPaths, inGroup)
		return
	}
	renderIndexTree(state, prefs, data, o, groupID, label, files, tree, dupPaths)
}

func renderIndexTrailing(file ChangeFile, viewed bool) {
	ui.Row().Key("trailing").Style(s.Align(s.Center), s.Justify(s.End), s.Gap(theme.SpaceHairline)).Children(func() {
		diffviewer.DiffStats(changeFileDiffCounts(file), changeFileStatsOptions()).Key("stats").Style(s.NoShrink(true))
		if viewed {
			ui.Icon(icons.Check()).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Status.Success.Text })), s.NoShrink(true)).AccessHidden(true)
		}
	})
}

func renderIndexTree(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	dupPaths map[string]bool,
) {
	tokens := theme.TokensOf()
	tree.sync(groupID, files)
	var activeItem filetree.Item
	if file, ok := tree.files[state.SelectedPath]; ok && (!state.hasSelectedStaged || !data.AllowStaging || file.Staged == state.selectedStaged) {
		activeItem = filetree.Item{
			Ref: filetree.FileRef{Source: "changes", Window: groupID, Path: file.Path},
			ID:  file.Path,
		}
		tree.state.Selected = file.Path
	} else {
		tree.state.Selected = ""
	}

	var openInTab func(filetree.Item)
	if onOpen := changesOpenFileCallback(o); onOpen != nil {
		openInTab = func(item filetree.Item) {
			if file, ok := tree.files[item.ID]; ok {
				onOpen(file.Path)
			}
		}
	}

	tree.state.SetCompact(true)
	tree.state.SetActive(activeItem)
	filetree.FileTree(&tree.state, filetree.Options{
		Label:         prop.Str(label),
		RootPath:      prop.Str(data.RootPath),
		HideHeader:    true,
		FitContent:    true,
		Height:        changesTreeFitMaxHeight,
		ReadOnly:      prop.True,
		TrailingWidth: changesIndexStatsSlotWidth,
		OnOpenInTab:   openInTab,
		OnActivate: func(item filetree.Item, _ bool) {
			defer state.Refresh()
			if file, ok := tree.files[item.ID]; ok {
				jumpToChangeFile(state, prefs, file, data.AllowStaging, dupPaths, o.OnSelectFile)
			}
		},
		Trailing: func(item filetree.Item) {
			if file, ok := tree.files[item.ID]; ok {
				renderIndexTrailing(file, state.isFileViewed(file))
				return
			}
			if count, ok := tree.counts[item.ID]; ok {
				ui.Text(strconv.Itoa(count)).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true))
			}
		},
	}).Key("tree-"+groupID).Style(s.BorderWidth(0), s.Radius(0))
}

func renderIndexFlatList(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	listState *list.State,
	dupPaths map[string]bool,
	inGroup bool,
) {
	items := make([]list.Item, 0, len(files))
	seen := make(map[string]bool, len(files))
	fileByPath := make(map[string]ChangeFile, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		file := f
		fileByPath[file.Path] = file
		name, dir := pathcore.SplitDisplayPath(file.Path)
		if name == "" {
			name = file.Path
		}
		viewed := state.isFileViewed(file)
		items = append(items, list.Item{
			ID:      file.Path,
			Title:   name,
			Context: dir,
			Leading: func() {
				icons.DrawFileType(file.Path, theme.IconSmall, theme.Tint{})
			},
			Trailing: func() {
				renderIndexTrailing(file, viewed)
			},
		})
	}

	selectedID := ""
	if f, ok := fileByPath[state.SelectedPath]; ok && (!state.hasSelectedStaged || !data.AllowStaging || f.Staged == state.selectedStaged) {
		selectedID = f.Path
	}

	padX := theme.SpaceMicro
	if inGroup {
		padX = 0
	}
	ui.Column().Key("list-wrap-"+groupID).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, padX)).Children(func() {
		list.List(listState, items, list.Options{
			Label:         prop.Str(label),
			SelectedID:    prop.Str(selectedID),
			EmptyMessage:  panelTextLive("threadPanelChangesEmpty", nil),
			TrailingWidth: changesIndexStatsSlotWidth,
			OnSelect: func(id string) {
				defer state.Refresh()
				if f, ok := fileByPath[id]; ok {
					jumpToChangeFile(state, prefs, f, data.AllowStaging, dupPaths, o.OnSelectFile)
				}
			},
			OnActivate: func(id string) {
				defer state.Refresh()
				if f, ok := fileByPath[id]; ok {
					jumpToChangeFile(state, prefs, f, data.AllowStaging, dupPaths, o.OnSelectFile)
				}
			},
		}).Key("list-" + groupID)
	})
}

func (t *changesFileTree) sync(groupID string, files []ChangeFile) {
	if t.initialized && changesFilesMatchSnapshot(t.snapshot, files) {
		for _, f := range files {
			if f.Path != "" {
				t.files[f.Path] = f
			}
		}
		return
	}
	sig := make([]threadcore.ChangesTreeSig, 0, len(files))
	seen := make(map[string]bool, len(files))
	nextFiles := make(map[string]ChangeFile, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		nextFiles[f.Path] = f
		sig = append(sig, changeFileTreeSig(f))
	}
	if !t.initialized {
		t.initialized = true
		t.state = filetree.State{
			Ref: filetree.FileRef{Source: "changes", Window: groupID},
		}
		nodes, counts := buildChangesTreeNodes(files)
		t.state.Nodes = nodes
		t.files = nextFiles
		t.counts = counts
		t.snapshot = sig
		return
	}
	t.files = nextFiles
	if slices.Equal(t.snapshot, sig) {
		return
	}
	nodes, counts := buildChangesTreeNodes(files)
	t.state.Replace(nodes)
	t.counts = counts
	t.snapshot = sig
}

func changeFileTreeSig(f ChangeFile) threadcore.ChangesTreeSig {
	return threadcore.ChangesTreeSig{
		Path:    f.Path,
		Kind:    threadcore.ChangeFileKind(f.Kind),
		Added:   f.Added,
		Deleted: f.Deleted,
	}
}

func changesFilesMatchSnapshot(snapshot []threadcore.ChangesTreeSig, files []ChangeFile) bool {
	return threadcore.ChangesFilesMatchSnapshot(snapshot, len(files), func(i int) threadcore.ChangesTreeSig {
		return changeFileTreeSig(files[i])
	})
}

func buildChangesTreeNodes(files []ChangeFile) ([]*filetree.FileNode, map[string]int) {
	var roots []*filetree.FileNode
	directories := make(map[string]*filetree.FileNode)
	counts := make(map[string]int)
	seen := make(map[string]bool, len(files))

	var ensureDir func(string) *filetree.FileNode
	ensureDir = func(dirPath string) *filetree.FileNode {
		if dirPath == "" || dirPath == "." || dirPath == "/" {
			return nil
		}
		if node := directories[dirPath]; node != nil {
			return node
		}
		parent := ensureDir(path.Dir(dirPath))
		id := changesDirIDPrefix + dirPath
		node := &filetree.FileNode{
			ID:        id,
			Name:      path.Base(dirPath),
			Path:      dirPath,
			Directory: true,
			Loaded:    true,
			Expanded:  true,
		}
		directories[dirPath] = node
		if parent == nil {
			roots = append(roots, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}

	for _, file := range files {
		if file.Path == "" || seen[file.Path] {
			continue
		}
		seen[file.Path] = true
		slashPath := strings.ReplaceAll(file.Path, `\`, "/")
		cleaned := strings.TrimPrefix(path.Clean(slashPath), "./")
		dir := path.Dir(cleaned)
		parent := ensureDir(dir)
		statusLabel := fmt.Sprintf("+%d −%d", file.Added, file.Deleted)
		if file.Kind == ChangeFileBinary {
			statusLabel = "bin"
		}
		node := &filetree.FileNode{
			ID:          file.Path,
			Name:        pathcore.LiteralBase(file.Path),
			Path:        file.Path,
			StatusLabel: statusLabel,
		}
		if parent == nil {
			roots = append(roots, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			counts[changesDirIDPrefix+cur]++
		}
	}
	for dirPath, node := range directories {
		node.StatusLabel = strconv.Itoa(counts[changesDirIDPrefix+dirPath])
	}
	return roots, counts
}
