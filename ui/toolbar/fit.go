package toolbar

import (
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolbarItemGap      float32 = 4
	toolbarDividerSpace float32 = 5 // 1 DIP line + 2 DIP margin on each side
	toolbarGroupGap     float32 = toolbarItemGap + toolbarDividerSpace + toolbarItemGap
	toolbarChromeInset  float32 = 8 // 3 DIP padding + 1 DIP border on each side
)

type flatItem struct {
	groupIdx int
	itemIdx  int
	width    float32
	pinned   bool
	compact  bool
}

type itemBadges struct {
	corner       *badge.BadgeOptions
	fallbackIcon *badge.BadgeOptions
	trailing     *badge.BadgeOptions
}

func classifyItemBadges(item Item) itemBadges {
	var out itemBadges
	if item.Icon != nil {
		if item.IconBadge != nil && badge.BadgeVisible(*item.IconBadge) {
			out.corner = item.IconBadge
		} else if item.Badge != nil && badge.BadgeVisible(*item.Badge) && badge.BadgeDisplayText(*item.Badge) == "" && !item.ShowLabel && !item.Switch {
			out.corner = item.Badge
		}
	} else if item.IconBadge != nil && badge.BadgeVisible(*item.IconBadge) {
		out.fallbackIcon = item.IconBadge
	}
	if item.Badge != nil && badge.BadgeVisible(*item.Badge) && item.Badge != out.corner {
		out.trailing = item.Badge
	}
	return out
}

func toolbarSizeSpacing(t *ui.Theme, s button.Size) (padding, gap float32) {
	switch s {
	case button.Small:
		return t.Space(2), t.Space(1)
	case button.Large:
		return t.Space(4), t.Space(2)
	default:
		return t.Space(3), t.Space(1.5)
	}
}

func inlineSwitchTrackDims(s button.Size) (w, h, thumb float32) {
	if s == button.Small {
		return 32, 18, 14
	}
	return 36, 20, 16
}

func measureSmallBadgeWidth(c *ui.Context, bo badge.BadgeOptions) float32 {
	if !badge.BadgeVisible(bo) {
		return 0
	}
	text := badge.BadgeDisplayText(bo)
	if text == "" {
		return 7
	}
	const (
		pillH    float32 = 15
		fontSize float32 = 10
	)
	padX := float32(4)
	if utf8.RuneCountInString(text) <= 1 {
		padX = 0
	}
	tw, _ := c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600})
	return max(pillH, float32(math.Ceil(float64(tw)))+2*padX)
}

func isInlineIconOnly(item Item) bool {
	if item.Switch && item.Checked != nil {
		return false
	}
	if item.Icon == nil || item.ShowLabel || len(item.Children) > 0 {
		return false
	}
	badges := classifyItemBadges(item)
	return badges.trailing == nil && badges.fallbackIcon == nil
}

func measureInlineItemWidth(c *ui.Context, item Item, o Options) float32 {
	t := c.Theme()
	h := o.Size.Height()
	if isInlineIconOnly(item) {
		return h
	}
	pad, gap := toolbarSizeSpacing(t, o.Size)
	iconSz := o.Size.IconSize()
	badges := classifyItemBadges(item)

	parts := 0
	contentW := float32(0)
	addPart := func(w float32) {
		if w <= 0 {
			return
		}
		if parts > 0 {
			contentW += gap
		}
		contentW += w
		parts++
	}

	if item.Icon != nil {
		addPart(iconSz)
	}
	if item.ShowLabel || item.Icon == nil {
		if item.Label != "" {
			tw, _ := c.MeasureText(0, ui.Span{Text: item.Label, Font: t.Font, Size: t.FontSize, Weight: 500})
			addPart(float32(math.Ceil(float64(tw))) + 2)
		}
	}
	if badges.fallbackIcon != nil {
		addPart(measureSmallBadgeWidth(c, *badges.fallbackIcon))
	}
	if badges.trailing != nil {
		addPart(measureSmallBadgeWidth(c, *badges.trailing))
	}
	if item.Switch && item.Checked != nil {
		sw, _, _ := inlineSwitchTrackDims(o.Size)
		addPart(sw)
	} else if len(item.Children) > 0 {
		addPart(theme.IconSmall)
	}

	return max(h, contentW+2*pad+2)
}

func calcKeptRowWidth(flat []flatItem, keep []bool, moreW float32, hasMore bool) float32 {
	total := float32(0)
	prevGroup := -1
	keptCount := 0
	for i, it := range flat {
		if !keep[i] {
			continue
		}
		if keptCount > 0 {
			if it.groupIdx == prevGroup {
				total += toolbarItemGap
			} else {
				total += toolbarGroupGap
			}
		}
		total += it.width
		prevGroup = it.groupIdx
		keptCount++
	}
	if hasMore {
		if keptCount > 0 {
			total += toolbarItemGap
		}
		total += moreW
	}
	return total
}

// partitionToolbar splits groups deterministically into inline and overflow
// slices for availW. Items overflow from trailing end to start, dropping
// unpinned items before pinned items.
func partitionToolbar(c *ui.Context, groups []Group, availW float32, o Options) (inlineGroups, overflowGroups []Group) {
	var flat []flatItem
	for gi, g := range groups {
		for ii, it := range g.Items {
			flat = append(flat, flatItem{
				groupIdx: gi,
				itemIdx:  ii,
				width:    measureInlineItemWidth(c, it, o),
				pinned:   it.Pinned,
			})
		}
	}
	if len(flat) == 0 {
		return nil, nil
	}

	budget := availW
	if o.Chrome {
		budget = max(0, budget-toolbarChromeInset)
	}
	moreW := o.Size.Height()

	keep := make([]bool, len(flat))
	for i := range keep {
		keep[i] = true
	}

	if calcKeptRowWidth(flat, keep, moreW, false) <= budget {
		return filterToolbarGroups(groups, flat, keep, true), nil
	}

	// Overflow is required: drop unpinned items from trailing end first.
	for i := len(flat) - 1; i >= 0; i-- {
		if flat[i].pinned {
			continue
		}
		keep[i] = false
		if calcKeptRowWidth(flat, keep, moreW, true) <= budget {
			return filterToolbarGroups(groups, flat, keep, true), filterToolbarGroups(groups, flat, keep, false)
		}
	}

	// Compact pinned labeled icons before allowing them to leave the row.
	for i := len(flat) - 1; i >= 0; i-- {
		it := groups[flat[i].groupIdx].Items[flat[i].itemIdx]
		if !keep[i] || !it.Pinned || it.Icon == nil || !it.ShowLabel {
			continue
		}
		it.ShowLabel = false
		flat[i].width = measureInlineItemWidth(c, it, o)
		flat[i].compact = true
		if calcKeptRowWidth(flat, keep, moreW, true) <= budget {
			return filterToolbarGroups(groups, flat, keep, true), filterToolbarGroups(groups, flat, keep, false)
		}
	}

	// Still wider than budget: drop pinned items from trailing end so the row
	// never clips or wraps past available width.
	for i := len(flat) - 1; i >= 0; i-- {
		if !keep[i] {
			continue
		}
		keep[i] = false
		if calcKeptRowWidth(flat, keep, moreW, true) <= budget {
			break
		}
	}
	return filterToolbarGroups(groups, flat, keep, true), filterToolbarGroups(groups, flat, keep, false)
}

func filterToolbarGroups(groups []Group, flat []flatItem, keep []bool, wantKept bool) []Group {
	var out []Group
	cursor := 0
	for _, g := range groups {
		n := len(g.Items)
		if n == 0 {
			continue
		}
		var picked []Item
		for j := 0; j < n; j++ {
			if keep[cursor+j] == wantKept {
				item := g.Items[j]
				if wantKept && flat[cursor+j].compact {
					item.ShowLabel = false
				}
				picked = append(picked, item)
			}
		}
		cursor += n
		if len(picked) > 0 {
			out = append(out, Group{
				ID:    g.ID,
				Label: g.Label,
				Items: picked,
			})
		}
	}
	return out
}
