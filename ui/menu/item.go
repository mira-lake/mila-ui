package menu

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	menuItemGap    float32 = 10
	menuCommandGap float32 = 14
)

// menuEntryContent owns the same visible columns for dropdown and object menus.
// legacyIcon preserves existing ObjectAction icon callbacks without retaining UI.
func menuEntryContent(c *ui.Context, item ui.Element, e Entry, legacyIcon func(), submenu, leadingSlot bool, prefixWidth float32, searchCategory string, trailingMode TrailingIconMode, tok *theme.Tokens, reduceMotion bool) {
	disabled := item.IsDisabled()
	selected := !disabled && e.Checked == nil && e.Selected != nil && *e.Selected
	fill, cutout := styleMenuItem(c, item, *tok, selected)
	item.Label(e.Label).Gap(menuItemGap).MinHeight(36).FontSize(tok.Typography.Body).AlignItems(ui.Center)
	foreground, secondary := tok.Text.Primary, tok.Text.Muted
	iconColor := tok.Text.Muted
	highlighted := !disabled && (item.Highlighted() || item.Hovered())
	isVisHidden := e.Control == MenuControlVisibility && e.Checked != nil && !*e.Checked
	if e.Danger {
		foreground = tok.Action.DangerText
		iconColor = foreground
	} else if isVisHidden {
		foreground = tok.Text.Muted
		secondary = tok.Text.Muted
		iconColor = tok.Text.Muted
	} else if e.Active {
		foreground = tok.Status.Info.Text
		secondary = tok.Status.Info.Text
		iconColor = tok.Status.Info.Text
	}
	if highlighted && tok.Mode != theme.AppearanceBlack {
		if e.Danger {
			fill = resolveDangerRowSurface(*tok)
			cutout = theme.Composite(fill, tok.Surface.Overlay)
			foreground = tok.Action.DangerText
			secondary = tok.Text.Secondary
		}
		if e.Highlight != nil {
			base := fill
			if selected && !e.Danger {
				base = cutout
			}
			fill, foreground = resolveMenuHighlight(*tok, e.Highlight, base, foreground)
			cutout = theme.Composite(fill, tok.Surface.Overlay)
			if e.Highlight.Background.A > 0 || e.Highlight.Text.A > 0 {
				secondary = foreground
			}
		}
		item.Background(fill)
	}
	if highlighted {
		if isVisHidden && !e.Danger && e.Highlight == nil {
			foreground = tok.Text.Secondary
			iconColor = tok.Text.Secondary
		} else if !e.Active {
			iconColor = foreground
		}
	}
	if disabled {
		disabledText, disabledIcon := menuDisabledInks(*tok, cutout)
		foreground, secondary, iconColor = disabledText, disabledText, disabledIcon
	}
	fitSupporting := !disabled && (selected || highlighted || item.Pressed())
	backdrop := cutout
	if fitSupporting && tok.Surface.Overlay.A < 255 {
		overlay := theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas))
		backdrop = theme.Composite(fill, overlay)
	}
	supportingInk := func(preferred ui.Color) ui.Color {
		if fitSupporting {
			return paintutil.FitInk(preferred, backdrop, theme.ContrastNormalText, tok.Selection.Text)
		}
		return preferred
	}
	secondary, iconColor = supportingInk(secondary), supportingInk(iconColor)
	checkInk := tok.Selection.Mark
	if disabled || highlighted && (e.Danger || e.Highlight != nil) {
		checkInk = foreground
	}
	checkInk = supportingInk(checkInk)
	item.TextColor(foreground)
	if e.Shortcut != nil {
		item.KeyShortcuts(e.Shortcut.Modifiers, e.Shortcut.Key)
	}

	var metaParts []string
	if e.Value != "" {
		metaParts = append(metaParts, e.Value)
	}
	if e.Avatar != nil && e.Avatar.Presence != badge.PresenceNone && !e.Avatar.Invisible {
		status := e.Avatar.StatusLabel
		if status == "" {
			status = badge.PresenceText(c, e.Avatar.Presence)
		}
		metaParts = append(metaParts, status)
	}
	if e.IconBadge != nil {
		if s := badge.AccessibleSummary(c, *e.IconBadge); s != "" {
			metaParts = append(metaParts, s)
		}
	}
	if e.Badge != nil {
		if s := badge.AccessibleSummary(c, *e.Badge); s != "" && (len(metaParts) == 0 || metaParts[len(metaParts)-1] != s) {
			metaParts = append(metaParts, s)
		}
	}
	if searchCategory != "" && (len(metaParts) == 0 || metaParts[len(metaParts)-1] != searchCategory) {
		metaParts = append(metaParts, searchCategory)
	}
	badgeDesc := strings.Join(metaParts, " · ")
	if e.Description == "" && badgeDesc != "" {
		item.Description(badgeDesc)
	}

	item.Children(func() {
		renderSlot := func() {
			if e.Avatar != nil {
				menuAvatar(c, *e.Avatar, 28, disabled, cutout)
				return
			}
			ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().TextColor(iconColor).AccessHidden(true).Children(func() {
				switch {
				case e.Checked != nil && e.Control == MenuControlCheckbox:
					renderMenuInlineCheckbox(c, item, *tok, *e.Checked, disabled, reduceMotion)
				case e.Checked != nil && e.Control == MenuControlDefault && *e.Checked:
					menuGlyph(c, icons.Check(), theme.IconDefault, checkInk, highlighted)
				case e.Checked != nil && e.Control == MenuControlDefault && e.Avatar == nil && e.Icon == nil:
					menuGlyph(c, icons.Square(), theme.IconDefault, iconColor, highlighted)
				case e.Icon != nil:
					menuGlyph(c, e.Icon, theme.IconDefault, iconColor, highlighted)
				case legacyIcon != nil:
					legacyIcon()
				}
			})
		}
		if e.IconBadge != nil && (e.Avatar != nil || e.Icon != nil || legacyIcon != nil || (e.Checked != nil && *e.Checked)) {
			bo := *e.IconBadge
			if e.Avatar != nil && e.Avatar.Shape == badge.AvatarCircle {
				bo.Overlap = badge.BadgeCircular
			}
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.Disabled = bo.Disabled || disabled
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = cutout
			}
			c.Key("icon-badge")
			badge.BadgeBox(c, bo, renderSlot)
		} else if leadingSlot {
			renderSlot()
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			rowGap := theme.SpaceInline
			if e.Prefix != "" {
				rowGap = menuCommandGap
			}
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(rowGap).Children(func() {
				if e.Prefix != "" {
					ui.Row(c).Width(prefixWidth).Shrink(0).AlignItems(ui.Center).AccessHidden(true).Children(func() {
						ui.Text(c, e.Prefix).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
					})
				}
				if e.InlineDescription && e.Description != "" {
					description := e.Description
					if badgeDesc != "" {
						description += " · " + badgeDesc
					}
					item.Description(description)
					ui.RichText(c,
						ui.Span{Text: e.Label, Weight: 600},
						ui.Span{Text: "  " + e.Description, Weight: 400, Color: secondary},
					).MinWidth(0).Shrink(1).SingleLine().AccessHidden(true)
				} else {
					ui.Text(c, e.Label).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").FontWeight(600)
				}
			})
			if e.Description != "" && !e.InlineDescription {
				descText := e.Description
				if badgeDesc != "" {
					item.Description(descText + " · " + badgeDesc)
				}
				descNode := ui.Text(c, descText).FontSize(tok.Typography.Caption).FontWeight(400).TextColor(secondary).LineHeight(1.5)
				if badgeDesc == "" {
					item.DescribedBy(descNode)
				} else {
					descNode.AccessHidden(true)
				}
			}
		})
		if e.Icon == nil && legacyIcon == nil && e.IconBadge != nil && e.Avatar == nil && (e.Checked == nil || !*e.Checked) {
			bo := *e.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if searchCategory != "" {
			c.Key("search-category-badge")
			badge.Badge(c, badge.Options{
				Text:       searchCategory,
				Tone:       badge.BadgeNeutral,
				Size:       badge.BadgeSmall,
				Decorative: true,
				NoCutout:   true,
				Disabled:   disabled,
			})
		}
		if e.Badge != nil {
			bo := *e.Badge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if e.Value != "" {
			ui.Text(c, e.Value).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if e.Shortcut != nil && e.Shortcut.Hint != "" {
			ui.Text(c, e.Shortcut.Hint).FontSize(tok.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if e.Checked != nil && e.Control == MenuControlSwitch {
			renderMenuInlineSwitch(c, item, *tok, cutout, *e.Checked, disabled, reduceMotion)
		} else if e.Checked != nil && e.Control == MenuControlVisibility {
			renderMenuVisibilityIcon(c, *tok, *e.Checked, e.Active, highlighted, disabled, supportingInk)
		} else if (e.Selected != nil && e.Checked == nil) || (e.Avatar != nil && e.Checked != nil) {
			ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
				checked := e.Checked
				if checked == nil {
					checked = e.Selected
				}
				if *checked {
					ui.Icon(c, icons.Check()).Size(14, 14).TextColor(checkInk)
				}
			})
		}
		if submenu {
			chevron := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chevron = icons.ChevronLeft()
			}
			ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
		} else if e.TrailingIcon != nil && trailingMode != TrailingIconOff {
			switch trailingMode {
			case TrailingIconHoverOnly:
				ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true).Children(func() {
					if highlighted && !disabled {
						menuGlyph(c, e.TrailingIcon, theme.IconSmall, supportingInk(foreground), true)
					}
				})
			default: // TrailingIconWatermark
				var ink ui.Color
				switch {
				case disabled:
					ink = tok.Surface.Overlay.Mix(tok.Disabled.Icon, 0.45)
				case highlighted:
					ink = supportingInk(foreground)
				default:
					// Hairline-subtle watermark at rest matching divider quietness.
					ink = tok.Surface.Overlay.Mix(tok.Text.Muted, 0.34)
				}
				menuGlyph(c, e.TrailingIcon, theme.IconSmall, ink, highlighted)
			}
		}
	})
}

func menuCommandWidth(c *ui.Context, command string) float32 {
	tok := theme.TokensOf(c)
	w, _ := c.MeasureText(0, ui.Span{Text: command, Font: tok.Typography.MonoFont, Size: tok.Typography.Caption})
	return float32(math.Ceil(float64(w))) + 8
}

func menuBadgeWidth(c *ui.Context, o *badge.Options) float32 {
	if o == nil || !badge.BadgeVisible(*o) {
		return 0
	}
	text := badge.BadgeDisplayText(*o)
	if o.Dot || (text == "" && o.Icon == nil) {
		return 7
	}
	const (
		pillH    float32 = 15
		iconSize float32 = 9
		iconGap  float32 = 2
	)
	hasIcon := o.Icon != nil
	iconOnly := hasIcon && text == ""
	padX := float32(4)
	if iconOnly || (!hasIcon && utf8.RuneCountInString(text) <= 1) {
		padX = 0
	}
	borderPad := float32(0)
	if o.Subtle {
		borderPad = 2 * theme.BorderWidthBase
	}
	var contentW float32
	if text != "" {
		tok := theme.TokensOf(c)
		fontSize := max(float32(9), tok.Typography.Micro-1)
		span := ui.Span{Text: text, Font: tok.Typography.UIFont, Size: fontSize, Weight: 600}
		if o.Text == "" && (o.Count > 0 || (o.Count == 0 && o.ShowZero)) {
			span.Features = "tnum"
		}
		w, _ := c.MeasureText(0, span)
		contentW = float32(math.Ceil(float64(w)))
		if hasIcon {
			contentW += iconSize + iconGap
		}
	} else if hasIcon {
		contentW = iconSize
	}
	return max(pillH, contentW+2*padX+borderPad)
}

func menuCategoryBadgeWidth(c *ui.Context, category string) float32 {
	if category == "" {
		return 0
	}
	tok := theme.TokensOf(c)
	w, _ := c.MeasureText(0, ui.Span{Text: category, Font: tok.Typography.UIFont, Size: 10, Weight: 600})
	return max(float32(15), float32(math.Ceil(float64(w)))+8)
}

func menuCommandMinPanelWidth(prefixWidth float32, leadingSlot bool) float32 {
	if prefixWidth <= 0 {
		return 0
	}
	// Panel padding/border (14) + row horizontal padding (20) + optional leading icon +
	// full untruncated command + command gap + minimal room for trailing label.
	w := float32(14) + 20 + prefixWidth + menuCommandGap + 68
	if leadingSlot {
		w += theme.IconDefault + menuItemGap
	}
	return w
}

func menuCommandRowWidth(c *ui.Context, e Entry, prefixWidth float32, leadingSlot bool, trailingMode TrailingIconMode) float32 {
	tok := theme.TokensOf(c)
	label, _ := c.MeasureText(0, ui.Span{Text: e.Label, Font: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 600})
	// Row padding, optional leading slot, panel padding/border and scrollbar allowance.
	w := float32(20) + float32(math.Ceil(float64(label))) + 24
	if leadingSlot || e.Avatar != nil {
		leading := theme.IconDefault
		if e.Avatar != nil {
			leading = 28
		}
		w += leading + menuItemGap
	}
	if e.Prefix != "" {
		w += prefixWidth + menuCommandGap
	}
	if e.InlineDescription && e.Description != "" {
		desc, _ := c.MeasureText(0, ui.Span{Text: "  " + e.Description, Font: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 400})
		w += min(float32(math.Ceil(float64(desc))), 180)
	}
	if bw := menuBadgeWidth(c, e.Badge); bw > 0 {
		w += bw + menuItemGap
	}
	if e.Value != "" {
		valW, _ := c.MeasureText(0, ui.Span{Text: e.Value, Font: tok.Typography.UIFont, Size: tok.Typography.Caption})
		w += float32(math.Ceil(float64(valW))) + menuItemGap
	}
	if e.Shortcut != nil && e.Shortcut.Hint != "" {
		hint, _ := c.MeasureText(0, ui.Span{Text: e.Shortcut.Hint, Font: tok.Typography.UIFont, Size: tok.Typography.Caption})
		w += float32(math.Ceil(float64(hint))) + menuItemGap
	}
	if e.Checked != nil && e.Control == MenuControlSwitch {
		w += menuSwitchTrackW + menuItemGap
	} else if e.Checked != nil && e.Control == MenuControlVisibility {
		w += 18 + menuItemGap
	}
	if len(e.Children) > 0 || (e.TrailingIcon != nil && trailingMode != TrailingIconOff) {
		w += theme.IconSmall + menuItemGap
	}
	if (e.Selected != nil && e.Checked == nil) || (e.Avatar != nil && e.Checked != nil) {
		w += 16 + menuItemGap
	}
	return w
}

func menuPrefixWidth(c *ui.Context, groups []MenuGroup) float32 {
	var prefixWidth float32
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
			}
		}
	}
	return prefixWidth
}

func menuCommandLayout(c *ui.Context, groups []MenuGroup, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	measure := false
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
				measure = true
			}
			if e.Value != "" || e.Control != MenuControlDefault || (e.InlineDescription && e.Description != "") || (e.Badge != nil && badge.BadgeVisible(*e.Badge)) {
				measure = true
			}
		}
	}
	if !measure {
		return
	}
	leadingSlot := menuHasLeadingSlot(groups)
	for _, group := range groups {
		for _, e := range group.Items {
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
