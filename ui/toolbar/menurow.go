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
	ancestors *toolbarcore.AncestorChain,
) {
	specMemo := ui.NewMemoFunc(func() *toolbarcore.OverflowRowSpec {
		entry := readEntry()
		snapshot := toolbarcore.ClassifyOverflowRow(toolbarcore.OverflowRowInput{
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
		return &snapshot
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

		type overflowFaceSnap struct {
			res       toolbarcore.OverflowFaceResult
			bg        s.Color
			fg        s.Color
			secondary s.Color
			mark      s.Color
		}
		faceMemo := ui.NewMemoFunc(func() *overflowFaceSnap {
			tok := panelTokens.Get()
			e := readEntry()
			var rawHBg, rawHText s.Color
			if e.Highlight != nil {
				rawHBg = paintutil.TokenColor(tok, e.Highlight.Background)
				rawHText = paintutil.TokenColor(tok, e.Highlight.Text)
			}
			snapshot := toolbarcore.ResolveOverflowFace(toolbarcore.OverflowFacePalette{
				TextPrimary:    toRGBA8(tok, tok.Text.Primary),
				TextMuted:      toRGBA8(tok, tok.Text.Muted),
				SurfaceOverlay: toRGBA8(tok, tok.Surface.Overlay),
				SurfaceCanvas:  toRGBA8(tok, tok.Surface.Canvas),
				SurfaceHover:   toRGBA8(tok, tok.Surface.Hover),
				SurfacePressed: toRGBA8(tok, tok.Surface.Pressed),
				SurfaceInset:   toRGBA8(tok, tok.Surface.Inset),
				DangerText:     toRGBA8(tok, tok.Action.DangerText),
				DangerFill:     toRGBA8(tok, tok.Action.DangerFill),
				OnDangerFill:   toRGBA8(tok, tok.Action.OnDangerFill),
				DangerOnFill:   toRGBA8(tok, tok.Status.Danger.OnFill),
				SelectionMark:  toRGBA8(tok, tok.Selection.Mark),
				DisabledText:   toRGBA8(tok, tok.Disabled.Text),
				DisabledIcon:   toRGBA8(tok, tok.Disabled.Icon),
			}, toolbarcore.OverflowFaceInput{
				Danger:             e.Danger,
				IsSwitch:           e.isSwitch,
				Disabled:           isDis.Get(),
				Highlighted:        row.Valid() && (row.Focused() || hoveredSig.Get()),
				Pressed:            pressedSig.Get(),
				FlatResting:        tok.Traits.FlatRestingSurfaces,
				HasHighlight:       e.Highlight != nil,
				HighlightBg:        toRGBA8(tok, rawHBg),
				HighlightText:      toRGBA8(tok, rawHText),
				ContrastNormalText: theme.ContrastNormalText,
			})
			out := overflowFaceSnap{
				res:       snapshot,
				bg:        fromRGBA8(snapshot.Background),
				fg:        fromRGBA8(snapshot.Foreground),
				secondary: fromRGBA8(snapshot.Secondary),
				mark:      fromRGBA8(snapshot.Mark),
			}
			if snapshot.UseRawHighlightBg {
				out.bg = rawHBg
			}
			if snapshot.UseRawHighlightText {
				out.fg = rawHText
				out.secondary = rawHText
				out.mark = rawHText
			}
			return &out
		}, nil)

		row.Style(
			s.Gap(theme.SpaceInline),
			s.MinHeight(34),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				snap := faceMemo.Get()
				fg := snap.fg
				attrs := []s.Attr{s.TextColor(fg)}
				ov := []s.Attr{s.TextColor(fg)}
				if snap.res.ApplyBackground {
					bg := snap.bg
					attrs = append(attrs, s.Background(bg))
					ov = append(ov, s.Background(bg))
				}
				ovAttr := s.Of(ov...)
				attrs = append(attrs, s.Hover(ovAttr), s.Pressed(ovAttr), s.Disabled(ovAttr))
				return s.Of(attrs...)
			}),
		)

		secondaryMemo := readers.Func[s.Color](func() s.Color { return faceMemo.Get().secondary })
		markMemo := readers.Func[s.Color](func() s.Color { return faceMemo.Get().mark })
		cutoutMemo := readers.Func[s.Color](func() s.Color { return fromRGBA8(faceMemo.Get().res.Cutout) })

		hasFilterVal := ui.NewMemo(func() bool { return readEntry().filterValue != "" })
		trailingKind := func() toolbarcore.OverflowTrailingKind { return specMemo.Get().Trailing }

		row.Children(func() {
			mount.KeepFocusWhileDisabled(isDis)
			ui.Show(func() bool { return specMemo.Get().ShowLeading }, func() {
				renderOverflowLeading(readEntry, specMemo, isDis, m.reduced, markMemo, cutoutMemo)
			})
			renderOverflowLabel(readEntry, panelTokens, secondaryMemo, readPrefixWidth)
			ui.Show(func() bool { return specMemo.Get().ShowFallbackIconBadge }, func() {
				mountToolbarBadge(func() badge.Item {
					e := readEntry()
					if e.IconBadge == nil {
						return badge.Item{Invisible: true}
					}
					return compactBadge(*e.IconBadge, nil)
				}, isDis.Get, m.reduced)
			})
			ui.Show(hasFilterVal, func() {
				filterCounter(func() string { return readEntry().filterValue }, isDis.Get, panelTokens)
			})
			ui.Show(func() bool { return !hasFilterVal.Get() && specMemo.Get().ShowTrailingBadge }, func() {
				mountToolbarBadge(func() badge.Item {
					e := readEntry()
					if e.Badge == nil {
						return badge.Item{Invisible: true}
					}
					return compactBadge(*e.Badge, nil)
				}, isDis.Get, m.reduced)
			})
			ui.Show(func() bool { sp := specMemo.Get(); return sp.ShowToggleCheck || sp.ShowRadioCheck }, func() {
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

		// The menu item owns ObserveInput for its pressed appearance. Check
		// the release on a child before the SDK can choose or close the row.
		canChoose := func() bool { return *m.alive && m.available() && !isDis.Peek() }
		var release *mount.ReleaseGuard
		primary := false
		row.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				primary = ev.Button == 0 && canChoose()
				pressedSig.Set(primary)
			case ui.PointerRelease:
				if ev.Button == 0 && (release.ConsumeBlocked() || !primary || !canChoose()) {
					suppressRelease.Set(true)
					m.c.Post(func() {
						if *m.alive && row.Valid() {
							suppressRelease.Set(false)
						}
					})
				}
				primary = false
				pressedSig.Set(false)
			case ui.PointerCancel:
				primary = false
				pressedSig.Set(false)
			}
		})
		release = mount.GuardRelease(row, nil)

		if shape.kind == toolbarcore.RowSubmenu && subParts != nil {
			subParts.Popup(func(subPanel ui.Element) {
				subPanel.Direction(m.dirReader.Peek())
				readers.WatchSnapshot(m.dirReader.Get, func(next, _ ui.Direction) {
					if subPanel.Valid() {
						subPanel.Direction(next)
					}
				})

				subProbe := paintutil.ObserveHost(subPanel)
				subTokens := subProbe.Tokens()
				winSize := m.c.Size()
				subClampDX := attachSideClamp(m.c, subPanel, 12)

				readChildGroups := func() []menu.MenuGroup {
					entry := readEntry()
					if (readSubmenuRoot == nil && entry.Disabled) || toolbarcore.HasAncestor(ancestors, groupSliceKey(entry.Children)) {
						return nil
					}
					return entry.Children
				}
				// A folded command sits above the menu path. Its availability
				// must guard both the displayed rows and live leaf dispatch.
				childRootFn := readSubmenuRoot
				if childRootFn == nil {
					childRootFn = readChildGroups
					ui.Watch(func() bool { return len(readChildGroups()) == 0 }, func(empty, _ bool) {
						if empty {
							subParts.Close()
						}
					})
				}
				dimsMemo := readers.Memo(func() [2]float32 {
					tok := subTokens.Get()
					w, pw := childMenuDimensions(m.c, m.mt, tok, readChildGroups(), m.readMenuWidth(), m.readFontSize())
					return [2]float32{w, pw}
				})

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

				curAnc := toolbarcore.PushAncestor(ancestors, groupSliceKey(readers.UntrackValue(readChildGroups)))
				m.groups(
					subParts,
					subTokens,
					childRootFn,
					readChildGroups,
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
				if suppressRelease.Peek() || !canChoose() {
					return
				}
				if ui.Untrack(m.readDisabled) {
					return
				}
				liveRoot := readers.UntrackValue(readSubmenuRoot)
				liveLvl, gi, ei, ancestorDisabled := toolbarcore.ResolveMenuPath(&menuGroupLevel{groups: liveRoot}, livePath)
				if liveLvl == nil {
					return
				}
				live := &liveLvl.(*menuGroupLevel).groups[gi].Items[ei]
				onAction := readers.UntrackValue(m.readOnAction)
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
			if suppressRelease.Peek() || !canChoose() {
				return
			}
			e := readers.UntrackValue(readEntry)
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
			invokeItemCallbacks(e.ID, e.onClick, readers.UntrackValue(m.readOnAction))
		})
	})
}

func renderOverflowLeading(
	readEntry func() overflowEntry,
	specMemo ui.Reader[*toolbarcore.OverflowRowSpec],
	isDis ui.Reader[bool],
	reduced ui.Reader[bool],
	markMemo ui.Reader[s.Color],
	cutoutMemo ui.Reader[s.Color],
) {
	readIcon := ui.NewMemo(func() *ui.SVG { return readEntry().Icon })

	renderSlot := func() {
		ui.Show(func() bool { return readEntry().Avatar != nil }, func() {
			readAv := func() badge.AvatarItem {
				if av := readEntry().Avatar; av != nil {
					return *av
				}
				return badge.AvatarItem{Invisible: true}
			}
			buildAv := func() {
				mount.Keyed(func() uint8 { return uint8(readAv().Shape) }, func(raw uint8) {
					badge.PresenceAvatar(func() string { return readAv().Name }, badge.PresenceAvatarOptions{
						Monogram:    func() string { return readAv().Monogram },
						Icon:        func() *ui.SVG { return readAv().Icon },
						Image:       func() *ui.Bitmap { return readAv().Image },
						Background:  func() s.Color { return readAv().Background },
						Foreground:  func() s.Color { return readAv().Foreground },
						Shape:       badge.AvatarShape(raw),
						Size:        28,
						Presence:    func() badge.BadgePresence { return readAv().Presence },
						Invisible:   func() bool { return readAv().Invisible },
						CutoutColor: cutoutMemo.Get,
						StatusLabel: func() string { return readAv().StatusLabel },
						Decorative:  true,
					}).Disabled(isDis.Get)
				})
			}
			if !readers.IsNil(reduced) {
				theme.WithReducedMotion(reduced, buildAv).Style(s.NoShrink(true))
			} else {
				buildAv()
			}
		}, func() {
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
							sp := specMemo.Get()
							if sp.IsToggle && readers.Flag(readEntry().Checked) {
								return s.TextColor(markMemo.Get())
							}
							return s.Of()
						}),
					)
				})
				ui.Show(func() bool {
					sp := specMemo.Get()
					return readIcon.Get() == nil && sp.IsToggle && readers.Flag(readEntry().Checked)
				}, func() {
					ui.Icon(icons.Check()).Style(
						s.Width(theme.IconDefault),
						s.Height(theme.IconDefault),
						s.Dynamic(func() s.Attr { return s.TextColor(markMemo.Get()) }),
					)
				})
			})
		})
	}

	ui.Show(func() bool { return specMemo.Get().OverlayLeadingIconBadge }, func() {
		mountToolbarBadgeBox(func() badge.Item {
			e := readEntry()
			if e.IconBadge == nil {
				return badge.Item{Invisible: true}
			}
			co := cutoutMemo.Get()
			bo := compactBadge(*e.IconBadge, &co)
			if e.Avatar != nil && e.Avatar.Shape == badge.AvatarCircle {
				bo.Overlap = badge.BadgeCircular
			}
			return bo
		}, isDis.Get, reduced, renderSlot)
	}, renderSlot)
}

func renderOverflowLabel(
	readEntry func() overflowEntry,
	panelTokens ui.Reader[*theme.Tokens],
	secondaryMemo ui.Reader[s.Color],
	readPrefixWidth func() float32,
) {
	inlineDescription := func() bool {
		e := readEntry()
		return e.InlineDescription && e.Description != ""
	}

	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Show(func() bool { return readEntry().Prefix != "" }, func() {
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
			ui.Show(inlineDescription, func() {
				ui.Spans(func() []ui.Span {
					e := readEntry()
					return []ui.Span{
						{Text: e.Label, Style: s.FontWeight(s.Semibold)},
						{Text: "  " + e.Description, Style: s.Of(s.FontWeight(s.Regular), s.TextColor(secondaryMemo.Get()))},
					}
				}).Style(s.MinWidth(0), s.Shrink(1), s.MaxLines(1)).AccessHidden(true)
			}, func() {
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
		ui.Show(func() bool {
			e := readEntry()
			return !e.InlineDescription && e.Description != ""
		}, func() {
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
