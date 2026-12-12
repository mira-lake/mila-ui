package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Submenus supply a complete menu entry. Only a folded toolbar command
// carries switch behavior, a filter count, or an item-specific callback.
type overflowEntry struct {
	menu.Entry
	isSwitch    bool
	filterValue string
	onClick     func()
}

func foldedEntry(item Item) overflowEntry {
	meta := itemMeta(item)
	return overflowEntry{
		Entry: menu.Entry{
			ID: item.ID, Label: item.Label, Description: item.Description,
			Icon: item.Icon, IconBadge: item.IconBadge, Badge: item.Badge, Shortcut: item.Shortcut,
			Disabled: meta.Unavailable(), Danger: item.Danger || item.Variant == VariantDanger,
			KeepOpen: item.KeepOpen, Checked: item.Checked, Children: item.Children,
		},
		isSwitch: meta.IsSwitch(), filterValue: item.filterValue(), onClick: item.OnClick,
	}
}

type overflowRowShape struct {
	kind     toolbarcore.OverflowRowKind
	keepOpen bool
}

func (m *overflowMenu) row(
	parts *ui.MenuParts,
	panelTokens ui.Reader[*theme.Tokens],
	readEntry func() overflowEntry,
	readLeadSlot func() bool,
	readPrefixWidth func() float32,
	readSubmenuRoot func() []menu.MenuGroup,
	submenuPath toolbarcore.MenuPath,
	ancestors *toolbarcore.AncestorChain[menu.MenuGroup],
) {
	specMemo := ui.NewMemoFunc(func() toolbarcore.OverflowRowSpec {
		entry := readEntry()
		return toolbarcore.ClassifyOverflowRow(toolbarcore.OverflowRowInput{
			HasChildren:      len(entry.Children) != 0,
			HasChecked:       !readers.IsNil(entry.Checked),
			CheckedValue:     readers.Flag(entry.Checked),
			IsSwitch:         entry.isSwitch,
			HasSelected:      !readers.IsNil(entry.Selected),
			SelectedValue:    readers.Flag(entry.Selected),
			HasIcon:          entry.Icon != nil,
			HasAvatar:        entry.Avatar != nil,
			HasIconBadge:     entry.IconBadge != nil,
			IconBadgeVisible: entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge),
			HasBadge:         entry.Badge != nil,
			BadgeVisible:     entry.Badge != nil && badge.BadgeVisible(*entry.Badge),
			HasTrailingIcon:  entry.TrailingIcon != nil,
			HasFilterValue:   entry.filterValue != "",
			KeepOpen:         entry.KeepOpen,
			ToolbarDisabled:  m.readDisabled(),
			EntryDisabled:    entry.Disabled,
			LeadSlot:         readLeadSlot(),
		})
	}, nil)

	mount.Keyed(func() overflowRowShape {
		sp := specMemo.Get()
		return overflowRowShape{kind: sp.Kind, keepOpen: sp.KeepOpen}
	}, func(shape overflowRowShape) {
		var row ui.Element
		var subParts *ui.MenuParts
		switch shape.kind {
		case toolbarcore.RowSubmenu:
			subParts = parts.Submenu()
			row = subParts.Trigger
		case toolbarcore.RowCheck:
			row = parts.Item().Role(ui.RoleMenuItemCheckBox).Checked(func() bool {
				return readers.Flag(readEntry().Checked)
			})
		case toolbarcore.RowRadio:
			row = parts.Item().Role(ui.RoleMenuItemRadio).Checked(func() bool {
				return readers.Flag(readEntry().Selected)
			})
		default:
			row = parts.Item()
		}

		isDis := ui.NewMemo(func() bool { return specMemo.Get().Disabled })
		suppressRelease := ui.NewSignal(false).OwnedWrite()
		row.Disabled(func() bool { return isDis.Get() || suppressRelease.Get() })
		if shape.keepOpen {
			row.KeepOpen()
		}

		hoveredSig := ui.NewSignal(false).OwnedWrite()
		pressedSig := ui.NewSignal(false).OwnedWrite()
		row.OnHover(func(in bool) {
			hoveredSig.Set(in)
			if !in && pressedSig.Peek() {
				pressedSig.Set(false)
			}
		})

		highlightedMemo := ui.NewMemo(func() bool {
			return row.Valid() && (row.Focused() || hoveredSig.Get())
		})

		menu.StyleMenuItem(row).
			Label(func() string {
				e := readEntry()
				return toolbarcore.AccessibleLabel(e.Label, e.filterValue)
			}).
			Description(func() string {
				e := readEntry()
				return accessibleDescription(m.c, e.Description, e.IconBadge, e.Badge, e.filterValue, e.Avatar)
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

		faceMemo := ui.NewMemoFunc(func() toolbarcore.OverflowFaceResult[s.Color] {
			tok := panelTokens.Get()
			e := readEntry()
			var hBg, hText s.Color
			if e.Highlight != nil {
				hBg, hText = e.Highlight.Background, e.Highlight.Text
			}
			return toolbarcore.ResolveOverflowFace(uiColorOps(tok), toolbarcore.OverflowFacePalette[s.Color]{
				TextPrimary:    tok.Text.Primary,
				TextMuted:      tok.Text.Muted,
				SurfaceOverlay: tok.Surface.Overlay,
				SurfaceCanvas:  tok.Surface.Canvas,
				SurfaceHover:   tok.Surface.Hover,
				SurfacePressed: tok.Surface.Pressed,
				SurfaceInset:   tok.Surface.Inset,
				DangerText:     tok.Action.DangerText,
				DangerFill:     tok.Action.DangerFill,
				OnDangerFill:   tok.Action.OnDangerFill,
				DangerOnFill:   tok.Status.Danger.OnFill,
				SelectionMark:  tok.Selection.Mark,
				DisabledText:   tok.Disabled.Text,
				DisabledIcon:   tok.Disabled.Icon,
			}, toolbarcore.OverflowFaceInput[s.Color]{
				Danger:             e.Danger,
				IsSwitch:           e.isSwitch,
				Disabled:           isDis.Get(),
				Highlighted:        highlightedMemo.Get(),
				Pressed:            pressedSig.Get(),
				FlatResting:        tok.Traits.FlatRestingSurfaces,
				HasHighlight:       e.Highlight != nil,
				HighlightBg:        hBg,
				HighlightText:      hText,
				ContrastNormalText: theme.ContrastNormalText,
			})
		}, nil)

		row.Style(
			s.Gap(theme.SpaceInline),
			s.MinHeight(34),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				res := faceMemo.Get()
				attrs := []s.Attr{s.TextColor(res.Foreground)}
				ov := []s.Attr{s.TextColor(res.Foreground)}
				if res.ApplyBackground {
					attrs = append(attrs, s.Background(res.Background))
					ov = append(ov, s.Background(res.Background))
				}
				ovAttr := s.Of(ov...)
				attrs = append(attrs, s.Hover(ovAttr), s.Pressed(ovAttr), s.Disabled(ovAttr))
				return s.Of(attrs...)
			}),
		)

		secondaryMemo := ui.NewMemo(func() s.Color { return faceMemo.Get().Secondary })
		markMemo := ui.NewMemo(func() s.Color { return faceMemo.Get().Mark })
		cutoutMemo := ui.NewMemo(func() s.Color { return faceMemo.Get().Cutout })

		showLeading := ui.NewMemo(func() bool { return specMemo.Get().ShowLeading })
		showFallback := ui.NewMemo(func() bool { return specMemo.Get().ShowFallbackIconBadge })
		hasFilterVal := ui.NewMemo(func() bool { return readEntry().filterValue != "" })
		showTrailingBadge := ui.NewMemo(func() bool { return !hasFilterVal.Get() && specMemo.Get().ShowTrailingBadge })
		showToggleCheck := ui.NewMemo(func() bool { return specMemo.Get().ShowToggleCheck })
		showRadioCheck := ui.NewMemo(func() bool { return specMemo.Get().ShowRadioCheck })
		hasShortcutHint := ui.NewMemo(func() bool {
			e := readEntry()
			return e.Shortcut != nil && e.Shortcut.Hint != ""
		})
		trailingKind := func() toolbarcore.OverflowTrailingKind { return specMemo.Get().Trailing }

		row.Children(func() {
			mount.KeepFocusWhileDisabled(isDis)
			ui.Show(showLeading, func() {
				renderOverflowLeading(readEntry, specMemo, isDis, m.reduced, markMemo, cutoutMemo)
			})
			renderOverflowLabel(readEntry, panelTokens, secondaryMemo, readPrefixWidth)
			ui.Show(showFallback, func() {
				badge.Badge(func() badge.Options {
					e := readEntry()
					if e.IconBadge == nil {
						return badge.Options{Invisible: true}
					}
					return compactBadge(*e.IconBadge, isDis.Get(), m.reduced.Get(), nil)
				})
			})
			ui.Show(hasFilterVal, func() {
				filterCounter(func() string { return readEntry().filterValue }, isDis.Get, panelTokens)
			})
			ui.Show(showTrailingBadge, func() {
				badge.Badge(func() badge.Options {
					e := readEntry()
					if e.Badge == nil {
						return badge.Options{Invisible: true}
					}
					return compactBadge(*e.Badge, isDis.Get(), m.reduced.Get(), nil)
				})
			})
			ui.Show(showToggleCheck, func() {
				ui.Icon(icons.Check()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
				).AccessHidden(true)
			})
			ui.Show(showRadioCheck, func() {
				ui.Icon(icons.Check()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
				).AccessHidden(true)
			})
			ui.Show(hasShortcutHint, func() {
				ui.Text(func() string {
					if sc := readEntry().Shortcut; sc != nil {
						return sc.Hint
					}
					return ""
				}).Style(
					s.NoShrink(true),
					s.MaxLines(1),
					s.Dynamic(func() s.Attr {
						tok := panelTokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryMemo.Get()))
					}),
				).AccessHidden(true)
			})
			mount.Keyed(trailingKind, func(tk toolbarcore.OverflowTrailingKind) {
				switch tk {
				case toolbarcore.TrailingSwitchTrack:
					checkedReader := ui.NewMemo(func() bool { return readers.Flag(readEntry().Checked) })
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
				case toolbarcore.TrailingIcon:
					ui.DynamicOn(func() *ui.SVG { return readEntry().TrailingIcon }, func(svg *ui.SVG) {
						if svg == nil {
							return
						}
						ui.Icon(svg).Style(
							s.Width(theme.IconSmall),
							s.Height(theme.IconSmall),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr { return s.TextColor(secondaryMemo.Get()) }),
						).AccessHidden(true)
					})
				}
			})
		})

		// Guard both submenu branches and leaf rows before SDK choose() so a
		// secondary/middle-button capture on a sibling never closes the menu,
		// opens a submenu, or dispatches a command.
		allowClick, _ := attachPrimaryPressGuardWithSuppress(m.c, row, m.alive, func() bool {
			return m.available() && !isDis.Peek()
		}, pressedSig, suppressRelease)

		if shape.kind == toolbarcore.RowSubmenu && subParts != nil {
			subParts.Popup(func(subPanel ui.Element) {
				subPanel.Direction(m.dirReader.Peek())
				ui.Watch(m.dirReader.Get, func(next, _ ui.Direction) {
					if subPanel.Valid() {
						subPanel.Direction(next)
					}
				})

				subProbe := paintutil.ObserveHost(subPanel)
				subTokens := subProbe.Tokens()
				winSize := m.c.Size()
				subClampDX := attachSideClamp(m.c, subPanel, 12)

				readChildGroups := ui.NewMemoFunc(func() []menu.MenuGroup {
					entry := readEntry()
					if (readSubmenuRoot == nil && entry.Disabled) || toolbarcore.HasAncestor(ancestors, entry.Children) {
						return nil
					}
					return entry.Children
				}, nil)
				// A folded command sits above the menu path. Its availability
				// must guard both the displayed rows and live leaf dispatch.
				childRootFn := readSubmenuRoot
				if childRootFn == nil {
					childRootFn = readChildGroups.Get
					ui.Watch(func() bool { return len(readChildGroups.Get()) == 0 }, func(empty, _ bool) {
						if empty {
							subParts.Close()
						}
					})
				}
				dimsMemo := ui.NewMemoFunc(func() [2]float32 {
					tok := subTokens.Get()
					w, pw := childMenuDimensions(m.c, m.mt, tok, readChildGroups.Get(), m.readMenuWidth(), m.readFontSize())
					return [2]float32{w, pw}
				}, nil)

				menu.StyleMenuPanel(subPanel)
				subPanel.Style(s.Dynamic(func() s.Attr {
					sz := winSize.Get()
					fs := m.readFontSize()
					dims := dimsMemo.Get()
					width := toolbarcore.ClampPopupWidth(dims[0], sz.Width)
					minW := min(toolbarcore.SubmenuPanelFallbackMinWidth, width)
					maxH := toolbarcore.PopupMaxHeight(m.readMenuMaxHeight(), sz.Height)
					attrs := []s.Attr{
						s.FontSize(fs),
						s.Width(width),
						s.MinWidth(minW),
						s.MaxWidth(width),
						s.MaxHeight(maxH),
					}
					dx := subClampDX.Get()
					if dx == 0 && width > 0 && row.Valid() {
						side := ui.SideRight
						if m.dirReader.Get() == ui.RightToLeft {
							side = ui.SideLeft
						}
						dx = overlay.SideClampShift(sz.Width, 12, 2, width, row.Bounds(), side)
					}
					if dx != 0 {
						attrs = append(attrs, s.X(dx))
					}
					return s.Of(attrs...)
				}))

				curAnc := toolbarcore.PushAncestor(ancestors, ui.Untrack(readChildGroups.Get))
				m.groups(
					subParts,
					subTokens,
					childRootFn,
					readChildGroups.Get,
					submenuPath,
					func() float32 { return dimsMemo.Get()[1] },
					curAnc,
				)
			}, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 2, EdgeMargin: 12})
			return
		}

		if readSubmenuRoot != nil {
			livePath := submenuPath
			row.OnClick(func() {
				if !allowClick() {
					return
				}
				if ui.Untrack(m.readDisabled) || !m.available() {
					return
				}
				liveRoot := ui.Untrack(readSubmenuRoot)
				live, ancestorDisabled := toolbarcore.ResolveMenuPath(liveRoot, livePath, &untrackSubmenuAdapter)
				if live == nil {
					return
				}
				onAction := ui.Untrack(m.readOnAction)
				sig, writable := live.Checked.(*ui.Signal[bool])
				writable = writable && sig != nil
				toggle, invoke := toolbarcore.CanDispatchMenuEntry(ancestorDisabled, live.Disabled, len(live.Children) > 0, writable, onAction != nil)
				if toggle && writable {
					sig.Set(!sig.Peek())
				}
				if invoke && live.ID != "" && onAction != nil {
					onAction(live.ID)
				}
			})
			return
		}

		row.OnClick(func() {
			if !allowClick() {
				return
			}
			if !m.available() {
				return
			}
			e := ui.Untrack(readEntry)
			toolbarDisabled := ui.Untrack(m.readDisabled)
			sig, writable := e.Checked.(*ui.Signal[bool])
			writable = writable && sig != nil
			toggle, invoke := toolbarcore.CanDispatchOverflowItem(toolbarDisabled, e.Disabled, len(e.Children) > 0, writable)
			if !invoke {
				return
			}
			if toggle && writable {
				sig.Set(!sig.Peek())
			}
			invokeItemCallbacks(e.ID, e.onClick, ui.Untrack(m.readOnAction))
		})
	})
}

func renderOverflowLeading(
	readEntry func() overflowEntry,
	specMemo *ui.Memo[toolbarcore.OverflowRowSpec],
	isDis ui.Reader[bool],
	reduced ui.Reader[bool],
	markMemo ui.Reader[s.Color],
	cutoutMemo ui.Reader[s.Color],
) {
	hasAvatar := ui.NewMemo(func() bool { return readEntry().Avatar != nil })
	readIcon := ui.NewMemo(func() *ui.SVG { return readEntry().Icon })
	overlayBadge := ui.NewMemo(func() bool { return specMemo.Get().OverlayLeadingIconBadge })

	renderSlot := func() {
		ui.Show(hasAvatar, func() {
			badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
				e := readEntry()
				if e.Avatar == nil {
					return badge.PresenceAvatarOptions{Invisible: true}
				}
				av := *e.Avatar
				av.Size = 28
				av.Decorative = true
				av.Disabled = av.Disabled || isDis.Get()
				av.ReduceMotion = av.ReduceMotion || reduced.Get()
				av.CutoutColor = cutoutMemo.Get()
				return av
			})
		})
		ui.Show(func() bool { return !hasAvatar.Get() }, func() {
			ui.Box().Style(
				s.Width(theme.IconDefault),
				s.Height(theme.IconDefault),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			).AccessHidden(true).Children(func() {
				showCheck := ui.NewMemo(func() bool {
					sp := specMemo.Get()
					return readIcon.Get() == nil && sp.IsToggle && readers.Flag(readEntry().Checked)
				})
				ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
					if svg == nil {
						return
					}
					ui.Icon(svg).Style(
						s.Width(theme.IconDefault),
						s.Height(theme.IconDefault),
						s.Dynamic(func() s.Attr {
							sp := specMemo.Get()
							if sp.IsToggle && readers.Flag(readEntry().Checked) {
								return s.TextColor(markMemo.Get())
							}
							return s.Of()
						}),
					)
				})
				ui.Show(showCheck, func() {
					ui.Icon(icons.Check()).Style(
						s.Width(theme.IconDefault),
						s.Height(theme.IconDefault),
						s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
					)
				})
			})
		})
	}

	ui.Show(overlayBadge, func() {
		badge.BadgeBox(func() badge.Options {
			e := readEntry()
			if e.IconBadge == nil {
				return badge.Options{Invisible: true}
			}
			co := cutoutMemo.Get()
			bo := compactBadge(*e.IconBadge, isDis.Get(), reduced.Get(), &co)
			if e.Avatar != nil && e.Avatar.Shape == badge.AvatarCircle {
				bo.Overlap = badge.BadgeCircular
			}
			return bo
		}, renderSlot)
	})
	ui.Show(func() bool { return !overlayBadge.Get() }, func() {
		renderSlot()
	})
}

func renderOverflowLabel(
	readEntry func() overflowEntry,
	panelTokens ui.Reader[*theme.Tokens],
	secondaryMemo ui.Reader[s.Color],
	readPrefixWidth func() float32,
) {
	hasPrefix := ui.NewMemo(func() bool { return readEntry().Prefix != "" })
	isInlineDesc := ui.NewMemo(func() bool {
		e := readEntry()
		return e.InlineDescription && e.Description != ""
	})
	isStackedDesc := ui.NewMemo(func() bool {
		e := readEntry()
		return !e.InlineDescription && e.Description != ""
	})

	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Show(hasPrefix, func() {
				ui.Text(func() string { return readEntry().Prefix }).Style(
					s.NoShrink(true),
					s.MaxLines(1),
					s.Dynamic(func() s.Attr {
						tok := panelTokens.Get()
						return s.Of(
							s.Font(tok.Typography.MonoFont),
							s.FontSize(tok.Typography.Caption),
							s.TextColor(secondaryMemo.Get()),
							s.Width(readPrefixWidth()),
						)
					}),
				).AccessHidden(true)
			})
			ui.Show(isInlineDesc, func() {
				ui.Spans(func() []ui.Span {
					e := readEntry()
					return []ui.Span{
						{Text: e.Label, Style: s.FontWeight(s.Semibold)},
						{Text: "  " + e.Description, Style: s.Of(s.FontWeight(s.Regular), s.TextColor(secondaryMemo.Get()))},
					}
				}).Style(s.MinWidth(0), s.Shrink(1), s.MaxLines(1)).AccessHidden(true)
			})
			ui.Show(func() bool { return !isInlineDesc.Get() }, func() {
				ui.Text(func() string { return readEntry().Label }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.MaxLines(1),
					s.Dynamic(func() s.Attr {
						if readEntry().isSwitch {
							return s.FontWeight(s.Medium)
						}
						return s.Of()
					}),
				)
			})
		})
		ui.Show(isStackedDesc, func() {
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
