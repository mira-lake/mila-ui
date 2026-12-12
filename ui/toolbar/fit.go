package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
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

func badgeHasDisplayText(bo badge.Options) bool {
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

func nativeSpace(tok *theme.Tokens, units float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(units)
	}
	return 4 * units
}

func nativeFont(tok *theme.Tokens) string {
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}

func toolbarSizeSpacing(tok *theme.Tokens, sz theme.ControlSize) (padding, gap float32) {
	switch sz {
	case theme.ControlSmall:
		return nativeSpace(tok, 2), nativeSpace(tok, 1)
	case theme.ControlLarge:
		return nativeSpace(tok, 4), nativeSpace(tok, 2)
	default:
		return nativeSpace(tok, 3), nativeSpace(tok, 1.5)
	}
}

func measureSmallBadgeWidth(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, bo badge.Options) float32 {
	visible := badge.BadgeVisible(bo)
	if !visible {
		return 0
	}
	text := badge.BadgeDisplayText(bo)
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

func measureInlineItemWidth(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, item Item, fontSize float32, size theme.ControlSize) float32 {
	meta := itemMeta(item)
	h := size.Height()
	if meta.IsInlineIconOnly() {
		return h
	}
	pad, gap := toolbarSizeSpacing(tok, size)
	_, fallbackBadge, trailingBadge := resolveItemBadges(item, meta.ClassifyBadges())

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
	sw, _, _ := toolbarcore.SwitchTrackDims(coreSize(size))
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
func partitionToolbar(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, layout *toolbarcore.Layout, groups []Group, budget, moreW, fontSize float32, size theme.ControlSize) {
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
				Width:      measureInlineItemWidth(c, mt, tok, *it, fontSize, size),
				Pinned:     it.Pinned,
				CanCompact: meta.CanCompact(),
			})
		}
	}
	layout.Partition(budget, moreW, func(gi, ii int) float32 {
		compact := groups[gi].Items[ii]
		compact.ShowLabel = false
		return measureInlineItemWidth(c, mt, tok, compact, fontSize, size)
	})
}
