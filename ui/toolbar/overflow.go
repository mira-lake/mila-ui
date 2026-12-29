package toolbar

import (
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func badgeSeverityRank(bo *badge.Item) int {
	if bo == nil {
		return 0
	}
	var p toolbarcore.Presence
	switch bo.Presence {
	case badge.PresenceOnline:
		p = toolbarcore.PresenceOnline
	case badge.PresenceBusy:
		p = toolbarcore.PresenceBusy
	case badge.PresenceDegraded:
		p = toolbarcore.PresenceDegraded
	case badge.PresenceOffline:
		p = toolbarcore.PresenceOffline
	case badge.PresenceError:
		p = toolbarcore.PresenceError
	}
	var t toolbarcore.BadgeTone
	switch bo.Tone {
	case badge.Brand:
		t = toolbarcore.ToneBrand
	case badge.Accent:
		t = toolbarcore.ToneAccent
	case badge.Success:
		t = toolbarcore.ToneSuccess
	case badge.Warning:
		t = toolbarcore.ToneWarning
	case badge.Danger:
		t = toolbarcore.ToneDanger
	}
	return toolbarcore.BadgeSeverityRank(badge.Visible(*bo), p, t)
}

func summarizeOverflowBadge(snap *layoutSnapshot, summary OverflowSummary, moreBadge *badge.Item, disabled bool) (badge.Item, bool) {
	if moreBadge != nil && badge.Visible(*moreBadge) {
		bo := *moreBadge
		bo.Size = badge.Small
		return bo, true
	}
	if summary == OverflowSummaryNone || disabled || !snap.hasMore {
		return badge.Item{}, false
	}
	bestRank := 0
	var chosen *badge.Item
	for _, fg := range snap.foldedGroups {
		for _, fi := range fg.items {
			if itemMeta(fi.item).Unavailable() {
				continue
			}
			if r := badgeSeverityRank(fi.item.IconBadge); r > bestRank {
				bestRank = r
				chosen = fi.item.IconBadge
			}
			if r := badgeSeverityRank(fi.item.Badge); r > bestRank {
				bestRank = r
				chosen = fi.item.Badge
			}
		}
	}
	if chosen == nil {
		return badge.Item{}, false
	}
	return badge.Item{Dot: true, Tone: chosen.Tone, Presence: chosen.Presence, Color: chosen.Color, Size: badge.Small}, true
}

func renderMoreTrigger(
	c *ui.Context,
	moreOpenSig *ui.Signal[bool],
	readSnap func() *layoutSnapshot,
	opts Options,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	tokens ui.Reader[*theme.Tokens],
	canOpen func() bool,
	onBlock func(),
) *ui.MenuParts {
	parts := ui.MenuBase(moreOpenSig)
	trig := parts.Trigger
	hoveredSig := ui.NewSignal(false).OwnedWrite()

	guardMenuTrigger(trig, canOpen, onBlock)
	trig.OnHover(hoveredSig.Set)

	resolvedLabel := func() string {
		if l := prop.ReadText(opts.MoreLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarMore", nil)
	}
	moreIcon := opts.MoreIcon
	if moreIcon == nil {
		moreIcon = icons.EllipsisVertical()
	}
	resolvedIcon := func() *ui.SVG { return moreIcon }

	buttonface.StyleButton(trig, buttonface.Style{
		Variant:  buttonface.Quiet,
		Size:     opts.Size,
		IconOnly: true,
	}, buttonface.StyleOpts{
		ApplySize:     true,
		TabStop:       prop.True,
		SkipFocusRing: true,
		Tokens:        tokens,
	}).Disabled(readNativeDisabled).Label(resolvedLabel).Tooltip(resolvedLabel).FocusRingOffset(1)

	readMoreBadge := func() *badge.Item {
		if opts.MoreBadge == nil {
			return nil
		}
		return opts.MoreBadge()
	}

	var (
		curSummary   badge.Item
		curSummaryOK bool
		hasSummary   bool
	)
	summaryVer := readers.VersionMemo(func() bool {
		bo, ok := summarizeOverflowBadge(readSnap(), opts.OverflowSummary, readMoreBadge(), readVisualDisabled())
		if hasSummary && ok == curSummaryOK && (!ok || bo == curSummary) {
			return false
		}
		hasSummary = true
		curSummary, curSummaryOK = bo, ok
		return true
	})
	trig.Description(func() string {
		_ = summaryVer.Get()
		if !curSummaryOK {
			return ""
		}
		if readMoreBadge() == nil || curSummary.Label == "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarMoreAttention", nil)
		}
		return i18n.BadgeAccessibleSummaryIn(c, badge.Visible(curSummary), curSummary.Label, badge.DisplayText(curSummary), uint8(curSummary.Presence), curSummary.Dot)
	})

	cutoutMemo := ui.NewMemo(func() s.Color {
		tok := tokens.Get()
		cutout := tok.Surface.Canvas
		if opts.Chrome {
			cutout = tok.Surface.Base
		}
		if !readVisualDisabled() {
			if moreOpenSig.Get() {
				return tok.RestingSurface(theme.Composite(tok.Surface.Pressed, cutout))
			}
			if hoveredSig.Get() {
				return tok.RestingSurface(theme.Composite(tok.Surface.Hover, cutout))
			}
		}
		return tok.RestingSurface(cutout)
	})

	trig.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		w := readSnap().moreW
		dis := readVisualDisabled()
		open := moreOpenSig.Get()
		hov := hoveredSig.Get()
		return s.Of(
			s.Width(w),
			s.Height(opts.Size.Height()),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(0),
			s.Gap(0),
			themerecipe.ToolbarOverflowTriggerAttr(tok, open, hov, false, dis),
		)
	}))

	ui.Effect(func() {
		if !trig.Valid() {
			return
		}
		tok := tokens.Get()
		trig.FocusRingColor(tok.Focus.Ring).FocusRingOffset(1).FocusRing(themerecipe.ComposerFocus(tok).NativeRing)
	})
	trig.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := tokens.Peek()
		ring := themerecipe.StrokeFocusRingOverlay(tok, r.X, r.Y, r.W, r.H, tok.Radius.Control)
		if ring.Width <= 0 || p.Disabled() || !trig.Valid() || !ui.Untrack(trig.FocusVisible) || ui.Untrack(readVisualDisabled) {
			return
		}
		if ring.Halo.A > 0 {
			p.Border(ui.Rect{X: ring.X - 2, Y: ring.Y - 2, W: ring.W + 4, H: ring.H + 4}, ring.Halo, 2, ring.Radius+2)
		}
		p.Border(ui.Rect{X: ring.X, Y: ring.Y, W: ring.W, H: ring.H}, ring.Ring, ring.Width, ring.Radius)
	})

	iconSz := opts.Size.IconSize()
	renderIcon := func() {
		toolbarGlyph(resolvedIcon, func() float32 { return min(iconSz, readSnap().moreW) })
	}

	trig.Children(func() {
		ui.Show(func() bool { _ = summaryVer.Get(); return curSummaryOK }, func() {
			mountToolbarBadgeBox(func() badge.Item {
				_ = summaryVer.Get()
				if !curSummaryOK {
					return badge.Item{Invisible: true}
				}
				co := cutoutMemo.Get()
				return compactBadge(curSummary, &co)
			}, readVisualDisabled, renderIcon)
		}, renderIcon)
	})
	return parts
}

func measureOverflowPanelWidth(
	c *ui.Context,
	mt *textmeasure.Table,
	tok *theme.Tokens,
	snap *layoutSnapshot,
	fontSize, menuWidth float32,
) float32 {
	const winW = math.MaxFloat32
	var calc toolbarcore.OverflowWidthCalc
	if width, ok := calc.ResolveExplicit(menuWidth, winW); ok {
		return width
	}
	font := nativeFont(tok)
	for _, fg := range snap.foldedGroups {
		leadSlot := fg.leadSlot
		for _, fi := range fg.items {
			it := &fi.item
			meta := itemMeta(*it)
			labelWeight := s.Regular
			if meta.IsSwitch() {
				labelWeight = s.Medium
			}
			lw := textmeasure.WidthIn(c, mt, it.Label, font, fontSize, labelWeight, "")
			var descW, trailingW, fallbackW, shortcutW float32
			if it.Description != "" {
				descW = textmeasure.WidthIn(c, mt, it.Description, font, tok.Typography.Caption, s.Regular, "")
			}
			hasTrailing := it.Badge != nil && badge.Visible(*it.Badge)
			if hasTrailing {
				trailingW = measureTrailingBadge(c, mt, tok, *it, *it.Badge)
			}
			hasFallback := it.Icon == nil && it.IconBadge != nil && badge.Visible(*it.IconBadge)
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, mt, tok, *it.IconBadge)
			}
			hasShortcut := it.Shortcut != nil && it.Shortcut.Hint != ""
			if hasShortcut {
				shortcutW = textmeasure.WidthIn(c, mt, it.Shortcut.Hint, font, tok.Typography.Caption, s.Regular, "")
			}
			// Reserve the check slot for the lifetime of a toggle. Checking
			// one item should not resize the popup or remeasure all its rows.
			hasCheckedIcon := !meta.IsSwitch() && !meta.HasSubmenu() && it.Icon != nil && !readers.IsNil(it.Checked)
			calc.AddRow(toolbarcore.OverflowRowMetrics{
				IsSwitch:             meta.IsSwitch(),
				HasIcon:              meta.HasIcon,
				LeadSlot:             leadSlot,
				HasDescription:       it.Description != "",
				HasTrailingBadge:     hasTrailing,
				HasFallbackIconBadge: hasFallback,
				HasShortcutHint:      hasShortcut,
				HasSubmenu:           meta.HasSubmenu(),
				HasCheckedIcon:       hasCheckedIcon,
				IconDefault:          theme.IconDefault,
				IconSmall:            theme.IconSmall,
				SpaceInline:          theme.SpaceInline,
				MeasuredLabelW:       lw,
				MeasuredDescW:        descW,
				TrailingBadgeW:       trailingW,
				FallbackIconBadgeW:   fallbackW,
				MeasuredShortcutW:    shortcutW,
			})
		}
	}
	return calc.Finish(winW)
}

type overflowMenu struct {
	c             weak.Pointer[ui.Context]
	mt            *textmeasure.Table
	alive         *bool
	dirReader     ui.Reader[ui.Direction]
	readFontSize  func() float32
	menuWidth     float32
	menuMaxHeight float32
	readDisabled  func() bool
	onAction      func(string)
	reduced       ui.Reader[bool]
	available     func() bool
	activePress   *ui.Signal[bool]
	drag          *overlay.MenuDrag
}

func buildOverflowPopup(
	m *overflowMenu,
	parts *ui.MenuParts,
	readSnap func() *layoutSnapshot,
	moreLabel prop.Text,
) {
	resolvedLabel := func() string {
		if l := prop.ReadText(moreLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(m.c.Value()), "toolbarMore", nil)
	}

	var escape mount.EscapePress
	escape.Bind(parts.Trigger)
	m.drag = overlay.BindMenuDrag(parts.Trigger, true)
	parts.Popup(func(panel ui.Element) {
		m.drag.Panel(panel)
		mount.MirrorDirection(panel, m.dirReader)
		escape.Panel(panel)

		panelTokens := paintutil.ObserveTheme(panel)
		c := m.c.Value()
		if c == nil {
			return
		}
		winSize := c.Size()
		menu.StyleMenuPanel(panel).Label(resolvedLabel)

		natural := ui.NewMemo(func() float32 {
			_ = c.Locale()
			_ = c.Zoom()
			return measureOverflowPanelWidth(c, m.mt, panelTokens.Get(), readSnap(), m.readFontSize(), m.menuWidth)
		})
		panel.Style(s.Dynamic(func() s.Attr {
			sz := winSize.Get()
			fs := m.readFontSize()
			panelW := toolbarcore.ClampPopupWidth(natural.Get(), sz.Width)
			maxH := toolbarcore.PopupMaxHeight(m.menuMaxHeight, sz.Height)
			minW := min(toolbarcore.OverflowPanelFallbackMinWidth, panelW)
			return s.Of(
				s.FontSize(fs),
				s.Width(panelW),
				s.MinWidth(minW),
				s.MaxWidth(panelW),
				s.MaxHeight(maxH),
			)
		}))

		mountMenuLevel(c, panel, func() []string {
			var keys []string
			for _, g := range readSnap().foldedGroups {
				keys = append(keys, g.key)
				for _, it := range g.items {
					keys = append(keys, it.key)
				}
			}
			return keys
		}, func(add func(string) *menuTarget) {
			for _, group := range readers.UntrackValue(readSnap).foldedGroups {
				gKey := group.key
				readGroup := func() foldedGroupSnap { return readSnap().foldedGroupByKey[gKey] }

				grpBox := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				grpBox.Role(ui.RoleGroup).Label(func() string { return readGroup().label })
				grpBox.Children(func() {
					groupHeading(
						func() string { return readGroup().label },
						func() bool { return readGroup().separator },
						panelTokens,
					)
					for _, item := range group.items {
						iKey := item.key
						readItem := func() Item {
							if fi := readSnap().foldedItemByKey[iKey]; fi != nil {
								return fi.item
							}
							return Item{Disabled: true}
						}
						m.row(parts, panelTokens, readItem, func() bool { return readGroup().leadSlot }, add(iKey))
					}
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 12})
}

func groupHeading(readLabel func() string, readSep func() bool, tokens ui.Reader[*theme.Tokens]) {
	ui.Show(readSep, func() {
		divider.Divider(divider.Options{Hairline: true}).Style(s.Margin(4, 6))
	})
	ui.Show(func() bool { return readLabel() != "" }, func() {
		ui.Text(readLabel).Style(
			s.Padding(6, 10),
			paintutil.Caption(tokens),
		)
	})
}

func childMenuDimensions(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, groups []menu.MenuGroup, menuWidth, fontSize float32) (width, prefixW float32) {
	font := nativeFont(tok)
	measure := func(text, f string, size float32, weight s.Weight) float32 {
		return textmeasure.WidthIn(c, mt, text, f, size, weight, "")
	}
	var calc toolbarcore.SubmenuWidthCalc
	for _, g := range groups {
		for _, e := range g.Items {
			if e.Prefix != "" {
				calc.ObservePrefix(measure(e.Prefix, tok.Typography.MonoFont, tok.Typography.Caption, s.Regular))
			}
		}
	}
	if w, pw, ok := calc.ResolveExplicit(menuWidth); ok {
		return w, pw
	}
	for _, g := range groups {
		if len(g.Items) == 0 {
			continue
		}
		var labelW, actionW float32
		if g.Label != "" {
			labelW = measure(g.Label, font, tok.Typography.Caption, s.Regular)
		}
		hasAction := menucore.CanDispatchGroupAction(g.ActionLabel != "", g.OnAction != nil)
		if hasAction {
			actionW = measure(g.ActionLabel, font, tok.Typography.Caption, s.Medium)
		}
		calc.AddGroupHeader(g.Label != "", hasAction, labelW, actionW)

		for _, e := range g.Items {
			var descW, fallbackW, badgeW, valueW, shortcutW float32
			labelW := measure(e.Label, font, fontSize, s.Semibold)
			if e.InlineDescription && e.Description != "" {
				descW = measure("  "+e.Description, font, fontSize, s.Regular)
			} else if e.Description != "" {
				descW = measure(e.Description, font, tok.Typography.Caption, s.Regular)
			}
			hasFallback := e.Icon == nil && e.Avatar == nil && e.IconBadge != nil && badge.Visible(*e.IconBadge)
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, mt, tok, *e.IconBadge)
			}
			hasBadge := e.Badge != nil && badge.Visible(*e.Badge)
			if hasBadge {
				badgeW = measureSmallBadgeWidth(c, mt, tok, *e.Badge)
			}
			if e.Value != "" {
				valueW = measure(e.Value, font, tok.Typography.Caption, s.Regular)
			}
			if e.Shortcut != nil && e.Shortcut.Hint != "" {
				shortcutW = measure(e.Shortcut.Hint, font, tok.Typography.Caption, s.Regular)
			}
			ctrl := toolbarcore.SubmenuControlDefault
			if e.Control == menu.ControlSwitch {
				ctrl = toolbarcore.SubmenuControlSwitch
			} else if e.Control == menu.ControlVisibility {
				ctrl = toolbarcore.SubmenuControlVisibility
			}
			calc.AddEntry(toolbarcore.SubmenuEntryMetrics{
				HasPrefix:            e.Prefix != "",
				HasDescription:       e.Description != "",
				InlineDescription:    e.InlineDescription,
				HasAvatar:            e.Avatar != nil,
				HasFallbackIconBadge: hasFallback,
				HasBadge:             hasBadge,
				HasValue:             e.Value != "",
				HasShortcutHint:      e.Shortcut != nil && e.Shortcut.Hint != "",
				HasChecked:           len(e.Children) == 0 && !readers.IsNil(e.Checked),
				HasSelected:          len(e.Children) == 0 && !readers.IsNil(e.Selected),
				HasChildren:          len(e.Children) > 0,
				HasTrailingIcon:      e.TrailingIcon != nil,
				Control:              ctrl,
				IconDefault:          theme.IconDefault,
				IconSmall:            theme.IconSmall,
				MeasuredLabelW:       labelW,
				MeasuredDescW:        descW,
				FallbackIconBadgeW:   fallbackW,
				BadgeW:               badgeW,
				MeasuredValueW:       valueW,
				MeasuredShortcutW:    shortcutW,
			})
		}
	}
	return calc.Finish()
}
