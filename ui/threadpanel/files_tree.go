package threadpanel

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFilesTreePane(
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	openFiles []string,
	isNarrowSwap, reduced bool,
) {
	syncFilesTree(state, prefs, data)
	changedCount := data.ChangedCount
	if changedCount <= 0 {
		changedCount = state.syncedChangedCount
	}

	tok := *theme.TokensOf().Peek()
	searchLabel := panelText("threadPanelFilesSearch", nil)
	filterLabel := panelText("threadPanelFilesFilterLabel", nil)

	if prefs.FilterChangedOnly {
		state.treeFilterMode = filesFilterModeChanged
	} else {
		state.treeFilterMode = filesFilterModeAll
	}

	ui.Column().Key("tree-controls").Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0), s.Padding(theme.SpaceMicro), s.Gap(theme.SpaceMicro), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		query := ui.NewSignal(state.Tree.Query)
		ui.Watch(query.Get, func(q, _ string) { state.Tree.SetQuery(q) })
		searchEl := input.SearchInput(query, input.SearchOptions{
			Label:       prop.Str(searchLabel),
			Placeholder: prop.Str(searchLabel),
			Size:        button.Small,
		}).Key("files-search").Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Ref(&state.searchHandle)
		if (isNarrowSwap && state.narrowTreeJustOpened) || state.focusSearchPending {
			focusWhenMounted(searchEl)
			state.narrowTreeJustOpened = false
			state.focusSearchPending = false
		}

		allLabel := panelText("threadPanelFilesFilterAll", nil)
		changedLabel := panelText("threadPanelFilesFilterChanged", map[string]any{"count": changedCount})
		filterOpts := []segmented.SegmentOption{
			{ID: filesFilterModeAll, Label: allLabel},
			{ID: filesFilterModeChanged, Label: changedLabel},
		}
		withPanelReduced(reduced, func() {
			segmented.Segmented(ui.NewSignal(state.treeFilterMode), filterOpts, segmented.Options{
				Label: prop.Str(filterLabel),
				Size:  button.Compact,
				Block: true,
				OnChange: func(id string) {
					defer state.Refresh()
					next := id == filesFilterModeChanged
					if prefs.FilterChangedOnly != next {
						prefs.FilterChangedOnly = next
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					}
				},
			}).Key("files-filter")
		}, s.Width(s.Fill), s.MinWidth(0))
	})

	if prefs.FilterChangedOnly && len(state.Tree.Nodes) == 0 {
		ui.Column().Key("tree-empty-changed").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			renderEmptyPanelState(icons.Filter(), panelText("threadPanelFilesNoChanged", nil), "")
		})
		return
	}

	activePath := state.SelectedPath
	if data.Document != nil && data.Document.Path != "" {
		activePath = data.Document.Path
	}
	var activeItem filetree.Item
	if node := lookupFilesTreeNode(state, activePath); node != nil {
		activeItem = state.Tree.Item(node)
		if isNarrowSwap {
			state.Tree.Selected = ""
		} else {
			state.Tree.Selected = node.ID
		}
	} else {
		state.Tree.Selected = ""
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
			openLabel := panelText("threadPanelFilesOpenInTab", nil)
			onPanelClick(button.IconButton(openLabel+": "+pathcore.LiteralBase(filePath), icons.SquareArrowOutUpLeft(), button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			}).Key("row-open-in-tab").Tooltip(openLabel), func() {
				onOpen(filePath)
			})
			return true
		}
	}

	state.Tree.SetCompact(true)
	state.Tree.SetActive(activeItem)
	if o.RevealSeq == 0 {
		state.appliedRevealSeq = 0
	} else if o.RevealSeq != state.seenRevealSeq {
		state.appliedRevealSeq = o.RevealSeq
		state.Tree.Locate(activeItem, o.RevealHighlight && !reduced)
	}

	filetree.FileTree(&state.Tree, filetree.Options{
		Label:         func() string { return panelText("threadPanelFilesTreeLabel", nil) },
		RootPath:      prop.Str(data.RootPath),
		Frameless:     true,
		FillHeight:    true,
		HideHeader:    true,
		FolderClick:   filetree.FileTreeFolderClickToggle,
		ReadOnly:      prop.Flag(o.ReadOnly || o.OnTreeAction == nil),
		OnOpenInTab:   openInTab,
		HoverTrailing: hoverTrailing,
		OnActivate: func(item filetree.Item, open bool) {
			defer state.Refresh()
			if item.Ref.Path == "" {
				return
			}
			target := item.Ref.Path
			state.SelectedPath = target
			if isNarrowSwap {
				closeNarrowFilesTree(state, false)
			}
			if state.PreviewTab {
				if open {
					if state.PreviewPath == target {
						state.PreviewPath = ""
					}
				} else if !slices.Contains(openFiles, target) {
					prev := state.PreviewPath
					if prev != "" && prev != target && slices.Contains(openFiles, prev) {
						closeFilesBatch(state, o, []string{prev})
					}
					state.PreviewPath = target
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
}

func syncFilesTree(state *FilesState, prefs *FilesPrefs, data FilesData) {
	filterChangedOnly := prefs != nil && prefs.FilterChangedOnly
	if len(data.Tree) > 0 {
		if state.syncedTreeVisited == nil {
			state.syncedTreeVisited = make(map[any]struct{}, len(data.Tree))
		}
		defer clear(state.syncedTreeVisited)
	}
	state.treeView.roots = data.Tree
	defer func() { state.treeView.roots = nil }()
	if state.hasSyncedTree &&
		state.syncedRootPath == data.RootPath &&
		state.syncedTreeFilter == filterChangedOnly {
		if matched, changedCount := threadcore.MatchFileTreeSig(&state.treeView, state.syncedTreeSig, state.syncedTreeVisited); matched {
			state.syncedChangedCount = changedCount
			return
		}
		clear(state.syncedTreeVisited)
	}
	clear(state.syncedTreeSig)
	sig, changedCount := threadcore.BuildFileTreeSigInto(&state.treeView, state.syncedTreeSig[:0], state.syncedTreeVisited)

	var projected []*filetree.FileNode
	if filterChangedOnly {
		projected = filterChangedFileNodes(data.Tree)
	} else {
		projected = cloneFileNodes(data.Tree)
	}

	if state.Tree.Ref.Source == "" {
		state.Tree.Ref.Source = "threadpanel-files"
	}
	rootChanged := state.syncedRootPath != data.RootPath
	if rootChanged {
		state.Tree.Ref.Root = data.RootPath
		state.Tree.CWD = data.RootPath
		state.savedExpanded = nil
	}

	filterChanged := state.hasSyncedTree && state.syncedTreeFilter != filterChangedOnly
	if filterChanged && filterChangedOnly && !rootChanged {
		state.savedExpanded = captureExpandedDirs(state.Tree.Nodes)
	}

	if !state.hasSyncedTree {
		state.Tree.Nodes = projected
		state.Tree.Invalidate()
	} else {
		state.Tree.Replace(projected)
		if filterChangedOnly {
			expandAllProjectedDirs(state.Tree.Nodes)
			state.Tree.Invalidate()
		} else if filterChanged && state.savedExpanded != nil {
			restoreExpandedDirs(state.Tree.Nodes, state.savedExpanded)
			state.savedExpanded = nil
			state.Tree.Invalidate()
		}
	}
	state.syncedRootPath = data.RootPath
	state.syncedTreeFilter = filterChangedOnly
	state.syncedTreeSig = sig
	state.syncedChangedCount = changedCount
	state.syncedPathIndex = buildFilesPathIndex(state.Tree.Nodes)
	state.hasSyncedTree = true
}

func captureExpandedDirs(nodes []*filetree.FileNode) map[string]bool {
	out := make(map[string]bool)
	var visit func([]*filetree.FileNode)
	visit = func(list []*filetree.FileNode) {
		for _, n := range list {
			if n == nil || !n.Directory {
				continue
			}
			out[n.Path] = n.Expanded
			visit(n.Children)
		}
	}
	visit(nodes)
	return out
}

func expandAllProjectedDirs(nodes []*filetree.FileNode) {
	for _, n := range nodes {
		if n == nil || !n.Directory {
			continue
		}
		if len(n.Children) > 0 {
			n.Expanded = true
		}
		expandAllProjectedDirs(n.Children)
	}
}

func restoreExpandedDirs(nodes []*filetree.FileNode, saved map[string]bool) {
	for _, n := range nodes {
		if n == nil || !n.Directory {
			continue
		}
		if exp, ok := saved[n.Path]; ok {
			n.Expanded = exp
		}
		restoreExpandedDirs(n.Children, saved)
	}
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

func buildFilesPathIndex(nodes []*filetree.FileNode) map[string]*filetree.FileNode {
	idx := make(map[string]*filetree.FileNode, len(nodes))
	var visit func([]*filetree.FileNode)
	visit = func(list []*filetree.FileNode) {
		for _, n := range list {
			if n == nil {
				continue
			}
			if !n.Directory {
				if n.Path != "" {
					if _, exists := idx[n.Path]; !exists {
						idx[n.Path] = n
					}
				}
				continue
			}
			if len(n.Children) > 0 {
				visit(n.Children)
			}
		}
	}
	visit(nodes)
	return idx
}

func lookupFilesTreeNode(state *FilesState, target string) *filetree.FileNode {
	if target == "" {
		return nil
	}
	if state.syncedPathIndex != nil {
		if n := state.syncedPathIndex[target]; n != nil && !n.Directory && n.Path == target {
			return n
		}
		if found := findTreeNodeByPath(state.Tree.Nodes, target); found != nil {
			state.syncedPathIndex[target] = found
			return found
		}
		return nil
	}
	return findTreeNodeByPath(state.Tree.Nodes, target)
}

func cloneFileNodes(nodes []*filetree.FileNode) []*filetree.FileNode {
	if len(nodes) == 0 {
		return nil
	}
	visited := make(map[*filetree.FileNode]bool)
	var clone func([]*filetree.FileNode) []*filetree.FileNode
	clone = func(list []*filetree.FileNode) []*filetree.FileNode {
		out := make([]*filetree.FileNode, 0, len(list))
		for _, n := range list {
			if n == nil || visited[n] {
				continue
			}
			visited[n] = true
			cp := *n
			if len(n.Children) > 0 {
				cp.Children = clone(n.Children)
			} else {
				cp.Children = nil
			}
			out = append(out, &cp)
		}
		return out
	}
	return clone(nodes)
}

func filterChangedFileNodes(nodes []*filetree.FileNode) []*filetree.FileNode {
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

func findTreeNodeByPath(nodes []*filetree.FileNode, target string) *filetree.FileNode {
	if target == "" {
		return nil
	}
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if !n.Directory && n.Path == target {
			return n
		}
		if found := findTreeNodeByPath(n.Children, target); found != nil {
			return found
		}
	}
	return nil
}
