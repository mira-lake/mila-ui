package threadpanel

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderChangesJumpPopover(
	c *ui.Context,
	anchor ui.Element,
	state *ChangesState,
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
	surface.PopoverWith(c.Key("jump-popover"), anchor, &state.jumpOpen, surface.PopoverOptions{
		Placement: surface.PopoverBelowEnd,
		Width:     popW,
		Padding:   theme.SpaceTight,
		Gap:       theme.SpaceMicro,
	}, func() {
		matches := filterChangeFiles(data.Files, state.HideTests, state.jumpQuery)
		items := make([]list.Item, 0, len(matches))
		fileByID := make(map[string]ChangeFile, len(matches))
		seen := make(map[string]bool, len(matches))
		for _, f := range matches {
			if f.Path == "" {
				continue
			}
			id := changeFileKey(f, data.AllowStaging, dupPaths)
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
				Leading: func(c *ui.Context) {
					palette.DrawFile(c, file.Path, theme.IconSmall, theme.Tint{})
				},
				Trailing: func(c *ui.Context) {
					renderIndexTrailing(c, file, viewed)
				},
			})
		}

		jumpTo := func(id string) {
			if file, ok := fileByID[id]; ok {
				state.jumpOpen = false
				jumpToChangeFile(state, file, data.AllowStaging, dupPaths, true, o.OnSelectFile)
			}
		}

		placeholder := panelText(c, "threadPanelChangesJumpPlaceholder", nil)
		searchEl := input.SearchInput(c.Key("jump-search"), &state.jumpQuery, input.SearchOptions{
			Label:        panelText(c, "threadPanelChangesJumpToFile", nil),
			Placeholder:  placeholder,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Bind(&state.jumpInputHandle).OnSubmit(func() {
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
		})
		if state.jumpJustOpened {
			searchEl.Focus()
			state.jumpJustOpened = false
		}

		selectedID := state.jumpSelectedID
		if _, ok := fileByID[selectedID]; !ok && len(items) > 0 {
			selectedID = items[0].ID
		}
		listEl := list.List(c.Key("jump-list"), &state.jumpList, items, list.Options{
			Label:         panelText(c, "threadPanelChangesJumpToFile", nil),
			SelectedID:    selectedID,
			EmptyMessage:  panelText(c, "threadPanelChangesEmpty", nil),
			TrailingWidth: changesJumpStatsSlotWidth,
			OnSelect: func(id string) {
				state.jumpSelectedID = id
			},
			OnActivate: jumpTo,
		})
		listEl.MaxHeight(changesJumpListMaxHeight)
	})
}

func renderChangesIndexDrawer(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	filtered []ChangeFile,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	drawerW := min(changesIndexWidth, max(float32(160), panelWidth-48))

	ui.Box(c.Key("index-backdrop")).Absolute().Fill().ZIndex(3).
		Background(tok.Surface.Scrim).AccessHidden(true).
		HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputPointerDown {
				closeIndexDrawer(c, state, true)
			}
			return true
		})

	drawer := ui.Column(c.Key("index-drawer")).Absolute().Top(0).Bottom(0).Width(drawerW).ZIndex(4).
		MinWidth(0).MinHeight(0).Background(tok.Surface.Raised).
		Role(ui.RoleGroup).Label(panelText(c, "threadPanelChangesIndexLabel", nil))
	if c.Direction() == ui.RightToLeft {
		drawer.Left(0)
	} else {
		drawer.Right(0)
	}
	applyTrailingPaneDivider(c, tok, drawer).Children(func() {
		renderChangesIndexPane(c, state, data, o, filtered, dupPaths, palette, true, reduced)
	})
}

func renderChangesIndexPane(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	filtered []ChangeFile,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	isDrawer bool,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	filterLabel := panelText(c, "threadPanelChangesFilter", nil)
	modeLabel := panelText(c, "threadPanelChangesListMode", nil)
	modeIcon := icons.List()
	if state.ListMode {
		modeLabel = panelText(c, "threadPanelChangesTreeMode", nil)
		modeIcon = icons.FolderTree()
	}

	ui.Row(c.Key("index-header")).FillWidth().Height(changesIndexHeaderHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceMicro).Gap(theme.SpaceHairline).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		filterEl := input.SearchInput(c.Key("index-filter"), &state.FilterQuery, input.SearchOptions{
			Label:        filterLabel,
			Placeholder:  filterLabel,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Grow(1).MinWidth(0)
		if isDrawer {
			filterEl.Bind(&state.drawerFilterHandle)
			if state.drawerJustOpened {
				filterEl.Focus(ui.FocusOptions{PreventScroll: true})
				state.drawerJustOpened = false
			}
		}
		button.IconButton(c.Key("index-mode"), modeLabel, modeIcon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).OnClick(func() {
			state.ListMode = !state.ListMode
		})
	})

	if len(filtered) == 0 {
		ui.Column(c.Key("index-empty")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			renderEmptyPanelState(c, icons.Filter(), panelText(c, "threadPanelChangesEmpty", nil), "")
		})
		return
	}

	separateNoise := state.separateNoiseEnabled()
	normalFiles, noiseFiles := splitNoiseChangeFiles(filtered, separateNoise)
	staged, unstaged := partitionChangeFiles(normalFiles)
	hasNoise := separateNoise && len(noiseFiles) > 0

	ui.Scroll(c.Key("index-scroll")).TrackScroll(&state.ListScroll).
		FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c.Key("index-content")).FillWidth().MinWidth(0).Padding(theme.SpaceMicro, 0).Children(func() {
			if data.AllowStaging && len(staged) > 0 {
				renderIndexGroup(c, state, data, o, "staged", panelText(c, "threadPanelChangesStaged", nil),
					state.StagedOpen, staged, &state.stagedTree, &state.stagedList, dupPaths, palette, isDrawer, len(unstaged) == 0 && !hasNoise)
				if len(unstaged) > 0 {
					renderIndexGroup(c, state, data, o, "unstaged", panelText(c, "threadPanelChangesUnstaged", nil),
						state.UnstagedOpen, unstaged, &state.unstagedTree, &state.unstagedList, dupPaths, palette, isDrawer, !hasNoise)
				}
			} else {
				if state.stagedTree.initialized && len(state.stagedTree.snapshot) > 0 {
					state.stagedTree.sync("staged", nil)
				}
				if len(normalFiles) > 0 {
					renderIndexCollection(c, state, data, o, "unstaged", panelText(c, "threadPanelChangesIndexLabel", nil),
						normalFiles, &state.unstagedTree, &state.unstagedList, dupPaths, palette, isDrawer, false)
				}
			}

			if hasNoise {
				noiseTitle := panelText(c, "threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
				renderIndexGroup(c, state, data, o, "noise", noiseTitle,
					&state.NoiseGroupOpen, noiseFiles, &state.noiseTree, &state.noiseList, dupPaths, palette, isDrawer, true)
			} else if state.noiseTree.initialized && len(state.noiseTree.snapshot) > 0 {
				state.noiseTree.sync("noise", nil)
			}
		})
	})
}

func renderIndexGroup(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, title string,
	open *bool,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	isDrawer, isLast bool,
) {
	tok := theme.TokensOf(c)
	countText := strconv.Itoa(len(files))
	section := card.ExpandableCard(c.Key("idx-group-"+groupID), open, card.ExpandableCardOptions{
		Title:             title,
		Flat:              true,
		LeadingDisclosure: true,
		Summary: func() {
			if groupID != "noise" {
				ui.Text(c, countText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
			}
		},
	}, func() {
		ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceTight).Children(func() {
			renderIndexCollection(c, state, data, o, groupID, title, files, tree, listState, dupPaths, palette, isDrawer, true)
		})
	})
	if isLast {
		section.BorderWidth(0)
	}
}

func renderIndexCollection(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	isDrawer, inGroup bool,
) {
	if state.ListMode {
		renderIndexFlatList(c, state, data, o, groupID, label, files, listState, dupPaths, palette, isDrawer, inGroup)
		return
	}
	renderIndexTree(c, state, data, o, groupID, label, files, tree, dupPaths, isDrawer)
}

func renderIndexTrailing(c *ui.Context, file ChangeFile, viewed bool) {
	tok := theme.TokensOf(c)
	ui.Row(c.Key("trailing")).AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceHairline).Children(func() {
		diffviewer.DiffStats(c.Key("stats"), changeFileStatsOptions(file)).Shrink(0)
		if viewed {
			ui.Icon(c, icons.Check()).Size(theme.IconSmall-2, theme.IconSmall-2).
				TextColor(tok.Status.Success.Text).Shrink(0).AccessHidden(true)
		}
	})
}

func renderIndexTree(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	dupPaths map[string]bool,
	isDrawer bool,
) {
	tree.sync(groupID, files)
	var activeItem filetree.Item
	if file, ok := tree.files[state.SelectedPath]; ok && (!state.hasSelectedStaged || !data.AllowStaging || file.Staged == state.selectedStaged) {
		activeItem = filetree.Item{
			Ref: filetree.FileRef{Source: "changes", Window: groupID, Path: file.Path},
			ID:  file.Path,
		}
		if isDrawer {
			tree.state.Selected = ""
		} else {
			tree.state.Selected = file.Path
		}
	} else {
		tree.state.Selected = ""
	}

	filetree.FileTree(c.Key("tree-"+groupID), &tree.state, filetree.Options{
		Label:         label,
		HideHeader:    true,
		FitContent:    true,
		Height:        changesTreeFitMaxHeight,
		Compact:       true,
		ReadOnly:      true,
		Active:        activeItem,
		TrailingWidth: changesIndexStatsSlotWidth,
		Activate: func(item filetree.Item, _ bool) {
			if file, ok := tree.files[item.ID]; ok {
				jumpToChangeFile(state, file, data.AllowStaging, dupPaths, isDrawer, o.OnSelectFile)
			}
		},
		Trailing: func(c *ui.Context, item filetree.Item) {
			if file, ok := tree.files[item.ID]; ok {
				renderIndexTrailing(c, file, state.isFileViewed(file))
				return
			}
			if count, ok := tree.counts[item.ID]; ok {
				rowTok := theme.TokensOf(c)
				ui.Text(c, strconv.Itoa(count)).FontSize(rowTok.Typography.Caption).
					FontFeatures("tnum").TextColor(rowTok.Text.Muted).SingleLine()
			}
		},
	}).BorderWidth(0).Radius(0)
}

func renderIndexFlatList(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	listState *list.State,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	isDrawer, inGroup bool,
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
			Leading: func(c *ui.Context) {
				palette.DrawFile(c, file.Path, theme.IconSmall, theme.Tint{})
			},
			Trailing: func(c *ui.Context) {
				renderIndexTrailing(c, file, viewed)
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
	ui.Column(c.Key("list-wrap-"+groupID)).FillWidth().MinWidth(0).Padding(0, padX).Children(func() {
		list.List(c.Key("list-"+groupID), listState, items, list.Options{
			Label:         label,
			SelectedID:    selectedID,
			EmptyMessage:  panelText(c, "threadPanelChangesEmpty", nil),
			TrailingWidth: changesIndexStatsSlotWidth,
			OnSelect: func(id string) {
				if f, ok := fileByPath[id]; ok {
					jumpToChangeFile(state, f, data.AllowStaging, dupPaths, false, o.OnSelectFile)
				}
			},
			OnActivate: func(id string) {
				if f, ok := fileByPath[id]; ok {
					jumpToChangeFile(state, f, data.AllowStaging, dupPaths, isDrawer, o.OnSelectFile)
				}
			},
		})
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
	sig := make([]changesTreeSig, 0, len(files))
	seen := make(map[string]bool, len(files))
	nextFiles := make(map[string]ChangeFile, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		nextFiles[f.Path] = f
		sig = append(sig, changesTreeSig{path: f.Path, kind: f.Kind, added: f.Added, deleted: f.Deleted})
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

func changesFilesMatchSnapshot(snapshot []changesTreeSig, files []ChangeFile) bool {
	if len(snapshot) != len(files) {
		return false
	}
	for i, f := range files {
		if f.Path == "" || snapshot[i].path != f.Path || snapshot[i].kind != f.Kind || snapshot[i].added != f.Added || snapshot[i].deleted != f.Deleted {
			return false
		}
	}
	return true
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
