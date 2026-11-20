package picker

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	first := ""
	if len(*selected) > 0 {
		first = (*selected)[0]
	}
	return treeSelect(c, &first, selected, state, nodes, o.TreeSelectOptions, o.Cascade)
}

func treeMultiTargets(n TreeSelectNode, cascade, disabled bool) []string {
	if disabled || n.Disabled {
		return nil
	}
	if !cascade || len(n.Children) == 0 {
		if n.Selectable {
			return []string{n.ID}
		}
		return nil
	}
	var ids []string
	for _, child := range n.Children {
		ids = append(ids, treeMultiTargets(child, true, false)...)
	}
	return ids
}

func treeMultiCheck(selected, targets []string) ui.CheckState {
	count := 0
	for _, id := range targets {
		if slices.Contains(selected, id) {
			count++
		}
	}
	if count == 0 {
		return ui.CheckOff
	}
	if count == len(targets) {
		return ui.CheckOn
	}
	return ui.CheckMixed
}

func treeMultiToggle(selected *[]string, nodes []TreeSelectNode, id string, cascade bool, changed func()) {
	var walk func([]TreeSelectNode, bool)
	walk = func(nodes []TreeSelectNode, disabled bool) {
		for _, n := range nodes {
			blocked := disabled || n.Disabled
			if n.ID == id {
				targets := treeMultiTargets(n, cascade, blocked)
				if len(targets) == 0 {
					return
				}
				remove := treeMultiCheck(*selected, targets) == ui.CheckOn
				for _, target := range targets {
					i := slices.Index(*selected, target)
					if remove && i >= 0 {
						*selected = slices.Delete(*selected, i, i+1)
					}
					if !remove && i < 0 {
						*selected = append(*selected, target)
					}
				}
				if changed != nil {
					changed()
				}
				return
			}
			walk(n.Children, blocked)
		}
	}
	walk(nodes, false)
}

func treeMultiRemove(selected *[]string, id string, changed func()) {
	if i := slices.Index(*selected, id); i >= 0 {
		*selected = slices.Delete(*selected, i, i+1)
		if changed != nil {
			changed()
		}
	}
}

func treeMultiPopupBody(c *ui.Context, selected *[]string, nodes []TreeSelectNode, o TreeSelectOptions, room float32, treeBody func()) {
	const regionGap, dividerHeight = 6, 1
	const separator = 2*regionGap + dividerHeight
	ui.Column(c).FillWidth().MinWidth(0).Gap(regionGap).Children(func() {
		treeRoom := room
		if count := len(*selected); count > 0 {
			tagHeight := treeMultiTagHeight(min(count, 2))
			if tagHeight+separator+selectRowMinHeight > room {
				tagHeight = treeMultiTagHeight(1)
			}
			treeMultiTags(c, selected, nodes, o, tagHeight)
			treeRoom -= tagHeight + separator
			ui.Box(c).FillWidth().Height(dividerHeight).Shrink(0).Background(c.Theme().Border).AccessHidden(true)
		}
		// Keep room for a complete tree row. In very short windows the outer
		// viewport can scroll the tag strip and tree viewport together.
		c.Key("tree-viewport")
		ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(max(selectRowMinHeight, treeRoom)).Shrink(0).Children(treeBody)
	})
}

func treeMultiTagHeight(rows int) float32 {
	// Size to complete 28-DIP tags and their spacing; clipping halfway through
	// the next tag makes the following tree appear to paint over the selection.
	return float32(rows*32 + 4)
}

func treeMultiTags(c *ui.Context, selected *[]string, nodes []TreeSelectNode, o TreeSelectOptions, height float32) {
	c.Key("selected-tags")
	ui.Scroll(c).FillWidth().MinWidth(0).Height(height).Shrink(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Padding(4).Children(func() {
			for _, id := range *selected {
				c.Key("tag:" + id)
				label, _ := treeSelectLabel(id, nodes, o.MissingLabels)
				tag := ui.Row(c).FillWidth().MinWidth(0).Radius(4).AlignItems(ui.Center).PaddingStart(8)
				styleSelectChip(c, tag).Children(func() {
					ui.Text(c, label).SingleLine().MinWidth(0).Grow(1).Tooltip(label)
					selectAction(c, i18n.Text(c, "selectRemove", map[string]any{"label": label}), icons.X(), o.Disabled || o.Loading || o.Error != "", SelectDefault).OnClick(func() { treeMultiRemove(selected, id, o.OnChange) })
				})
			}
		})
	})
}

func treeMultiRows(c *ui.Context, tree ui.TreeParts, nodes []TreeSelectNode, s *TreeSelectState, selected []string, cascade, disabled bool, depth int, confirm func(string)) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	for _, n := range nodes {
		ns := s.node(n.ID)
		blocked := disabled || n.Disabled
		var open *bool
		if len(n.Children) > 0 {
			open = &ns.open
		}
		c.Key(n.ID)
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
			row = part.Row.Bind(&ns.handle)
			children = func(fn func()) { part.Group(fn) }
		}
		targets := treeMultiTargets(n, cascade, blocked)
		check := treeMultiCheck(selected, targets)
		if blocked && slices.Contains(selected, n.ID) {
			check = ui.CheckOn
		}
		// Categories remain keyboard navigation stops, but a row with no
		// selection action must not advertise a pointer action with a full fill.
		highlighted := !blocked && (row.FocusVisible() || len(targets) > 0 && row.Hovered())
		choice := SelectOption{ID: n.ID, Label: n.Label, Description: n.Description, Icon: n.Icon, Disabled: blocked}
		selectOptionFacePrefix(c, row, choice, false, false, func() {
			arrow := ui.Box(c).Size(20, 20).Shrink(0).Center().AccessHidden(true)
			if open != nil {
				arrow.OnClick(func() { *open = !*open; ns.handle.Focus(c) })
				if !blocked && arrow.Hovered() {
					if black {
						selectOutline(arrow, t.TextMuted, 4)
					} else {
						arrow.Background(t.SurfaceHover).Radius(4)
					}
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
			if len(targets) > 0 || blocked {
				value := check
				color := ui.Color{}
				if black {
					color = t.TextMuted
				} else if highlighted {
					color = t.AccentText
				}
				checkbox.CheckboxState(c, &value, checkbox.CheckboxOptions{Label: n.Label, HideLabel: true, Disabled: blocked, Color: color}).TabStop(false).OnClick(func() {
					if !blocked {
						confirm(n.ID)
						ns.handle.Focus(c)
					}
				})
			}
		})
		row.Padding(0, 12).Checked(check == ui.CheckOn)
		if check == ui.CheckMixed {
			row.Mixed()
		}
		row.PaddingStart(12 + min(treeMaxIndent, treeIndent*float32(depth)))
		if highlighted {
			selectAccentHighlight(t, row)
		}
		row.OnClick(func() {
			if !blocked {
				if len(targets) > 0 {
					confirm(n.ID)
				}
			}
		})
		children(func() { treeMultiRows(c, tree, n.Children, s, selected, cascade, blocked, depth+1, confirm) })
	}
}
