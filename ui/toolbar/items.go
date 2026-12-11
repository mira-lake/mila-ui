package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// compactBadge places a small decorative badge on a known surface. Inline
// badge slots have no cutout; overlays keep any explicit host cutout.
func compactBadge(bo badge.Options, disabled, reduced bool, cutout *ui.Color) badge.Options {
	bo.Size = badge.BadgeSmall
	bo.Decorative = true
	bo.Disabled = bo.Disabled || disabled
	bo.ReduceMotion = bo.ReduceMotion || reduced
	if cutout == nil {
		bo.NoCutout = true
	} else if bo.CutoutColor.A == 0 && !bo.NoCutout {
		bo.CutoutColor = *cutout
	}
	return bo
}

func invokeItemCallbacks(id string, onClick func(), onAction func(string)) {
	if onClick != nil {
		onClick()
	}
	if onAction != nil && id != "" {
		onAction(id)
	}
}

func formatToolbarBadgeSummary(c *ui.Context, bo badge.Options) string {
	return toolbarcore.FormatBadgeSummary(badge.AccessibleSummary(c, bo), badge.BadgeDisplayText(bo), bo.Label)
}

func accessibleDescription(c *ui.Context, description string, iconBadge, trailingBadge *badge.Options, filterValue string, avatar *badge.PresenceAvatarOptions) string {
	var presenceStatus, iconSummary, trailingSummary string
	var trailingHasLabel bool
	if avatar != nil && !avatar.Invisible && avatar.Presence != badge.PresenceNone {
		presenceStatus = avatar.StatusLabel
		if presenceStatus == "" {
			presenceStatus = badge.PresenceText(c, avatar.Presence)
		}
	}
	if iconBadge != nil {
		iconSummary = formatToolbarBadgeSummary(c, *iconBadge)
	}
	if trailingBadge != nil {
		trailingHasLabel = trailingBadge.Label != ""
		trailingSummary = formatToolbarBadgeSummary(c, *trailingBadge)
	}
	return toolbarcore.AccessibleDescription(description, presenceStatus, iconSummary, trailingSummary, trailingHasLabel, filterValue)
}

func itemTooltipText(item Item, iconOnly bool) string {
	var hint string
	if item.Shortcut != nil {
		hint = item.Shortcut.Hint
	}
	return toolbarcore.TooltipText(item.Tooltip, item.Label, hint, iconOnly)
}

func renderInlineItemBody(c *ui.Context, elem ui.Element, item Item, cutout ui.Color, o Options) {
	disabled := elem.IsDisabled()
	meta := itemMeta(item)
	isSwitch := meta.IsSwitch()
	iconSz := o.Size.IconSize()
	cornerBadge, fallbackBadge, trailingBadge := resolveItemBadges(item, meta.ClassifyBadges())
	reduced := motion.Reduced(c, o.ReduceMotion)

	elem.Children(func() {
		if item.Icon != nil {
			renderGlyph := func() {
				ui.Box(c).Size(iconSz, iconSz).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, item.Icon).Size(iconSz, iconSz).AccessHidden(true)
				})
			}
			if cornerBadge != nil {
				c.Key("corner-badge")
				badge.BadgeBox(c, compactBadge(*cornerBadge, disabled, reduced, &cutout), renderGlyph)
			} else {
				c.Key("icon")
				renderGlyph()
			}
		}
		if (item.ShowLabel || item.Icon == nil) && item.Label != "" {
			ui.Text(c, item.Label).SingleLine().Shrink(0).AccessHidden(isSwitch)
		}
		if fallbackBadge != nil {
			c.Key("fallback-icon-badge")
			badge.Badge(c, compactBadge(*fallbackBadge, disabled, reduced, nil))
		}
		if value := item.filterValue(); value != "" {
			filterCounter(c, value, disabled)
		} else if trailingBadge != nil {
			c.Key("trailing-badge")
			badge.Badge(c, compactBadge(*trailingBadge, disabled, reduced, nil))
		}
		if meta.HasSubmenu() {
			c.Key("submenu-chevron")
			ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		} else if isSwitch {
			c.Key("switch-track")
			renderCompactSwitchTrack(c, elem, cutout, *item.Checked, o.Size, disabled, reduced)
		}
	})
}

func decorateAccessibility(c *ui.Context, elem ui.Element, item Item, iconOnly bool) {
	elem.Label(item.accessibleLabel())
	if tip := itemTooltipText(item, iconOnly); tip != "" {
		elem.Tooltip(tip)
	}
	if desc := accessibleDescription(c, item.Description, item.IconBadge, item.Badge, item.filterValue(), nil); desc != "" {
		elem.Description(desc)
	}
	if item.Shortcut != nil {
		elem.KeyShortcuts(item.Shortcut.Modifiers, item.Shortcut.Key)
	}
}

// Commit a native value edit after construction, when the SDK can also
// see an ancestor disabled by its caller after Children returned.
func inlineChoice(c *ui.Context, item Item, o Options, hostValid func() bool) ui.Element {
	meta := itemMeta(item)
	value := *item.Checked
	var elem ui.Element
	if meta.IsSwitch() {
		elem = choiceinput.Switch(c, &value, meta.Unavailable())
	} else {
		elem = choiceinput.Toggle(c, &value, meta.Unavailable())
	}
	checked, id, onClick, onAction := item.Checked, item.ID, item.OnClick, o.OnAction
	return elem.OnChange(func() {
		if !hostValid() {
			return
		}
		*checked = value
		invokeItemCallbacks(id, onClick, onAction)
	})
}

func renderInlineActionOrToggle(c *ui.Context, item Item, itemW float32, o Options, hostValid func() bool) ui.Element {
	iconOnly := itemMeta(item).IsInlineIconOnly()
	var elem ui.Element
	if item.Checked != nil {
		elem = inlineChoice(c, item, o, hostValid)
	} else {
		id, onClick, onAction := item.ID, item.OnClick, o.OnAction
		elem = ui.ButtonBase(c).OnClick(func() {
			if hostValid() {
				invokeItemCallbacks(id, onClick, onAction)
			}
		})
	}

	cutout := applyInlineToolbarFace(c, elem, item, iconOnly, item.Checked != nil && *item.Checked, false, o)
	elem.FontSize(o.FontSize).Width(itemW).Shrink(0)
	decorateAccessibility(c, elem, item, iconOnly)
	renderInlineItemBody(c, elem, item, cutout, o)
	return elem
}

func renderInlineMenuTrigger(c *ui.Context, open *bool, item Item, itemW float32, o Options) ui.MenuParts {
	parts := ui.MenuBase(c, open)
	iconOnly := itemMeta(item).IsInlineIconOnly()
	cutout := applyInlineToolbarFace(c, parts.Trigger, item, iconOnly, false, parts.Open(), o)
	parts.Trigger.FontSize(o.FontSize).Width(itemW).Shrink(0)
	decorateAccessibility(c, parts.Trigger, item, iconOnly)
	renderInlineItemBody(c, parts.Trigger, item, cutout, o)
	return parts
}

func renderInlineSwitch(c *ui.Context, item Item, itemW float32, o Options, hostValid func() bool) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	disabled := itemMeta(item).Unavailable()
	pad, gap := toolbarSizeSpacing(t, o.Size)

	elem := inlineChoice(c, item, o, hostValid).
		Width(itemW).Height(o.Size.Height()).Padding(0, pad).Gap(gap).Shrink(0).
		Radius(tok.Radius.Control).FontSize(o.FontSize).FontWeight(500).
		Disabled(disabled).Busy(item.Busy).Center()
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(1)

	face := toolbarcore.ResolveSwitchFace(uiColorOps(&tok), inlineFacePalette(&tok), toolbarcore.SwitchFaceInput{
		Subtle: item.Variant == VariantSubtle, Unavailable: disabled,
		Hovered: elem.Hovered(), Pressed: elem.Pressed(), Chrome: o.Chrome, DarkMode: tok.Mode == theme.AppearanceDark,
	})
	if face.ApplyBorder {
		elem.Border(1, face.Border)
	}
	elem.Background(face.Background).TextColor(face.Text)
	decorateAccessibility(c, elem, item, false)
	renderInlineItemBody(c, elem, item, face.Cutout, o)
	return elem
}

func renderCompactSwitchTrack(c *ui.Context, owner ui.Element, host ui.Color, on bool, size theme.ControlSize, disabled, reduced bool) {
	tok := theme.TokensOf(c)
	trackW, trackH, thumbSz := toolbarcore.SwitchTrackDims(coreSize(size))
	offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
	offThumb, onThumb := tok.Text.Secondary, tok.Action.OnPrimary
	if tok.Traits.FlatRestingSurfaces {
		offTrack, onTrack = tok.Surface.Canvas, tok.Text.Primary
		offThumb, onThumb = tok.Text.Muted, tok.Surface.Canvas
	}
	rim := tok.Border.Control
	if tok.Traits.StrokeElevation {
		rim = tok.Text.Primary
	}
	var shadow theme.ShadowSpec
	if !tok.Traits.SuppressShadows {
		shadow = tok.Shadow.Subtle
	}
	choiceface.SwitchTrack(c, owner, choiceface.SwitchTrackOptions{
		Width: trackW, Height: trackH, ThumbSize: thumbSz, On: on,
		Pressed: owner.Pressed(), Disabled: disabled, ReduceMotion: reduced,
		Colors: func(pos float32) choiceface.SwitchColors {
			if disabled {
				return choiceface.SwitchColors{Track: tok.Disabled.Surface, Thumb: tok.Disabled.Icon, Edge: tok.Disabled.Border}
			}
			track := offTrack.Mix(onTrack, pos)
			backdrop := theme.Composite(track, host)
			thumb := offThumb.Mix(onThumb, pos)
			if theme.ContrastRatio(thumb, backdrop) < theme.ContrastNonText {
				thumb = paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
			}
			var glow ui.Color
			if !tok.Traits.SuppressShadows {
				glow = tok.Border.Strong.Mix(onTrack, pos)
			}
			return choiceface.SwitchColors{
				Track: track, Thumb: thumb, Edge: tok.Border.Control.Alpha(1 - pos),
				ThumbRim: rim, ThumbShadow: shadow, PressGlow: glow,
			}
		},
	})
}
