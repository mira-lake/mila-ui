package toolbar

import (
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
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

	button.StyleButton(trig, button.Style{
		Variant:  button.Quiet,
		Size:     opts.Size,
		IconOnly: true,
	}).Disabled(readNativeDisabled).Label(resolvedLabel).Tooltip(resolvedLabel).FocusRingOffset(1)

	readMoreBadge := func() *badge.Item {
		if opts.MoreBadge == nil {
			return nil
		}
		return opts.MoreBadge()
	}

	type summaryBadgeSnap struct {
		bo badge.Item
		ok bool
	}
	summaryMemo := ui.NewMemoFunc(func() *summaryBadgeSnap {
		bo, ok := summarizeOverflowBadge(readSnap(), opts.OverflowSummary, readMoreBadge(), readVisualDisabled())
		return &summaryBadgeSnap{bo: bo, ok: ok}
	}, nil)
	trig.Description(func() string {
		sm := summaryMemo.Get()
		if !sm.ok {
			return ""
		}
		if readMoreBadge() == nil || sm.bo.Label == "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarMoreAttention", nil)
		}
		return i18n.BadgeAccessibleSummaryIn(c, badge.Visible(sm.bo), sm.bo.Label, badge.DisplayText(sm.bo), uint8(sm.bo.Presence), sm.bo.Dot)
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
		attrs := []s.Attr{
			s.Width(w),
			s.Height(opts.Size.Height()),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(0),
			s.Gap(0),
		}
		if tok.Traits.StrokeElevation {
			attrs = append(attrs, blackToolbarActionAttr(tok, open, hov, false, dis))
			return s.Of(attrs...)
		}
		if !dis && open {
			ov := s.Background(tok.Surface.Pressed)
			attrs = append(attrs, ov, s.Hover(ov), s.Pressed(ov))
		}
		return s.Of(attrs...)
	}))

	var paintFocus bool
	ui.Effect(func() {
		if !trig.Valid() {
			return
		}
		tok := tokens.Get()
		if tok.Traits.StrokeElevation {
			trig.FocusRing(false)
			paintFocus = !readVisualDisabled() && trig.FocusVisible()
			trig.Repaint()
		} else {
			paintFocus = false
			tok.ConfigureFocusRing(trig, false).FocusRingOffset(1)
		}
	})
	trig.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if paintFocus && !p.Disabled() {
			tok := tokens.Peek()
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		}
	})

	iconSz := opts.Size.IconSize()
	renderIcon := func() {
		toolbarGlyph(resolvedIcon, func() float32 { return min(iconSz, readSnap().moreW) })
	}

	trig.Children(func() {
		ui.Show(func() bool { return summaryMemo.Get().ok }, func() {
			mountToolbarBadgeBox(func() badge.Item {
				sm := summaryMemo.Get()
				if !sm.ok {
					return badge.Item{Invisible: true}
				}
				co := cutoutMemo.Get()
				return compactBadge(sm.bo, &co)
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

	parts.Popup(func(panel ui.Element) {
		mount.MirrorDirection(panel, m.dirReader)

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

		mountMenuLevel(func() []string {
			var keys []string
			for _, g := range readSnap().foldedGroups {
				keys = append(keys, g.key)
				for _, it := range g.items {
					keys = append(keys, it.key)
				}
			}
			return keys
		}, func(add func(string, string) *menuTarget) {
			for _, group := range readers.UntrackValue(readSnap).foldedGroups {
				gKey := group.key
				readGroup := func() foldedGroupSnap { return readSnap().foldedGroupByKey[gKey] }

				grpBox := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				grpBox.Role(ui.RoleGroup).Label(func() string { return readGroup().label })
				grpBox.Children(func() {
					m.groupHeading(
						func() string { return readGroup().label },
						func() bool { return readGroup().separator },
						panelTokens, nil,
					)
					for _, item := range group.items {
						iKey := item.key
						readLive := func() overflowEntry {
							if fi := readSnap().foldedItemByKey[iKey]; fi != nil {
								return foldedEntry(fi.item)
							}
							return overflowEntry{Entry: menu.Entry{Disabled: true}}
						}
						entry := ui.NewMemoFunc(func() *overflowEntry {
							v := readLive()
							return &v
						}, nil)
						readLead := func() bool { return readGroup().leadSlot }
						m.row(
							parts,
							panelTokens,
							func() overflowEntry { return *entry.Get() },
							readLive,
							readLead,
							func() float32 { return 0 },
							nil,
							toolbarcore.MenuPath{},
							nil,
							add(gKey, iKey),
						)
					}
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 12})
}

func (m *overflowMenu) groupHeading(readLabel func() string, readSep func() bool, tokens ui.Reader[*theme.Tokens], action func()) {
	ui.Show(readSep, func() {
		divider.Divider(divider.Options{Hairline: true}).Style(s.Margin(4, 6))
	})
	if action != nil {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(4, 10), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Text(readLabel).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), paintutil.Caption(tokens))
			action()
		})
		return
	}
	ui.Show(func() bool { return readLabel() != "" }, func() {
		ui.Text(readLabel).Style(
			s.Padding(6, 10),
			paintutil.Caption(tokens),
		)
	})
}

type subLevelGroupSnap struct {
	key       string
	gKey      toolbarcore.IdentityKey
	action    string
	label     string
	separator bool
	items     []string
	itemByKey map[string]subLevelItemSnap
}

type subLevelItemSnap struct {
	eKey  toolbarcore.IdentityKey
	entry menu.Entry
}

type subLevelSnap struct {
	groups     []subLevelGroupSnap
	groupByKey map[string]subLevelGroupSnap
}

func snapshotMenuGroups(groups []menu.MenuGroup) subLevelSnap {
	if len(groups) == 0 {
		return subLevelSnap{}
	}
	var grpTracker, itemTracker toolbarcore.OccurrenceTracker
	defer grpTracker.Reset()
	defer itemTracker.Reset()
	var sepTracker toolbarcore.GroupSeparatorTracker

	out := make([]subLevelGroupSnap, 0, len(groups))
	byKey := make(map[string]subLevelGroupSnap, len(groups))
	for gi := range groups {
		grp := &groups[gi]
		gk := grpTracker.Next(grp.ID)
		show, sep, _ := sepTracker.Next(len(grp.Items) > 0)
		if !show {
			continue
		}
		gElemKey := toolbarcore.EncodeScopedKey("ovf-sub-grp", gk)
		itemTracker.Reset()
		items := make([]string, len(grp.Items))
		itemMap := make(map[string]subLevelItemSnap, len(grp.Items))
		for ei := range grp.Items {
			me := grp.Items[ei]
			ek := itemTracker.Next(me.ID)
			// The path uses occurrence for live resolution. Anonymous and
			// repeated rows also need a mount identity that retires their
			// descendants if a different parent takes the same slot.
			firstSlot := ei + 1
			if ek.Occurrence > 1 {
				firstSlot = 0
			}
			eElemKey := toolbarcore.InlineItemKey(0, me.ID, me.Label, ei, firstSlot).ElementKey()
			sn := subLevelItemSnap{eKey: ek, entry: me}
			items[ei] = eElemKey
			itemMap[eElemKey] = sn
		}
		gs := subLevelGroupSnap{
			key:       gElemKey,
			gKey:      gk,
			label:     grp.Label,
			separator: sep,
			items:     items,
			itemByKey: itemMap,
		}
		if menucore.CanDispatchGroupAction(grp.ActionLabel != "", grp.OnAction != nil) {
			gs.action = grp.ActionLabel
		}
		out = append(out, gs)
		byKey[gElemKey] = gs
	}
	return subLevelSnap{groups: out, groupByKey: byKey}
}

func (m *overflowMenu) groups(
	parts *ui.MenuParts,
	panelTokens ui.Reader[*theme.Tokens],
	readRootChildren func() []menu.MenuGroup,
	readGroups func() []menu.MenuGroup,
	pathPrefix toolbarcore.MenuPath,
	readPrefixWidth func() float32,
	ancestors func() *toolbarcore.AncestorChain,
) {
	snapMemo := ui.NewMemoFunc(func() *subLevelSnap {
		snapshot := snapshotMenuGroups(readGroups())
		return &snapshot
	}, nil)
	mountMenuLevel(func() []string {
		var keys []string
		for _, g := range snapMemo.Get().groups {
			keys = append(keys, g.key)
			if g.action != "" {
				keys = append(keys, "action")
			}
			keys = append(keys, g.items...)
		}
		return keys
	}, func(add func(string, string) *menuTarget) {
		for _, group := range snapMemo.Peek().groups {
			gElemKey := group.key
			readGrp := func() subLevelGroupSnap { return snapMemo.Get().groupByKey[gElemKey] }

			box := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			box.Role(ui.RoleGroup).Label(func() string { return readGrp().label })
			box.Children(func() {
				var action func()
				if group.action != "" {
					key := group.gKey
					action = func() {
						m.headerAction(parts, panelTokens, func() string { return readGrp().action }, add(gElemKey, "action"), func() {
							invokeGroupAction(readers.UntrackValue(readRootChildren), pathPrefix, key)
						})
					}
				}
				m.groupHeading(func() string { return readGrp().label }, func() bool { return readGrp().separator }, panelTokens, action)
				for _, eElemKey := range group.items {
					readItemSnap := func() subLevelItemSnap { return readGrp().itemByKey[eElemKey] }
					initGKey := readers.UntrackValue(readGrp).gKey
					initEKey := readers.UntrackValue(readItemSnap).eKey
					entryPath := toolbarcore.AppendMenuPath(pathPrefix, toolbarcore.MenuPathStep{Group: initGKey, Entry: initEKey})
					entry := ui.NewMemoFunc(func() *overflowEntry {
						me := readItemSnap().entry
						oe := overflowEntry{Entry: me, isSwitch: me.Control == menu.ControlSwitch && !readers.IsNil(me.Checked)}
						oe.KeepOpen = menucore.EntryKeepOpen(me.KeepOpen, !readers.IsNil(me.Checked), toMenuCoreControl(me.Control))
						oe.Disabled = toolbarcore.MenuEntryDisabled(me.Disabled, len(me.Children) > 0, readers.Writable(me.Checked), m.onAction != nil)
						return &oe
					}, nil)
					m.row(
						parts,
						panelTokens,
						func() overflowEntry { return *entry.Get() },
						nil,
						readers.True,
						readPrefixWidth,
						readRootChildren,
						entryPath,
						ancestors,
						add(gElemKey, eElemKey),
					)
				}
			})
		}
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
				HasChecked:           !readers.IsNil(e.Checked),
				HasSelected:          !readers.IsNil(e.Selected),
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
