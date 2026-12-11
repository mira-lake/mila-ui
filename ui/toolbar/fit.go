package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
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

func coreSize(s theme.ControlSize) toolbarcore.ControlSize {
	switch s {
	case theme.ControlSmall:
		return toolbarcore.SizeSmall
	case theme.ControlLarge:
		return toolbarcore.SizeLarge
	default:
		return toolbarcore.SizeMedium
	}
}

func badgeHasDisplayText(bo badge.Options) bool {
	return !bo.Invisible && !bo.Dot && (bo.Text != "" || bo.Count > 0 || (bo.Count == 0 && bo.ShowZero))
}

func itemMeta(item Item) toolbarcore.ItemMeta {
	meta := toolbarcore.ItemMeta{
		Variant:      coreVariant(item.Variant),
		HasIcon:      item.Icon != nil,
		ShowLabel:    item.ShowLabel,
		HasChildren:  len(item.Children) > 0,
		HasChecked:   item.Checked != nil,
		Switch:       item.Switch,
		Disabled:     item.Disabled,
		Busy:         item.Busy,
		Danger:       item.Danger,
		HasIconBadge: item.IconBadge != nil,
		HasBadge:     item.Badge != nil,
	}
	if item.IconBadge != nil {
		meta.IconBadgeVisible = badge.BadgeVisible(*item.IconBadge)
	}
	if item.Badge != nil {
		meta.BadgeVisible = badge.BadgeVisible(*item.Badge)
		meta.BadgeHasText = badgeHasDisplayText(*item.Badge)
	}
	return meta
}

func resolveItemBadges(item Item, slots toolbarcore.BadgeSlots) (corner, fallbackIcon, trailing *badge.Options) {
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

func measureSmallBadgeWidth(c *ui.Context, bo badge.Options) float32 {
	visible := badge.BadgeVisible(bo)
	if !visible {
		return 0
	}
	text := badge.BadgeDisplayText(bo)
	var measured float32
	if !bo.Dot && text != "" {
		tok := theme.TokensOf(c)
		fontSize := max(float32(9), tok.Typography.Micro-1)
		span := ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600}
		if bo.Text == "" && (bo.Count > 0 || (bo.Count == 0 && bo.ShowZero)) {
			span.Features = "tnum"
		}
		measured, _ = c.MeasureText(0, span)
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

func measureInlineItemWidth(c *ui.Context, item Item, o Options) float32 {
	meta := itemMeta(item)
	h := o.Size.Height()
	if meta.IsInlineIconOnly() {
		return h
	}
	t := c.Theme()
	pad, gap := toolbarSizeSpacing(t, o.Size)
	_, fallbackBadge, trailingBadge := resolveItemBadges(item, meta.ClassifyBadges())

	var labelW, fallbackW, trailingW float32
	if (item.ShowLabel || item.Icon == nil) && item.Label != "" {
		labelW, _ = c.MeasureText(0, ui.Span{Text: item.Label, Font: t.Font, Size: o.FontSize, Weight: 500})
	}
	if fallbackBadge != nil {
		fallbackW = measureSmallBadgeWidth(c, *fallbackBadge)
	}
	if trailingBadge != nil {
		trailingW = measureTrailingBadge(c, item, *trailingBadge)
	}
	sw, _, _ := toolbarcore.SwitchTrackDims(coreSize(o.Size))
	return toolbarcore.InlineItemWidth(toolbarcore.InlineItemMetrics{
		Height:          h,
		PadX:            pad,
		Gap:             gap,
		IconSize:        o.Size.IconSize(),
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
func partitionToolbar(c *ui.Context, layout *toolbarcore.Layout, groups []Group, budget, moreW float32, o Options) {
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
		layout.BeginGroup(len(items))
		for ii := range items {
			it := &items[ii]
			meta := itemMeta(*it)
			layout.AddItem(toolbarcore.ItemFitInput{
				Width:      measureInlineItemWidth(c, *it, o),
				Pinned:     it.Pinned,
				CanCompact: meta.CanCompact(),
			})
		}
	}
	layout.Partition(budget, moreW, func(gi, ii int) float32 {
		compact := groups[gi].Items[ii]
		compact.ShowLabel = false
		return measureInlineItemWidth(c, compact, o)
	})
}
