package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treePopupEdge = 4
	treePopupGap  = 5
	treeIndent    = 16
	treeMaxIndent = 64
)

// TreeSelectNode is a caller-owned local choice with a stable, nonempty ID,
// unique across the whole tree. Labels may repeat. Selectable explicitly allows
// confirmation, including on branches; its zero value makes a category only.
// Disabled makes this node and its descendants unavailable. Children is finite
// local data, with no loading or file-system semantics.
type TreeSelectNode struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	Selectable, Disabled   bool
	Children               []TreeSelectNode
}

// TreeSelectOptions styles a tree picker using the ordinary Select frame and
// popup. MissingLabels supplies names for IDs temporarily absent from the tree data.
// OnChange reports changed values from confirmation or explicit clear only.
// Disabled, Loading and Error prevent confirmation without discarding the value.
// ReduceMotion disables loading indicator motion in addition to system settings.
type TreeSelectOptions struct {
	OnChange                              func()
	Label, Placeholder                    string
	Clearable, Disabled, Invalid, Loading bool
	ReduceMotion                          bool
	Error                                 string
	MissingLabels                         map[string]string
}

// TreeSelectState retains expansion, popup visibility and native focus identity.
// Keep one zero-value-ready state per keyed instance and window, outside the
// view. The selected ID and tree data remain separately owned by the caller.
type TreeSelectState struct {
	open         bool
	active       string
	hadTreeFocus bool
	refocusTree  bool
	shown        bool
	popup        ui.Handle
	nodes        map[string]*treeSelectNodeState
	// Popup-only scratch released whenever the popup closes or unmounts so
	// closed tree pickers never retain host catalog strings or icons.
	index       pickercore.TreeIndex
	icons       []*ui.SVG
	otherLabels map[string]string
}

type treeSelectNodeState struct {
	open   bool
	handle ui.Handle
}

func (n *treeSelectNodeState) bind(c *ui.Context, row ui.Element) ui.Element {
	if n.handle == (ui.Handle{}) {
		n.handle = handlepool.For(c).Take()
	}
	return row.Bind(&n.handle)
}

func (s *TreeSelectState) node(id string) *treeSelectNodeState {
	if s.nodes == nil {
		s.nodes = make(map[string]*treeSelectNodeState)
	}
	if s.nodes[id] == nil {
		s.nodes[id] = &treeSelectNodeState{}
	}
	return s.nodes[id]
}

// Expanded reports retained branch expansion, even while the popup is closed.
func (s *TreeSelectState) Expanded(id string) bool {
	n := s.nodes[id]
	return n != nil && n.open
}

// SetExpanded changes branch expansion without changing the selected ID. When
// a focused descendant becomes hidden, focus returns to the visible ancestor.
func (s *TreeSelectState) SetExpanded(id string, expanded bool) {
	if !expanded {
		if n := s.nodes[id]; n != nil {
			n.open = false
			if n.handle == (ui.Handle{}) {
				delete(s.nodes, id)
			}
		}
		return
	}
	s.node(id).open = true
}

func (s *TreeSelectState) releaseCatalog() {
	s.index.Reset()
	if s.icons != nil {
		clear(s.icons)
		s.icons = nil
	}
	if s.otherLabels != nil {
		clear(s.otherLabels)
		s.otherLabels = nil
	}
}

func (s *TreeSelectState) retire(pool *handlepool.Pool) {
	s.open, s.shown, s.hadTreeFocus = false, false, false
	s.active = ""
	pool.Put(s.popup)
	s.popup = ui.Handle{}
	for id, node := range s.nodes {
		pool.Put(node.handle)
		node.handle = ui.Handle{}
		if !node.open {
			delete(s.nodes, id)
		}
	}
	s.releaseCatalog()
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

// TreeSelect edits one caller-owned ID using a native TreeBase in an overlay popover.
// Empty ID means unselected; unknown or folded selections are retained. Key the
// instance before construction. Arrows navigate/expand without selecting; Enter,
// Space or a selectable row confirms. Disclosure arrows never confirm. Escape,
// Tab away and outside presses dismiss without changing the value.
func TreeSelect(c *ui.Context, selected *string, state *TreeSelectState, nodes []TreeSelectNode, o TreeSelectOptions) ui.Element {
	if state == nil {
		panic("picker: TreeSelect requires a non-nil *TreeSelectState")
	}
	return treeSelect(c, selected, nil, state, nodes, o, false)
}

func treeSelect(c *ui.Context, selected *string, multiple *[]string, state *TreeSelectState, nodes []TreeSelectNode, o TreeSelectOptions, cascade bool) ui.Element {
	options := SelectOptions{OnChange: o.OnChange, Label: o.Label, Placeholder: o.Placeholder,
		Clearable: o.Clearable, Disabled: o.Disabled, Invalid: o.Invalid, Loading: o.Loading,
		ReduceMotion: o.ReduceMotion, Error: o.Error, MissingLabels: o.MissingLabels}
	frame := selectFrame(c, options)
	pool := handlepool.For(c)
	mount.Bind(c, frame, "tree-owner", state, func(s *TreeSelectState) { s.retire(pool) })
	var available func() bool
	if state.open {
		available = overlay.WatchAnchor(c, frame, &state.open, func() {
			releasePopupFocus(c, state.popup.FocusWithin(c) || frame.FocusWithin())
		})
	}
	showStatus := o.Loading || o.Error != ""
	var otherLabels map[string]string
	var label string
	var glyph *ui.SVG
	reserveIcon := false
	if state.open {
		clear(state.icons)
		state.icons = state.icons[:0]
		pickercore.BuildTreeIndex(&state.index, nodes, inspectTreeSelectNode, func(_ int, n *TreeSelectNode) {
			state.icons = append(state.icons, n.Icon)
			if n.Icon != nil {
				reserveIcon = true
			}
		})
		if multiple != nil && len(*multiple) > 1 && !showStatus {
			state.otherLabels = state.index.FillTagLabels((*multiple)[1:], o.MissingLabels, state.otherLabels)
			otherLabels = state.otherLabels
		} else if state.otherLabels != nil {
			clear(state.otherLabels)
			state.otherLabels = nil
		}
		var flatIdx int
		label, flatIdx = state.index.FindLabel(*selected, o.MissingLabels)
		if flatIdx >= 0 && flatIdx < len(state.icons) {
			glyph = state.icons[flatIdx]
		}
	} else {
		state.releaseCatalog()
		var found *TreeSelectNode
		label, found = pickercore.FindRawTreeLabel(nodes, *selected, o.MissingLabels, inspectTreeSelectNode)
		if found != nil {
			glyph = found.Icon
		}
	}
	firstLabel := label
	overflowBadge := ""
	if multiple != nil {
		label, overflowBadge = pickercore.TreeSummaryLabel(firstLabel, len(*multiple))
	}
	wasOpen := state.shown
	hasChip := multiple != nil && len(*multiple) > 0
	var trigger ui.Element
	frame.Children(func() {
		c.Key("trigger")
		// The dropdown trigger owns the tree popup and its composed value face.
		trigger = ui.ButtonBase(c).Role(ui.RolePopUpButton).HasPopup(ui.PopupTree).
			Expanded(state.open).Label(o.Label).Value(label).Disabled(o.Disabled).
			Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false).
			MinWidth(0).Grow(1).Height(button.Medium.Height() - 2).AlignItems(ui.Center)
		if hasChip {
			trigger.Padding(3, 0).PaddingStart(4).PaddingEnd(2)
		} else {
			trigger.Padding(0, 12).Gap(8)
		}
		trigger.OnClick(func() { state.open = !state.open; trigger.Focus() })
		trigger.OnShortcut(0, ui.KeyDown, func() { state.open = true })
		trigger.OnShortcut(0, ui.KeyUp, func() { state.open = true })
		buildValueContent := func() {
			if glyph != nil {
				ui.Icon(c, glyph).Size(16, 16).Shrink(0).AccessHidden(true)
			}
			text := label
			if multiple != nil {
				text = firstLabel
			}
			if *selected == "" {
				text = selectPlaceholder(c, options)
			}
			value := ui.Text(c, text).Grow(1).MinWidth(0).SingleLine().AccessHidden(true)
			if *selected == "" {
				value.TextColor(theme.TokensOf(c).Text.Muted)
			}
			if overflowBadge != "" {
				ui.Text(c, overflowBadge).FontFeatures("tnum").TextColor(theme.TokensOf(c).Text.Secondary).Shrink(0).AccessHidden(true)
			}
		}
		trigger.Children(func() {
			if hasChip {
				c.Key("value-chip")
				chip := ui.Row(c).MinWidth(0).Grow(1).Height(26).Padding(0, 8).Gap(8).AlignItems(ui.Center).Radius(theme.TokensOf(c).Radius.Small)
				styleSelectChip(c, chip).Children(buildValueContent)
			} else {
				buildValueContent()
			}
		})
		var ids []string
		if *selected != "" {
			ids = []string{*selected}
		}
		selectClear(c, frame, options, ids, func() {
			*selected = ""
			if multiple != nil {
				*multiple, _ = pickercore.ClearIDs(*multiple)
			}
			state.open = false
			trigger.Focus()
		})
		c.Key("disclose")
		selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(state.open), o.Disabled, options.Variant).TabStop(false).
			OnClick(func() { state.open = !state.open; trigger.Focus() })
	})
	// Native focus is committed independently of construction order. Reconcile
	// hidden descendants before building the tree, without touching selection.
	panelFocused := state.popup.FocusWithin(c)
	rowFocused := false
	for id, n := range state.nodes {
		panelFocused = panelFocused || n.handle.FocusWithin(c)
		if n.handle.Focused(c) {
			rowFocused = true
			state.active = id
		}
	}
	var target string
	var visible bool
	if state.open {
		target, visible = state.index.ResolveFocus(state.Expanded, state.active, *selected)
	}
	// Resolve Tab/blur before constructing the overlay so a closed popup
	// cannot linger until a later native frame. Do not reclaim the new focus.
	dismissal := pickercore.EvaluateTreeDismissal(pickercore.TreeDismissalInput{
		Open:         state.open,
		WasOpen:      wasOpen,
		ShowStatus:   showStatus,
		Target:       target,
		FrameFocused: frame.FocusWithin(),
		FramePressed: frame.PressedInside(),
		PanelFocused: panelFocused,
		RowFocused:   rowFocused,
		HadTreeFocus: state.hadTreeFocus,
		RefocusTree:  state.refocusTree,
	})
	state.open = dismissal.NextOpen
	// When host data replaces the focused tree with status or no rows, keep
	// the popup readable and return its vanished row's focus to the trigger.
	toTrigger := dismissal.FocusTrigger
	if toTrigger {
		trigger.Focus()
	}
	confirm := func(id string) {
		if available == nil || !available() || showStatus {
			return
		}
		if multiple != nil {
			if updated, changed := pickercore.ToggleLiveTree(nodes, *multiple, id, cascade, inspectTreeSelectNode); changed {
				*multiple = updated
				selectChanged(options)
			}
			return
		}
		info := pickercore.LookupLiveTreeNode(nodes, id, inspectTreeSelectNode)
		if !info.Found || info.Blocked || !info.Selectable {
			return
		}
		state.open = false
		trigger.Focus()
		if *selected != id {
			*selected = id
			selectChanged(options)
		}
	}
	var panel ui.Element
	if state.open && available != nil {
		if state.popup == (ui.Handle{}) {
			state.popup = pool.Take()
		}
		type treeOverlayOwner struct {
			state *TreeSelectState
			key   string
		}
		ov := ui.Local(frame, "tree-overlay-owner", func() treeOverlayOwner { return treeOverlayOwner{} })
		if ov.state != state || ov.key == "" {
			ov.state = state
			ov.key = nextPickerKey("tree-select-overlay-")
		}
		width, height := c.Size()
		anchor := trigger.Bounds()
		room := pickercore.TreePopupRoom(height, anchor.Y, anchor.H, treePopupEdge, treePopupGap, selectPopupPadding, selectPopupBorder, selectPopupMaxHeight)
		overlay.Owner(c, ov.key).Children(func() {
			panel = ui.Box(c).Bind(&state.popup).Role(ui.RolePopup).OnClick(func() {})
			panel.Children(func() {
				selectPopupViewport(c, panel, frame, options, width, room, func() {
					if selectStatus(c, options) {
						return
					}
					treeBody := func() {
						c.Key("tree")
						tree := ui.TreeBase(c)
						trigger.Controls(tree.Root)
						tree.Root.Label(o.Label).Multiselectable(multiple != nil).FillWidth().MinWidth(0).Padding(2, 4, 6, 4).Children(func() {
							if len(state.index.Nodes) == 0 {
								return
							}
							if multiple == nil {
								env := &treeRowsEnv{
									nodes:       nodes,
									state:       state,
									snap:        &state.index,
									icons:       state.icons,
									selected:    *selected,
									reserveIcon: reserveIcon,
									available:   available,
									confirm:     confirm,
									focus:       func(h *ui.Handle) { h.Focus(c) },
								}
								env.renderSiblings(c, tree, 0)
							} else {
								counts := state.index.ComputeCounts(*multiple, cascade)
								branchCheckbox := state.index.HasBranchCheckbox(counts)
								env := &treeMultiRowsEnv{
									tok:            theme.TokensOf(c),
									nodes:          nodes,
									state:          state,
									snap:           &state.index,
									icons:          state.icons,
									counts:         counts,
									reserveIcon:    reserveIcon,
									branchCheckbox: branchCheckbox,
									available:      available,
									confirm:        confirm,
									focus:          func(h *ui.Handle) { h.Focus(c) },
								}
								env.renderSiblings(c, tree, 0)
							}
						})
						if len(state.index.Nodes) == 0 {
							ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(theme.TokensOf(c).Text.Muted)
						}
					}
					if multiple == nil {
						treeBody()
					} else {
						treeMultiPopupBody(c, multiple, firstLabel, otherLabels, o, room, available, func() {
							state.refocusTree = true
						}, treeBody)
					}
				})
			})
			// Tab order follows AttachTo's anchor. Keep the native anchor on the
			// focusable trigger, while accounting for the shared frame's 1-DIP
			// border so the popup still aligns with the complete field.
			panel.AttachTo(trigger, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(treePopupGap, 0, 0).AttachEdgeMargin(treePopupEdge)
			offset := float32(-1)
			if c.Direction() == ui.RightToLeft {
				offset = 1
			}
			panel.Left(offset)
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				if available() {
					trigger.Focus()
				}
				state.open = false
			} else if panel.PressedOutside() && frame.PressedOutside() {
				// The frame's clear/disclosure buttons belong to this field too.
				// Dismissing on their pointer-down would reopen on pointer-up.
				state.open = false
			}
		})
	}
	var requestedID string
	if pickercore.ShouldFocusTreeTarget(state.open, showStatus, target, wasOpen, visible, trigger.Focused(), state.refocusTree) {
		handle := &state.node(target).handle
		if *handle == (ui.Handle{}) {
			*handle = pool.Take()
		}
		handle.Focus(c)
		requestedID = target
		c.Resolve(*handle).ScrollIntoView()
		state.active = target
	}
	state.refocusTree = false
	for id, n := range state.nodes {
		if id != requestedID && n.handle != (ui.Handle{}) && !c.Resolve(n.handle).Valid() {
			pool.Put(n.handle)
			n.handle = ui.Handle{}
		}
		if !n.open && n.handle == (ui.Handle{}) {
			delete(state.nodes, id)
		}
	}
	if !state.open {
		state.releaseCatalog()
	}
	state.hadTreeFocus = state.open && !toTrigger && panel.Valid() && panel.FocusWithin()
	state.shown = state.open
	trigger.Expanded(state.open)
	selectFrameState(c, frame, options, state.open)
	return frame
}

type treeRowsEnv struct {
	nodes       []TreeSelectNode
	state       *TreeSelectState
	snap        *pickercore.TreeIndex
	icons       []*ui.SVG
	selected    string
	reserveIcon bool
	available   func() bool
	confirm     func(string)
	focus       func(*ui.Handle)
}

func toggleTreeNodeExpand(nodes []TreeSelectNode, state *TreeSelectState, id string, available func() bool, focus func(*ui.Handle)) {
	if available != nil && !available() {
		return
	}
	info := pickercore.LookupLiveTreeNode(nodes, id, inspectTreeSelectNode)
	if !info.Found || info.Blocked || !info.HasChildren {
		return
	}
	ns := state.node(id)
	ns.open = !ns.open
	if focus != nil {
		focus(&ns.handle)
	}
}

func (e *treeRowsEnv) toggleExpand(id string) {
	toggleTreeNodeExpand(e.nodes, e.state, id, e.available, e.focus)
}

func (e *treeRowsEnv) clickRow(id string) {
	if e.available != nil && !e.available() {
		return
	}
	info := pickercore.LookupLiveTreeNode(e.nodes, id, inspectTreeSelectNode)
	if !info.Found || info.Blocked {
		return
	}
	if info.Selectable {
		e.confirm(id)
	} else if info.HasChildren {
		ns := e.state.node(id)
		ns.open = !ns.open
	}
}

func (e *treeRowsEnv) renderSiblings(c *ui.Context, tree ui.TreeParts, firstIdx int) {
	for flatIdx := firstIdx; flatIdx >= 0; flatIdx = e.snap.Nodes[flatIdx].NextSibling {
		n := &e.snap.Nodes[flatIdx]
		ns := e.state.node(n.ID)
		var open *bool
		if n.HasChildren {
			open = &ns.open
		}
		nodeID := n.ID
		c.Key(pickerSafeKey("", nodeID))
		row, children := treeRowShell(c, tree, ns, open, n.Blocked, n.Depth)
		choice := SelectOption{ID: nodeID, Label: n.Label, Description: n.Description, Icon: e.icons[flatIdx], Disabled: n.Blocked}
		selectOptionFaceState(c, row, &choice, e.selected == nodeID, false, false, row.Hovered() || row.FocusVisible(), e.reserveIcon, pickercore.Query{}, func() {
			arrow := ui.Box(c).Size(20, 20).Shrink(0).Center().AccessHidden(true)
			if open != nil {
				arrow.OnClick(func() { e.toggleExpand(nodeID) })
				glyph := icons.ChevronRight()
				if c.Direction() == ui.RightToLeft {
					glyph = icons.ChevronLeft()
				}
				if *open {
					glyph = icons.ChevronDown()
				}
				arrow.Children(func() { ui.Icon(c, glyph).Size(14, 14).AccessHidden(true) })
			}
		}, nil)
		row.PaddingStart(pickercore.TreeRowIndent(n.Depth, 12, treeIndent, treeMaxIndent)).AccessSelected(e.selected == nodeID)
		row.OnClick(func() { e.clickRow(nodeID) })
		children(func() {
			if n.FirstChild >= 0 {
				e.renderSiblings(c, tree, n.FirstChild)
			}
		})
	}
}

func treeRowShell(c *ui.Context, tree ui.TreeParts, ns *treeSelectNodeState, open *bool, blocked bool, depth int) (ui.Element, func(func())) {
	var row ui.Element
	var children func(func())
	if blocked {
		// TreeBase's navigation includes every Item, even disabled ones.
		// Unavailable subtrees remain readable but are not navigation stops.
		row = ui.Row(c).Role(ui.RoleTreeItem).Level(depth + 1)
		if open != nil {
			row.Expanded(*open)
		}
		children = func(fn func()) {
			if open != nil && *open {
				ui.Column(c).FillWidth().Children(fn)
			}
		}
	} else {
		part := tree.Item(open)
		row = ns.bind(c, part.Row)
		children = func(fn func()) { part.Group(fn) }
	}
	return row, children
}
