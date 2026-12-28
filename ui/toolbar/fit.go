package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func coreVariant(v ItemVariant) toolbarcore.ItemVariant {
	switch v {
	case VariantSubtle:
		return toolbarcore.VariantSubtle
	case VariantPrimary:
		return toolbarcore.VariantPrimary
	case VariantDanger:
		return toolbarcore.VariantDanger
	case VariantFilter:
		return toolbarcore.VariantFilter
	default:
		return toolbarcore.VariantQuiet
	}
}

func coreSize(sz theme.ControlSize) toolbarcore.ControlSize {
	switch sz {
	case theme.ControlSmall:
		return toolbarcore.SizeSmall
	case theme.ControlLarge:
		return toolbarcore.SizeLarge
	default:
		return toolbarcore.SizeMedium
	}
}

func badgeHasDisplayText(bo badge.Item) bool {
	return !bo.Invisible && !bo.Dot && (bo.Text != "" || bo.Count > 0 || (bo.Count == 0 && bo.ShowZero))
}

func itemMeta(item Item) toolbarcore.ItemMeta {
	hasChecked := !readers.IsNil(item.Checked)
	readOnlyChecked := hasChecked && !readers.Writable(item.Checked)
	meta := toolbarcore.ItemMeta{
		Variant:      coreVariant(item.Variant),
		HasIcon:      item.Icon != nil,
		ShowLabel:    item.ShowLabel,
		HasChildren:  len(item.Children) > 0,
		HasChecked:   hasChecked,
		Switch:       item.Switch,
		Disabled:     item.Disabled || (readOnlyChecked && len(item.Children) == 0),
		Busy:         item.Busy,
		Danger:       item.Danger,
		HasIconBadge: item.IconBadge != nil,
		HasBadge:     item.Badge != nil,
	}
	if item.IconBadge != nil {
		meta.IconBadgeVisible = badge.Visible(*item.IconBadge)
	}
	if item.Badge != nil {
		meta.BadgeVisible = badge.Visible(*item.Badge)
		meta.BadgeHasText = badgeHasDisplayText(*item.Badge)
		meta.BadgeDot = item.Badge.Dot
		meta.BadgeHasIcon = item.Badge.Icon != nil
	}
	return meta
}

func resolveItemBadges(item Item, slots toolbarcore.BadgeSlots) (corner, fallbackIcon, trailing *badge.Item) {
	switch slots.Corner {
	case toolbarcore.BadgeFromIcon:
		corner = item.IconBadge
	case toolbarcore.BadgeFromTrailing:
		corner = item.Badge
	}
	if slots.FallbackIcon == toolbarcore.BadgeFromIcon {
		fallbackIcon = item.IconBadge
	}
	if slots.Trailing == toolbarcore.BadgeFromTrailing {
		trailing = item.Badge
	}
	return corner, fallbackIcon, trailing
}

func nativeFont(tok *theme.Tokens) string {
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}

func switchDims(size theme.ControlSize) (width, height, thumb float32) {
	switch size {
	case theme.ControlMini:
		return 24, 14, 10
	case theme.ControlCompact:
		return 28, 16, 12
	default:
		return toolbarcore.SwitchTrackDims(coreSize(size))
	}
}

func dividerLength(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlMini, theme.ControlCompact:
		return size.IconSize()
	default:
		return toolbarcore.DividerLength(coreSize(size))
	}
}

// Reserve a separate slot for text pills wider than a compact counter.
func inlineBadges(item Item, meta toolbarcore.ItemMeta) toolbarcore.BadgeSlots {
	slots := meta.ClassifyBadges()
	if slots.Corner == toolbarcore.BadgeFromIcon {
		b := item.IconBadge
		if !b.Dot && (b.Text != "" || b.Count > 9 || b.Icon != nil && badgeHasDisplayText(*b)) {
			slots.Corner = toolbarcore.BadgeNone
			slots.FallbackIcon = toolbarcore.BadgeFromIcon
		}
	}
	return slots
}

func inlineSquare(item Item) bool {
	meta := itemMeta(item)
	return meta.IsInlineIconOnly() && inlineBadges(item, meta).FallbackIcon == toolbarcore.BadgeNone
}

func measureSmallBadgeWidth(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, bo badge.Item) float32 {
	visible := badge.Visible(bo)
	if !visible {
		return 0
	}
	text := badge.DisplayText(bo)
	var measured float32
	if !bo.Dot && text != "" {
		fontSize := max(float32(9), tok.Typography.Micro-1)
		features := ""
		if bo.Text == "" && (bo.Count > 0 || (bo.Count == 0 && bo.ShowZero)) {
			features = "tnum"
		}
		measured = textmeasure.WidthIn(c, mt, text, nativeFont(tok), fontSize, s.Semibold, features)
	}
	return toolbarcore.SmallBadgeWidth(toolbarcore.SmallBadgeMetrics{
		Visible:       visible,
		Dot:           bo.Dot,
		HasIcon:       bo.Icon != nil,
		Subtle:        bo.Subtle,
		Text:          text,
		MeasuredTextW: measured,
		BorderWidth:   theme.BorderWidthBase,
	})
}

func measureInlineItemWidth(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, item Item, meta toolbarcore.ItemMeta, fontSize float32, size theme.ControlSize) float32 {
	slots := inlineBadges(item, meta)
	h := size.Height()
	if meta.IsInlineIconOnly() && slots.FallbackIcon == toolbarcore.BadgeNone {
		return h
	}
	pad, gap := buttonface.SizeSpacing(size, tok)
	_, fallbackBadge, trailingBadge := resolveItemBadges(item, slots)

	var labelW, fallbackW, trailingW float32
	if (item.ShowLabel || item.Icon == nil) && item.Label != "" {
		labelW = textmeasure.WidthIn(c, mt, item.Label, nativeFont(tok), fontSize, s.Medium, "")
	}
	if fallbackBadge != nil {
		fallbackW = measureSmallBadgeWidth(c, mt, tok, *fallbackBadge)
	}
	if trailingBadge != nil {
		trailingW = measureTrailingBadge(c, mt, tok, item, *trailingBadge)
	}
	sw, _, _ := switchDims(size)
	return toolbarcore.InlineItemWidth(toolbarcore.InlineItemMetrics{
		Height:          h,
		PadX:            pad,
		Gap:             gap,
		IconSize:        size.IconSize(),
		IconOnly:        false,
		HasIcon:         meta.HasIcon,
		ShowLabel:       meta.ShowLabel,
		HasLabel:        item.Label != "",
		HasSubmenu:      meta.HasSubmenu(),
		IsSwitch:        meta.IsSwitch(),
		MeasuredLabelW:  labelW,
		FallbackBadgeW:  fallbackW,
		TrailingBadgeW:  trailingW,
		SubmenuChevronW: theme.IconSmall,
		SwitchTrackW:    sw,
	})
}

// partitionToolbar populates layout with each inline item's measured width and
// priority-collapse decision without allocating in steady state.
func partitionToolbar(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, state *toolbarcore.State, groups []Group, budget, moreW, fontSize float32, size theme.ControlSize) {
	layout := &state.Layout
	totalItems := 0
	for i := range groups {
		totalItems += len(groups[i].Items)
	}
	layout.Begin(len(groups), totalItems)
	if totalItems == 0 {
		return
	}
	for gi := range groups {
		items := groups[gi].Items
		layout.BeginGroup()
		for ii := range items {
			it := &items[ii]
			meta := itemMeta(*it)
			layout.AddItem(toolbarcore.ItemFitInput{
				Width:      measureInlineItemWidth(c, mt, tok, *it, meta, fontSize, size),
				Pinned:     it.Pinned,
				CanCompact: meta.CanCompact(),
			})
		}
	}
	// Index while every item is still kept. The overflow boundary must not
	// affect identities, even for commands that never appear inline.
	state.SlotIndex.IndexInlineSlots(layout, "", func(gi, ii int) string { return groups[gi].Items[ii].ID })
	layout.Partition(budget, moreW, func(gi, ii int) float32 {
		compact := groups[gi].Items[ii]
		compact.ShowLabel = false
		return measureInlineItemWidth(c, mt, tok, compact, itemMeta(compact), fontSize, size)
	})
}
