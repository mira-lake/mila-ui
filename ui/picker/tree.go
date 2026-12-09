package picker

import (
	"cmp"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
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
func (s *TreeSelectState) SetExpanded(id string, expanded bool) { s.node(id).open = expanded }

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
	if state.open {
		if multiple != nil && len(*multiple) > 1 && !showStatus {
			otherLabels = make(map[string]string, len(*multiple)-1)
			for _, id := range (*multiple)[1:] {
				otherLabels[id] = cmp.Or(o.MissingLabels[id], id)
			}
		}
		nodes, _ = uniqueTreeNodes(nodes, make(map[string]bool), otherLabels)
	}
	label, glyph := treeSelectLabel(*selected, nodes, o.MissingLabels)
	firstLabel := label
	if multiple != nil && len(*multiple) > 1 {
		label += " +" + fmt.Sprint(len(*multiple)-1)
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
			if multiple != nil && len(*multiple) > 1 {
				ui.Text(c, "+"+fmt.Sprint(len(*multiple)-1)).FontFeatures("tnum").TextColor(theme.TokensOf(c).Text.Secondary).Shrink(0).AccessHidden(true)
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
				*multiple = nil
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
		target, visible = treeSelectFocus(nodes, state, state.active, *selected)
	}
	// Resolve Tab/blur before constructing the overlay so a closed popup
	// cannot linger until a later native frame. Do not reclaim the new focus.
	unavailable := target == "" || showStatus
	leavingTree := state.hadTreeFocus && !panelFocused && !frame.PressedInside() && !state.refocusTree
	if state.open && wasOpen && (leavingTree || unavailable && !frame.FocusWithin() && !panelFocused && !state.refocusTree) {
		state.open = false
	}
	// When host data replaces the focused tree with status or no rows, keep
	// the popup readable and return its vanished row's focus to the trigger.
	toTrigger := state.open && (unavailable && (rowFocused || state.refocusTree) || showStatus && panelFocused)
	if toTrigger {
		trigger.Focus()
	}
	confirm := func(id string) {
		if available == nil || !available() || showStatus {
			return
		}
		if multiple != nil {
			treeMultiToggle(multiple, nodes, id, cascade, o.OnChange)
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
		// Reserve the window edge, anchor gap and panel padding/border.
		const inset = treePopupEdge + treePopupGap + 2*(selectPopupPadding+selectPopupBorder)
		room := max(1, min(selectPopupMaxHeight, max(anchor.Y, height-anchor.Y-anchor.H)-inset))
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
						reserveIcon := hasAnyTreeIcon(nodes)
						tree.Root.Label(o.Label).Multiselectable(multiple != nil).FillWidth().MinWidth(0).Padding(2, 4, 6, 4).Children(func() {
							if multiple == nil {
								treeSelectRows(c, tree, nodes, state, *selected, false, reserveIcon, 0, confirm)
							} else {
								counts := treeMultiCounts(nodes, *multiple, cascade)
								branchCheckbox := treeMultiHasBranchCheckbox(nodes, counts, false)
								treeMultiRows(c, tree, nodes, state, counts, false, reserveIcon, branchCheckbox, 0, confirm)
							}
						})
						if len(nodes) == 0 {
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
	if state.open && !o.Loading && o.Error == "" && target != "" && (!wasOpen || !visible || trigger.Focused() || state.refocusTree) {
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
	state.hadTreeFocus = state.open && !toTrigger && panel.Valid() && panel.FocusWithin()
	state.shown = state.open
	trigger.Expanded(state.open)
	selectFrameState(c, frame, options, state.open)
	return frame
}

// uniqueTreeNodes keeps the first occurrence of an ID in preorder. An
// ambiguous parent and its descendants cannot form an addressable branch.
// Requested tag labels start with their fallback and are filled by kept nodes.
func uniqueTreeNodes(nodes []TreeSelectNode, seen map[string]bool, tagLabels map[string]string) ([]TreeSelectNode, bool) {
	var unique []TreeSelectNode
	for i, node := range nodes {
		keep := node.ID != "" && !seen[node.ID]
		changed := !keep
		if keep {
			seen[node.ID] = true
			if tagLabels != nil {
				if _, requested := tagLabels[node.ID]; requested {
					tagLabels[node.ID] = node.Label
				}
			}
			node.Children, changed = uniqueTreeNodes(node.Children, seen, tagLabels)
		}
		if changed && unique == nil {
			unique = append(make([]TreeSelectNode, 0, len(nodes)), nodes[:i]...)
		}
		if keep && unique != nil {
			unique = append(unique, node)
		}
	}
	if unique != nil {
		return unique, true
	}
	return nodes, false
}

func treeSelectLabel(id string, nodes []TreeSelectNode, missing map[string]string) (string, *ui.SVG) {
	var find func([]TreeSelectNode) *TreeSelectNode
	find = func(nodes []TreeSelectNode) *TreeSelectNode {
		for i := range nodes {
			if nodes[i].ID == id {
				return &nodes[i]
			}
			if n := find(nodes[i].Children); n != nil {
				return n
			}
		}
		return nil
	}
	if n := find(nodes); n != nil {
		return n.Label, n.Icon
	}
	return cmp.Or(missing[id], id), nil
}

// treeSelectFocus prefers the active visible node, its folded ancestor, then
// the visible selected node and finally the first available node.
func treeSelectFocus(nodes []TreeSelectNode, s *TreeSelectState, active, selected string) (string, bool) {
	first, chosen, target := "", "", ""
	visible := false
	var walk func([]TreeSelectNode, string, bool)
	walk = func(nodes []TreeSelectNode, ancestor string, disabled bool) {
		for _, n := range nodes {
			blocked := disabled || n.Disabled
			isVisible := ancestor == "" && !blocked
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
				if !blocked {
					target = n.ID
					if ancestor != "" {
						target = ancestor
					}
				}
			}
			next := ancestor
			if next == "" && !s.Expanded(n.ID) {
				next = n.ID
			}
			walk(n.Children, next, blocked)
		}
	}
	walk(nodes, "", false)
	if target != "" {
		return target, visible
	}
	if chosen != "" {
		return chosen, false
	}
	return first, false
}

func treeSelectRows(c *ui.Context, tree ui.TreeParts, nodes []TreeSelectNode, s *TreeSelectState, selected string, disabled, reserveIcon bool, depth int, confirm func(string)) {
	for _, n := range nodes {
		ns := s.node(n.ID)
		blocked := disabled || n.Disabled
		var open *bool
		if len(n.Children) > 0 {
			open = &ns.open
		}
		c.Key(pickerSafeKey("", n.ID))
		row, children := treeRowShell(c, tree, ns, open, blocked, depth)
		choice := SelectOption{ID: n.ID, Label: n.Label, Description: n.Description, Icon: n.Icon, Disabled: blocked}
		selectOptionFaceState(c, row, choice, selected == n.ID, false, false, row.Hovered() || row.FocusVisible(), reserveIcon, searchmatch.Query{}, func() {
			arrow := ui.Box(c).Size(20, 20).Shrink(0).Center().AccessHidden(true)
			if open != nil {
				arrow.OnClick(func() { *open = !*open; ns.handle.Focus(c) })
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
		row.PaddingStart(12 + min(treeMaxIndent, treeIndent*float32(depth))).AccessSelected(selected == n.ID)
		row.OnClick(func() {
			if !blocked {
				if n.Selectable {
					confirm(n.ID)
				} else if open != nil {
					*open = !*open
				}
			}
		})
		children(func() { treeSelectRows(c, tree, n.Children, s, selected, blocked, reserveIcon, depth+1, confirm) })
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
