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
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	reduced bool,
) {
	if len(data.Files) == 0 {
		closeQuickJump(state)
	}
	popW := min(float32(320), max(float32(220), panelWidth-24))
	surface.PopoverWith(anchor, fieldSignal(&state.jumpOpen), surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     popW,
		Padding:   theme.SpaceTight,
		Gap:       theme.SpaceMicro,
	}, func() {
		query := fieldSignal(&state.jumpQuery)
		var submit func()
		placeholder := panelText("threadPanelChangesJumpPlaceholder", nil)
		searchEl := input.SearchInput(query, input.SearchOptions{
			Label:       func() string { return panelText("threadPanelChangesJumpToFile", nil) },
			Placeholder: prop.Str(placeholder),
			Size:        button.Compact,
		})
		searchEl.Key("jump-search").Ref(&state.jumpInputHandle)
		searchEl.OnSubmit(func() {
			if submit != nil {
				submit()
			}
		})
		if state.jumpJustOpened {
			focusWhenMounted(searchEl.Element)
			state.jumpJustOpened = false
		}

		ui.DynamicOn(query.Get, func(q string) {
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
						palette.DrawFile(file.Path, theme.IconSmall, theme.Tint{})
					},
					Trailing: func() {
						renderIndexTrailing(file, viewed)
					},
				})
			}

			jumpTo := func(id string) {
				if file, ok := fileByID[id]; ok {
					defer state.Refresh()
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

func renderChangesIndexPane(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	query *ui.Signal[string],
	matches ui.Reader[*[]ChangeFile],
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	filterLabel := panelText("threadPanelChangesFilter", nil)
	modeLabel := panelText("threadPanelChangesListMode", nil)
	modeIcon := icons.List()
	if prefs.ListMode {
		modeLabel = panelText("threadPanelChangesTreeMode", nil)
		modeIcon = icons.FolderTree()
	}

	ui.Row().Key("index-header").Style(s.Width(s.Fill), s.Height(changesIndexHeaderHeight), s.NoShrink(true), s.MinWidth(0), s.Padding(0, theme.SpaceMicro), s.Gap(theme.SpaceHairline), s.Align(s.Center), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		input.SearchInput(query, input.SearchOptions{
			Label:       prop.Str(filterLabel),
			Placeholder: prop.Str(filterLabel),
			Size:        button.Compact,
		}).Key("index-filter").Style(s.Grow(1)).Style(s.MinWidth(0))
		onPanelClick(button.IconButton(modeLabel, modeIcon, button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Key("index-mode").Tooltip(modeLabel), func() {
			defer state.Refresh()
			prefs.ListMode = !prefs.ListMode
			notifyChangesPrefsChange(o.OnPrefsChange, prefs)
		})
	})

	ui.DynamicOn(query.Get, func(_ string) {
		filtered := *matches.Peek()
		if len(filtered) == 0 {
			ui.Column().Key("index-empty").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				renderEmptyPanelState(icons.Filter(), panelText("threadPanelChangesEmpty", nil), "")
			})
			return
		}

		separateNoise := prefs.SeparateNoiseFiles()
		normalFiles, noiseFiles := splitNoiseChangeFiles(filtered, separateNoise)
		staged, unstaged := partitionChangeFiles(normalFiles)
		hasNoise := separateNoise && len(noiseFiles) > 0

		ui.ScrollView().Key("index-scroll").TrackScroll(scrollState(&state.ListScroll)).
			Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Key("index-content").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, 0)).Children(func() {
				if data.AllowStaging && len(staged) > 0 {
					renderIndexGroup(state, prefs, data, o, "staged", panelText("threadPanelChangesStaged", nil),
						state.StagedOpen, staged, &state.stagedTree, &state.stagedList, dupPaths, palette, len(unstaged) == 0 && !hasNoise, reduced)
					if len(unstaged) > 0 {
						renderIndexGroup(state, prefs, data, o, "unstaged", panelText("threadPanelChangesUnstaged", nil),
							state.UnstagedOpen, unstaged, &state.unstagedTree, &state.unstagedList, dupPaths, palette, !hasNoise, reduced)
					}
				} else {
					if state.stagedTree.initialized && len(state.stagedTree.snapshot) > 0 {
						state.stagedTree.sync("staged", nil)
					}
					if len(normalFiles) > 0 {
						renderIndexCollection(state, prefs, data, o, "unstaged", panelText("threadPanelChangesIndexLabel", nil),
							normalFiles, &state.unstagedTree, &state.unstagedList, dupPaths, palette, false, reduced)
					}
				}

				if hasNoise {
					noiseTitle := panelText("threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
					renderIndexGroup(state, prefs, data, o, "noise", noiseTitle,
						&state.NoiseGroupOpen, noiseFiles, &state.noiseTree, &state.noiseList, dupPaths, palette, true, reduced)
				} else if state.noiseTree.initialized && len(state.noiseTree.snapshot) > 0 {
					state.noiseTree.sync("noise", nil)
				}
			})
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
	palette icons.FileTypePalette,
	isLast, reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	countText := strconv.Itoa(len(files))
	withPanelReduced(reduced, func() {
		section := card.ExpandableCard(fieldSignal(open), card.ExpandableCardOptions{
			Title:             prop.Str(title),
			Flat:              true,
			LeadingDisclosure: true,
			Summary: func() {
				if groupID != "noise" {
					ui.Text(countText).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted))
				}
			},
		}, func() {
			ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceTight)).Children(func() {
				renderIndexCollection(state, prefs, data, o, groupID, title, files, tree, listState, dupPaths, palette, true, reduced)
			})
		}).Key("idx-group-" + groupID)
		if isLast {
			section.Style(s.BorderWidth(0))
		}
	}, s.Width(s.Fill), s.MinWidth(0))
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
	palette icons.FileTypePalette,
	inGroup, reduced bool,
) {
	if prefs.ListMode {
		renderIndexFlatList(state, prefs, data, o, groupID, label, files, listState, dupPaths, palette, inGroup)
		return
	}
	renderIndexTree(state, prefs, data, o, groupID, label, files, tree, dupPaths, reduced)
}

func renderIndexTrailing(file ChangeFile, viewed bool) {
	tok := *theme.TokensOf().Peek()
	ui.Row().Key("trailing").Style(s.Align(s.Center), s.Justify(s.End), s.Gap(theme.SpaceHairline)).Children(func() {
		diffviewer.DiffStats(changeFileDiffCounts(file), changeFileStatsOptions()).Key("stats").Style(s.NoShrink(true))
		if viewed {
			ui.Icon(icons.Check()).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(tok.Status.Success.Text), s.NoShrink(true)).AccessHidden(true)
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
	reduced bool,
) {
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
				rowTok := *theme.TokensOf().Peek()
				ui.Text(strconv.Itoa(count)).Style(s.FontSize(rowTok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(rowTok.Text.Muted), s.SingleLine(true))
			}
		},
	}).Key("tree-" + groupID).Style(s.BorderWidth(0)).Style(s.Radius(0))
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
	palette icons.FileTypePalette,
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
				palette.DrawFile(file.Path, theme.IconSmall, theme.Tint{})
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
