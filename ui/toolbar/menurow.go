package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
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

// Folded commands and menu entries share row behavior. Filter counts and
// item callbacks belong only to toolbar commands.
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

func (m *overflowMenu) row(
	parts *ui.MenuParts,
	panelTokens ui.Reader[*theme.Tokens],
	readEntry func() overflowEntry,
	readLiveEntry func() overflowEntry,
	readLeadSlot func() bool,
	readPrefixWidth func() float32,
	readSubmenuRoot func() []menu.MenuGroup,
	submenuPath toolbarcore.MenuPath,
	ancestors func() *toolbarcore.AncestorChain,
	target *menuTarget,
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
			IconBadgeVisible: entry.IconBadge != nil && badge.Visible(*entry.IconBadge),
			HasBadge:         entry.Badge != nil,
			BadgeVisible:     entry.Badge != nil && badge.Visible(*entry.Badge),
			HasTrailingIcon:  entry.TrailingIcon != nil,
			HasFilterValue:   entry.filterValue != "",
			KeepOpen:         entry.KeepOpen,
			ToolbarDisabled:  m.readDisabled(),
			EntryDisabled:    entry.Disabled,
			LeadSlot:         readLeadSlot(),
		})
		return &snapshot
	}, nil)

	mount.KeyedInt(func() int {
		sp := specMemo.Get()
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
		case toolbarcore.RowRadio:
			row = parts.Item().Role(ui.RoleMenuItemRadio).Checked(func() bool {
				return readers.Flag(readEntry().Selected)
			})
		default:
			row = parts.Item()
		}

		rowAlive := true
		lastDis := false
		ui.OnCleanup(func() { rowAlive = false })
		isDis := ui.NewMemo(func() bool {
			d := specMemo.Get().Disabled
			lastDis = d
			return d
		})
		target.row, target.disabled = row, isDis
		suppressRelease := ui.NewSignal(false).OwnedWrite()
		row.Disabled(func() bool { return isDis.Get() || suppressRelease.Get() })
		if keepOpen {
			row.KeepOpen()
		}

		pressedSig := ui.NewSignal(false).OwnedWrite()

		// MenuParts owns OnHover: it moves focus and keeps the submenu
		// open while the pointer crosses another row on the way to it.
		menu.StyleMenuItem(row).
			Label(func() string {
				e := readEntry()
				return toolbarcore.AccessibleLabel(e.Label, e.filterValue)
			}).
			Description(func() string {
				e := readEntry()
				desc := accessibleDescription(m.c.Value(), e.Description, e.IconBadge, e.Badge, e.filterValue, e.Avatar)
				return menucore.AccessibleMetaSummary(desc, e.Value, "", "", "")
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
				Highlighted:        row.Focused(),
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
			if !e.Danger && !isDis.Get() {
				if e.Control == menu.ControlVisibility && !readers.IsNil(e.Checked) && !readers.Flag(e.Checked) {
					out.fg = tok.Text.Muted
				} else if e.Active {
					out.fg = tok.Status.Info.Text
					out.secondary = out.fg
				}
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
				// A second button can take capture without clearing the
				// original row's native pressed state.
				if !pressedSig.Get() && !snap.res.ApplyBackground {
					tok := panelTokens.Get()
					hi := row.Focused() && !isDis.Get()
					rest := s.Background(tok.InteractiveSurface(false, hi, false))
					if tok.Traits.StrokeElevation {
						rest = s.Shadow(s.BoxShadow{})
						if hi {
							rest = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong)
						}
					}
					attrs = append(attrs, s.Pressed(rest))
				}
				return s.Of(attrs...)
			}),
		)

		var secondaryMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { return faceMemo.Get().secondary })
		var markMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { return faceMemo.Get().mark })
		var cutoutMemo ui.Reader[s.Color] = readers.Func[s.Color](func() s.Color { return fromRGBA8(faceMemo.Get().res.Cutout) })

		hasFilterVal := ui.NewMemo(func() bool { return readEntry().filterValue != "" })

		row.Children(func() {
			hasCheckbox := func() bool { return readEntry().Control == menu.ControlCheckbox && specMemo.Get().IsToggle }
			hasEye := func() bool { return readEntry().Control == menu.ControlVisibility && specMemo.Get().IsToggle }
			ui.Show(hasCheckbox, func() {
				mountOverflowCheckbox(row, panelTokens, readEntry, pressedSig, isDis, m.reduced)
			})
			ui.Show(func() bool { return !hasCheckbox() && specMemo.Get().ShowLeading }, func() {
				renderOverflowLeading(readEntry, specMemo, isDis, markMemo, cutoutMemo)
			})
			renderOverflowLabel(readEntry, panelTokens, secondaryMemo, readPrefixWidth)
			ui.Show(func() bool { return readEntry().Value != "" }, func() {
				ui.Text(func() string { return readEntry().Value }).Style(s.MaxWidth(s.Percent(35)), s.MaxLines(1), paintutil.Caption(panelTokens), s.Dynamic(func() s.Attr { return s.TextColor(secondaryMemo.Get()) }))
			})
			ui.Show(func() bool { return specMemo.Get().ShowFallbackIconBadge }, func() {
				mountToolbarBadge(func() badge.Item {
					e := readEntry()
					if e.IconBadge == nil {
						return badge.Item{Invisible: true}
					}
					return compactBadge(*e.IconBadge, nil)
				}, isDis.Get)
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
				}, isDis.Get)
			})
			ui.Show(func() bool {
				sp := specMemo.Get()
				return !hasEye() && !hasCheckbox() && (sp.ShowToggleCheck || sp.ShowRadioCheck)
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
			ui.Show(hasEye, func() {
				ui.DynamicOn(func() bool { return readers.Flag(readEntry().Checked) }, func(on bool) {
					glyph := icons.EyeOff()
					if on {
						glyph = icons.Eye()
					}
					ui.Icon(glyph).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true)).AccessHidden(true)
				})
			})
			mount.KeyedInt(func() int { return int(specMemo.Get().Trailing) }, func(raw int) {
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

		canChoose := func() bool {
			if !*m.alive || !m.available() {
				return false
			}
			if rowAlive {
				return !isDis.Peek()
			}
			return !lastDis
		}
		m.bindMenuPress(row, readEntry, isDis, pressedSig, suppressRelease, canChoose)

		if kind == toolbarcore.RowSubmenu && subParts != nil {
			subParts.Popup(func(subPanel ui.Element) {
				mount.MirrorDirection(subPanel, m.dirReader)

				subTokens := paintutil.ObserveTheme(subPanel)
				c := m.c.Value()
				if c == nil {
					return
				}
				winSize := c.Size()
				subClampDX := attachSideClamp(c, subPanel, 12)

				parentChain := func() *toolbarcore.AncestorChain {
					if ancestors == nil {
						return nil
					}
					return ancestors()
				}
				readChildGroups := func() []menu.MenuGroup {
					entry := readEntry()
					if entry.Disabled || toolbarcore.HasAncestor(parentChain(), groupSliceKey(entry.Children)) {
						return nil
					}
					return entry.Children
				}
				// A folded command sits above the menu path. Its availability
				// must guard both the displayed rows and live leaf dispatch.
				childRootFn := readSubmenuRoot
				if childRootFn == nil {
					childRootFn = func() []menu.MenuGroup {
						entry := readLiveEntry()
						if entry.Disabled || toolbarcore.HasAncestor(parentChain(), groupSliceKey(entry.Children)) {
							return nil
						}
						return entry.Children
					}
				}
				ui.Watch(func() bool { return len(readChildGroups()) == 0 }, func(empty, _ bool) {
					if empty {
						subParts.Close()
					}
				})
				var naturalWidth, prefixWidth float32
				dimsMemo := readers.VersionMemo(func() bool {
					tok := subTokens.Get()
					w, pw := childMenuDimensions(m.c.Value(), m.mt, tok, readChildGroups(), m.menuWidth, m.readFontSize())
					changed := w != naturalWidth || pw != prefixWidth
					naturalWidth, prefixWidth = w, pw
					return changed
				})

				menu.StyleMenuPanel(subPanel)
				subPanel.Style(s.Dynamic(func() s.Attr {
					sz := winSize.Get()
					fs := m.readFontSize()
					_ = dimsMemo.Get()
					width := toolbarcore.ClampPopupWidth(naturalWidth, sz.Width)
					minW := min(toolbarcore.SubmenuPanelFallbackMinWidth, width)
					maxH := toolbarcore.PopupMaxHeight(m.menuMaxHeight, sz.Height)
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

				curAnc := func() *toolbarcore.AncestorChain {
					return toolbarcore.PushAncestor(parentChain(), groupSliceKey(readEntry().Children))
				}
				m.groups(
					subParts,
					subTokens,
					childRootFn,
					readChildGroups,
					submenuPath,
					func() float32 { _ = dimsMemo.Get(); return prefixWidth },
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
				sig, writable := live.Checked.(*ui.Signal[bool])
				writable = writable && sig != nil
				toggle, invoke := toolbarcore.CanDispatchMenuEntry(ancestorDisabled, live.Disabled, len(live.Children) > 0, writable, m.onAction != nil)
				if toggle && writable {
					sig.Set(!sig.Peek())
				}
				if invoke && m.onAction != nil {
					m.onAction(live.ID)
				}
			})
			return
		}

		row.OnClick(func() {
			if suppressRelease.Peek() || !canChoose() {
				return
			}
			e := readers.UntrackValue(readLiveEntry)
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
			invokeItemCallbacks(e.ID, e.onClick, m.onAction)
		})
	})
}

func renderOverflowLeading(
	readEntry func() overflowEntry,
	specMemo ui.Reader[*toolbarcore.OverflowRowSpec],
	isDis ui.Reader[bool],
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
			mount.KeyedInt(func() int { return int(readAv().Shape) }, func(raw int) {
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
							if sp.IsToggle && readEntry().Control != menu.ControlVisibility && readers.Flag(readEntry().Checked) {
								return s.TextColor(markMemo.Get())
							}
							return s.Of()
						}),
					)
				})
				ui.Show(func() bool {
					sp := specMemo.Get()
					return readIcon.Get() == nil && sp.IsToggle && readEntry().Control != menu.ControlVisibility && readers.Flag(readEntry().Checked)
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
				bo.Overlap = badge.Circular
			}
			return bo
		}, isDis.Get, renderSlot)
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
					s.MaxWidth(s.Percent(35)), s.MinWidth(0), s.MaxLines(1),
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

func (m *overflowMenu) bindMenuPress(row ui.Element, readEntry func() overflowEntry, isDis ui.Reader[bool], pressedSig, suppressRelease *ui.Signal[bool], canChoose func() bool) {
	ui.OnCleanup(func() {
		if m.activePress == pressedSig {
			m.activePress = nil
		}
	})
	var pressedID, pressedLabel string
	ui.Watch(isDis.Get, func(dis, _ bool) {
		if dis && m.activePress == pressedSig {
			m.activePress = nil
			pressedSig.Set(false)
		}
	})
	row.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			// A new button can replace capture without a cancellation.
			if m.activePress != nil {
				m.activePress.Set(false)
				m.activePress = nil
			}
			if ev.Button == 0 && canChoose() && row.Valid() {
				entry := readers.UntrackValue(readEntry)
				pressedID, pressedLabel = entry.ID, entry.Label
				m.activePress = pressedSig
				pressedSig.Set(true)
				row.Focus(ui.FocusOptions{PreventScroll: true})
			}
		case ui.PointerRelease, ui.PointerCancel:
			matched := m.activePress == pressedSig
			if matched {
				m.activePress = nil
				pressedSig.Set(false)
			}
			entry := readers.UntrackValue(readEntry)
			same := pressedID == entry.ID && (entry.ID != "" || pressedLabel == entry.Label)
			if ev.Kind == ui.PointerRelease && ev.Button == 0 && (!matched || !same || !canChoose()) {
				suppressRelease.Set(true)
				if c := m.c.Value(); c != nil {
					c.Post(func() {
						if *m.alive && row.Valid() {
							suppressRelease.Set(false)
						}
					})
				}
			}
		}
	})
}

func mountOverflowCheckbox(row ui.Element, tokens ui.Reader[*theme.Tokens], entry func() overflowEntry, pressed, disabled, reduced ui.Reader[bool]) {
	choiceface.CheckboxBox(row, choiceface.CheckboxBoxOptions{
		Size: theme.IconSmall, RadiusFunc: func() float32 { return tokens.Get().Radius.Small },
		StateReader: readers.Func[ui.CheckState](func() ui.CheckState {
			if readers.Flag(entry().Checked) {
				return ui.CheckOn
			}
			return ui.CheckOff
		}),
		PressedReader: pressed, HoveredReader: readers.Func[bool](row.Focused), DisabledReader: disabled, ReduceMotionReader: reduced,
		Colors: func(dis bool) choiceface.CheckboxColors {
			tok := tokens.Get()
			if dis {
				return choiceface.CheckboxColors{UncheckedFill: tok.Disabled.Surface, CheckedFill: tok.Disabled.Surface, UncheckedBorder: tok.Disabled.Border, CheckedBorder: tok.Disabled.Border, MarkInk: tok.Disabled.Icon}
			}
			fill, ink := tok.CheckFill()
			return choiceface.CheckboxColors{UncheckedFill: tok.Surface.Inset, UncheckedBorder: tok.Border.Control, HoverBorder: tok.Border.Strong, CheckedFill: fill, MarkInk: ink}
		},
	})
}
