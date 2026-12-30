package changespanel

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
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
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*changesViewSnap],
	o Options,
) {
	c := ui.Current()
	// The next press of a double-click can land on the newly revealed diff.
	var afterClick bool
	state.rootHandle.Children(func() {
		shield := ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(2)).
			AccessHidden(true).KeepFocus().OnClick(func() {}).PassThrough(true)
		shield.OnPressOutside(func() { afterClick = false })
		mount.ObserveInput(state.rootHandle, func(ev ui.InputEvent) {
			if !afterClick || (ev.Kind != ui.InputPointerDown && ev.Kind != ui.InputKeyDown) {
				return
			}
			afterClick = false
			if ev.Kind == ui.InputPointerDown && ev.Pointer == ui.PointerMouse && ev.Button == 0 && ev.Clicks == 2 {
				shield.PassThrough(false)
				c.Post(func() { shield.PassThrough(true) })
			}
		})
	})
	popW := min(float32(320), max(float32(220), snapReader.Peek().panelWidth-24))
	surface.PopoverWith(anchor, jumpOpen, surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     popW,
		Padding:   theme.SpaceTight,
		Gap:       theme.SpaceMicro,
	}, func() {
		query := state.updates.BindString(&state.jumpQuery)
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
			panelchrome.FocusWhenMounted(searchEl.Element)
			state.jumpJustOpened = false
		}

		type jumpResults struct {
			snap  *changesViewSnap
			query string
			items []list.Item
			files map[string]File
		}
		results := ui.NewMemo(func() *jumpResults {
			_ = c.Locale()
			snap := snapReader.Get()
			q := query.Get()
			matches := filterChangeFiles(snap.data.Files, prefs.HideTests, q, state.draft)
			items, files, _ := indexItems(state, matches, snap.data.AllowStaging, snap.dupPaths)
			return &jumpResults{snap, q, items, files}
		})
		selected := panelchrome.FieldString(&state.jumpSelectedID)
		ui.Watch(results.Get, func(next, prev *jumpResults) {
			if id := selected.Peek(); id != "" {
				if _, ok := next.files[id]; ok {
					if prev != nil && prev.query != next.query {
						state.jumpList.Reveal(id)
					}
					return
				}
			}
			// A removed selection must not silently retarget Enter to a different file.
			id := ""
			if len(next.items) > 0 && (prev == nil || prev.query != next.query ||
				(len(prev.items) == 0 && searchEl.Focused())) {
				id = next.items[0].ID
			}
			selected.Set(id)
			if id != "" {
				state.jumpList.Reveal(id)
			}
		})
		var mouseRelease bool
		jumpTo := func(id string) {
			res := results.Peek()
			if file, ok := res.files[id]; ok {
				defer state.Refresh()
				afterClick = mouseRelease
				jumpOpen.Set(false)
				state.jumpOpen = false
				jumpToChangeFile(state, prefs, file, res.snap.data.AllowStaging, res.snap.dupPaths, o.OnSelectFile)
			}
		}
		submit = func() { jumpTo(selected.Peek()) }
		resultsList := list.List(&state.jumpList, func() []list.Item { return results.Get().items }, list.Options{
			Label:           panelchrome.TextLive("threadPanelChangesJumpToFile", nil),
			SelectedID:      selected.Get,
			EmptyMessage:    panelchrome.TextLive("threadPanelChangesEmpty", nil),
			TrailingWidth:   changesJumpStatsSlotWidth,
			ActivateOnClick: true,
			OnSelect:        selected.Set,
			OnActivate:      jumpTo,
		}).Key("jump-list").Style(s.MaxHeight(changesJumpListMaxHeight))
		mount.ObserveInput(resultsList, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp && ev.Pointer == ui.PointerMouse && ev.Button == 0 && !ev.Canceled {
				mouseRelease = true
				c.Post(func() { mouseRelease = false })
			}
		})
	})
}

type changesIndexBodySnap struct {
	snap     *changesViewSnap
	filtered *[]File
	locale   string
}

func renderChangesIndexPane(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*changesViewSnap],
	o Options,
	query *ui.Signal[string],
	matches ui.Reader[*[]File],
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	filterLabel := i18n.Live(c, "threadPanelChangesFilter")
	modeLabel := func() string {
		_ = c.Locale()
		_ = snapReader.Get()
		if prefs.ListMode {
			return panelchrome.TextIn(c, "threadPanelChangesTreeMode", nil)
		}
		return panelchrome.TextIn(c, "threadPanelChangesListMode", nil)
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
		panelchrome.SeamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		input.SearchInput(query, input.SearchOptions{
			Label:       filterLabel,
			Placeholder: filterLabel,
			Size:        button.Compact,
		}).Key("index-filter").Style(s.Grow(1), s.MinWidth(0))
		panelchrome.BindClick(button.Button(modeLabel, button.Options{
			Icon: modeIcon,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		}).Key("index-mode"), func() {
			defer state.Refresh()
			prefs.ListMode = !prefs.ListMode
			notifyPrefsChange(o.OnPrefsChange, prefs)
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
		ui.ScrollView().Key("index-scroll").TrackScroll(panelchrome.ScrollState(&state.ListScroll)).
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
						renderIndexGroup(state, prefs, data, o, "staged", i18n.TextFor(bs.locale, "threadPanelChangesStaged", nil),
							state.StagedOpen, staged, &state.stagedTree, &state.stagedList, dupPaths, len(unstaged) == 0 && !hasNoise)
						if len(unstaged) > 0 {
							renderIndexGroup(state, prefs, data, o, "unstaged", i18n.TextFor(bs.locale, "threadPanelChangesUnstaged", nil),
								state.UnstagedOpen, unstaged, &state.unstagedTree, &state.unstagedList, dupPaths, !hasNoise)
						}
					} else {
						if state.stagedTree.initialized && len(state.stagedTree.snapshot) > 0 {
							state.stagedTree.sync("staged", nil, false, "")
						}
						if len(normalFiles) > 0 {
							renderIndexCollection(state, prefs, data, o, "unstaged", i18n.TextFor(bs.locale, "threadPanelChangesIndexLabel", nil),
								normalFiles, &state.unstagedTree, &state.unstagedList, dupPaths, false)
						}
					}

					if hasNoise {
						noiseTitle := i18n.TextFor(bs.locale, "threadPanelChangesNoiseGroup", map[string]any{"count": len(noiseFiles)})
						renderIndexGroup(state, prefs, data, o, "noise", noiseTitle,
							&state.NoiseGroupOpen, noiseFiles, &state.noiseTree, &state.noiseList, dupPaths, true)
					} else if state.noiseTree.initialized && len(state.noiseTree.snapshot) > 0 {
						state.noiseTree.sync("noise", nil, false, "")
					}
				})
			})
		})
	}, func() {
		ui.Column().Key("index-empty").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			panelchrome.RenderEmptyState(icons.Filter(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
		})
	})
}

func renderIndexGroup(
	state *State,
	prefs *Prefs,
	data Data,
	o Options,
	groupID, title string,
	open *bool,
	files []File,
	tree *changesFileTree,
	listState *list.State,
	dupPaths map[string]bool,
	isLast bool,
) {
	tokens := theme.TokensOf()
	countText := strconv.Itoa(len(files))
	section := card.ExpandableCard(state.updates.BindBool(open), card.ExpandableCardOptions{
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
	state *State,
	prefs *Prefs,
	data Data,
	o Options,
	groupID, label string,
	files []File,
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

func renderIndexTrailing(file File, viewed bool) {
	ui.Row().Key("trailing").Style(s.Align(s.Center), s.Justify(s.End), s.Gap(theme.SpaceHairline)).Children(func() {
		diffviewer.DiffStats(changeFileDiffCounts(file), changeFileStatsOptions()).Key("stats").Style(s.NoShrink(true))
		if viewed {
			ui.Icon(icons.Check()).Style(s.Width(theme.IconSmall-2), s.Height(theme.IconSmall-2), s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Status.Success.Text })), s.NoShrink(true)).AccessHidden(true)
		}
	})
}

func sideLabel(name string, staged bool, locale string) string {
	key := "threadPanelChangesUnstaged"
	if staged {
		key = "threadPanelChangesStaged"
	}
	return name + " · " + i18n.TextFor(locale, key, nil)
}

func (s *State) selected(f File, staging bool) bool {
	return s.SelectedPath == f.Path && (!staging || !s.hasSelectedStaged || f.Staged == s.selectedStaged)
}

func indexID(file File, allowStaging bool) string {
	return threadcore.ChangeFileElementKey(threadcore.ChangeEntryKey{Path: file.Path, Staged: allowStaging && file.Staged})
}

func renderIndexTree(
	state *State,
	prefs *Prefs,
	data Data,
	o Options,
	groupID, label string,
	files []File,
	tree *changesFileTree,
	dupPaths map[string]bool,
) {
	tokens := theme.TokensOf()
	tree.sync(groupID, files, data.AllowStaging, ui.Untrack(ui.Current().Locale))
	var activeItem filetree.Item
	for _, file := range files {
		if state.selected(file, data.AllowStaging) {
			id := indexID(file, data.AllowStaging)
			activeItem = filetree.Item{Ref: filetree.FileRef{Source: "changes", Window: groupID, Path: file.Path}, ID: id}
		}
	}
	var openInTab func(filetree.Item)
	if onOpen := changesOpenFileCallback(o); onOpen != nil {
		openInTab = func(item filetree.Item) {
			if file, ok := tree.files[item.ID]; ok {
				onOpen(file.Path)
			}
		}
	}

	if ui.Untrack(func() filetree.Item { return tree.state.Active() }) != activeItem {
		tree.state.SetSelected(activeItem.ID)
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
				renderIndexTrailing(file, state.isFileViewed(file, data.AllowStaging))
				return
			}
			if count, ok := tree.counts[item.ID]; ok {
				ui.Text(strconv.Itoa(count)).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true))
			}
		},
	}).Key("tree-"+groupID).Style(s.BorderWidth(0), s.Radius(0))
}

func indexItems(state *State, files []File, staging bool, duplicates map[string]bool) ([]list.Item, map[string]File, string) {
	items := make([]list.Item, 0, len(files))
	fileByID := make(map[string]File, len(files))
	selectedID := ""
	locale := ui.Untrack(ui.Current().Locale)
	for _, file := range files {
		if file.Path == "" {
			continue
		}
		id := indexID(file, staging)
		fileByID[id] = file
		if state.selected(file, staging) {
			selectedID = id
		}
		name, dir := pathcore.SplitDisplayPath(file.Path)
		if name == "" {
			name = file.Path
		}
		if duplicates[file.Path] {
			name = sideLabel(name, file.Staged, locale)
		}
		viewed := state.isFileViewed(file, staging)
		items = append(items, list.Item{
			ID: id, Title: name, Context: dir,
			Leading:  func() { icons.DrawFileType(file.Path, theme.IconSmall, theme.Tint{}) },
			Trailing: func() { renderIndexTrailing(file, viewed) },
		})
	}

	return items, fileByID, selectedID
}

func renderIndexFlatList(
	state *State,
	prefs *Prefs,
	data Data,
	o Options,
	groupID, label string,
	files []File,
	listState *list.State,
	dupPaths map[string]bool,
	inGroup bool,
) {
	var duplicates map[string]bool
	if groupID == "noise" {
		duplicates = dupPaths
	}
	items, fileByID, selectedID := indexItems(state, files, data.AllowStaging, duplicates)
	jump := func(id string) {
		if f, ok := fileByID[id]; ok {
			defer state.Refresh()
			jumpToChangeFile(state, prefs, f, data.AllowStaging, dupPaths, o.OnSelectFile)
		}
	}
	padX := theme.SpaceMicro
	if inGroup {
		padX = 0
	}
	ui.Column().Key("list-wrap-"+groupID).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, padX)).Children(func() {
		list.List(listState, items, list.Options{
			Label:         prop.Str(label),
			SelectedID:    prop.Str(selectedID),
			EmptyMessage:  panelchrome.TextLive("threadPanelChangesEmpty", nil),
			TrailingWidth: changesIndexStatsSlotWidth,
			OnSelect:      jump,
			OnActivate:    jump,
		}).Key("list-" + groupID)
	})
}

func (t *changesFileTree) sync(groupID string, files []File, allowStaging bool, locale string) {
	var duplicates map[string]bool
	if groupID == "noise" && allowStaging {
		duplicates = duplicateStagedPaths(files, true)
	}
	if len(duplicates) == 0 {
		locale = ""
	}
	sigAt := func(i int) threadcore.ChangesTreeSig {
		f := files[i]
		return threadcore.ChangesTreeSig{Path: indexID(f, allowStaging), Kind: threadcore.ChangeFileKind(f.Kind), Added: f.Added, Deleted: f.Deleted}
	}
	same := t.initialized && t.locale == locale && threadcore.ChangesFilesMatchSnapshot(t.snapshot, len(files), sigAt)
	if !same {
		t.snapshot = make([]threadcore.ChangesTreeSig, len(files))
		t.files = make(map[string]File, len(files))
		t.locale = locale
	}
	for i, f := range files {
		if !same {
			t.snapshot[i] = sigAt(i)
		}
		// Keep only metadata when the tree is closed or its group disappears.
		f.OldText, f.NewText = "", ""
		t.files[t.snapshot[i].Path] = f
	}
	if same {
		return
	}
	nodes, counts := buildChangesTreeNodes(files, allowStaging, duplicates, locale)
	t.counts = counts
	if !t.initialized {
		t.initialized = true
		t.state = filetree.State{
			Ref: filetree.FileRef{Source: "changes", Window: groupID},
		}
		t.state.Nodes = nodes
		return
	}
	t.state.Replace(nodes)
}

func buildChangesTreeNodes(files []File, allowStaging bool, duplicates map[string]bool, locale string) ([]*filetree.FileNode, map[string]int) {
	var roots []*filetree.FileNode
	directories := make(map[string]*filetree.FileNode)
	counts := make(map[string]int)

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
		if file.Path == "" {
			continue
		}
		name := pathcore.LiteralBase(file.Path)
		if duplicates[file.Path] {
			name = sideLabel(name, file.Staged, locale)
		}
		slashPath := strings.ReplaceAll(file.Path, `\`, "/")
		cleaned := strings.TrimPrefix(path.Clean(slashPath), "./")
		dir := path.Dir(cleaned)
		parent := ensureDir(dir)
		statusLabel := fmt.Sprintf("+%d −%d", file.Added, file.Deleted)
		if file.Kind == FileBinary {
			statusLabel = "bin"
		}
		node := &filetree.FileNode{
			ID:          indexID(file, allowStaging),
			Name:        name,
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
