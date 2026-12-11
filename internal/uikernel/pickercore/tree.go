package pickercore

import (
	"cmp"
	"slices"
	"strconv"
)

// CheckState represents the tri-state selection rollup of a tree node.
type CheckState uint8

const (
	// CheckOff indicates zero selectable targets in the node's scope are selected.
	CheckOff CheckState = iota
	// CheckOn indicates all selectable targets in the node's scope are selected.
	CheckOn
	// CheckMixed indicates a strict subset of selectable targets are selected.
	CheckMixed
)

// TreeNodeMeta carries the UI-independent fields of a single tree node.
type TreeNodeMeta struct {
	ID          string
	Label       string
	Description string
	Selectable  bool
	Disabled    bool
}

// IndexedTreeNode is a deduplicated node stored in flat preorder inside a
// TreeIndex. All descendants of node i occupy the half-open slice [i+1, SubtreeEnd).
type IndexedTreeNode struct {
	TreeNodeMeta
	Blocked     bool
	Depth       int
	Parent      int
	FirstChild  int
	NextSibling int
	SubtreeEnd  int
	HasChildren bool
}

// TreeCounts summarizes selectable target counts and selected descendants for
// one node in a multi-select tree.
type TreeCounts struct {
	Total        int
	Checked      int
	DescSelected int
	SelfSelected bool
}

// State maps Total and Checked to CheckOff, CheckOn, or CheckMixed.
func (c TreeCounts) State() CheckState {
	if c.Checked == 0 {
		return CheckOff
	}
	if c.Checked == c.Total {
		return CheckOn
	}
	return CheckMixed
}

// EffectiveState returns CheckOn for a disabled node whose own ID is retained
// in the selection, and otherwise returns c.State().
func (c TreeCounts) EffectiveState(blocked bool) CheckState {
	if blocked && c.SelfSelected {
		return CheckOn
	}
	return c.State()
}

// LiveTreeNodeInfo describes the current availability and capabilities of a
// tree node resolved against live host tree data under preorder deduplication.
type LiveTreeNodeInfo struct {
	Found       bool
	Blocked     bool
	Selectable  bool
	HasChildren bool
}

// TreeIndex holds a deduplicated, cycle-safe preorder arena of tree nodes and
// reusable scratch buffers while a tree popup is open. Call Reset when the
// popup closes or unmounts so host strings and large backing storage are
// released instead of retained while closed.
type TreeIndex struct {
	Nodes       []IndexedTreeNode
	ByID        map[string]int
	counts      []TreeCounts
	selectedSet map[string]struct{}
}

// Reset clears and releases all indexed nodes, maps, and scratch slices so
// closed or unmounted tree pickers do not retain host catalog data or peak
// backing capacity.
func (idx *TreeIndex) Reset() {
	if idx == nil {
		return
	}
	clear(idx.Nodes)
	clear(idx.ByID)
	clear(idx.counts)
	clear(idx.selectedSet)
	idx.Nodes = nil
	idx.ByID = nil
	idx.counts = nil
	idx.selectedSet = nil
}

// BuildTreeIndex indexes roots into dst in iterative preorder, keeping only the
// first occurrence of each non-empty ID and dropping empty or duplicate
// branches (including cyclic references) without recursion. When non-nil,
// onKeep is invoked once for each retained node with its flat index.
func BuildTreeIndex[T any](dst *TreeIndex, roots []T, inspect func(*T) (TreeNodeMeta, []T), onKeep func(flatIdx int, node *T)) {
	if dst == nil {
		return
	}
	clear(dst.Nodes)
	dst.Nodes = dst.Nodes[:0]
	if dst.ByID == nil {
		dst.ByID = make(map[string]int, len(roots))
	} else {
		clear(dst.ByID)
	}
	if len(roots) == 0 || inspect == nil {
		return
	}

	type frame struct {
		nodes     []T
		cursor    int
		parentIdx int
		lastChild int
		depth     int
		disabled  bool
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{
		nodes:     roots,
		parentIdx: -1,
		lastChild: -1,
	})

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.nodes) {
			if top.parentIdx >= 0 {
				dst.Nodes[top.parentIdx].SubtreeEnd = len(dst.Nodes)
			}
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.nodes[top.cursor]
		top.cursor++

		meta, children := inspect(raw)
		if meta.ID == "" {
			continue
		}
		if _, dup := dst.ByID[meta.ID]; dup {
			continue
		}

		flatIdx := len(dst.Nodes)
		blocked := top.disabled || meta.Disabled
		dst.ByID[meta.ID] = flatIdx
		dst.Nodes = append(dst.Nodes, IndexedTreeNode{
			TreeNodeMeta: meta,
			Blocked:      blocked,
			Depth:        top.depth,
			Parent:       top.parentIdx,
			FirstChild:   -1,
			NextSibling:  -1,
			SubtreeEnd:   flatIdx + 1,
		})

		if top.parentIdx >= 0 {
			dst.Nodes[top.parentIdx].HasChildren = true
		}
		if top.lastChild >= 0 {
			dst.Nodes[top.lastChild].NextSibling = flatIdx
		} else if top.parentIdx >= 0 {
			dst.Nodes[top.parentIdx].FirstChild = flatIdx
		}
		top.lastChild = flatIdx

		if onKeep != nil {
			onKeep(flatIdx, raw)
		}
		if len(children) > 0 {
			stack = append(stack, frame{
				nodes:     children,
				parentIdx: flatIdx,
				lastChild: -1,
				depth:     top.depth + 1,
				disabled:  blocked,
			})
		}
	}
}

// FindRawTreeLabel searches roots in cycle-safe iterative preorder for id
// without constructing a full TreeIndex. Visited physical node pointers are
// tracked so cyclic slices terminate in bounded visits while arbitrary-depth
// acyclic chains remain completely searchable.
func FindRawTreeLabel[T any](roots []T, id string, missing map[string]string, inspect func(*T) (TreeNodeMeta, []T)) (string, *T) {
	if id == "" || len(roots) == 0 || inspect == nil {
		return cmp.Or(missing[id], id), nil
	}
	type frame struct {
		nodes  []T
		cursor int
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{nodes: roots})
	var visited map[*T]struct{}

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.nodes) {
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.nodes[top.cursor]
		top.cursor++
		if visited != nil {
			if _, seen := visited[raw]; seen {
				continue
			}
		}

		meta, children := inspect(raw)
		if meta.ID == id {
			return meta.Label, raw
		}
		if len(children) == 0 {
			continue
		}
		if visited == nil {
			visited = make(map[*T]struct{}, 16)
		}
		visited[raw] = struct{}{}
		stack = append(stack, frame{nodes: children})
	}
	return cmp.Or(missing[id], id), nil
}

// LookupLiveTreeNode resolves id against live host tree data using the same
// preorder deduplication and ancestor-disabled inheritance rules as
// BuildTreeIndex. Callers use it inside deferred callbacks to reject stale,
// deleted, or newly disabled targets.
func LookupLiveTreeNode[T any](roots []T, id string, inspect func(*T) (TreeNodeMeta, []T)) LiveTreeNodeInfo {
	if id == "" || len(roots) == 0 || inspect == nil {
		return LiveTreeNodeInfo{}
	}
	type frame struct {
		nodes    []T
		cursor   int
		disabled bool
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{nodes: roots})
	seen := make(map[string]struct{}, len(roots))

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.nodes) {
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.nodes[top.cursor]
		top.cursor++

		meta, children := inspect(raw)
		if meta.ID == "" {
			continue
		}
		if _, dup := seen[meta.ID]; dup {
			continue
		}
		seen[meta.ID] = struct{}{}
		blocked := top.disabled || meta.Disabled
		if meta.ID == id {
			hasKeptChild := false
			for i := range children {
				cMeta, _ := inspect(&children[i])
				if cMeta.ID != "" {
					if _, dup := seen[cMeta.ID]; !dup {
						hasKeptChild = true
						break
					}
				}
			}
			return LiveTreeNodeInfo{
				Found:       true,
				Blocked:     blocked,
				Selectable:  meta.Selectable,
				HasChildren: hasKeptChild,
			}
		}
		if len(children) > 0 {
			stack = append(stack, frame{nodes: children, disabled: blocked})
		}
	}
	return LiveTreeNodeInfo{}
}

// ToggleLiveTree resolves id against live host tree data (applying preorder
// deduplication and inherited disabled state) and toggles its enabled
// selectable targets against selected, preserving existing order and retaining
// unknown, disabled, and unrelated IDs.
func ToggleLiveTree[T any](roots []T, selected []string, id string, cascade bool, inspect func(*T) (TreeNodeMeta, []T)) ([]string, bool) {
	if id == "" || len(roots) == 0 || inspect == nil {
		return selected, false
	}
	type frame struct {
		nodes    []T
		cursor   int
		disabled bool
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{nodes: roots})
	seen := make(map[string]struct{}, len(roots))

	var targetMeta TreeNodeMeta
	var targetChildren []T
	found := false
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.nodes) {
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.nodes[top.cursor]
		top.cursor++

		meta, children := inspect(raw)
		if meta.ID == "" {
			continue
		}
		if _, dup := seen[meta.ID]; dup {
			continue
		}
		seen[meta.ID] = struct{}{}
		blocked := top.disabled || meta.Disabled
		if meta.ID == id {
			if blocked {
				return selected, false
			}
			targetMeta = meta
			targetChildren = children
			found = true
			break
		}
		if len(children) > 0 {
			stack = append(stack, frame{nodes: children, disabled: blocked})
		}
	}
	if !found {
		return selected, false
	}

	if !cascade {
		if !targetMeta.Selectable {
			return selected, false
		}
		return ToggleID(selected, targetMeta.ID), true
	}

	// Collect enabled selectable leaves inside target's deduplicated subtree.
	// Disabled descendants still occupy IDs in preorder deduplication, while
	// remaining excluded from selectable targets.
	type subFrame struct {
		nodes        []T
		cursor       int
		nodeID       string
		selectable   bool
		blocked      bool
		hasKeptChild bool
	}
	var subBuf [16]subFrame
	subStack := append(subBuf[:0], subFrame{
		nodes:      targetChildren,
		nodeID:     targetMeta.ID,
		selectable: targetMeta.Selectable,
	})
	var targets []string

	for len(subStack) > 0 {
		top := &subStack[len(subStack)-1]
		if top.cursor >= len(top.nodes) {
			if !top.hasKeptChild && !top.blocked && top.selectable {
				targets = append(targets, top.nodeID)
			}
			subStack = subStack[:len(subStack)-1]
			continue
		}
		raw := &top.nodes[top.cursor]
		top.cursor++

		meta, children := inspect(raw)
		if meta.ID == "" {
			continue
		}
		if _, dup := seen[meta.ID]; dup {
			continue
		}
		seen[meta.ID] = struct{}{}
		top.hasKeptChild = true
		blocked := top.blocked || meta.Disabled
		if len(children) == 0 {
			if !blocked && meta.Selectable {
				targets = append(targets, meta.ID)
			}
			continue
		}
		subStack = append(subStack, subFrame{
			nodes:      children,
			nodeID:     meta.ID,
			selectable: meta.Selectable,
			blocked:    blocked,
		})
	}
	if len(targets) == 0 {
		return selected, false
	}
	return ToggleTargets(selected, targets), true
}

// FindLabel resolves id against the deduplicated index and missing fallback
// map, returning the display label and flat node index (-1 if absent).
func (idx *TreeIndex) FindLabel(id string, missing map[string]string) (string, int) {
	if idx != nil && id != "" {
		if flatIdx, ok := idx.ByID[id]; ok {
			return idx.Nodes[flatIdx].Label, flatIdx
		}
	}
	return cmp.Or(missing[id], id), -1
}

// FillTagLabels populates dst with resolved labels for every ID in ids, using
// kept tree labels when present and falling back to missing[id] or id.
func (idx *TreeIndex) FillTagLabels(ids []string, missing, dst map[string]string) map[string]string {
	if len(ids) == 0 {
		return nil
	}
	if dst == nil {
		dst = make(map[string]string, len(ids))
	} else {
		clear(dst)
	}
	for _, id := range ids {
		label, _ := idx.FindLabel(id, missing)
		dst[id] = label
	}
	return dst
}

// ResolveFocus picks the next focus target in the tree: it prefers the active
// visible node, then its outermost collapsed ancestor (when active is hidden
// inside a folded non-disabled branch), then the visible selected node, and
// finally the first available visible node. It also reports whether active was
// directly visible.
func (idx *TreeIndex) ResolveFocus(expanded func(id string) bool, active, selected string) (target string, visible bool) {
	if idx == nil || len(idx.Nodes) == 0 {
		return "", false
	}
	first, chosen := "", ""
	collapsedID := ""
	collapsedEnd := -1

	for i := range idx.Nodes {
		if i >= collapsedEnd {
			collapsedID = ""
		}
		n := &idx.Nodes[i]
		ancestor := collapsedID
		isVisible := ancestor == "" && !n.Blocked
		if isVisible {
			if first == "" {
				first = n.ID
			}
			if n.ID == selected {
				chosen = n.ID
			}
		}
		if n.ID == active {
			visible = isVisible
			if !n.Blocked {
				target = n.ID
				if ancestor != "" {
					target = ancestor
				}
			}
		}
		if collapsedID == "" && n.HasChildren && (expanded == nil || !expanded(n.ID)) {
			collapsedID = n.ID
			collapsedEnd = n.SubtreeEnd
		}
	}
	if target != "" {
		return target, visible
	}
	if chosen != "" {
		return chosen, false
	}
	return first, false
}

// ComputeCounts aggregates selectable targets and selected descendant counts
// for every node in idx in a single reverse-preorder pass without allocating a
// per-node map. The returned slice is backed by idx's reusable scratch storage
// and indexed by flat node index; borrowed lookup maps are cleared before return.
func (idx *TreeIndex) ComputeCounts(selected []string, cascade bool) []TreeCounts {
	if idx == nil || len(idx.Nodes) == 0 {
		return nil
	}
	n := len(idx.Nodes)
	if cap(idx.counts) < n {
		idx.counts = make([]TreeCounts, n)
	} else {
		idx.counts = idx.counts[:n]
		clear(idx.counts)
	}

	var selSet map[string]struct{}
	reusableSet := false
	if len(selected) > linearLookupThreshold {
		if len(selected) <= maxReusableEntries {
			if idx.selectedSet == nil {
				idx.selectedSet = make(map[string]struct{}, len(selected))
			} else {
				clear(idx.selectedSet)
			}
			selSet = idx.selectedSet
			reusableSet = true
		} else {
			selSet = make(map[string]struct{}, len(selected))
		}
		for _, id := range selected {
			selSet[id] = struct{}{}
		}
		if reusableSet {
			defer clear(selSet)
		}
	}

	counts := idx.counts
	for i := n - 1; i >= 0; i-- {
		node := &idx.Nodes[i]
		c := &counts[i]
		if len(selected) > 0 {
			if selSet != nil {
				_, c.SelfSelected = selSet[node.ID]
			} else {
				c.SelfSelected = slices.Contains(selected, node.ID)
			}
		}
		if !node.Blocked && node.Selectable && (!cascade || !node.HasChildren) {
			c.Total++
			if c.SelfSelected {
				c.Checked++
			}
		}
		if p := node.Parent; p >= 0 {
			parent := &idx.Nodes[p]
			pc := &counts[p]
			if cascade && !parent.Blocked {
				pc.Total += c.Total
				pc.Checked += c.Checked
			}
			pc.DescSelected += c.DescSelected
			if c.SelfSelected {
				pc.DescSelected++
			}
		}
	}
	return counts
}

// HasBranchCheckbox reports whether any branch in idx renders a checkbox column
// (either because it has selectable targets or because it is disabled).
func (idx *TreeIndex) HasBranchCheckbox(counts []TreeCounts) bool {
	if idx == nil {
		return false
	}
	for i := range idx.Nodes {
		n := &idx.Nodes[i]
		if n.HasChildren && ((i < len(counts) && counts[i].Total > 0) || n.Blocked) {
			return true
		}
	}
	return false
}

// ToggleTargets toggles a non-empty list of target IDs against selected. For a
// single target it adds or removes that ID; for multiple targets it appends any
// missing target IDs in order, or removes all targets when every target is
// already selected.
func ToggleTargets(selected, targets []string) []string {
	if len(targets) == 0 {
		return selected
	}
	if len(targets) == 1 {
		return ToggleID(selected, targets[0])
	}
	selectedSet := make(map[string]struct{}, len(selected))
	for _, id := range selected {
		selectedSet[id] = struct{}{}
	}
	initial := len(selected)
	for _, target := range targets {
		if _, ok := selectedSet[target]; !ok {
			selected = append(selected, target)
			selectedSet[target] = struct{}{}
		}
	}
	if len(selected) != initial {
		return selected
	}
	remove := make(map[string]struct{}, len(targets))
	for _, target := range targets {
		remove[target] = struct{}{}
	}
	return slices.DeleteFunc(selected, func(id string) bool { _, ok := remove[id]; return ok })
}

// TreeDismissalInput captures focus and status observations before rendering a
// tree popup overlay.
type TreeDismissalInput struct {
	Open         bool
	WasOpen      bool
	ShowStatus   bool
	Target       string
	FrameFocused bool
	FramePressed bool
	PanelFocused bool
	RowFocused   bool
	HadTreeFocus bool
	RefocusTree  bool
}

// TreeDismissalDecision describes the pre-overlay open state and whether focus
// should return to the trigger when the tree shows status or no rows.
type TreeDismissalDecision struct {
	NextOpen     bool
	FocusTrigger bool
}

// EvaluateTreeDismissal resolves Tab/blur dismissal and status focus handback
// before constructing the tree overlay.
func EvaluateTreeDismissal(in TreeDismissalInput) TreeDismissalDecision {
	unavailable := in.Target == "" || in.ShowStatus
	leavingTree := in.HadTreeFocus && !in.PanelFocused && !in.FramePressed && !in.RefocusTree
	nextOpen := in.Open
	if nextOpen && in.WasOpen && (leavingTree || unavailable && !in.FrameFocused && !in.PanelFocused && !in.RefocusTree) {
		nextOpen = false
	}
	focusTrigger := nextOpen && (unavailable && (in.RowFocused || in.RefocusTree) || in.ShowStatus && in.PanelFocused)
	return TreeDismissalDecision{
		NextOpen:     nextOpen,
		FocusTrigger: focusTrigger,
	}
}

// ShouldFocusTreeTarget reports whether the active tree row target should take
// focus on the current frame.
func ShouldFocusTreeTarget(open, showStatus bool, target string, wasOpen, visible, triggerFocused, refocusTree bool) bool {
	return open && !showStatus && target != "" && (!wasOpen || !visible || triggerFocused || refocusTree)
}

// TreeSummaryLabel formats the accessible trigger label and overflow badge text
// for a multi-select tree trigger.
func TreeSummaryLabel(firstLabel string, totalSelected int) (accessibleLabel, overflowBadge string) {
	if totalSelected <= 1 {
		return firstLabel, ""
	}
	badge := "+" + strconv.Itoa(totalSelected-1)
	return firstLabel + " " + badge, badge
}

// TreeRowIndent computes the clamped leading indentation for a tree row at depth.
func TreeRowIndent(depth int, base, step, maxIndent float32) float32 {
	if depth < 0 {
		depth = 0
	}
	return base + min(maxIndent, step*float32(depth))
}
