package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (m *overflowMenu) row(
	parts *ui.MenuParts,
	panelTokens ui.Reader[*theme.Tokens],
	readEntry func() Item,
	readLeadSlot func() bool,
	target *menuTarget,
) {
	var (
		curSpec toolbarcore.OverflowRowSpec
		hasSpec bool
	)
	specVer := readers.VersionMemo(func() bool {
		entry := readEntry()
		meta := itemMeta(entry)
		next := toolbarcore.ClassifyOverflowRow(toolbarcore.OverflowRowInput{
			HasChildren:      len(entry.Children) != 0,
			HasChecked:       !readers.IsNil(entry.Checked),
			CheckedValue:     readers.Flag(entry.Checked),
			IsSwitch:         meta.IsSwitch(),
			HasIcon:          entry.Icon != nil,
			HasIconBadge:     entry.IconBadge != nil,
			IconBadgeVisible: entry.IconBadge != nil && badge.Visible(*entry.IconBadge),
			HasBadge:         entry.Badge != nil,
			BadgeVisible:     entry.Badge != nil && badge.Visible(*entry.Badge),
			HasFilterValue:   entry.filterValue() != "",
			KeepOpen:         entry.KeepOpen,
			ToolbarDisabled:  m.readDisabled(),
			EntryDisabled:    meta.Unavailable(),
			LeadSlot:         readLeadSlot(),
		})
		if hasSpec && next == curSpec {
			return false
		}
		hasSpec = true
		curSpec = next
		return true
	})
	readSpec := func() toolbarcore.OverflowRowSpec {
		_ = specVer.Get()
		return curSpec
	}

	var restore, hovered, rehover bool
	mount.KeyedInt(func() int {
		// Capture focus before replacing just this row and its submenu.
		restore = target.panels.FocusWithin() || target.row.Valid() && ui.Untrack(target.row.Focused)
		rehover = hovered && !restore
		sp := readSpec()
		k := int(sp.Kind) << 1
		if sp.KeepOpen {
			k |= 1
		}
		return k
	}, func(shapeKey int) {
		kind := toolbarcore.OverflowRowKind(shapeKey >> 1)
		keepOpen := shapeKey&1 != 0

		var row ui.Element
		var subParts *ui.MenuParts
		switch kind {
		case toolbarcore.RowSubmenu:
			subParts = parts.Submenu()
			row = subParts.Trigger
		case toolbarcore.RowCheck:
			row = parts.Item().Role(ui.RoleMenuItemCheckBox).Checked(func() bool {
				return readers.Flag(readEntry().Checked)
			})
		default:
			row = parts.Item()
		}

		isDis := ui.NewMemo(func() bool {
			return readSpec().Disabled
		})
		target.row, target.disabled = row, isDis
		// Disabling an open branch can strand focus on either side of the popup.
		recoverAfterBlur := func() {
			c := ui.Current()
			c.Post(func() {
				if row.Valid() && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
					target.recoverFocus()
				}
			})
		}
		row.OnFocus(func(in bool) {
			if !in && isDis.Peek() {
				recoverAfterBlur()
			}
		})
		row.Disabled(isDis.Get)
		row.OnHover(func(in bool) { hovered = in })
		if rehover {
			// A stationary pointer re-enters a replacement row during layout.
			resume := func() { row.Disabled(isDis.Peek()) }
			row.Disabled(true).OnHover(func(bool) { resume() })
			overlay.AfterLayout(ui.Current(), resume)
		}
		if restore {
			target.recoverFocus()
		}
		row.Busy(func() bool { return readEntry().Busy })
		if keepOpen {
			row.KeepOpen()
		}

		pressedSig := ui.NewSignal(false).OwnedWrite()

		// MenuParts owns OnHover: it moves focus and keeps the submenu
		// open while the pointer crosses another row on the way to it.
		menu.StyleMenuItem(row).
			Label(func() string {
				e := readEntry()
				return toolbarcore.AccessibleLabel(e.Label, e.filterValue())
			}).
			Description(func() string {
				e := readEntry()
				return accessibleDescription(m.c.Value(), e.Description, e.IconBadge, e.Badge, e.filterValue(), nil)
			})

		ui.Effect(func() {
			if !row.Valid() {
				return
			}
			sc := readEntry().Shortcut
			if sc != nil {
				row.KeyShortcuts(sc.Modifiers, sc.Key)
			} else {
				row.KeyShortcuts(0, 0)
			}
		})

		var (
			curTok       *theme.Tokens
			curIn        toolbarcore.OverflowFaceInput
			curStyle     s.Attr
			curSecondary s.Color
			curMark      s.Color
			curCutout    s.Color
			hasPlan      bool
		)
		faceVer := readers.VersionMemo(func() bool {
			tok := panelTokens.Get()
			e := readEntry()
			in := toolbarcore.OverflowFaceInput{
				Danger:      e.Danger || e.Variant == VariantDanger,
				IsSwitch:    itemMeta(e).IsSwitch(),
				Disabled:    isDis.Get(),
				Highlighted: row.Focused(),
				Pressed:     pressedSig.Get(),
			}
			if hasPlan && tok == curTok && in == curIn {
				return false
			}
			hasPlan = true
			curTok, curIn = tok, in
			curStyle, curSecondary, curMark, curCutout = themerecipe.ToolbarOverflowRow(tok, toolbarcore.OverflowFacePalette{
				TextPrimary:    toRGBA8(tok, tok.Text.Primary),
				TextMuted:      toRGBA8(tok, tok.Text.Muted),
				SurfaceOverlay: toRGBA8(tok, tok.FloatingFillFor(tok.Surface.Overlay)),
				SurfaceCanvas:  toRGBA8(tok, tok.Surface.Canvas),
				SurfaceHover:   toRGBA8(tok, tok.MenuRowSurface(false, true, false)),
				SurfacePressed: toRGBA8(tok, tok.MenuRowSurface(false, true, true)),
				SurfaceInset:   toRGBA8(tok, tok.Surface.Inset),
				DangerText:     toRGBA8(tok, tok.Action.DangerText),
				DangerFill:     toRGBA8(tok, tok.Action.DangerFill),
				OnDangerFill:   toRGBA8(tok, tok.Action.OnDangerFill),
				DangerOnFill:   toRGBA8(tok, tok.Status.Danger.OnFill),
				SelectionMark:  toRGBA8(tok, tok.Selection.Mark),
				DisabledText:   toRGBA8(tok, tok.Disabled.Text),
				DisabledIcon:   toRGBA8(tok, tok.Disabled.Icon),
			}, in)
			return true
		})

		row.Style(
			s.Gap(theme.SpaceInline),
			s.MinHeight(34),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				_ = faceVer.Get()
				return curStyle
			}),
		)

		var secondaryMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { _ = faceVer.Get(); return curSecondary })
		var markMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { _ = faceVer.Get(); return curMark })
		var cutoutMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { _ = faceVer.Get(); return curCutout })

		hasFilterVal := ui.NewMemo(func() bool { return readEntry().filterValue() != "" })

		row.Children(func() {
			ui.Show(func() bool { return readSpec().ShowLeading }, func() {
				renderOverflowLeading(readEntry, readSpec, isDis, markMemo, cutoutMemo)
			})
			renderOverflowLabel(readEntry, panelTokens, secondaryMemo)
			ui.Show(func() bool { return readSpec().ShowFallbackIconBadge }, func() {
				mountToolbarBadge(func() badge.Item {
					e := readEntry()
					if e.IconBadge == nil {
						return badge.Item{Invisible: true}
					}
					return compactBadge(*e.IconBadge, nil)
				}, isDis.Get)
			})
			ui.Show(hasFilterVal, func() {
				filterCounter(func() string { return readEntry().filterValue() }, isDis.Get, panelTokens, secondaryMemo)
			})
			ui.Show(func() bool { return !hasFilterVal.Get() && readSpec().ShowTrailingBadge }, func() {
				mountToolbarBadge(func() badge.Item {
					e := readEntry()
					if e.Badge == nil {
						return badge.Item{Invisible: true}
					}
					return compactBadge(*e.Badge, nil)
				}, isDis.Get)
			})
			ui.Show(func() bool {
				return readSpec().ShowToggleCheck
			}, func() {
				ui.Icon(icons.Check()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
				).AccessHidden(true)
			})
			ui.Show(func() bool {
				e := readEntry()
				return e.Shortcut != nil && e.Shortcut.Hint != ""
			}, func() {
				ui.Text(func() string {
					if sc := readEntry().Shortcut; sc != nil {
						return sc.Hint
					}
					return ""
				}).Style(
					s.MaxWidth(s.Percent(35)), s.MinWidth(0), s.MaxLines(1),
					s.Dynamic(func() s.Attr {
						tok := panelTokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryMemo.Get()))
					}),
				).AccessHidden(true)
			})
			mount.KeyedInt(func() int { return int(readSpec().Trailing) }, func(raw int) {
				switch toolbarcore.OverflowTrailingKind(raw) {
				case toolbarcore.TrailingSwitchTrack:
					checkedReader := readers.Func[bool](func() bool { return readers.Flag(readEntry().Checked) })
					renderCompactSwitchTrack(row, cutoutMemo, checkedReader, pressedSig, button.Small, isDis, m.reduced, panelTokens)
				case toolbarcore.TrailingSubmenuChevron:
					ui.DynamicOn(m.dirReader.Get, func(dir ui.Direction) {
						chev := icons.ChevronRight()
						if dir == ui.RightToLeft {
							chev = icons.ChevronLeft()
						}
						ui.Icon(chev).Style(
							s.Width(theme.IconSmall),
							s.Height(theme.IconSmall),
							s.NoShrink(true),
						).AccessHidden(true)
					})
				}
			})
		})

		canChoose := func() bool {
			if !*m.alive || !m.available() {
				return false
			}
			return !ui.Untrack(m.readDisabled) && !itemMeta(readers.UntrackValue(readEntry)).Unavailable()
		}
		checkable := kind == toolbarcore.RowCheck
		bindItemClick(m.c.Value(), row, readEntry, m.onAction, canChoose, pressedSig, checkable, &rowPress{
			menu: m, disabled: isDis, branch: subParts, target: target,
		})

		if subParts != nil {
			ui.Watch(isDis.Get, func(dis, _ bool) {
				if dis && len(target.panels) > 0 {
					subParts.Close()
					recoverAfterBlur()
				}
			})
			buildItemPopup(m.c.Value(), m.mt, subParts, nil, readEntry, m.menuWidth, m.menuMaxHeight, m.onAction, panelTokens, canChoose, &target.panels, m.drag)
		}
	})
}

func renderOverflowLeading(
	readEntry func() Item,
	readSpec func() toolbarcore.OverflowRowSpec,
	isDis ui.Reader[bool],
	markMemo ui.Reader[s.Color],
	cutoutMemo ui.Reader[s.Color],
) {
	readIcon := ui.NewMemo(func() *ui.SVG { return readEntry().Icon })

	renderSlot := func() {
		ui.Box().Style(
			s.Width(theme.IconDefault),
			s.Height(theme.IconDefault),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).AccessHidden(true).Children(func() {
			ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(theme.IconDefault),
					s.Height(theme.IconDefault),
					s.Dynamic(func() s.Attr {
						sp := readSpec()
						if sp.IsToggle && readers.Flag(readEntry().Checked) {
							return s.TextColor(markMemo.Get())
						}
						return s.Of()
					}),
				)
			})
			ui.Show(func() bool {
				sp := readSpec()
				return readIcon.Get() == nil && sp.IsToggle && readers.Flag(readEntry().Checked)
			}, func() {
				ui.Icon(icons.Check()).Style(
					s.Width(theme.IconDefault),
					s.Height(theme.IconDefault),
					s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
				)
			})
		})
	}
	ui.Show(func() bool { return readSpec().OverlayLeadingIconBadge }, func() {
		mountToolbarBadgeBox(func() badge.Item {
			e := readEntry()
			if e.IconBadge == nil {
				return badge.Item{Invisible: true}
			}
			co := cutoutMemo.Get()
			return compactBadge(*e.IconBadge, &co)
		}, isDis.Get, renderSlot)
	}, renderSlot)
}

func renderOverflowLabel(
	readEntry func() Item,
	panelTokens ui.Reader[*theme.Tokens],
	secondaryMemo ui.Reader[s.Color],
) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Text(func() string { return readEntry().Label }).Style(
			s.MinWidth(0),
			s.Shrink(1),
			s.MaxLines(1),
			s.Dynamic(func() s.Attr {
				if itemMeta(readEntry()).IsSwitch() {
					return s.FontWeight(s.Medium)
				}
				return s.Of()
			}),
		)
		ui.Show(func() bool { return readEntry().Description != "" }, func() {
			ui.Text(func() string { return readEntry().Description }).Style(
				s.LineHeight(1.35),
				s.Dynamic(func() s.Attr {
					tok := panelTokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryMemo.Get()))
				}),
			).AccessHidden(true)
		})
	})
}
