package menubar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (b *menuBarState) mountTrigger(rowKey string) {
	readMenu := ui.NewMemoFunc(func() *MenuBarMenu {
		sn := b.snapMemo.Get()
		if i, ok := sn.byKey[rowKey]; ok {
			return &sn.menus[i]
		}
		return &MenuBarMenu{Disabled: true}
	}, nil)
	menuID := readMenu.Peek().ID
	itemDisabled := ui.NewMemo(func() bool {
		return readMenu.Get().Disabled
	})
	effMenuDisabled := ui.NewMemo(func() bool {
		return itemDisabled.Get() || b.barDisabled.Get()
	})

	initOpen := menuID != "" && !b.blockedSync() && b.activeOpenID.Peek() == menuID && !itemDisabled.Peek()
	itemOpenSig := ui.NewSignal(initOpen).OwnedWrite()
	parts := ui.MenuBase(itemOpenSig)
	trigger := parts.Trigger.OnKey(mount.RepeatActivation)
	// A resize or a label edit can clip the native return target.
	shown := trigger.InView(ui.InViewOptions{Amount: 1})
	readers.WatchBool(func() bool {
		return (itemOpenSig.Get() || trigger.Focused()) && !shown.Get() && b.gate.Get().CanAct()
	}, func(clipped, _ bool) {
		if clipped {
			trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})

	entry := &triggerEntry{parts: parts, openSig: itemOpenSig}
	b.slots[rowKey] = entry
	ui.OnCleanup(func() {
		if b.slots[rowKey] == entry {
			delete(b.slots, rowKey)
			b.hoverSwitchGen++
		}
		if itemOpenSig.Peek() {
			itemOpenSig.Set(false)
		}
	})

	readMenuLabel := func() string { return readMenu.Get().Label }
	button.StyleButton(trigger, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Disabled(itemDisabled.Get).Role(ui.RoleMenuItem).Label(readMenuLabel).FocusRingOffset(-2).Style(s.Gap(theme.SpaceInline))

	trigger.Description(func() string {
		m := readMenu.Get()
		var desc string
		c := b.c.Value()
		if m.IconBadge != nil {
			ib := *m.IconBadge
			desc = i18n.BadgeAccessibleSummaryIn(c, badge.Visible(ib), ib.Label, badge.DisplayText(ib), uint8(ib.Presence), ib.Dot)
		}
		if m.Badge != nil {
			tb := *m.Badge
			if sm := i18n.BadgeAccessibleSummaryIn(c, badge.Visible(tb), tb.Label, badge.DisplayText(tb), uint8(tb.Presence), tb.Dot); sm != "" && sm != desc {
				if desc == "" {
					desc = sm
				} else {
					desc += " · " + sm
				}
			}
		}
		return desc
	})

	hoveredSig := ui.NewSignal(false).OwnedWrite()

	var (
		primaryPressed bool
		blockOpen      bool
	)
	trigger.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blockOpen = false
			primaryPressed = ev.Button == 0 && !b.syncUnavailable() && !itemDisabled.Peek()
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !primaryPressed || b.syncUnavailable() || itemDisabled.Peek() {
					blockOpen = true
					if c := b.c.Value(); c != nil {
						c.Post(func() {
							if b.alive {
								blockOpen = false
							}
						})
					}
				}
				primaryPressed = false
			}
		case ui.PointerCancel:
			primaryPressed = false
			blockOpen = false
		}
	})

	triggerBg := func() s.Color {
		tok := b.tokens.Get()
		dis := effMenuDisabled.Get()
		anyOpen := b.activeOpenID.Get() != ""
		isOpen := itemOpenSig.Get() && !dis
		switch {
		case isOpen:
			return tok.Surface.Pressed
		case !anyOpen && !dis && !b.quietPointer.Get() && hoveredSig.Get():
			return tok.Surface.Hover
		default:
			return s.Transparent
		}
	}

	trigger.Style(s.Dynamic(func() s.Attr {
		tok := b.tokens.Get()
		bg := triggerBg()
		border := s.Transparent
		anyOpen := b.activeOpenID.Get() != ""
		if !anyOpen && b.keyboardReturn.Get() == menuID && trigger.Focused() && !trigger.FocusVisible() {
			border = tok.Focus.Ring
		}
		return s.Of(
			s.Background(bg),
			s.BorderColor(border),
			s.Hover(s.Background(bg), s.BorderColor(border)),
			s.Pressed(s.Background(bg), s.BorderColor(border)),
		)
	}))

	// Track hover and real pointer motion directly on the trigger
	// so stationary pointers never steal ownership after scroll or reorder.
	trigger.OnHover(func(in bool) {
		hoveredSig.Set(in)
		if !in {
			b.hoverSwitchGen++
		}
	})
	trigger.OnPointerMove(func(lx, ly float32) {
		wx, wy := trigger.LocalToWindow(lx, ly)
		if !b.recordPointerMove(wx, wy) {
			return
		}
		c := b.c.Value()
		if c == nil || !c.Preferences().Hover() || b.syncUnavailable() || itemDisabled.Peek() {
			return
		}
		cur := b.activeOpenID.Peek()
		if cur != "" && cur != menuID {
			b.hoverSwitchGen++
			gen := b.hoverSwitchGen
			srcMenu := cur
			c.Post(func() {
				if !b.alive || !trigger.Valid() || b.slots[rowKey] != entry || !hoveredSig.Peek() ||
					gen != b.hoverSwitchGen || b.syncUnavailable() || itemDisabled.Peek() {
					return
				}
				if curNow := b.activeOpenID.Peek(); curNow != "" && curNow == srcMenu && curNow != menuID {
					b.switchToMenu(menuID, false)
				}
			})
		}
	})
	trigger.Children(func() {
		menuBarTriggerContent(readMenu, effMenuDisabled, triggerBg, b.tokens)
	})

	// Sync native MenuBase open transitions back to host openID.
	ui.Watch(itemOpenSig.Get, func(open, prev bool) {
		if !b.alive || b.syncing || open == prev {
			return
		}
		if open {
			// The host can replace its initial request before the first paint.
			requested := b.activeOpenID.Peek() == menuID
			if blockOpen || b.blockedSync() || (!requested && !b.gate.Peek().CanAct()) || itemDisabled.Peek() {
				blockOpen = false
				b.syncing = true
				itemOpenSig.Set(false)
				b.syncing = false
				return
			}
			if initOpen {
				// Give the first popup a return target before it mounts.
				// Hidden or inert ancestors can reject this focus.
				initOpen = false
				trigger.Focus(ui.FocusOptions{PreventScroll: true})
				if !trigger.Focused() {
					itemOpenSig.Set(false)
					return
				}
			}
			b.hoverSwitchGen++
			b.syncing = true
			b.keyboardReturn.Set("")
			b.slots.closeExcept(rowKey)
			b.setHostOpen(menuID)
			trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
			b.syncing = false
			return
		}
		b.hoverSwitchGen++
		b.quietPointer.Set(true)
		if b.openID.Peek() == menuID {
			b.syncing = true
			b.openID.Set("")
			b.syncing = false
		}
	})

	b.mountTriggerPopup(entry, readMenu, menuID, readMenuLabel)
}

func (b *menuBarState) mountTriggerPopup(
	entry *triggerEntry,
	readMenu *ui.Memo[*MenuBarMenu],
	menuID string,
	readMenuLabel func() string,
) {
	parts := entry.parts
	var pendingIntoGen uint64
	stepPeer := func(step int) bool {
		sn := b.snapMemo.Peek()
		idx, ok := sn.byID[menuID]
		if !ok || len(sn.menus) <= 1 {
			return false
		}
		for n := 1; n < len(sn.menus); n++ {
			nextIdx := (idx + step*n + len(sn.menus)) % len(sn.menus)
			if !sn.menus[nextIdx].Disabled {
				b.switchToMenu(sn.menus[nextIdx].ID, true)
				return true
			}
		}
		return false
	}

	var secondarySteal, blockAction bool
	hasAction := b.opts.OnAction != nil
	readGroups := readers.MemoFunc(func() []menupkg.MenuGroup {
		m := readMenu.Get()
		groups, _ := projectMenuLevel(m.Groups, hasAction, nil)
		return groups
	}, sameFlatGroups).Get
	readChildren := func(group, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		root := readMenu.Peek().Groups
		return projectChild(root, group, row, hasAction, pushGroupAncestor(nil, root))
	}

	opts := menupkg.Options{
		Label:     readMenuLabel,
		Width:     b.opts.Width,
		MaxHeight: b.opts.MaxHeight,
		OnAction: func(id string) {
			if blockAction {
				blockAction = false
				return
			}
			// The popup checks its anchor and entry before toggling Checked.
			// The toggle itself may disable this menu. Publish the native
			// close before a callback can request the same menu again.
			if !b.alive || !b.gate.Peek().CanAct() || b.opts.OnAction == nil {
				return
			}
			closed := !entry.openSig.Peek() && b.openID.Peek() == menuID
			if closed {
				b.retireOpen()
			}
			b.opts.OnAction(id)
			if closed && entry.valid() && b.openID.Peek() == menuID {
				entry.openSig.Set(true)
			}
		},
	}

	navigate := func(panel ui.Element, _ bool) {
		// A command can retire the native return target while the popup owns focus.
		at := b.snapMemo.Peek().byID[menuID]
		handoff := mount.HandoffOnRemoval{Candidates: func() []ui.Element {
			if !b.alive || !b.gate.Peek().CanAct() {
				return nil
			}
			sn := b.snapMemo.Peek()
			if sn.enabledKey(menuID) != "" {
				return nil
			}
			for offset := range len(sn.keys) {
				i := (at + offset) % len(sn.keys)
				if peer := b.slots[sn.keys[i]]; !sn.menus[i].Disabled && peer.valid() {
					return []ui.Element{peer.parts.Trigger}
				}
			}
			return nil
		}}
		handoff.WatchWithin(panel)
		mount.ObserveInput(panel, func(ev ui.InputEvent) {
			if !b.alive {
				return
			}
			// Flush pending disabled bindings before the popup checks its
			// anchor. A check can itself disable the menu during dispatch.
			if ev.Kind == ui.InputPointerUp && ev.Button == 0 ||
				ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				if b.syncUnavailable() {
					return
				}
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				blockAction = false
				secondarySteal = ev.Button != 0
			case ui.InputPointerUp:
				if ev.Button == 0 && secondarySteal {
					secondarySteal = false
					blockAction = true
					if c := b.c.Value(); c != nil {
						c.Post(func() {
							if b.alive {
								blockAction = false
							}
						})
					}
				}
			case ui.InputKeyDown:
				secondarySteal = false
				blockAction = false
			}
		})
		ui.OnCleanup(func() {
			secondarySteal = false
			blockAction = false
		})
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			if k.Key == ui.KeyEscape {
				b.hoverSwitchGen++
				b.keyboardReturn.Set(menuID)
				b.quietPointer.Set(true)
				return false
			}
			if !ui.Untrack(panel.FocusWithin) {
				return false
			}
			into, out := ui.KeyRight, ui.KeyLeft
			c := b.c.Value()
			if c != nil && mount.PeekDirection(c, panel) == ui.RightToLeft {
				into, out = out, into
			}
			switch k.Key {
			case out:
				return stepPeer(-1)
			case into:
				// Yield to MenuBase's native handler first: if the
				// focused row opens a submenu, focus moves out of
				// panel synchronously; otherwise switch to next peer.
				pendingIntoGen++
				gen := pendingIntoGen
				if c != nil {
					c.Post(func() {
						if !b.alive || gen != pendingIntoGen || !panel.Valid() {
							return
						}
						if b.activeOpenID.Peek() == menuID && ui.Untrack(panel.FocusWithin) {
							stepPeer(1)
						}
					})
				}
				return false
			}
			return false
		})
	}

	overlay.WithSubmenuSource(parts.Trigger, readChildren, func() {
		overlay.SubmenuSourceFor[menupkg.MenuGroup](parts.Trigger).TakeFocusFirst = func() bool {
			first := entry.focusFirst
			entry.focusFirst = false
			return first
		}
		menupkg.BuildPopupNavigation(parts, readGroups, opts, true, navigate)
	})
}

func menuBarTriggerContent(
	readMenu *ui.Memo[*MenuBarMenu],
	disabled ui.Reader[bool],
	triggerBg func() s.Color,
	tokens ui.Reader[*theme.Tokens],
) {
	readIcon := ui.NewMemo(func() *ui.SVG { return readMenu.Get().Icon })
	hasIcon := ui.NewMemo(func() bool { return readIcon.Get() != nil })
	hasIconBadge := ui.NewMemo(func() bool { return readMenu.Get().IconBadge != nil })
	hasIconWithBadge := ui.NewMemo(func() bool { return hasIcon.Get() && hasIconBadge.Get() })
	hasIconNoBadge := ui.NewMemo(func() bool { return hasIcon.Get() && !hasIconBadge.Get() })
	hasIconBadgeFallback := ui.NewMemo(func() bool { return !hasIcon.Get() && hasIconBadge.Get() })
	hasBadge := ui.NewMemo(func() bool { return readMenu.Get().Badge != nil })

	cutoutColor := func() s.Color {
		tok := tokens.Get()
		return theme.Composite(triggerBg(), tok.Surface.Canvas)
	}

	ui.Show(hasIconWithBadge, func() {
		mountMenubarBadgeBox(func() badge.Item {
			m := readMenu.Get()
			if m.IconBadge == nil {
				return badge.Item{}
			}
			bo := *m.IconBadge
			bo.Size = badge.Small
			bo.Decorative = true
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = cutoutColor()
			}
			return bo
		}, disabled.Get, func() {
			ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall)).AccessHidden(true)
			})
		})
	})

	ui.Show(hasIconNoBadge, func() {
		ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
			if svg == nil {
				return
			}
			ui.Icon(svg).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall))
		})
	})

	ui.Text(func() string { return readMenu.Get().Label })

	ui.Show(hasIconBadgeFallback, func() {
		mountMenubarBadge(func() badge.Item {
			m := readMenu.Get()
			if m.IconBadge == nil {
				return badge.Item{}
			}
			bo := *m.IconBadge
			bo.Size = badge.Small
			bo.Decorative = true
			bo.NoCutout = true
			return bo
		}, disabled.Get)
	})

	ui.Show(hasBadge, func() {
		mountMenubarBadge(func() badge.Item {
			m := readMenu.Get()
			if m.Badge == nil {
				return badge.Item{}
			}
			bo := *m.Badge
			bo.Size = badge.Small
			bo.Decorative = true
			bo.NoCutout = true
			return bo
		}, disabled.Get)
	})
}

type menubarBadgeStaticKey struct {
	max        int
	showZero   bool
	subtle     bool
	dot        bool
	size       badge.Size
	anchor     badge.BadgeAnchor
	overlap    badge.BadgeOverlap
	offset     [2]float32
	noCutout   bool
	decorative bool
}

func menubarBadgeStaticKeyOf(v badge.Item) menubarBadgeStaticKey {
	return menubarBadgeStaticKey{
		max:        v.Max,
		showZero:   v.ShowZero,
		subtle:     v.Subtle,
		dot:        v.Dot,
		size:       v.Size,
		anchor:     v.Anchor,
		overlap:    v.Overlap,
		offset:     v.Offset,
		noCutout:   v.NoCutout,
		decorative: v.Decorative,
	}
}

func menubarBadgeOptionsFrom(k menubarBadgeStaticKey, read func() badge.Item) badge.Options {
	return badge.Options{
		Max:         k.max,
		ShowZero:    k.showZero,
		Text:        func() string { return read().Text },
		Icon:        func() *ui.SVG { return read().Icon },
		Subtle:      k.subtle,
		Dot:         k.dot,
		Presence:    func() badge.BadgePresence { return read().Presence },
		Invisible:   func() bool { return read().Invisible },
		Tone:        func() badge.Tone { return read().Tone },
		Color:       func() s.Color { return read().Color },
		Size:        k.size,
		Anchor:      k.anchor,
		Overlap:     k.overlap,
		Offset:      k.offset,
		CutoutColor: func() s.Color { return read().CutoutColor },
		NoCutout:    k.noCutout,
		Label:       func() string { return read().Label },
		Decorative:  k.decorative,
	}
}

func mountMenubarBadge(read func() badge.Item, readDisabled func() bool) {
	mountKeyedBadge(read, readDisabled, false, nil)
}

func mountMenubarBadgeBox(read func() badge.Item, readDisabled func() bool, target func()) {
	mountKeyedBadge(read, readDisabled, true, target)
}

func mountKeyedBadge(read func() badge.Item, readDisabled func() bool, boxed bool, target func()) {
	mount.KeyedAny(func() any { return menubarBadgeStaticKeyOf(read()) }, func(v any) {
		count := func() int { return read().Count }
		opts := menubarBadgeOptionsFrom(v.(menubarBadgeStaticKey), read)
		var el ui.Element
		if boxed {
			el = badge.Box(count, opts, target)
		} else {
			el = badge.Count(count, opts)
		}
		el.Disabled(readDisabled)
	})
}
