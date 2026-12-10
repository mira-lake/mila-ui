package toolbar

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item Item) unavailable() bool { return item.Disabled || item.Busy }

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
	s := badge.AccessibleSummary(c, bo)
	if s == "" {
		return ""
	}
	if txt := badge.BadgeDisplayText(bo); txt != "" && bo.Label != "" && !strings.Contains(bo.Label, txt) {
		return bo.Label + ": " + txt
	}
	return s
}

func accessibleDescription(c *ui.Context, description string, iconBadge, trailingBadge *badge.Options, filterValue string, avatar *badge.PresenceAvatarOptions) string {
	var parts []string
	if description != "" {
		parts = append(parts, description)
	}
	if avatar != nil && !avatar.Invisible && avatar.Presence != badge.PresenceNone {
		status := avatar.StatusLabel
		if status == "" {
			status = badge.PresenceText(c, avatar.Presence)
		}
		parts = append(parts, status)
	}
	if iconBadge != nil {
		if s := formatToolbarBadgeSummary(c, *iconBadge); s != "" {
			parts = append(parts, s)
		}
	}
	if trailingBadge != nil && (trailingBadge.Label != "" || filterValue == "") {
		if s := formatToolbarBadgeSummary(c, *trailingBadge); s != "" && (len(parts) == 0 || parts[len(parts)-1] != s) {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " \u00b7 ")
}

func itemTooltipText(item Item, iconOnly bool) string {
	if item.Tooltip != "" {
		return item.Tooltip
	}
	hasHint := item.Shortcut != nil && item.Shortcut.Hint != ""
	if !iconOnly && !hasHint {
		return ""
	}
	if hasHint && item.Label != "" {
		return item.Label + " (" + item.Shortcut.Hint + ")"
	}
	return item.Label
}

func renderInlineItemBody(c *ui.Context, elem ui.Element, item Item, cutout ui.Color, o Options) {
	disabled := elem.IsDisabled()
	isSwitch := item.isSwitch()
	iconSz := o.Size.IconSize()
	badges := classifyItemBadges(item)
	reduced := motion.Reduced(c, o.ReduceMotion)

	elem.Children(func() {
		if item.Icon != nil {
			renderGlyph := func() {
				ui.Box(c).Size(iconSz, iconSz).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, item.Icon).Size(iconSz, iconSz).AccessHidden(true)
				})
			}
			if badges.corner != nil {
				bo := compactBadge(*badges.corner, disabled, reduced, &cutout)
				c.Key("corner-badge")
				badge.BadgeBox(c, bo, renderGlyph)
			} else {
				c.Key("icon")
				renderGlyph()
			}
		}
		if item.ShowLabel || item.Icon == nil {
			if item.Label != "" {
				ui.Text(c, item.Label).SingleLine().Shrink(0).AccessHidden(isSwitch)
			}
		}
		if badges.fallbackIcon != nil {
			bo := compactBadge(*badges.fallbackIcon, disabled, reduced, nil)
			c.Key("fallback-icon-badge")
			badge.Badge(c, bo)
		}
		if value := item.filterValue(); value != "" {
			filterCounter(c, value, disabled)
		} else if badges.trailing != nil {
			bo := compactBadge(*badges.trailing, disabled, reduced, nil)
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if item.hasSubmenu() {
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
func inlineChoice(c *ui.Context, item Item, o Options) ui.Element {
	value := *item.Checked
	var elem ui.Element
	if item.isSwitch() {
		elem = choiceinput.Switch(c, &value, item.unavailable())
	} else {
		elem = choiceinput.Toggle(c, &value, item.unavailable())
	}
	checked, id, onClick, onAction := item.Checked, item.ID, item.OnClick, o.OnAction
	return elem.OnChange(func() {
		*checked = value
		invokeItemCallbacks(id, onClick, onAction)
	})
}

func renderInlineActionOrToggle(c *ui.Context, item Item, itemW float32, o Options) ui.Element {
	iconOnly := isInlineIconOnly(item)
	var elem ui.Element
	if item.Checked != nil {
		elem = inlineChoice(c, item, o)
	} else {
		id, onClick, onAction := item.ID, item.OnClick, o.OnAction
		elem = ui.ButtonBase(c).OnClick(func() { invokeItemCallbacks(id, onClick, onAction) })
	}

	cutout := applyInlineToolbarFace(c, elem, item, iconOnly, item.Checked != nil && *item.Checked, false, o)
	elem.FontSize(o.FontSize).Width(itemW).Shrink(0)
	decorateAccessibility(c, elem, item, iconOnly)
	renderInlineItemBody(c, elem, item, cutout, o)
	return elem
}

func renderInlineMenuTrigger(c *ui.Context, open *bool, item Item, itemW float32, o Options) ui.MenuParts {
	parts := ui.MenuBase(c, open)
	iconOnly := isInlineIconOnly(item)
	cutout := applyInlineToolbarFace(c, parts.Trigger, item, iconOnly, false, parts.Open(), o)
	parts.Trigger.FontSize(o.FontSize).Width(itemW).Shrink(0)
	decorateAccessibility(c, parts.Trigger, item, iconOnly)
	renderInlineItemBody(c, parts.Trigger, item, cutout, o)
	return parts
}

func renderInlineSwitch(c *ui.Context, item Item, itemW float32, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	disabled := item.unavailable()
	pad, gap := toolbarSizeSpacing(t, o.Size)
	h := o.Size.Height()

	elem := inlineChoice(c, item, o).
		Width(itemW).Height(h).Padding(0, pad).Gap(gap).Shrink(0).
		Radius(tok.Radius.Control).FontSize(o.FontSize).FontWeight(500).
		Disabled(disabled).Busy(item.Busy).Center()
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(1)

	bg := ui.Transparent
	cutout := tok.Surface.Canvas
	if o.Chrome {
		cutout = tok.Surface.Base
	}
	base := cutout
	if item.Variant == VariantSubtle {
		bg = subtleToolbarFill(tok, o)
		cutout = theme.Composite(bg, base)
		elem.Border(1, tok.Border.Subtle)
	}
	if !disabled {
		if elem.Pressed() {
			bg = tok.Surface.Pressed
			cutout = theme.Composite(tok.Surface.Pressed, base)
		} else if elem.Hovered() {
			bg = tok.Surface.Hover
			cutout = theme.Composite(tok.Surface.Hover, base)
		}
	}
	ink := tok.Text.Primary
	if disabled {
		ink = tok.Disabled.Text
		if item.Variant == VariantSubtle {
			bg = tok.Disabled.Surface
			cutout = theme.Composite(bg, base)
			elem.Border(1, tok.Disabled.Border)
		}
	}
	elem.Background(bg).TextColor(ink)
	decorateAccessibility(c, elem, item, false)

	renderInlineItemBody(c, elem, item, cutout, o)

	return elem
}

func renderCompactSwitchTrack(c *ui.Context, owner ui.Element, host ui.Color, on bool, size theme.ControlSize, disabled, reduced bool) {
	tok := theme.TokensOf(c)
	trackW, trackH, thumbSz := inlineSwitchTrackDims(size)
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
		Width:        trackW,
		Height:       trackH,
		ThumbSize:    thumbSz,
		On:           on,
		Pressed:      owner.Pressed(),
		Disabled:     disabled,
		ReduceMotion: reduced,
		Colors: func(pos float32) choiceface.SwitchColors {
			if disabled {
				return choiceface.SwitchColors{
					Track: tok.Disabled.Surface,
					Thumb: tok.Disabled.Icon,
					Edge:  tok.Disabled.Border,
				}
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
				Track:       track,
				Thumb:       thumb,
				Edge:        tok.Border.Control.Alpha(1 - pos),
				ThumbRim:    rim,
				ThumbShadow: shadow,
				PressGlow:   glow,
			}
		},
	})
}
