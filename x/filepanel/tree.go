package filepanel

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func syncFilesTreeState(state *State, prefs *Prefs, data Data, enteringSwap bool) {
	syncFilesTree(state, prefs, data)
	activePath := state.SelectedPath
	if data.Document != nil && data.Document.Path != "" {
		activePath = data.Document.Path
	}
	var activeItem filetree.Item
	if node := lookupFilesTreeNode(state, activePath); node != nil {
		activeItem = state.Tree.Item(node)
	}
	// Refreshing the same document must leave the user's cursor and range alone.
	if enteringSwap {
		state.Tree.SetSelected("")
	} else if ui.Untrack(func() filetree.Item { return state.Tree.Active() }) != activeItem {
		state.Tree.SetSelected(activeItem.ID)
	}
	state.Tree.SetCompact(true)
	state.Tree.SetActive(activeItem)
}

func renderFilesTreePane(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	o Options,
	currentRoot func(string) bool,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	searchLabel := i18n.Live(c, "threadPanelFilesSearch")
	filterLabel := i18n.Live(c, "threadPanelFilesFilterLabel")

	var tree ui.Element
	filterSig := ui.NewSignal(filesFilterModeAll)
	readers.WatchBool(func() bool {
		_ = snapReader.Get()
		return prefs.FilterChangedOnly
	}, func(changed, _ bool) {
		if changed {
			filterSig.Set(filesFilterModeChanged)
		} else {
			filterSig.Set(filesFilterModeAll)
		}
	})

	ui.Column().Key("tree-controls").Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(theme.SpaceMicro),
		s.Gap(theme.SpaceMicro),
		panelchrome.SeamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		query := ui.NewSignal(state.Tree.Query)
		readers.WatchString(func() string { return state.Tree.QueryValue() }, func(value, _ string) {
			if value != query.Peek() {
				query.Set(value)
			}
		})
		ui.Watch(query.Get, func(q, prev string) {
			state.Tree.SetQuery(q)
			if q == "" && prev != "" && !snapReader.Peek().narrowTreeSwap {
				if active := ui.Untrack(func() filetree.Item { return state.Tree.Active() }); active != (filetree.Item{}) {
					state.Tree.SetSelected(active.ID)
				}
			}
		})
		// A host query can change while revealing a file. Only animate the
		// clear affordance while the search field is in use.
		var searchEl ui.Element
		idle := ui.NewSignal(true)
		theme.WithReducedMotion(idle, func() {
			field := input.SearchInput(query, input.SearchOptions{
				Label:       searchLabel,
				Placeholder: searchLabel,
				Size:        button.Small,
			})
			searchEl = field.OnKey(func(k ui.KeyEvent) bool {
				if !field.Focused() {
					return false
				}
				if field.Composing() {
					return isSaveShortcut(k)
				}
				if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyEnter {
					return false
				}
				return filetreecore.EnterResults(&state.Tree, tree.ID(), k.Key == ui.KeyEnter, k.Repeat)
			}).Key("files-search").Style(s.Width(s.Fill), s.MinWidth(0)).Ref(&state.searchHandle)
			searchEl.OnFocus(func(focused bool) { idle.Set(!focused) })
		}).Style(s.Width(s.Fill), s.MinWidth(0))
		ui.OnCleanup(func() {
			if state.searchHandle == searchEl {
				state.searchHandle = ui.Element{}
			}
		})

		flushSearchFocus := func() {
			if (snapReader.Peek().narrowTreeSwap && state.narrowTreeJustOpened) || state.focusSearchPending {
				panelchrome.FocusWhenMounted(searchEl)
				state.narrowTreeJustOpened = false
				state.focusSearchPending = false
			}
		}
		flushSearchFocus()
		readers.WatchAny(func() any { return snapReader.Get() }, func(_, _ any) {
			flushSearchFocus()
		})

		filterOpts := func() []segmented.SegmentOption {
			_ = c.Locale()
			snap := snapReader.Get()
			changedCount := snap.data.ChangedCount
			if changedCount <= 0 {
				changedCount = state.syncedChangedCount
			}
			return []segmented.SegmentOption{
				{ID: filesFilterModeAll, Label: panelchrome.TextIn(c, "threadPanelFilesFilterAll", nil)},
				{ID: filesFilterModeChanged, Label: panelchrome.TextIn(c, "threadPanelFilesFilterChanged", map[string]any{"count": changedCount})},
			}
		}
		segmented.Segmented(filterSig, filterOpts, segmented.Options{
			Label: filterLabel,
			Size:  button.Compact,
			Block: true,
			OnChange: func(id string) {
				defer state.Refresh()

				filterSig.Set(id)
				next := id == filesFilterModeChanged
				if prefs.FilterChangedOnly != next {
					prefs.FilterChangedOnly = next
					notifyPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		}).Key("files-filter")
	})

	mount.KeyedBool(func() bool {
		snap := snapReader.Get()
		return snap.treeEmptyChanged
	}, func(emptyChanged bool) {
		if emptyChanged {
			ui.Column().Key("tree-empty-changed").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				panelchrome.RenderEmptyState(icons.Filter(), i18n.Live(c, "threadPanelFilesNoChanged"), nil)
			})
			return
		}

		var hoverTrailing func(filetree.Item) bool
		var openInTab func(filetree.Item)
		if o.OnOpenInTab != nil {
			onOpen := o.OnOpenInTab
			openInTab = func(item filetree.Item) {
				if item.Ref.Path != "" && !state.Tree.IsDirectory(item) {
					onOpen(item.Ref.Path)
				}
			}
			hoverTrailing = func(item filetree.Item) bool {
				if item.Ref.Path == "" || state.Tree.IsDirectory(item) {
					return false
				}
				filePath := item.Ref.Path
				baseName := pathcore.LiteralBase(filePath)
				openLabel := i18n.Live(c, "threadPanelFilesOpenInTab")
				panelchrome.BindClick(button.IconButton(func() string { return openLabel() + ": " + baseName }, icons.SquareArrowOutUpLeft(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				}).Key("row-open-in-tab").Tooltip(openLabel), func() {
					onOpen(filePath)
				})
				return true
			}
		}

		tree = filetree.FileTree(&state.Tree, filetree.Options{
			Label:         i18n.Live(c, "threadPanelFilesTreeLabel"),
			RootPath:      func() string { return snapReader.Get().data.RootPath },
			Frameless:     true,
			FillHeight:    true,
			HideHeader:    true,
			FolderClick:   filetree.FileTreeFolderClickToggle,
			ReadOnly:      func() bool { return snapReader.Get().readOnlyOpt || o.OnTreeAction == nil },
			OnOpenInTab:   openInTab,
			HoverTrailing: hoverTrailing,
			OnActivate: func(item filetree.Item, open bool) {
				defer state.Refresh()
				if item.Ref.Path == "" {
					return
				}
				openFiles := snapReader.Peek().openFiles
				target := item.Ref.Path
				state.SelectedPath = target
				if snapReader.Peek().narrowTreeSwap {
					closeNarrowFilesTree(state, false)
				}
				state.pendingPreview = ""
				if state.PreviewTab {
					if open {
						if state.PreviewPath == target {
							state.PreviewPath = ""
						}
					} else if !slices.Contains(openFiles, target) {
						prev := state.PreviewPath
						if prev != "" && prev != target && slices.Contains(openFiles, prev) {
							root, gen := snapReader.Peek().data.RootPath, state.rootGeneration
							closeFile(state, o, prev)
							if !currentRoot(root) || state.rootGeneration != gen {
								return
							}
						}
						state.pendingPreview = target
					}
				}
				if o.OnSelectFile != nil {
					o.OnSelectFile(target)
				}
			},
			Read:      o.OnReadDir,
			OnRefresh: o.OnRefresh,
			OnAction:  o.OnTreeAction,
		}).Key("files-tree")
	})
}

// Apply updates a live directory without changing the host snapshot.
// Keep its unfiltered counterpart so a read in Changed can also update All.
type projectedDirectory struct {
	node, full *filetree.FileNode
	request    uint64
}

// Begin publishes the token before Apply installs its children. A projection
// made in between must still recognize that token when the read completes.
func projectDirectory(node, full *filetree.FileNode) projectedDirectory {
	d := projectedDirectory{node: node, full: full}
	if !node.Loading {
		d.request = node.Request
	}
	return d
}

func (d projectedDirectory) completed() bool {
	return !d.node.Loading && d.node.Request != 0 && d.node.Request != d.request && d.node.Error == ""
}

func (state *State) readCompleted() bool {
	for _, dir := range state.directories {
		if dir.completed() {
			return true
		}
	}
	return false
}

func syncFilesTree(state *State, prefs *Prefs, data Data) {
	readCompleted := state.readCompleted()
	filterChangedOnly := prefs != nil && prefs.FilterChangedOnly
	if len(data.Tree) > 0 {
		if state.syncedTreeVisited == nil {
			state.syncedTreeVisited = make(map[any]struct{}, len(data.Tree))
		}
		defer clear(state.syncedTreeVisited)
	}
	state.treeView.roots = data.Tree
	defer func() { state.treeView.roots = nil }()
	sameRoot := state.hasSyncedTree && state.syncedRootPath == data.RootPath
	matched := false
	if sameRoot {
		matched, _ = threadcore.MatchFileTreeSig(&state.treeView, state.syncedTreeSig, state.syncedTreeVisited)
		if matched && !readCompleted && state.syncedTreeFilter == filterChangedOnly {
			return
		}
		clear(state.syncedTreeVisited)
	}
	if !matched {
		clear(state.syncedTreeSig)
		state.syncedTreeSig, _ = threadcore.BuildFileTreeSigInto(&state.treeView, state.syncedTreeSig[:0], state.syncedTreeVisited)
	}

	if state.Tree.Ref.Source == "" {
		state.Tree.Ref.Source = DefaultSource
	}
	if !sameRoot {
		state.Tree.Ref.Root = data.RootPath
		state.Tree.CWD = data.RootPath
	}
	var full []*filetree.FileNode
	if !matched {
		full = cloneFileNodes(data.Tree, make(map[*filetree.FileNode]bool))
	}
	var expansion map[filetree.Item]bool
	if sameRoot {
		old := state.Tree.Nodes
		if state.syncedTreeFilter {
			old = state.fullTree
			expansion = make(map[filetree.Item]bool, len(state.directories))
		}
		if state.syncedTreeFilter || readCompleted {
			// Only newly attached children need isolation. Share the cycle
			// guard across replies that arrive in the same UI turn.
			copied := make(map[*filetree.FileNode]bool)
			for _, d := range state.directories {
				n := d.node
				if d.completed() {
					copied[n] = true
					d.full.Children = cloneFileNodes(n.Children, copied)
					d.full.Loaded, d.full.Partial = n.Loaded, n.Partial
				}
				if state.syncedTreeFilter {
					expansion[state.Tree.Item(n)] = n.Expanded
					d.full.Request, d.full.Loading, d.full.Error = n.Request, n.Loading, n.Error
				}
			}
		}
		if matched {
			full = old
		} else {
			filetree.RetainFileNodes(old, full)
		}
	}
	state.fullTree = nil
	clear(state.directories)
	state.directories = state.directories[:0]
	projected := full
	if filterChangedOnly {
		state.fullTree = full
		projected = state.filterChangedFileNodes(full, expansion)
	}
	// Replace would restore the unfiltered children of unloaded directories.
	state.Tree.Nodes = projected
	state.Tree.Invalidate()
	state.syncedRootPath = data.RootPath
	state.syncedTreeFilter = filterChangedOnly
	state.indexTree(projected, filterChangedOnly)
	state.hasSyncedTree = true
}

type filesTreeView struct {
	roots []*filetree.FileNode
}

// RootCount returns the number of top-level nodes.
func (v *filesTreeView) RootCount() int { return len(v.roots) }

// RootAt returns top-level node i or nil.
func (v *filesTreeView) RootAt(i int) any {
	n := v.roots[i]
	if n == nil {
		return nil
	}
	return n
}

// ChildCount returns the number of children under node.
func (v *filesTreeView) ChildCount(node any) int {
	return len(node.(*filetree.FileNode).Children)
}

// ChildAt returns child i under node or nil.
func (v *filesTreeView) ChildAt(node any, i int) any {
	ch := node.(*filetree.FileNode).Children[i]
	if ch == nil {
		return nil
	}
	return ch
}

// Sig builds the content signature for node with parent index parentIdx.
func (v *filesTreeView) Sig(node any, parentIdx int) threadcore.FileTreeSig {
	n := node.(*filetree.FileNode)
	var icon any
	if n.Icon != nil {
		icon = n.Icon
	}
	return threadcore.FileTreeSig{
		ParentIdx:       parentIdx,
		ID:              n.ID,
		Name:            n.Name,
		Path:            n.Path,
		Ref:             threadcore.FileTreeRef(n.Ref),
		Icon:            icon,
		Directory:       n.Directory,
		Loaded:          n.Loaded,
		Loading:         n.Loading,
		Partial:         n.Partial,
		Modified:        n.Modified,
		ContainsChanges: n.ContainsChanges,
		Ignored:         n.Ignored,
		ReadOnly:        n.ReadOnly,
		Status:          n.Status,
		StatusLabel:     n.StatusLabel,
		StatusTone:      uint8(n.StatusTone),
		ErrText:         n.Error,
		LinkTarget:      n.LinkTarget,
		ChildCount:      len(n.Children),
	}
}

func (s *State) indexTree(nodes []*filetree.FileNode, filtered bool) {
	s.syncedChangedCount = 0
	if s.syncedPathIndex == nil {
		s.syncedPathIndex = make(map[string]*filetree.FileNode, len(nodes))
	} else {
		clear(s.syncedPathIndex)
	}
	visited := make(map[*filetree.FileNode]bool)
	var visit func([]*filetree.FileNode)
	visit = func(list []*filetree.FileNode) {
		for _, n := range list {
			if n == nil || visited[n] {
				continue
			}
			visited[n] = true
			if n.Directory {
				if !filtered {
					s.directories = append(s.directories, projectDirectory(n, n))
				}
				visit(n.Children)
				continue
			}
			if n.Modified || n.ContainsChanges {
				s.syncedChangedCount++
			}
			if n.Path != "" && s.syncedPathIndex[n.Path] == nil {
				s.syncedPathIndex[n.Path] = n
			}
		}
	}
	visit(nodes)
}

func lookupFilesTreeNode(state *State, target string) *filetree.FileNode {
	return state.syncedPathIndex[target]
}

func cloneFileNodes(nodes []*filetree.FileNode, visited map[*filetree.FileNode]bool) []*filetree.FileNode {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*filetree.FileNode, 0, len(nodes))
	for _, n := range nodes {
		if n == nil || visited[n] {
			continue
		}
		visited[n] = true
		cp := *n
		cp.Children = cloneFileNodes(n.Children, visited)
		out = append(out, &cp)
	}
	return out
}

func (s *State) filterChangedFileNodes(nodes []*filetree.FileNode, expansion map[filetree.Item]bool) []*filetree.FileNode {
	if len(nodes) == 0 {
		return nil
	}
	visited := make(map[*filetree.FileNode]bool)
	var filter func([]*filetree.FileNode) []*filetree.FileNode
	filter = func(list []*filetree.FileNode) []*filetree.FileNode {
		var out []*filetree.FileNode
		for _, n := range list {
			if n == nil || visited[n] {
				continue
			}
			visited[n] = true
			if n.Directory {
				kept := filter(n.Children)
				if len(kept) == 0 && !n.Modified && !n.ContainsChanges {
					continue
				}
				cp := *n
				cp.Children = kept
				if len(kept) > 0 {
					cp.Expanded = true
					cp.Loaded = true
					cp.ContainsChanges = true
				}
				if exp, ok := expansion[s.Tree.Item(n)]; ok {
					cp.Expanded = exp
				}
				s.directories = append(s.directories, projectDirectory(&cp, n))
				out = append(out, &cp)
				continue
			}
			if n.Modified || n.ContainsChanges {
				cp := *n
				cp.Children = nil
				out = append(out, &cp)
			}
		}
		return out
	}
	return filter(nodes)
}
