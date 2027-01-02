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
	snapMemo, readRaw := newTreeSnapshotMemo(readers.SplitList[TreeSelectNode](nodes))
	ro := resolveSelectOpts(treeSelectOptsToSelect(o))
	return mountTreeSelect(selected, nil, state, snapMemo, readRaw, &ro, false, selected != nil)
}

type treeSiblingPos struct {
	pos  int32
	size int32
}

type treeCatalog struct {
	index       pickercore.TreeIndex
	icons       []*ui.SVG
	reserveIcon bool
	siblings    []treeSiblingPos
}

type treePopupSnap struct {
	*treeCatalog
	visibleIDs []string
	visibleIdx map[string]int
	navigable  []string
	navPos     map[string]int
	firstChild map[string]string
}

func indexTree(nodes []TreeSelectNode) *treeCatalog {
	catalog := new(treeCatalog)
	pickercore.BuildTreeIndex(&catalog.index, nodes, inspectTreeSelectNode, func(_ int, n *TreeSelectNode) {
		catalog.icons = append(catalog.icons, n.Icon)
		catalog.reserveIcon = catalog.reserveIcon || n.Icon != nil
	})
	if n := len(catalog.index.Nodes); n > 0 {
		catalog.siblings = make([]treeSiblingPos, n)
		fillSiblings := func(first int) {
			var count int32
			for i := first; i >= 0; i = catalog.index.Nodes[i].NextSibling {
				count++
				catalog.siblings[i].pos = count
			}
			for i := first; i >= 0; i = catalog.index.Nodes[i].NextSibling {
				catalog.siblings[i].size = count
			}
		}
		fillSiblings(0)
		for i := range n {
			if fc := catalog.index.Nodes[i].FirstChild; fc >= 0 {
				fillSiblings(fc)
			}
		}
	}
	return catalog
}

func (catalog *treeCatalog) visible(isExpanded func(string) bool) *treePopupSnap {
	if catalog == nil {
		return nil
	}
	sn := &treePopupSnap{treeCatalog: catalog, visibleIdx: make(map[string]int), navPos: make(map[string]int), firstChild: make(map[string]string)}
	for i := 0; i < len(sn.index.Nodes); {
		nd := &sn.index.Nodes[i]
		sn.visibleIdx[nd.ID] = len(sn.visibleIDs)
		sn.visibleIDs = append(sn.visibleIDs, nd.ID)
		if !nd.Blocked {
			sn.navPos[nd.ID] = len(sn.navigable)
			sn.navigable = append(sn.navigable, nd.ID)
			if nd.Parent >= 0 {
				parent := sn.index.Nodes[nd.Parent].ID
				if sn.firstChild[parent] == "" {
					sn.firstChild[parent] = nd.ID
				}
			}
		}
		if nd.HasChildren && !isExpanded(nd.ID) {
			i = nd.SubtreeEnd
		} else {
			i++
		}
	}
	return sn
}

func (sn *treePopupSnap) node(id string) (pickercore.IndexedTreeNode, *ui.SVG, int) {
	if sn != nil {
		if i, ok := sn.index.ByID[id]; ok {
			return sn.index.Nodes[i], sn.icons[i], i
		}
	}
	return pickercore.IndexedTreeNode{ID: id, Blocked: true}, nil, -1
}

// resolveFocus resolves the next tree focus target in O(1) when active is
// already visible in navPos, falling back to TreeIndex.ResolveFocus when
// active is hidden, empty, or absent.
func (sn *treePopupSnap) resolveFocus(expanded func(string) bool, active, selected string) (target string, visible bool) {
	if sn == nil || len(sn.navigable) == 0 {
		return "", false
	}
	if active != "" {
		if _, ok := sn.navPos[active]; ok {
			return active, true
		}
	}
	return sn.index.ResolveFocus(expanded, active, selected)
}

func bindTreeRow(row ui.Element, id string, blocked bool, state *TreeSelectState, snap *ui.Memo[*treePopupSnap], rows map[string]ui.Element, active *ui.Signal[string]) *ui.Signal[bool] {
	readers.WatchInt(func() int { nd, _, _ := snap.Get().node(id); return nd.Depth + 1 }, func(level, _ int) { row.Level(level) })
	readers.WatchUint64(func() uint64 {
		sn := snap.Get()
		_, _, i := sn.node(id)
		if sn == nil || i < 0 || i >= len(sn.siblings) {
			return 0
		}
		sp := sn.siblings[i]
		return uint64(uint32(sp.pos))<<32 | uint64(uint32(sp.size))
	}, func(packed, _ uint64) {
		if packed != 0 && row.Valid() {
			row.PositionInSet(int(uint32(packed>>32)), int(uint32(packed)))
		}
	})
	row.Expanded(func() bool { nd, _, _ := snap.Get().node(id); return nd.HasChildren && state.Expanded(id) })
	hovered := ui.NewSignal(false).OwnedWrite()
	if !blocked {
		row.TabStop(active.Peek() == id)
		rows[id] = row
		ui.OnCleanup(func() {
			if rows[id] == row {
				delete(rows, id)
			}
		})
		row.OnFocus(func(on bool) {
			if on {
				active.Set(id)
			}
		})
		row.OnHover(hovered.Set)
	}
	return hovered
}

func mountSingleTreeRow(
	nodeID string,
	state *TreeSelectState,
	popupSnapMemo *ui.Memo[*treePopupSnap],
	single *ui.Signal[string],
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	dirReader ui.Reader[ui.Direction],
	rowEls map[string]ui.Element,
	activeIDSig *ui.Signal[string],
	keyHighlightSig *ui.Signal[bool],
	confirmID func(string),
	toggleExpand func(id string, keepFocus bool),
) {
	readNode := func() (pickercore.IndexedTreeNode, *ui.SVG, bool) {
		sn := popupSnapMemo.Get()
		nd, glyph, _ := sn.node(nodeID)
		return nd, glyph, sn != nil && sn.reserveIcon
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

		hoveredSig := bindTreeRow(row, nodeID, blocked, state, popupSnapMemo, rowEls, activeIDSig)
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
				if allowClick() {
					confirmID(nodeID)
				}
			})
		}
	})
}

func focusTreeUnavailable(
	c *ui.Context,
	alive *bool,
	focusInitialized *bool,
	openSig *ui.Signal[bool],
	openedFromTrigger bool,
	multi bool,
	ro *resolvedSelectOpts,
	dis *pickerDisabled,
	panel, triggerEl ui.Element,
	tagNav *treeMultiTagNav,
) {
	if dis.Peek() {
		return
	}
	tagFocused := func() bool {
		return !ro.hasStatusPeek() && multi && tagNav.region.Valid() && ui.Untrack(tagNav.region.FocusWithin)
	}
	if !openedFromTrigger {
		if panel.Valid() && !tagFocused() {
			panel.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
		}
		return
	}
	if triggerEl.Valid() {
		c.Post(func() {
			if *alive && panel.Valid() && openSig.Peek() && !*focusInitialized && triggerEl.Valid() && !dis.Peek() && !tagFocused() {
				triggerEl.Focus()
			}
		})
	}
}

func focusTreeTagFallback(openedFromTrigger, byKey bool, dis *pickerDisabled, panel, triggerEl ui.Element) {
	if !openedFromTrigger && panel.Valid() {
		panel.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
	} else if triggerEl.Valid() && !dis.Peek() {
		if byKey {
			triggerEl.Focus(ui.FocusOptions{FocusVisible: true})
		} else {
			triggerEl.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
		}
	}
}
