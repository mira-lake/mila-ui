package picker

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func treeMultiTargets(dst []string, n TreeSelectNode, cascade bool) []string {
	if n.Disabled {
		return dst
	}
	if !cascade || len(n.Children) == 0 {
		if n.Selectable {
			return append(dst, n.ID)
		}
		return dst
	}
	for _, child := range n.Children {
		dst = treeMultiTargets(dst, child, true)
	}
	return dst
}

type treeTargetCounts struct {
	total, checked int
	descSelected   int
	selfSelected   bool
}

func (counts treeTargetCounts) state() ui.CheckState {
	if counts.checked == 0 {
		return ui.CheckOff
	}
	if counts.checked == counts.total {
		return ui.CheckOn
	}
	return ui.CheckMixed
}

// treeMultiCounts aggregates selectable targets for each row (cascade leaves
// or independent selectable nodes) and counts selected descendants strictly
// below each branch in a single traversal.
func treeMultiCounts(nodes []TreeSelectNode, selected []string, cascade bool) map[string]treeTargetCounts {
	var selection map[string]bool
	if len(selected) > 0 {
		selection = make(map[string]bool, len(selected))
		for _, id := range selected {
			selection[id] = true
		}
	}
	counts := make(map[string]treeTargetCounts)
	var visit func(TreeSelectNode, bool) treeTargetCounts
	visit = func(n TreeSelectNode, disabled bool) treeTargetCounts {
		blocked := disabled || n.Disabled
		var count treeTargetCounts
		count.selfSelected = selection[n.ID]
		if !blocked {
			if cascade {
				if n.Selectable && len(n.Children) == 0 {
					count.total = 1
					if count.selfSelected {
						count.checked = 1
					}
				}
			} else if n.Selectable {
				count.total = 1
				if count.selfSelected {
					count.checked = 1
				}
			}
		}
		for _, child := range n.Children {
			childCounts := visit(child, blocked)
			if cascade && !blocked {
				count.total += childCounts.total
				count.checked += childCounts.checked
			}
			count.descSelected += childCounts.descSelected
			if childCounts.selfSelected {
				count.descSelected++
			}
		}
		counts[n.ID] = count
		return count
	}
	for _, n := range nodes {
		visit(n, false)
	}
	return counts
}

func treeMultiToggle(selected *[]string, nodes []TreeSelectNode, id string, cascade bool, changed func()) {
	var walk func([]TreeSelectNode, bool)
	walk = func(nodes []TreeSelectNode, disabled bool) {
		for _, n := range nodes {
			blocked := disabled || n.Disabled
			if n.ID == id {
				if blocked {
					return
				}
				targets := treeMultiTargets(nil, n, cascade)
				if len(targets) == 0 {
					return
				}
				*selected = toggleTreeTargets(*selected, targets)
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

func toggleTreeTargets(selected, targets []string) []string {
	if len(targets) == 1 {
		if i := slices.Index(selected, targets[0]); i >= 0 {
			return slices.Delete(selected, i, i+1)
		}
		return append(selected, targets[0])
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

func treeMultiRemove(selected *[]string, id string, changed func()) {
	if i := slices.Index(*selected, id); i >= 0 {
		*selected = slices.Delete(*selected, i, i+1)
		if changed != nil {
			changed()
		}
	}
}

func treeMultiPopupBody(c *ui.Context, selected *[]string, firstLabel string, otherLabels map[string]string, o TreeSelectOptions, room float32, available func() bool, treeBody func()) {
	const regionGap = 6
	const separator = 2*regionGap + theme.BorderWidthBase
	count := len(*selected)
	maxTagHeight := float32(0)
	fitsBoth := false
	if count > 0 {
		maxTagHeight = treeMultiTagHeight(2)
		if count == 1 || maxTagHeight+separator+selectRowMinHeight > room {
			maxTagHeight = treeMultiTagHeight(1)
		}
		fitsBoth = maxTagHeight+separator+selectRowMinHeight <= room
	}
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(regionGap)
	if count > 0 && fitsBoth {
		// Constrain the shared column to room so single-pass flex layout gives
		// the tree viewport exact remaining height based on wrapped chip height.
		col.MaxHeight(room)
	}
	col.Children(func() {
		if count > 0 {
			treeMultiTags(c, selected, firstLabel, otherLabels, o, maxTagHeight, available)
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

func treeMultiTagHeight(rows int) float32 {
	// Size to complete compact chips and their vertical spacing; clipping halfway
	// through a wrapped row makes the following tree appear to paint over chips.
	if rows <= 0 {
		return 0
	}
	return float32(rows*treeMultiChipHeight + (rows-1)*treeMultiTagGap + 2*treeMultiTagPad)
}

func treeMultiTags(c *ui.Context, selected *[]string, firstLabel string, otherLabels map[string]string, o TreeSelectOptions, maxHeight float32, available func() bool) ui.Element {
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
				tag := ui.Row(c).MaxWidthPercent(100).MinWidth(0).Height(treeMultiChipHeight).Gap(2).PaddingStart(8).PaddingEnd(2).Radius(theme.TokensOf(c).Radius.Small).AlignItems(ui.Center)
				styleSelectChip(c, tag).Children(func() {
					ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1).Tooltip(label)
					selectAction(c, i18n.Text(c, "selectRemove", map[string]any{"label": label}), icons.X(), o.Disabled || o.Loading || o.Error != "", SelectMinimal).OnClick(func() {
						if available() {
							treeMultiRemove(selected, id, o.OnChange)
						}
					})
				})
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

func treeMultiHasBranchCheckbox(nodes []TreeSelectNode, counts map[string]treeTargetCounts, disabled bool) bool {
	for _, n := range nodes {
		blocked := disabled || n.Disabled
		if len(n.Children) > 0 {
			if counts[n.ID].total > 0 || blocked {
				return true
			}
			if treeMultiHasBranchCheckbox(n.Children, counts, blocked) {
				return true
			}
		}
	}
	return false
}

func treeMultiRows(c *ui.Context, tree ui.TreeParts, nodes []TreeSelectNode, s *TreeSelectState, counts map[string]treeTargetCounts, disabled, reserveIcon, branchCheckbox bool, depth int, confirm func(string)) {
	tok := theme.TokensOf(c)
	for _, n := range nodes {
		ns := s.node(n.ID)
		blocked := disabled || n.Disabled
		var open *bool
		if len(n.Children) > 0 {
			open = &ns.open
		}
		c.Key(pickerSafeKey("", n.ID))
		row, children := treeRowShell(c, tree, ns, open, blocked, depth)
		count := counts[n.ID]
		check := count.state()
		if blocked && count.selfSelected {
			check = ui.CheckOn
		}
		// Categories remain keyboard navigation stops, but a row with no
		// selection action must not advertise a pointer action with a full fill.
		highlighted := !blocked && (row.FocusVisible() || count.total > 0 && row.Hovered())
		foldedCount := 0
		if open != nil && !*open && count.descSelected > 0 {
			foldedCount = count.descSelected
		}
		choice := SelectOption{ID: n.ID, Label: n.Label, Description: n.Description, Icon: n.Icon, Disabled: blocked}
		var suffix func()
		if foldedCount > 0 {
			suffix = func() {
				badge := ui.Row(c).Height(18).MinWidth(18).Padding(0, 6).Gap(4).Radius(theme.RadiusPill).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
					Background(tok.Selection.Surface).AccessHidden(true)
				if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
					badge.Border(theme.BorderWidthBase, tok.Selection.Border)
				}
				badge.Children(func() {
					dotColor := tok.Selection.Mark
					textColor := tok.Text.Secondary
					if blocked {
						dotColor = tok.Disabled.Icon
						textColor = tok.Disabled.Text
					}
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Background(dotColor).Shrink(0).AccessHidden(true)
					ui.Text(c, strconv.Itoa(foldedCount)).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(textColor).SingleLine().AccessHidden(true)
				})
			}
		}
		showCheck := count.total > 0 || blocked
		selectOptionFaceState(c, row, choice, false, false, false, highlighted, reserveIcon, searchmatch.Query{}, func() {
			if open != nil || branchCheckbox || !showCheck {
				arrow := ui.Box(c).Size(20, 20).Shrink(0).Center().AccessHidden(true)
				if open != nil {
					arrow.OnClick(func() { *open = !*open; ns.handle.Focus(c) })
					if !blocked && arrow.Hovered() {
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
				checkbox.CheckboxState(c, &value, checkbox.Options{Label: n.Label, HideLabel: true, Disabled: blocked, Color: tok.Selection.Mark}).Size(20, selectRowMinHeight).TabStop(false).OnClick(func() {
					if !blocked {
						confirm(n.ID)
						ns.handle.Focus(c)
					}
				})
			} else if branchCheckbox {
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
		row.PaddingStart(12 + min(treeMaxIndent, treeIndent*float32(depth)))
		row.OnClick(func() {
			if !blocked {
				if count.total > 0 {
					confirm(n.ID)
				}
			}
		})
		children(func() {
			treeMultiRows(c, tree, n.Children, s, counts, blocked, reserveIcon, branchCheckbox, depth+1, confirm)
		})
	}
}
