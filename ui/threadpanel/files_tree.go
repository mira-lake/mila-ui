package threadpanel

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFilesTreePane(
	c *ui.Context,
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

	tok := theme.TokensOf(c)
	searchLabel := panelText(c, "threadPanelFilesSearch", nil)
	filterLabel := panelText(c, "threadPanelFilesFilterLabel", nil)

	if prefs.FilterChangedOnly {
		state.treeFilterMode = filesFilterModeChanged
	} else {
		state.treeFilterMode = filesFilterModeAll
	}

	ui.Column(c.Key("tree-controls")).FillWidth().Shrink(0).MinWidth(0).
		Padding(theme.SpaceMicro).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		searchEl := input.SearchInput(c.Key("files-search"), &state.Tree.Query, input.SearchOptions{
			Label:        searchLabel,
			Placeholder:  searchLabel,
			Size:         button.Small,
			ReduceMotion: reduced,
		}).FillWidth().MinWidth(0).Bind(&state.searchHandle)
		if (isNarrowSwap && state.narrowTreeJustOpened) || state.focusSearchPending {
			searchEl.Focus(ui.FocusOptions{PreventScroll: true})
			state.narrowTreeJustOpened = false
			state.focusSearchPending = false
		}

		allLabel := panelText(c, "threadPanelFilesFilterAll", nil)
		changedLabel := panelText(c, "threadPanelFilesFilterChanged", map[string]any{"count": changedCount})
		filterOpts := []segmented.SegmentOption{
			{ID: filesFilterModeAll, Label: allLabel},
			{ID: filesFilterModeChanged, Label: changedLabel},
		}
		segmented.Segmented(c.Key("files-filter"), &state.treeFilterMode, filterOpts, segmented.Options{
			Label:        filterLabel,
			Size:         button.Compact,
			Block:        true,
			ReduceMotion: reduced,
			OnChange: func(id string) {
				next := id == filesFilterModeChanged
				if prefs.FilterChangedOnly != next {
					prefs.FilterChangedOnly = next
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		})
	})

	if prefs.FilterChangedOnly && len(state.Tree.Nodes) == 0 {
		ui.Column(c.Key("tree-empty-changed")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			renderEmptyPanelState(c, icons.Filter(), panelText(c, "threadPanelFilesNoChanged", nil), "")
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
			openLabel := panelText(c, "threadPanelFilesOpenInTab", nil)
			button.IconButton(c.Key("row-open-in-tab"), openLabel+": "+pathcore.LiteralBase(filePath), icons.SquareArrowOutUpLeft(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			}).Tooltip(openLabel).OnClick(func() {
				onOpen(filePath)
			})
			return true
		}
	}

	if o.RevealSeq == 0 {
		state.appliedRevealSeq = 0
	} else if o.RevealSeq != state.seenRevealSeq {
		state.appliedRevealSeq = o.RevealSeq
	}

	filetree.FileTree(c.Key("files-tree"), &state.Tree, filetree.Options{
		Label:           panelText(c, "threadPanelFilesTreeLabel", nil),
		RootPath:        data.RootPath,
		Frameless:       true,
		FillHeight:      true,
		HideHeader:      true,
		Compact:         true,
		ReduceMotion:    reduced,
		FolderClick:     filetree.FileTreeFolderClickToggle,
		Active:          activeItem,
		RevealHighlight: o.RevealHighlight && !reduced,
		RevealSeq:       state.appliedRevealSeq,
		ReadOnly:        o.ReadOnly || o.OnTreeAction == nil,
		OnOpenInTab:     openInTab,
		HoverTrailing:   hoverTrailing,
		OnActivate: func(item filetree.Item, open bool) {
			if item.Ref.Path == "" {
				return
			}
			target := item.Ref.Path
			state.SelectedPath = target
			if isNarrowSwap {
				closeNarrowFilesTree(c, state, false)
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
	})
}

func syncFilesTree(state *FilesState, prefs *FilesPrefs, data FilesData) {
	filterChangedOnly := prefs != nil && prefs.FilterChangedOnly
	if len(data.Tree) > 0 {
		if state.syncedTreeVisited == nil {
			state.syncedTreeVisited = make(map[*filetree.FileNode]struct{}, len(data.Tree))
		}
		defer clear(state.syncedTreeVisited)
	}
	if state.hasSyncedTree &&
		state.syncedRootPath == data.RootPath &&
		state.syncedTreeFilter == filterChangedOnly {
		if matched, changedCount := matchFilesTreeSig(data.Tree, state.syncedTreeSig, state.syncedTreeVisited); matched {
			state.syncedChangedCount = changedCount
			return
		}
		clear(state.syncedTreeVisited)
	}
	clear(state.syncedTreeSig)
	sig, changedCount := buildFilesTreeSigInto(data.Tree, state.syncedTreeSig[:0], state.syncedTreeVisited)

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

func nodeFilesTreeSig(n *filetree.FileNode, parentIdx int) filesTreeSig {
	return filesTreeSig{
		parentIdx:       parentIdx,
		id:              n.ID,
		name:            n.Name,
		path:            n.Path,
		ref:             n.Ref,
		icon:            n.Icon,
		directory:       n.Directory,
		loaded:          n.Loaded,
		loading:         n.Loading,
		partial:         n.Partial,
		modified:        n.Modified,
		containsChanges: n.ContainsChanges,
		ignored:         n.Ignored,
		readOnly:        n.ReadOnly,
		status:          n.Status,
		statusLabel:     n.StatusLabel,
		statusTone:      n.StatusTone,
		errText:         n.Error,
		linkTarget:      n.LinkTarget,
		childCount:      len(n.Children),
	}
}

func matchFilesTreeSig(nodes []*filetree.FileNode, prev []filesTreeSig, visited map[*filetree.FileNode]struct{}) (bool, int) {
	if len(nodes) == 0 {
		return len(prev) == 0, 0
	}
	_, idx, changedCount, ok := syncFilesTreeSigWalk(nodes, -1, prev, nil, visited, 0, 0, false)
	return ok && idx == len(prev), changedCount
}

func buildFilesTreeSigInto(nodes []*filetree.FileNode, buf []filesTreeSig, visited map[*filetree.FileNode]struct{}) ([]filesTreeSig, int) {
	if len(nodes) == 0 {
		return buf[:0], 0
	}
	if cap(buf) < len(nodes) {
		buf = make([]filesTreeSig, 0, len(nodes))
	}
	out, _, changedCount, _ := syncFilesTreeSigWalk(nodes, -1, nil, buf[:0], visited, 0, 0, true)
	return out, changedCount
}

// syncFilesTreeSigWalk shares one deduplicating preorder traversal for both
// warm-hit signature matching and signature construction. Recording each first
// visited node's effective parent index distinguishes cyclic or nil-child
// restructurings that visit the same nodes in the same preorder.
func syncFilesTreeSigWalk(
	list []*filetree.FileNode,
	parentIdx int,
	prev, out []filesTreeSig,
	visited map[*filetree.FileNode]struct{},
	idx, changedCount int,
	building bool,
) ([]filesTreeSig, int, int, bool) {
	for _, n := range list {
		if n == nil {
			continue
		}
		if _, seen := visited[n]; seen {
			continue
		}
		visited[n] = struct{}{}
		curIdx := idx
		sig := nodeFilesTreeSig(n, parentIdx)
		if building {
			out = append(out, sig)
		} else if curIdx >= len(prev) || prev[curIdx] != sig {
			return out, idx, changedCount, false
		}
		idx++
		if !n.Directory && (n.Modified || n.ContainsChanges) {
			changedCount++
		}
		if len(n.Children) > 0 {
			var ok bool
			out, idx, changedCount, ok = syncFilesTreeSigWalk(n.Children, curIdx, prev, out, visited, idx, changedCount, building)
			if !ok {
				return out, idx, changedCount, false
			}
		}
	}
	return out, idx, changedCount, true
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
