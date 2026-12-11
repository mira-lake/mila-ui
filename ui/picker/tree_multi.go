package picker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treeMultiChipHeight = 24
	treeMultiTagPad     = 4
	treeMultiTagGap     = 4
)

// TreeMultiSelectOptions configures a finite tree multiple picker.
// Cascade aggregates enabled selectable leaves; branch IDs are never added.
// Without Cascade, each explicitly Selectable node is independent.
type TreeMultiSelectOptions struct {
	TreeSelectOptions
	Cascade bool
}

// TreeMultiSelect edits an ordered unique set of caller-owned IDs, retaining
// the popup after every toggle. Keep state per keyed instance and window.
// In Cascade mode branches summarize enabled selectable leaves only; disabled
// branches are excluded. Existing unknown, disabled and branch IDs are preserved
// until explicit removal or clear. Navigation and external updates never notify.
func TreeMultiSelect(c *ui.Context, selected *[]string, state *TreeSelectState, nodes []TreeSelectNode, o TreeMultiSelectOptions) ui.Element {
	if state == nil {
		panic("picker: TreeMultiSelect requires a non-nil *TreeSelectState")
	}
	first := ""
	if len(*selected) > 0 {
		first = (*selected)[0]
	}
	return treeSelect(c, &first, selected, state, nodes, o.TreeSelectOptions, o.Cascade)
}

func treeCheckStateToUI(state pickercore.CheckState) ui.CheckState {
	switch state {
	case pickercore.CheckOn:
		return ui.CheckOn
	case pickercore.CheckMixed:
		return ui.CheckMixed
	default:
		return ui.CheckOff
	}
}

func treeMultiPopupBody(c *ui.Context, selected *[]string, firstLabel string, otherLabels map[string]string, o TreeSelectOptions, room float32, available func() bool, onRemoved func(), treeBody func()) {
	const regionGap = 6
	count := len(*selected)
	maxTagHeight, fitsBoth := pickercore.TreeMultiPopupBudget(count, room, selectRowMinHeight, treeMultiChipHeight, treeMultiTagGap, treeMultiTagPad, regionGap, theme.BorderWidthBase)
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(regionGap)
	if count > 0 && fitsBoth {
		// Constrain the shared column to room so single-pass flex layout gives
		// the tree viewport exact remaining height based on wrapped chip height.
		col.MaxHeight(room)
	}
	col.Children(func() {
		if count > 0 {
			treeMultiTags(c, selected, firstLabel, otherLabels, o, maxTagHeight, available, onRemoved)
			divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
		}
		// Keep room for a complete tree row. In very short windows the outer
		// viewport can scroll the tag strip and tree viewport together.
		c.Key("tree-viewport")
		treeScroll := ui.Scroll(c).FillWidth().MinWidth(0)
		switch {
		case count == 0:
			treeScroll.MaxHeight(max(selectRowMinHeight, room)).Shrink(0)
		case fitsBoth:
			treeScroll.MinHeight(0).Shrink(1)
		default:
			treeScroll.MaxHeight(selectRowMinHeight).Shrink(0)
		}
		treeScroll.Children(treeBody)
	})
}

type treeMultiTagEnv struct {
	selected  *[]string
	onChange  func()
	available func() bool
	onRemoved func()
}

func (e *treeMultiTagEnv) remove(id string) {
	if e.available == nil || !e.available() {
		return
	}
	if updated, removed := pickercore.RemoveID(*e.selected, id); removed {
		*e.selected = updated
		if e.onChange != nil {
			e.onChange()
		}
	}
	if e.onRemoved != nil {
		e.onRemoved()
	}
}

func treeMultiTags(c *ui.Context, selected *[]string, firstLabel string, otherLabels map[string]string, o TreeSelectOptions, maxHeight float32, available func() bool, onRemoved func()) ui.Element {
	env := &treeMultiTagEnv{
		selected:  selected,
		onChange:  o.OnChange,
		available: available,
		onRemoved: onRemoved,
	}
	disabled := o.Disabled || o.Loading || o.Error != ""
	c.Key("selected-tags")
	scroll := ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(maxHeight).Shrink(0)
	scroll.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(treeMultiTagGap).Padding(treeMultiTagPad).AlignItems(ui.Center).Children(func() {
			for i, id := range *selected {
				c.Key(pickerSafeKey("tag:", id))
				label := firstLabel
				if i > 0 {
					label = otherLabels[id]
				}
				tagID := id
				chip := tag.Tag(c, label, tag.Options{
					Borderless:   true,
					Disabled:     disabled,
					ReduceMotion: o.ReduceMotion,
					CloseLabel:   i18n.Text(c, "selectRemove", map[string]any{"label": label}),
					OnClose:      func() { env.remove(tagID) },
				}).Height(treeMultiChipHeight).Tooltip(label)
				styleSelectChip(c, chip)
			}
		})
	})
	return scroll
}

func treeMultiCollapsedCountText(c *ui.Context, count int) string {
	nounKey := "selectionBarItems"
	if count == 1 {
		nounKey = "selectionBarItem"
	}
	return i18n.Text(c, "selectionBarAnnounce", map[string]any{
		"count": count,
		"noun":  i18n.Text(c, nounKey, nil),
	})
}

type treeMultiRowsEnv struct {
	tok            theme.Tokens
	nodes          []TreeSelectNode
	state          *TreeSelectState
	snap           *pickercore.TreeIndex
	icons          []*ui.SVG
	counts         []pickercore.TreeCounts
	reserveIcon    bool
	branchCheckbox bool
	available      func() bool
	confirm        func(string)
	focus          func(*ui.Handle)
}

func (e *treeMultiRowsEnv) toggleExpand(id string) {
	toggleTreeNodeExpand(e.nodes, e.state, id, e.available, e.focus)
}

func (e *treeMultiRowsEnv) clickCheckbox(id string) {
	if e.available != nil && !e.available() {
		return
	}
	info := pickercore.LookupLiveTreeNode(e.nodes, id, inspectTreeSelectNode)
	if !info.Found || info.Blocked {
		return
	}
	e.confirm(id)
	if e.focus != nil {
		e.focus(&e.state.node(id).handle)
	}
}

func (e *treeMultiRowsEnv) clickRow(id string) {
	if e.available != nil && !e.available() {
		return
	}
	info := pickercore.LookupLiveTreeNode(e.nodes, id, inspectTreeSelectNode)
	if !info.Found || info.Blocked {
		return
	}
	e.confirm(id)
}

func (e *treeMultiRowsEnv) renderSiblings(c *ui.Context, tree ui.TreeParts, firstIdx int) {
	tok := e.tok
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
		count := e.counts[flatIdx]
		check := treeCheckStateToUI(count.EffectiveState(n.Blocked))
		// Categories remain keyboard navigation stops, but a row with no
		// selection action must not advertise a pointer action with a full fill.
		highlighted := !n.Blocked && (row.FocusVisible() || count.Total > 0 && row.Hovered())
		foldedCount := 0
		if open != nil && !*open && count.DescSelected > 0 {
			foldedCount = count.DescSelected
		}
		choice := SelectOption{ID: nodeID, Label: n.Label, Description: n.Description, Icon: e.icons[flatIdx], Disabled: n.Blocked}
		var suffix func()
		if foldedCount > 0 {
			suffix = func() {
				badge := ui.Row(c).Height(18).MinWidth(18).Padding(0, 6).Gap(4).Radius(theme.RadiusPill).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
					Background(tok.Selection.Surface).AccessHidden(true)
				if tok.Traits.StrongBorders {
					badge.Border(theme.BorderWidthBase, tok.Selection.Border)
				}
				badge.Children(func() {
					dotColor := tok.Selection.Mark
					textColor := tok.Text.Secondary
					if n.Blocked {
						dotColor = tok.Disabled.Icon
						textColor = tok.Disabled.Text
					}
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Background(dotColor).Shrink(0).AccessHidden(true)
					ui.Text(c, strconv.Itoa(foldedCount)).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(textColor).SingleLine().AccessHidden(true)
				})
			}
		}
		showCheck := count.Total > 0 || n.Blocked
		selectOptionFaceState(c, row, &choice, false, false, false, highlighted, e.reserveIcon, pickercore.Query{}, func() {
			if open != nil || e.branchCheckbox || !showCheck {
				arrow := ui.Box(c).Size(20, 20).Shrink(0).Center().AccessHidden(true)
				if open != nil {
					arrow.OnClick(func() { e.toggleExpand(nodeID) })
					if !n.Blocked && arrow.Hovered() {
						arrow.Background(tok.Surface.Hover).Radius(tok.Radius.Small)
					}
					glyph := icons.ChevronRight()
					if c.Direction() == ui.RightToLeft {
						glyph = icons.ChevronLeft()
					}
					if *open {
						glyph = icons.ChevronDown()
					}
					arrow.Children(func() { ui.Icon(c, glyph).Size(14, 14).AccessHidden(true) })
				}
			}
			if showCheck {
				value := check
				checkbox.CheckboxState(c, &value, checkbox.Options{Label: n.Label, HideLabel: true, Disabled: n.Blocked, Color: tok.Selection.Mark}).Size(20, selectRowMinHeight).TabStop(false).OnClick(func() {
					e.clickCheckbox(nodeID)
				})
			} else if e.branchCheckbox {
				ui.Box(c).Size(20, 20).Shrink(0).AccessHidden(true)
			}
		}, suffix)
		if foldedCount > 0 {
			desc := treeMultiCollapsedCountText(c, foldedCount)
			if n.Description != "" {
				desc = n.Description + " · " + desc
			}
			row.Description(desc)
		}
		row.Padding(0, 12).Checked(check == ui.CheckOn)
		if check == ui.CheckMixed {
			row.Mixed()
		}
		row.PaddingStart(pickercore.TreeRowIndent(n.Depth, 12, treeIndent, treeMaxIndent))
		row.OnClick(func() { e.clickRow(nodeID) })
		children(func() {
			if n.FirstChild >= 0 {
				e.renderSiblings(c, tree, n.FirstChild)
			}
		})
	}
}
