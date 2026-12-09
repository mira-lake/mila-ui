package toolbar

import (
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolbarItemGap      float32 = 4
	toolbarDividerSpace float32 = 5 // 1 DIP line + 2 DIP margin on each side
	toolbarGroupGap     float32 = toolbarItemGap + toolbarDividerSpace + toolbarItemGap
	toolbarChromeInset  float32 = 8 // 3 DIP padding + 1 DIP border on each side
)

type itemFit struct {
	width   float32
	kept    bool
	compact bool
}

// A groupFit pairs the host's items with decisions from this build pass.
type groupFit struct {
	source *Group
	items  []itemFit
	kept   int
}

func (g groupFit) foldedItems(yield func(*Item) bool) {
	if g.kept == len(g.items) {
		return
	}
	for i, fit := range g.items {
		if !fit.kept && !yield(&g.source.Items[i]) {
			return
		}
	}
}

type toolbarLayout struct {
	source []Group
	items  []itemFit // one decision per action, in source order across groups
	folded []int     // per-group counts, allocated on the first fold
}

func (l toolbarLayout) groups(yield func(groupFit) bool) {
	remaining := l.items
	for gi := range l.source {
		group := &l.source[gi]
		n := len(group.Items)
		if n == 0 {
			continue
		}
		kept := n
		if l.folded != nil {
			kept -= l.folded[gi]
		}
		if !yield(groupFit{source: group, items: remaining[:n:n], kept: kept}) {
			return
		}
		remaining = remaining[n:]
	}
}

// visitFromEnd walks the source items backwards until visit reports it is done.
func (l toolbarLayout) visitFromEnd(visit func(group int, item *Item, fit *itemFit) bool) bool {
	index := len(l.items)
	for gi := len(l.source) - 1; gi >= 0; gi-- {
		items := l.source[gi].Items
		for i := len(items) - 1; i >= 0; i-- {
			index--
			if visit(gi, &items[i], &l.items[index]) {
				return true
			}
		}
	}
	return false
}

// indexInlineSlots records each visible or focused ID's first source slot,
// including a predecessor folded into More. Other folded IDs need no storage.
func (l toolbarLayout) indexInlineSlots(first map[string]int, focusID string) {
	slot := len(l.items)
	l.visitFromEnd(func(_ int, item *Item, fit *itemFit) bool {
		if item.ID != "" && (fit.kept || item.ID == focusID || first[item.ID] != 0) {
			first[item.ID] = slot
		}
		slot--
		return false
	})
}

type itemBadges struct {
	corner       *badge.Options
	fallbackIcon *badge.Options
	trailing     *badge.Options
}

func classifyItemBadges(item Item) itemBadges {
	var out itemBadges
	if item.Icon != nil {
		if item.IconBadge != nil && badge.BadgeVisible(*item.IconBadge) {
			out.corner = item.IconBadge
		} else if item.Badge != nil && badge.BadgeVisible(*item.Badge) && badge.BadgeDisplayText(*item.Badge) == "" && !item.ShowLabel && !item.isSwitch() {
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

func toolbarSizeSpacing(t *ui.Theme, s theme.ControlSize) (padding, gap float32) {
	switch s {
	case theme.ControlSmall:
		return t.Space(2), t.Space(1)
	case theme.ControlLarge:
		return t.Space(4), t.Space(2)
	default:
		return t.Space(3), t.Space(1.5)
	}
}

func inlineSwitchTrackDims(s theme.ControlSize) (w, h, thumb float32) {
	if s == theme.ControlSmall {
		return 32, 18, 14
	}
	return 36, 20, 16
}

func measureSmallBadgeWidth(c *ui.Context, bo badge.Options) float32 {
	if !badge.BadgeVisible(bo) {
		return 0
	}
	text := badge.BadgeDisplayText(bo)
	if bo.Dot || (text == "" && bo.Icon == nil) {
		return 7
	}
	const (
		pillH    float32 = 15
		iconSize float32 = 9
		iconGap  float32 = 2
	)
	hasIcon := bo.Icon != nil
	iconOnly := hasIcon && text == ""
	padX := float32(4)
	if iconOnly || (!hasIcon && utf8.RuneCountInString(text) <= 1) {
		padX = 0
	}
	borderPad := float32(0)
	if bo.Subtle {
		borderPad = 2 * theme.BorderWidthBase
	}
	var contentW float32
	if text != "" {
		tok := theme.TokensOf(c)
		fontSize := max(float32(9), tok.Typography.Micro-1)
		span := ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600}
		if bo.Text == "" && (bo.Count > 0 || (bo.Count == 0 && bo.ShowZero)) {
			span.Features = "tnum"
		}
		tw, _ := c.MeasureText(0, span)
		contentW = float32(math.Ceil(float64(tw)))
		if hasIcon {
			contentW += iconSize + iconGap
		}
	} else if hasIcon {
		contentW = iconSize
	}
	return max(pillH, contentW+2*padX+borderPad)
}

func (item Item) hasSubmenu() bool {
	return len(item.Children) > 0
}

func (item Item) isSwitch() bool {
	return !item.hasSubmenu() && item.Switch && item.Checked != nil
}

func isInlineIconOnly(item Item) bool {
	if item.isSwitch() {
		return false
	}
	if item.Icon == nil || item.ShowLabel || item.hasSubmenu() {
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
			tw, _ := c.MeasureText(0, ui.Span{Text: item.Label, Font: t.Font, Size: o.FontSize, Weight: 500})
			addPart(float32(math.Ceil(float64(tw))) + 2)
		}
	}
	if badges.fallbackIcon != nil {
		addPart(measureSmallBadgeWidth(c, *badges.fallbackIcon))
	}
	if badges.trailing != nil {
		addPart(measureTrailingBadge(c, item, *badges.trailing))
	}
	if item.hasSubmenu() {
		addPart(theme.IconSmall)
	} else if item.isSwitch() {
		sw, _, _ := inlineSwitchTrackDims(o.Size)
		addPart(sw)
	}

	return max(h, contentW+2*pad+2)
}

// partitionToolbar keeps each inline item's measured width with its layout
// decision. Items fold from the trailing end, with unpinned items going first.
func partitionToolbar(c *ui.Context, groups []Group, budget, moreW float32, o Options) toolbarLayout {
	var keptItems, keptGroups int
	for _, g := range groups {
		keptItems += len(g.Items)
		if len(g.Items) > 0 {
			keptGroups++
		}
	}
	if keptItems == 0 {
		return toolbarLayout{}
	}

	layout := toolbarLayout{source: groups, items: make([]itemFit, 0, keptItems)}
	var itemWidths float64
	for _, group := range groups {
		for _, item := range group.Items {
			width := measureInlineItemWidth(c, item, o)
			itemWidths += float64(width)
			layout.items = append(layout.items, itemFit{width: width, kept: true})
		}
	}

	// Each adjacent pair takes an item gap. Crossing a nonempty group
	// boundary adds a divider and one extra gap, regardless of which groups
	// survived. Keep totals so folding each item costs constant time.
	rowWidth := func() float64 {
		return itemWidths + float64(max(0, keptItems-1))*float64(toolbarItemGap) +
			float64(max(0, keptGroups-1))*float64(toolbarGroupGap-toolbarItemGap)
	}
	if rowWidth() <= float64(budget) {
		return layout
	}
	drop := func(group int, fit *itemFit) {
		if layout.folded == nil {
			layout.folded = make([]int, len(groups))
		}
		layout.folded[group]++
		if layout.folded[group] == len(groups[group].Items) {
			keptGroups--
		}
		fit.kept = false
		itemWidths -= float64(fit.width)
		keptItems--
	}
	fitsMore := func() bool {
		width := rowWidth() + float64(moreW)
		if keptItems > 0 {
			width += float64(toolbarItemGap)
		}
		return width <= float64(budget)
	}

	// Fold unpinned actions before compacting pinned labels.
	if layout.visitFromEnd(func(group int, item *Item, fit *itemFit) bool {
		if item.Pinned {
			return false
		}
		drop(group, fit)
		return fitsMore()
	}) {
		return layout
	}
	if layout.visitFromEnd(func(_ int, item *Item, fit *itemFit) bool {
		if !fit.kept || item.Icon == nil || !item.ShowLabel {
			return false
		}
		compact := *item
		compact.ShowLabel = false
		width := measureInlineItemWidth(c, compact, o)
		itemWidths += float64(width) - float64(fit.width)
		fit.width = width
		fit.compact = true
		// The trigger and its gap take space only after the first fold.
		if layout.folded == nil {
			return rowWidth() <= float64(budget)
		}
		return fitsMore()
	}) {
		return layout
	}

	// Even compact pinned actions may have to fold to leave room for More.
	layout.visitFromEnd(func(group int, _ *Item, fit *itemFit) bool {
		if !fit.kept {
			return false
		}
		drop(group, fit)
		return fitsMore()
	})
	return layout
}
