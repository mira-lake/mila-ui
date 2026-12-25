package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treePopupEdge float32 = 4
	treePopupGap  float32 = 5
	treeIndent    float32 = 16
	treeMaxIndent float32 = 64
)

// TreeSelectNode is a caller-owned local choice with a stable, nonempty ID,
// unique across the whole tree. Labels may repeat. Selectable explicitly allows
// confirmation, including on branches; its zero value makes a category only.
// Disabled makes this node and its descendants unavailable. Children is finite
// local data, with no loading or file-system semantics.
type TreeSelectNode struct {
	// ID uniquely identifies this node across the entire tree and is stored in the selection signal.
	ID string
	// Label is the visible name of the tree node.
	Label string
	// Description optionally renders secondary text beneath Label in the tree popup.
	Description string
	// Icon optionally renders a leading SVG glyph for the tree node.
	Icon *ui.SVG
	// Selectable explicitly allows confirming this node; zero value treats branches as categories only.
	Selectable bool
	// Disabled makes this node and all of its descendants unavailable for selection.
	Disabled bool
	// Children supplies finite nested child nodes beneath this branch.
	Children []TreeSelectNode
}

// TreeSelectOptions styles a tree picker using the ordinary Select frame and
// popup. MissingLabels supplies names for IDs temporarily absent from the tree
// data. OnChange reports changed values from confirmation or explicit clear
// only. Loading and Error prevent confirmation without discarding the value.
// Disable a tree picker by chaining Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type TreeSelectOptions struct {
	// OnChange runs when explicit user confirmation or clear changes the bound selection signal.
	OnChange func()
	// Label sets the accessible name of the trigger and tree popup.
	Label prop.Text
	// Placeholder sets the copy shown in the trigger when nothing is selected.
	Placeholder prop.Text
	// Clearable enables an explicit clear control on the trigger when a selection is present.
	Clearable bool
	// Invalid applies invalid-input visual and accessibility styling to the trigger.
	Invalid prop.Bool
	// Loading replaces tree candidates with a loading indicator without altering the current selection.
	Loading prop.Bool
	// Error displays an error state inside the popup when non-empty without altering the current selection.
	Error prop.Text
	// MissingLabels resolves display names for selected IDs temporarily absent from the tree data.
	MissingLabels func() map[string]string
}

// TreeSelectState retains caller-owned branch expansion state across open/close
// cycles. It is zero-value ready and nil-receiver safe; call Expanded,
// SetExpanded, and Toggle on the UI thread (or sequentially outside a mounted
// window). Popup-only catalogs, icons, and focus identity live on the mounted
// control and are released automatically when the popup closes or unmounts.
type TreeSelectState struct {
	expanded map[string]bool
	ver      *ui.Signal[uint64]
}

func (st *TreeSelectState) ensureVer() *ui.Signal[uint64] {
	if st == nil {
		return nil
	}
	if st.ver == nil {
		st.ver = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return st.ver
}

// Expanded reports retained branch expansion (tracked when called inside a
// reactive computation), even while the popup is closed. Calling Expanded on a
// zero-value TreeSelectState initializes its reactive version signal so later
// SetExpanded calls notify subscribers created before the first write.
func (st *TreeSelectState) Expanded(id string) bool {
	if st == nil {
		return false
	}
	if v := st.ensureVer(); v != nil {
		_ = v.Get()
	}
	return st.expanded[id]
}

func (st *TreeSelectState) expandedPeek(id string) bool {
	if st == nil {
		return false
	}
	return st.expanded[id]
}

// SetExpanded changes branch expansion reactively without changing the selected
// ID. When a focused descendant becomes hidden, focus returns to its visible
// ancestor.
func (st *TreeSelectState) SetExpanded(id string, expanded bool) {
	if st == nil || id == "" {
		return
	}
	cur := st.expanded[id]
	if cur == expanded {
		return
	}
	if !expanded {
		delete(st.expanded, id)
	} else {
		if st.expanded == nil {
			st.expanded = make(map[string]bool)
		}
		st.expanded[id] = true
	}
	if v := st.ensureVer(); v != nil {
		v.Set(v.Peek() + 1)
	}
}

// Toggle flips branch expansion for id and returns the resulting expanded state.
func (st *TreeSelectState) Toggle(id string) bool {
	if st == nil || id == "" {
		return false
	}
	next := !st.expanded[id]
	st.SetExpanded(id, next)
	return next
}

func inspectTreeSelectNode(n *TreeSelectNode) (pickercore.TreeNodeMeta, []TreeSelectNode) {
	return pickercore.TreeNodeMeta{
		ID:          n.ID,
		Label:       n.Label,
		Description: n.Description,
		Selectable:  n.Selectable,
		Disabled:    n.Disabled,
	}, n.Children
}

func treeSelectOptsToSelect(o TreeSelectOptions) SelectOptions {
	return SelectOptions{
		OnChange:      o.OnChange,
		Label:         o.Label,
		Placeholder:   o.Placeholder,
		Clearable:     o.Clearable,
		Invalid:       o.Invalid,
		Loading:       o.Loading,
		Error:         o.Error,
		MissingLabels: o.MissingLabels,
	}
}

// TreeSelect edits one caller-owned ID signal using a hierarchical tree in an
// anchored popover. Empty ID means unselected; unknown or folded selections
// are retained. Arrows navigate/expand without selecting; Enter, Space, or a
// selectable row confirms. Disclosure arrows never confirm. Escape, Tab away,
// and outside presses dismiss without changing the value. Passing a nil
// selected signal renders safely disabled; passing a nil state uses a local
// zero-value state.
func TreeSelect[V ui.ListValue[TreeSelectNode]](
	selected *ui.Signal[string],
	state *TreeSelectState,
	nodes V,
	o TreeSelectOptions,
) ui.Element {
	if state == nil {
		state = &TreeSelectState{}
	}
	snapMemo, readRaw := newTreeSnapshotMemo(readers.ListOf[TreeSelectNode](nodes))
	ro := resolveSelectOpts(treeSelectOptsToSelect(o))
	return mountTreeSelect(selected, nil, state, snapMemo, readRaw, &ro, false, selected != nil)
}

type treePopupSnap struct {
	index       pickercore.TreeIndex
	icons       []*ui.SVG
	reserveIcon bool
	visibleIDs  []string
	visibleIdx  map[string]int
	navigable   []string
	parentOf    map[string]string
	firstChild  map[string]string
}

func buildTreePopupSnap(nodes []TreeSelectNode, isExpanded func(string) bool) *treePopupSnap {
	sn := &treePopupSnap{
		visibleIdx: make(map[string]int),
		parentOf:   make(map[string]string),
		firstChild: make(map[string]string),
	}
	pickercore.BuildTreeIndex(&sn.index, nodes, inspectTreeSelectNode, func(_ int, n *TreeSelectNode) {
		sn.icons = append(sn.icons, n.Icon)
		if n.Icon != nil {
			sn.reserveIcon = true
		}
	})
	if len(sn.index.Nodes) == 0 {
		return sn
	}
	var walk func(firstIdx int, parentID string)
	walk = func(firstIdx int, parentID string) {
		for idx := firstIdx; idx >= 0; idx = sn.index.Nodes[idx].NextSibling {
			nd := &sn.index.Nodes[idx]
			sn.visibleIDs = append(sn.visibleIDs, nd.ID)
			sn.visibleIdx[nd.ID] = idx
			if parentID != "" {
				sn.parentOf[nd.ID] = parentID
				if _, ok := sn.firstChild[parentID]; !ok && !nd.Blocked {
					sn.firstChild[parentID] = nd.ID
				}
			}
			if !nd.Blocked {
				sn.navigable = append(sn.navigable, nd.ID)
			}
			if nd.HasChildren && nd.FirstChild >= 0 && isExpanded(nd.ID) {
				walk(nd.FirstChild, nd.ID)
			}
		}
	}
	walk(0, "")
	return sn
}

func mountSingleTreeRow(
	nodeID string,
	state *TreeSelectState,
	popupSnapMemo *ui.Memo[*treePopupSnap],
	readRaw func() []TreeSelectNode,
	single *ui.Signal[string],
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	dirReader ui.Reader[ui.Direction],
	rowEls map[string]ui.Element,
	activeIDSig *ui.Signal[string],
	keyHighlightSig *ui.Signal[bool],
	available func() bool,
	confirmID func(string),
	toggleExpand func(id string, keepFocus bool),
) {
	readNode := func() (pickercore.IndexedTreeNode, *ui.SVG, bool) {
		sn := popupSnapMemo.Get()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		return sn.index.Nodes[idx], glyph, sn.reserveIcon
	}

	peekNode := func() (pickercore.IndexedTreeNode, *ui.SVG, bool) {
		sn := popupSnapMemo.Peek()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		return sn.index.Nodes[idx], glyph, sn.reserveIcon
	}

	ui.DynamicOn(func() bool {
		nd, _, _ := readNode()
		return nd.Blocked
	}, func(blocked bool) {
		var row ui.Element
		if blocked {
			row = ui.Row().Role(ui.RoleTreeItem).KeepFocus()
		} else {
			row = ui.ButtonBase().Role(ui.RoleTreeItem)
		}

		ndInit, _, _ := peekNode()
		row.Level(ndInit.Depth + 1)
		if ndInit.HasChildren {
			row.Expanded(func() bool { return state.Expanded(nodeID) })
		}

		hoveredSig := ui.NewSignal(false).OwnedWrite()
		if !blocked {
			row.TabStop(activeIDSig.Peek() == nodeID)
			ui.Watch(activeIDSig.Get, func(cur, _ string) {
				if row.Valid() {
					row.TabStop(cur == nodeID)
				}
			})
			rowEls[nodeID] = row
			ui.OnCleanup(func() {
				if rowEls != nil && rowEls[nodeID] == row {
					delete(rowEls, nodeID)
				}
			})
			row.OnFocus(func(on bool) {
				if on && activeIDSig.Peek() != nodeID {
					activeIDSig.Set(nodeID)
				}
			})
			row.OnHover(func(in bool) {
				hoveredSig.Set(in)
			})
		}

		readChoice := func() SelectOption {
			nd, glyph, _ := readNode()
			return SelectOption{
				ID:          nodeID,
				Label:       nd.Label,
				Description: nd.Description,
				Icon:        glyph,
				Disabled:    nd.Blocked,
			}
		}
		readSelected := func() bool {
			return single != nil && single.Get() == nodeID
		}
		readHighlighted := func() bool {
			return !blocked && (hoveredSig.Get() || (row.FocusVisible() && keyHighlightSig.Get()))
		}
		readReserveIcon := func() bool {
			_, _, res := readNode()
			return res
		}

		row.Checked(readSelected).AccessSelected(readSelected)

		allowClick := styleSelectOptionRow(
			row,
			readChoice,
			readSelected,
			false,
			false,
			readHighlighted,
			readReserveIcon,
			func() searchmatch.Query { return searchmatch.Query{} },
			optionVisuals{Reader: tokens},
			func() {
				arrow := ui.Box().
					Style(s.Size(20, 20), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					AccessHidden(true)
				hasKids := ui.NewMemo(func() bool {
					nd, _, _ := readNode()
					return nd.HasChildren
				})
				arrow.Children(func() {
					ui.Show(hasKids, func() {
						hit := ui.Box().
							Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).
							AccessHidden(true)
						if !blocked {
							bindPickerClick(hit, dis, false, nil, func() {
								toggleExpand(nodeID, true)
							})
						}
						hit.Children(func() {
							ui.Icon(func() *ui.SVG {
								if state.Expanded(nodeID) {
									return icons.ChevronDown()
								}
								if dirReader.Get() == ui.RightToLeft {
									return icons.ChevronLeft()
								}
								return icons.ChevronRight()
							}).Style(s.Size(14, 14)).AccessHidden(true)
						})
					})
				})
			},
			nil,
		)

		row.Style(s.PaddingStart(func() float32 {
			nd, _, _ := readNode()
			return pickercore.TreeRowIndent(nd.Depth, 12, treeIndent, treeMaxIndent)
		}))

		if !blocked {
			row.OnClick(func() {
				if !allowClick() {
					return
				}
				if dis.syncNow() {
					confirmID(nodeID)
					return
				}
				if available != nil && !available() {
					return
				}
				nodes := readers.UntrackValue(readRaw)
				info := pickercore.LookupLiveTreeNode(nodes, nodeID, inspectTreeSelectNode)
				if !info.Found || info.Blocked {
					return
				}
				if info.Selectable {
					confirmID(nodeID)
				} else if info.HasChildren {
					toggleExpand(nodeID, true)
				}
			})
		}
	})
}
