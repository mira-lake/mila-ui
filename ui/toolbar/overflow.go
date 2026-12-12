package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func badgeSeverityRank(bo *badge.Options) int {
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
	case badge.BadgeBrand:
		t = toolbarcore.ToneBrand
	case badge.BadgeAccent:
		t = toolbarcore.ToneAccent
	case badge.BadgeSuccess:
		t = toolbarcore.ToneSuccess
	case badge.BadgeWarning:
		t = toolbarcore.ToneWarning
	case badge.BadgeDanger:
		t = toolbarcore.ToneDanger
	}
	return toolbarcore.BadgeSeverityRank(badge.BadgeVisible(*bo), p, t)
}

func summarizeOverflowBadge(snap layoutSnapshot, summary OverflowSummary, moreBadge *badge.Options, disabled bool) (badge.Options, bool) {
	if moreBadge != nil && badge.BadgeVisible(*moreBadge) {
		bo := *moreBadge
		bo.Size = badge.BadgeSmall
		return bo, true
	}
	if summary == OverflowSummaryNone || disabled || !snap.hasMore {
		return badge.Options{}, false
	}
	bestRank := 0
	var chosen *badge.Options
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
		return badge.Options{}, false
	}
	return badge.Options{Dot: true, Tone: chosen.Tone, Presence: chosen.Presence, Color: chosen.Color, Size: badge.BadgeSmall}, true
}

func renderMoreTrigger(
	c *ui.Context,
	alive *bool,
	moreOpenSig *ui.Signal[bool],
	readSnap func() layoutSnapshot,
	readMoreLabel func() string,
	readMoreIcon func() *ui.SVG,
	readMoreBadge func() *badge.Options,
	readSummary func() OverflowSummary,
	readSize func() theme.ControlSize,
	readChrome func() bool,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canOpen func() bool,
	onBlock func(),
) *ui.MenuParts {
	parts := ui.MenuBase(moreOpenSig)
	trig := parts.Trigger
	hoveredSig := ui.NewSignal(false).OwnedWrite()

	var primDown bool
	trig.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
			if canOpen != nil && !canOpen() {
				return true
			}
		}
		return false
	})
	trig.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				if canOpen != nil && !canOpen() {
					primDown = false
					if onBlock != nil {
						onBlock()
					}
					return
				}
				primDown = true
			} else {
				primDown = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !primDown || (canOpen != nil && !canOpen()) {
					if onBlock != nil {
						onBlock()
					}
				}
				primDown = false
			}
		case ui.PointerCancel:
			primDown = false
		}
	})
	trig.OnHover(hoveredSig.Set)

	resolvedLabel := func() string {
		if l := readMoreLabel(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarMore", nil)
	}
	resolvedIcon := func() *ui.SVG {
		if ic := readMoreIcon(); ic != nil {
			return ic
		}
		return icons.EllipsisVertical()
	}

	initSize := ui.Untrack(readSize)
	button.StyleButton(trig, button.Style{
		Variant:          button.Quiet,
		Size:             initSize,
		IconOnly:         true,
		DisabledFunc:     readNativeDisabled,
		ReduceMotionFunc: reduced.Get,
	}).Label(resolvedLabel).Tooltip(resolvedLabel).FocusRingOffset(1)

	type summaryBadgeSnap struct {
		bo badge.Options
		ok bool
	}
	summaryMemo := ui.NewMemoFunc(func() summaryBadgeSnap {
		bo, ok := summarizeOverflowBadge(readSnap(), readSummary(), readMoreBadge(), readVisualDisabled())
		return summaryBadgeSnap{bo: bo, ok: ok}
	}, nil)
	hasSummary := ui.NewMemo(func() bool {
		return summaryMemo.Get().ok
	})

	trig.Description(func() string {
		sm := summaryMemo.Get()
		if !sm.ok {
			return ""
		}
		if readMoreBadge() == nil || sm.bo.Label == "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarMoreAttention", nil)
		}
		return badge.AccessibleSummaryIn(c, sm.bo)
	})

	cutoutMemo := ui.NewMemo(func() s.Color {
		tok := tokens.Get()
		cutout := tok.Surface.Canvas
		if readChrome() {
			cutout = tok.Surface.Base
		}
		if tok.Traits.StrokeElevation {
			return tok.Surface.Canvas
		}
		if !readVisualDisabled() {
			if moreOpenSig.Get() {
				return theme.Composite(tok.Surface.Pressed, cutout)
			}
			if hoveredSig.Get() {
				return theme.Composite(tok.Surface.Hover, cutout)
			}
		}
		return cutout
	})

	trig.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		w := readSnap().moreW
		sz := readSize()
		dis := readVisualDisabled()
		open := moreOpenSig.Get()
		hov := hoveredSig.Get()
		attrs := []s.Attr{
			s.Width(w),
			s.Height(sz.Height()),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(0),
			s.Gap(0),
		}
		if tok.Traits.StrokeElevation {
			attrs = append(attrs, blackToolbarActionAttr(tok, trig, open, hov, false, dis))
			return s.Of(attrs...)
		}
		if !dis && open {
			ov := s.Background(tok.Surface.Pressed)
			attrs = append(attrs, ov, s.Hover(ov), s.Pressed(ov))
		}
		return s.Of(attrs...)
	}))

	ui.Effect(func() {
		if !trig.Valid() {
			return
		}
		tok := tokens.Get()
		if tok.Traits.StrokeElevation {
			trig.FocusRing(false)
			_ = readVisualDisabled()
			_ = trig.FocusVisible()
			trig.Repaint()
		} else {
			tok.ConfigureFocusRing(trig, false).FocusRingOffset(1)
		}
	})
	trig.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := tokens.Peek()
		if tok.Traits.StrokeElevation && !p.Disabled() && !ui.Untrack(readVisualDisabled) && trig.Valid() && ui.Untrack(trig.FocusVisible) {
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		}
	})

	renderIcon := func() {
		ui.Box().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				sz := min(readSize().IconSize(), readSnap().moreW)
				return s.Of(s.Width(sz), s.Height(sz))
			}),
		).AccessHidden(true).Children(func() {
			ui.DynamicOn(resolvedIcon, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Dynamic(func() s.Attr {
					sz := min(readSize().IconSize(), readSnap().moreW)
					return s.Of(s.Width(sz), s.Height(sz))
				})).AccessHidden(true)
			})
		})
	}

	trig.Children(func() {
		ui.Show(hasSummary, func() {
			badge.BadgeBox(func() badge.Options {
				sm := summaryMemo.Get()
				if !sm.ok {
					return badge.Options{Invisible: true}
				}
				co := cutoutMemo.Get()
				return compactBadge(sm.bo, readVisualDisabled(), reduced.Get(), &co)
			}, renderIcon)
		})
		ui.Show(func() bool { return !hasSummary.Get() }, func() {
			renderIcon()
		})
	})
	return parts
}

func measureOverflowPanelWidth(
	c *ui.Context,
	mt *textmeasure.Table,
	tok *theme.Tokens,
	snap layoutSnapshot,
	fontSize, menuWidth, winW float32,
) float32 {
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
			lw := textmeasure.WidthIn(c, mt, it.Label, font, fontSize, s.Medium, "")
			var descW, trailingW, fallbackW, shortcutW float32
			if it.Description != "" {
				descW = textmeasure.WidthIn(c, mt, it.Description, font, tok.Typography.Caption, s.Regular, "")
			}
			hasTrailing := it.Badge != nil && badge.BadgeVisible(*it.Badge)
			if hasTrailing {
				trailingW = measureTrailingBadge(c, mt, tok, *it, *it.Badge)
			}
			hasFallback := it.Icon == nil && it.IconBadge != nil && badge.BadgeVisible(*it.IconBadge)
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, mt, tok, *it.IconBadge)
			}
			hasShortcut := it.Shortcut != nil && it.Shortcut.Hint != ""
			if hasShortcut {
				shortcutW = textmeasure.WidthIn(c, mt, it.Shortcut.Hint, font, tok.Typography.Caption, s.Regular, "")
			}
			calc.AddRow(toolbarcore.OverflowRowMetrics{
				IsSwitch:             meta.IsSwitch(),
				HasIcon:              meta.HasIcon,
				LeadSlot:             leadSlot,
				HasDescription:       it.Description != "",
				HasTrailingBadge:     hasTrailing,
				HasFallbackIconBadge: hasFallback,
				HasShortcutHint:      hasShortcut,
				HasSubmenu:           meta.HasSubmenu(),
				HasCheckedIcon:       !readers.IsNil(it.Checked) && peekBoolReader(it.Checked) && it.Icon != nil,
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
	c                 *ui.Context
	mt                *textmeasure.Table
	alive             *bool
	dirReader         ui.Reader[ui.Direction]
	readFontSize      func() float32
	readMenuWidth     func() float32
	readMenuMaxHeight func() float32
	readDisabled      func() bool
	readOnAction      func() func(string)
	reduced           ui.Reader[bool]
	available         func() bool
}

func buildOverflowPopup(
	m *overflowMenu,
	parts *ui.MenuParts,
	readSnap func() layoutSnapshot,
	readMoreLabel func() string,
) {
	resolvedLabel := func() string {
		if l := readMoreLabel(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(m.c), "toolbarMore", nil)
	}

	parts.Popup(func(panel ui.Element) {
		panel.Direction(m.dirReader.Peek())
		ui.Watch(m.dirReader.Get, func(next, _ ui.Direction) {
			if panel.Valid() {
				panel.Direction(next)
			}
		})

		panelProbe := paintutil.ObserveHost(panel)
		panelTokens := panelProbe.Tokens()
		winSize := m.c.Size()
		menu.StyleMenuPanel(panel).Label(resolvedLabel)

		panel.Style(s.Dynamic(func() s.Attr {
			tok := panelTokens.Get()
			sz := winSize.Get()
			fs := m.readFontSize()
			panelW := measureOverflowPanelWidth(m.c, m.mt, tok, readSnap(), fs, m.readMenuWidth(), sz.Width)
			maxH := toolbarcore.PopupMaxHeight(m.readMenuMaxHeight(), sz.Height)
			minW := min(toolbarcore.OverflowPanelFallbackMinWidth, panelW)
			return s.Of(
				s.FontSize(fs),
				s.Width(panelW),
				s.MinWidth(minW),
				s.MaxWidth(panelW),
				s.MaxHeight(maxH),
			)
		}))

		groupKeys := ui.NewMemoFunc(func() []string {
			sn := readSnap()
			out := make([]string, len(sn.foldedGroups))
			for i, fg := range sn.foldedGroups {
				out[i] = fg.key
			}
			return out
		}, equalStringSlices)

		ui.For(groupKeys, func(k string) string { return k }, func(gKey string) {
			readGroup := ui.NewMemoFunc(func() foldedGroupSnap {
				return readSnap().foldedGroupByKey[gKey]
			}, nil)

			grpBox := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			ui.Effect(func() {
				if !grpBox.Valid() {
					return
				}
				lbl := readGroup.Get().label
				if lbl != "" {
					grpBox.Role(ui.RoleGroup).Label(lbl)
				}
			})

			itemKeys := ui.NewMemoFunc(func() []string {
				fg := readGroup.Get()
				out := make([]string, len(fg.items))
				for i, fi := range fg.items {
					out[i] = fi.key
				}
				return out
			}, equalStringSlices)

			grpBox.Children(func() {
				m.groupHeading(
					func() string { return readGroup.Get().label },
					func() bool { return readGroup.Get().separator },
					panelTokens,
				)
				ui.For(itemKeys, func(k string) string { return k }, func(iKey string) {
					readFolded := ui.NewMemoFunc(func() foldedItemSnap {
						return readSnap().foldedItemByKey[iKey]
					}, nil)
					readEntry := ui.NewMemoFunc(func() overflowEntry {
						return foldedEntry(readFolded.Get().item)
					}, nil)
					readLead := func() bool { return readGroup.Get().leadSlot }
					m.row(
						parts,
						panelTokens,
						readEntry.Get,
						readLead,
						func() float32 { return 0 },
						nil,
						toolbarcore.MenuPath{},
						nil,
					)
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 12})
}

func (m *overflowMenu) groupHeading(readLabel func() string, readSep func() bool, tokens ui.Reader[*theme.Tokens]) {
	showSep := ui.NewMemo(readSep)
	showLabel := ui.NewMemo(func() bool { return readLabel() != "" })
	ui.Show(showSep, func() {
		divider.Divider(divider.Options{Hairline: true}).Style(s.Margin(4, 6))
	})
	ui.Show(showLabel, func() {
		ui.Text(readLabel).Style(
			s.Padding(6, 10),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}),
		)
	})
}

type subLevelGroupSnap struct {
	key       string
	gKey      toolbarcore.IdentityKey
	label     string
	separator bool
	items     []subLevelItemSnap
	itemByKey map[string]subLevelItemSnap
}

type subLevelItemSnap struct {
	key      string
	eKey     toolbarcore.IdentityKey
	entry    menu.Entry
	groupIdx int
	itemIdx  int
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
		items := make([]subLevelItemSnap, len(grp.Items))
		itemMap := make(map[string]subLevelItemSnap, len(grp.Items))
		for ei := range grp.Items {
			me := grp.Items[ei]
			ek := itemTracker.Next(me.ID)
			eElemKey := toolbarcore.EncodeScopedKey("ovf-sub-item", ek)
			sn := subLevelItemSnap{key: eElemKey, eKey: ek, entry: me, groupIdx: gi, itemIdx: ei}
			items[ei] = sn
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
	ancestors *toolbarcore.AncestorChain[menu.MenuGroup],
) {
	snapMemo := ui.NewMemoFunc(func() subLevelSnap {
		return snapshotMenuGroups(readGroups())
	}, nil)
	groupKeys := ui.NewMemoFunc(func() []string {
		sn := snapMemo.Get()
		out := make([]string, len(sn.groups))
		for i, g := range sn.groups {
			out[i] = g.key
		}
		return out
	}, equalStringSlices)

	ui.For(groupKeys, func(k string) string { return k }, func(gElemKey string) {
		readGrp := ui.NewMemoFunc(func() subLevelGroupSnap {
			return snapMemo.Get().groupByKey[gElemKey]
		}, nil)

		box := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		ui.Effect(func() {
			if !box.Valid() {
				return
			}
			lbl := readGrp.Get().label
			if lbl != "" {
				box.Role(ui.RoleGroup).Label(lbl)
			}
		})

		itemKeys := ui.NewMemoFunc(func() []string {
			g := readGrp.Get()
			out := make([]string, len(g.items))
			for i, it := range g.items {
				out[i] = it.key
			}
			return out
		}, equalStringSlices)

		box.Children(func() {
			m.groupHeading(
				func() string { return readGrp.Get().label },
				func() bool { return readGrp.Get().separator },
				panelTokens,
			)
			ui.For(itemKeys, func(k string) string { return k }, func(eElemKey string) {
				readItemSnap := ui.NewMemoFunc(func() subLevelItemSnap {
					return readGrp.Get().itemByKey[eElemKey]
				}, nil)
				initGKey := ui.Untrack(readGrp.Get).gKey
				initEKey := ui.Untrack(readItemSnap.Get).eKey
				entryPath := toolbarcore.AppendMenuPath(pathPrefix, toolbarcore.MenuPathStep{Group: initGKey, Entry: initEKey})
				readEntry := ui.NewMemoFunc(func() overflowEntry {
					me := readItemSnap.Get().entry
					oe := overflowEntry{Entry: me}
					oe.Disabled = toolbarcore.MenuEntryDisabled(me.Disabled, len(me.Children) > 0, readers.Writable(me.Checked), m.readOnAction() != nil)
					return oe
				}, nil)
				m.row(
					parts,
					panelTokens,
					readEntry.Get,
					func() bool { return true },
					readPrefixWidth,
					readRootChildren,
					entryPath,
					ancestors,
				)
			})
		})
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
		if g.ActionLabel != "" {
			actionW = measure(g.ActionLabel, font, tok.Typography.Caption, s.Medium)
		}
		calc.AddGroupHeader(g.Label != "", g.ActionLabel != "", labelW, actionW)

		for _, e := range g.Items {
			var descW, fallbackW, badgeW, valueW, shortcutW float32
			labelW := measure(e.Label, font, fontSize, s.Semibold)
			if e.InlineDescription && e.Description != "" {
				descW = measure("  "+e.Description, font, fontSize, s.Regular)
			} else if e.Description != "" {
				descW = measure(e.Description, font, tok.Typography.Caption, s.Regular)
			}
			hasFallback := e.Icon == nil && e.Avatar == nil && e.IconBadge != nil
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, mt, tok, *e.IconBadge)
			}
			if e.Badge != nil {
				badgeW = measureSmallBadgeWidth(c, mt, tok, *e.Badge)
			}
			if e.Value != "" {
				valueW = measure(e.Value, font, tok.Typography.Caption, s.Regular)
			}
			if e.Shortcut != nil && e.Shortcut.Hint != "" {
				shortcutW = measure(e.Shortcut.Hint, font, tok.Typography.Caption, s.Regular)
			}
			ctrl := toolbarcore.SubmenuControlDefault
			if e.Control == menu.MenuControlSwitch {
				ctrl = toolbarcore.SubmenuControlSwitch
			} else if e.Control == menu.MenuControlVisibility {
				ctrl = toolbarcore.SubmenuControlVisibility
			}
			calc.AddEntry(toolbarcore.SubmenuEntryMetrics{
				HasPrefix:            e.Prefix != "",
				HasDescription:       e.Description != "",
				InlineDescription:    e.InlineDescription,
				HasAvatar:            e.Avatar != nil,
				HasFallbackIconBadge: hasFallback,
				HasBadge:             e.Badge != nil,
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
