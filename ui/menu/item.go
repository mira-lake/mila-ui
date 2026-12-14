package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type entryRenderSnap struct {
	entry          Entry
	legacyIcon     func()
	submenu        bool
	leadingSlot    bool
	prefixWidth    float32
	searchCategory string
	trailingMode   TrailingIconMode
	disabled       bool
	customDesc     bool
}

// menuEntryContent owns the shared visible columns for dropdown, context, and
// row action menus. beforeChildren optionally mounts an underlay (such as hold
// progress) behind the label text and icons.
func menuEntryContent(
	c *ui.Context,
	item ui.Element,
	snap ui.Reader[*entryRenderSnap],
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	pressed ui.Reader[bool],
	reduced ui.Reader[bool],
	beforeChildren func(),
) {
	disabledReader := ui.NewMemo(func() bool { return snap.Get().disabled })
	checkedValReader := ui.NewMemo(func() bool {
		sn := snap.Get()
		return readers.Flag(sn.entry.Checked)
	})
	selectedReader := readers.Func[bool](func() bool {
		sn := snap.Get()
		if sn.disabled || !readers.IsNil(sn.entry.Checked) {
			return false
		}
		return readers.Flag(sn.entry.Selected)
	})
	highlightedReader := ui.NewMemo(func() bool {
		return !disabledReader.Get() && item.Focused()
	})

	type entryVisualSnap struct {
		vis       menucore.EntryVisuals
		fill      s.Color
		fg        s.Color
		secondary s.Color
		iconColor s.Color
		checkInk  s.Color
	}
	visReader := ui.NewMemoFunc(func() *entryVisualSnap {
		tok := tokens.Get()
		pal := entryVisualPalette(tok)
		sn := snap.Get()
		dis := sn.disabled
		sel := !dis && readers.IsNil(sn.entry.Checked) && readers.Flag(sn.entry.Selected)
		hi := !dis && item.Focused()
		pr := !dis && readers.Flag(pressed)
		st := menucore.ResolveItemStyle(&pal.ItemStylePalette, sel, hi, pr, dis)
		isVisHidden := sn.entry.Control == MenuControlVisibility && !readers.IsNil(sn.entry.Checked) && !readers.Flag(sn.entry.Checked)
		visIn := menucore.EntryVisualInput{
			Selected:    sel,
			Highlighted: hi,
			Pressed:     pr,
			Disabled:    dis,
			Danger:      sn.entry.Danger,
			Active:      sn.entry.Active,
			IsVisHidden: isVisHidden,
		}
		var rawHBg, rawHText s.Color
		if sn.entry.Highlight != nil {
			visIn.HasHighlight = true
			rawHBg = resolveColor(tok, sn.entry.Highlight.Background)
			rawHText = resolveColor(tok, sn.entry.Highlight.Text)
			visIn.HighlightBg = toRGBA8(rawHBg)
			visIn.HighlightText = toRGBA8(rawHText)
		}
		snapshot := menucore.ResolveEntryVisuals(&pal, st, visIn)
		out := entryVisualSnap{
			vis:       snapshot,
			fill:      fromRGBA8(snapshot.Fill),
			fg:        fromRGBA8(snapshot.Foreground),
			secondary: fromRGBA8(snapshot.Secondary),
			iconColor: fromRGBA8(snapshot.IconColor),
			checkInk:  fromRGBA8(snapshot.CheckInk),
		}
		if snapshot.UseRawHighlightBg {
			out.fill = rawHBg
		}
		if snapshot.UseRawHighlightText {
			out.fg = rawHText
			if snapshot.Secondary == visIn.HighlightText {
				out.secondary = rawHText
			}
			if snapshot.IconColor == visIn.HighlightText {
				out.iconColor = rawHText
			}
			if snapshot.CheckInk == visIn.HighlightText {
				out.checkInk = rawHText
			}
		}
		return &out
	}, nil)

	styleMenuItemReactive(item, tokens, disabledReader, pressed, selectedReader, func(tok *theme.Tokens, _ menucore.ItemStyleResult) s.Attr {
		vis := visReader.Get()
		attrs := []s.Attr{
			s.Gap(menucore.ItemGap),
			s.MinHeight(36),
			s.FontSize(tok.Typography.Body),
			s.Align(s.Center),
			s.TextColor(vis.fg),
		}
		if vis.vis.SetBackground {
			attrs = append(attrs, s.Background(vis.fill))
		}
		return s.Of(attrs...)
	})

	item.Label(func() string { return snap.Get().entry.Label })

	// Sync KeyShortcuts reactively when Shortcut changes.
	readers.WatchSnapshot(func() MenuShortcut {
		if sc := snap.Get().entry.Shortcut; sc != nil {
			return *sc
		}
		return MenuShortcut{}
	}, func(sc, prev MenuShortcut) {
		if !item.Valid() {
			return
		}
		if sc.Key != 0 || prev.Key != 0 {
			item.KeyShortcuts(sc.Modifiers, sc.Key)
		}
	})

	descInfo := readers.Memo(func() struct {
		itemDesc       string
		useDescribedBy bool
	} {
		sn := snap.Get()
		if sn.customDesc {
			return struct {
				itemDesc       string
				useDescribedBy bool
			}{}
		}
		e := sn.entry
		var presenceStatus, iconBadgeSummary, badgeSummary string
		if e.Avatar != nil && e.Avatar.Presence != badge.PresenceNone && !e.Avatar.Invisible {
			presenceStatus = e.Avatar.StatusLabel
			if presenceStatus == "" {
				presenceStatus = badge.PresenceTextIn(c, e.Avatar.Presence)
			}
		}
		if e.IconBadge != nil {
			iconBadgeSummary = badge.AccessibleSummaryIn(c, *e.IconBadge)
		}
		if e.Badge != nil {
			badgeSummary = badge.AccessibleSummaryIn(c, *e.Badge)
		}
		badgeDesc := menucore.AccessibleMetaSummary(e.Value, presenceStatus, iconBadgeSummary, badgeSummary, sn.searchCategory)
		d, by := menucore.ResolveAccessibleDescription(e.Description, badgeDesc, e.InlineDescription)
		return struct {
			itemDesc       string
			useDescribedBy bool
		}{itemDesc: d, useDescribedBy: by}
	})

	if !snap.Peek().customDesc {
		item.Description(func() string { return descInfo.Get().itemDesc })
	}

	cutoutReader := readers.Func[s.Color](func() s.Color { return fromRGBA8(visReader.Get().vis.Cutout) })
	backdropReader := readers.Func[s.Color](func() s.Color { return fromRGBA8(visReader.Get().vis.Backdrop) })
	fitSupportingReader := readers.Func[bool](func() bool { return visReader.Get().vis.FitSupporting })
	iconColorReader := readers.Func[s.Color](func() s.Color { return visReader.Get().iconColor })
	checkInkReader := readers.Func[s.Color](func() s.Color { return visReader.Get().checkInk })
	secondaryReader := readers.Func[s.Color](func() s.Color { return visReader.Get().secondary })

	iconBadgePlaceReader := readers.Memo(func() menucore.IconBadgePlacement {
		sn := snap.Get()
		e := sn.entry
		return menucore.ResolveIconBadgePlacement(
			e.IconBadge != nil,
			e.Avatar != nil,
			e.Icon != nil,
			sn.legacyIcon != nil,
			!readers.IsNil(e.Checked),
			checkedValReader.Get(),
		)
	})

	item.Children(func() {
		if beforeChildren != nil {
			beforeChildren()
		}

		// Leading slot: either wrapped in BadgeBox or rendered directly.
		leading := func() {
			renderEntryLeadingSlot(item, snap, tokens, iconColorReader, checkInkReader, cutoutReader, checkedValReader, pressed, highlightedReader, disabledReader, reduced)
		}
		mount.Keyed(func() uint8 {
			if iconBadgePlaceReader.Get() == menucore.IconBadgeLeading {
				return 2
			}
			if snap.Get().leadingSlot {
				return 1
			}
			return 0
		}, func(mode uint8) {
			if mode == 0 {
				return
			}
			if mode == 1 {
				leading()
				return
			}
			mountMenuBadgeBox(func() badge.Item {
				sn := snap.Get()
				if sn.entry.IconBadge == nil {
					return badge.Item{}
				}
				bo := *sn.entry.IconBadge
				if sn.entry.Avatar != nil && sn.entry.Avatar.Shape == badge.AvatarCircle {
					bo.Overlap = badge.BadgeCircular
				}
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				if bo.CutoutColor.A == 0 && !bo.NoCutout {
					bo.CutoutColor = cutoutReader.Get()
				}
				return bo
			}, disabledReader, leading)
		})

		// Primary label & optional prefix / inline or stacked description.
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if snap.Get().entry.Prefix != "" {
						return s.Gap(menucore.CommandGap)
					}
					return s.Gap(theme.SpaceInline)
				}),
			).Children(func() {
				ui.Show(func() bool { return snap.Get().entry.Prefix != "" }, func() {
					ui.Row().Style(
						s.NoShrink(true),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							return s.Width(snap.Get().prefixWidth)
						}),
					).AccessHidden(true).Children(func() {
						ui.Text(func() string { return snap.Get().entry.Prefix }).Style(
							s.NoShrink(true),
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									s.Font(tok.Typography.MonoFont),
									s.FontSize(tok.Typography.Caption),
									s.TextColor(secondaryReader.Get()),
								)
							}),
						).AccessHidden(true)
					})
				})

				inlineDescription := func() bool {
					e := snap.Get().entry
					return e.InlineDescription && e.Description != ""
				}
				ui.Show(inlineDescription, func() {
					ui.Spans(func() []ui.Span {
						e := snap.Get().entry
						return []ui.Span{
							{Text: e.Label, Style: s.FontWeight(s.Semibold)},
							{Text: "  " + e.Description, Style: s.Of(s.FontWeight(s.Regular), s.TextColor(secondaryReader.Get()))},
						}
					}).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true)).AccessHidden(true)
				}, func() {
					ui.Text(func() string { return snap.Get().entry.Label }).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontWeight(s.Semibold),
					)
				})
			})

			ui.Show(func() bool {
				e := snap.Get().entry
				return e.Description != "" && !e.InlineDescription
			}, func() {
				descNode := ui.Text(func() string { return snap.Get().entry.Description }).Style(
					s.FontWeight(s.Regular),
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryReader.Get()))
					}),
				)
				descNode.AccessHidden(func() bool { return !descInfo.Get().useDescribedBy })
				ui.Watch(func() bool { return descInfo.Get().useDescribedBy }, func(use, _ bool) {
					if use && item.Valid() && descNode.Valid() {
						item.DescribedBy(descNode)
					}
				})
			})
		})

		// Fallback inline IconBadge when no leading anchor exists.
		ui.Show(func() bool { return iconBadgePlaceReader.Get() == menucore.IconBadgeFallback }, func() {
			mountMenuBadge(func() badge.Item {
				sn := snap.Get()
				if sn.entry.IconBadge == nil {
					return badge.Item{}
				}
				bo := *sn.entry.IconBadge
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				bo.NoCutout = true
				return bo
			}, disabledReader)
		})

		// Promoted search category pill.
		ui.Show(func() bool { return snap.Get().searchCategory != "" }, func() {
			badge.Text(func() string { return snap.Get().searchCategory }, badge.Options{
				Tone:       func() badge.Tone { return badge.BadgeNeutral },
				Size:       badge.BadgeSmall,
				Decorative: true,
				NoCutout:   true,
			}).Disabled(disabledReader)
		})

		// Trailing Badge.
		ui.Show(func() bool { return snap.Get().entry.Badge != nil }, func() {
			mountMenuBadge(func() badge.Item {
				sn := snap.Get()
				if sn.entry.Badge == nil {
					return badge.Item{}
				}
				bo := *sn.entry.Badge
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				bo.NoCutout = true
				return bo
			}, disabledReader)
		})

		// Value readout.
		ui.Show(func() bool { return snap.Get().entry.Value != "" }, func() {
			ui.Text(func() string { return snap.Get().entry.Value }).Style(
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryReader.Get()))
				}),
			).AccessHidden(true)
		})

		// Shortcut hint.
		ui.Show(func() bool {
			sc := snap.Get().entry.Shortcut
			return sc != nil && sc.Hint != ""
		}, func() {
			ui.Text(func() string {
				if sc := snap.Get().entry.Shortcut; sc != nil {
					return sc.Hint
				}
				return ""
			}).Style(
				s.NoShrink(true),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(secondaryReader.Get()))
				}),
			).AccessHidden(true)
		})

		// Trailing inline control: Switch, Visibility, or Radio/Avatar Checkmark.
		mount.Keyed(func() uint8 {
			e := snap.Get().entry
			hasChk := !readers.IsNil(e.Checked)
			hasSel := !readers.IsNil(e.Selected)
			if hasChk && e.Control == MenuControlSwitch {
				return 1
			}
			if hasChk && e.Control == MenuControlVisibility {
				return 2
			}
			if (hasSel && !hasChk) || (e.Avatar != nil && hasChk) {
				return 3
			}
			return 0
		}, func(kind uint8) {
			switch kind {
			case 1:
				renderMenuInlineSwitch(item, tokens, cutoutReader, checkedValReader, pressed, disabledReader, reduced)
			case 2:
				activeReader := readers.Func[bool](func() bool { return snap.Get().entry.Active })
				renderMenuVisibilityIcon(tokens, backdropReader, fitSupportingReader, checkedValReader, activeReader, highlightedReader, disabledReader)
			case 3:
				ui.Box().Style(
					s.Width(menucore.RadioCheckSlotSize),
					s.Height(menucore.RadioCheckSlotSize),
					s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center),
				).AccessHidden(true).Children(func() {
					ui.Show(func() bool {
						e := snap.Get().entry
						if !readers.IsNil(e.Checked) {
							return e.Checked.Get()
						}
						return readers.Flag(e.Selected)
					}, func() {
						ui.Icon(icons.Check()).Style(
							s.Width(14),
							s.Height(14),
							s.Dynamic(func() s.Attr { return s.TextColor(checkInkReader.Get()) }),
						)
					})
				})
			}
		})

		// Trailing submenu chevron or decorative TrailingIcon.
		mount.Keyed(func() menucore.TrailingPresentation {
			sn := snap.Get()
			return menucore.ResolveTrailingPresentation(
				toCoreTrailingMode(sn.trailingMode),
				sn.submenu,
				sn.entry.TrailingIcon != nil,
				highlightedReader.Get(),
				sn.disabled,
			)
		}, func(kind menucore.TrailingPresentation) {
			switch kind {
			case menucore.TrailingSubmenuChevron:
				ui.Dynamic(func() {
					chevron := icons.ChevronRight()
					if dirReader.Get() == ui.RightToLeft {
						chevron = icons.ChevronLeft()
					}
					ui.Icon(chevron).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr { return s.TextColor(iconColorReader.Get()) }),
					).AccessHidden(true)
				})
			case menucore.TrailingReserveOnly:
				ui.Box().Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
			case menucore.TrailingGlyph:
				trailIconReader := readers.Func[*ui.SVG](func() *ui.SVG { return snap.Get().entry.TrailingIcon })
				trailInkReader := readers.Memo(func() s.Color {
					tok := tokens.Get()
					pal := entryVisualPalette(tok)
					sn := snap.Get()
					vis := visReader.Get()
					return fromRGBA8(menucore.ResolveTrailingIconInk(
						toCoreTrailingMode(sn.trailingMode),
						pal.SurfaceOverlay,
						pal.DisabledIcon,
						pal.TextMuted,
						vis.vis.Foreground,
						vis.vis.Backdrop,
						pal.SelectionText,
						vis.vis.FitSupporting,
						highlightedReader.Get(),
						sn.disabled,
					))
				})
				trailHiReader := readers.Func[bool](func() bool {
					if snap.Get().trailingMode == TrailingIconHoverOnly {
						return true
					}
					return highlightedReader.Get()
				})
				ui.Box().Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
					menuGlyph(trailIconReader, theme.IconSmall, trailInkReader, trailHiReader, tokens)
				})
			}
		})
		mount.KeepFocusWhileDisabled(disabledReader)
	})
}

func renderEntryLeadingSlot(
	item ui.Element,
	snap ui.Reader[*entryRenderSnap],
	tokens ui.Reader[*theme.Tokens],
	iconColor ui.Reader[s.Color],
	checkInk ui.Reader[s.Color],
	cutout ui.Reader[s.Color],
	checkedVal ui.Reader[bool],
	pressed ui.Reader[bool],
	highlighted ui.Reader[bool],
	disabled ui.Reader[bool],
	reduced ui.Reader[bool],
) {
	ui.Show(func() bool { return snap.Get().entry.Avatar != nil }, func() {
		menuAvatar(func() badge.AvatarItem {
			if av := snap.Get().entry.Avatar; av != nil {
				return *av
			}
			return badge.AvatarItem{}
		}, menucore.AvatarSlotWidth, disabled, cutout)
	}, func() {
		ui.Box().Style(
			s.Width(theme.IconDefault),
			s.Height(theme.IconDefault),
			s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.TextColor(iconColor.Get()) }),
		).AccessHidden(true).Children(func() {
			// Classify leading slot kind so inline CheckboxBox stays mounted
			// across checked toggles and animates smoothly without remounting.
			mount.Keyed(func() uint8 {
				sn := snap.Get()
				e := sn.entry
				hasChk := !readers.IsNil(e.Checked)
				switch {
				case hasChk && e.Control == MenuControlCheckbox:
					return 1
				case hasChk && e.Control == MenuControlDefault && checkedVal.Get():
					return 2
				case hasChk && e.Control == MenuControlDefault && e.Avatar == nil && e.Icon == nil:
					return 3
				case e.Icon != nil:
					return 4
				case sn.legacyIcon != nil:
					return 5
				default:
					return 0
				}
			}, func(kind uint8) {
				switch kind {
				case 1:
					renderMenuInlineCheckbox(item, tokens, checkedVal, pressed, highlighted, disabled, reduced)
				case 2:
					menuGlyph(ui.NewSignal(icons.Check()), theme.IconDefault, checkInk, highlighted, tokens)
				case 3:
					menuGlyph(ui.NewSignal(icons.Square()), theme.IconDefault, iconColor, highlighted, tokens)
				case 4:
					svgReader := readers.Func[*ui.SVG](func() *ui.SVG { return snap.Get().entry.Icon })
					menuGlyph(svgReader, theme.IconDefault, iconColor, highlighted, tokens)
				case 5:
					ui.Dynamic(func() {
						if fn := snap.Get().legacyIcon; fn != nil {
							fn()
						}
					})
				}
			})
		})
	})
}

func menuCommandWidth(c *ui.Context, tok *theme.Tokens, command string) float32 {
	w := measureTextIn(c, command, tok.Typography.MonoFont, tok.Typography.Caption, s.Regular, "")
	return menucore.CommandPrefixWidth(w)
}

type menuBadgeStaticKey struct {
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

func menuBadgeStaticKeyOf(v badge.Item) menuBadgeStaticKey {
	return menuBadgeStaticKey{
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

func menuBadgeOptionsFrom(k menuBadgeStaticKey, read func() badge.Item) badge.Options {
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

func mountMenuBadge(read func() badge.Item, disabled ui.Reader[bool]) {
	mount.KeyedAny(func() any { return menuBadgeStaticKeyOf(read()) }, func(v any) {
		el := badge.Count(func() int { return read().Count }, menuBadgeOptionsFrom(v.(menuBadgeStaticKey), read))
		if !readers.IsNil(disabled) {
			el.Disabled(disabled.Get)
		}
	})
}

func mountMenuBadgeBox(read func() badge.Item, disabled ui.Reader[bool], target func()) {
	mount.KeyedAny(func() any { return menuBadgeStaticKeyOf(read()) }, func(v any) {
		el := badge.BadgeBox(func() int { return read().Count }, menuBadgeOptionsFrom(v.(menuBadgeStaticKey), read), target)
		if !readers.IsNil(disabled) {
			el.Disabled(disabled.Get)
		}
	})
}

func menuBadgeWidth(c *ui.Context, tok *theme.Tokens, o *badge.Item) float32 {
	if o == nil {
		return 0
	}
	visible := badge.BadgeVisible(*o)
	if !visible {
		return 0
	}
	text := badge.BadgeDisplayText(*o)
	var measured float32
	if !o.Dot && text != "" {
		fontSize := max(float32(9), tok.Typography.Micro-1)
		features := ""
		if o.Text == "" && (o.Count > 0 || (o.Count == 0 && o.ShowZero)) {
			features = "tnum"
		}
		measured = measureTextIn(c, text, tok.Typography.UIFont, fontSize, s.Semibold, features)
	}
	return menucore.BadgeWidth(menucore.BadgeMetrics{
		Visible:       visible,
		Dot:           o.Dot,
		HasIcon:       o.Icon != nil,
		Subtle:        o.Subtle,
		Text:          text,
		MeasuredTextW: measured,
	})
}

func menuCategoryBadgeWidth(c *ui.Context, tok *theme.Tokens, category string) float32 {
	if category == "" {
		return 0
	}
	w := measureTextIn(c, category, tok.Typography.UIFont, 10, s.Semibold, "")
	return menucore.CategoryBadgeWidth(w)
}

func menuCommandRowWidth(c *ui.Context, tok *theme.Tokens, e Entry, prefixWidth float32, leadingSlot bool, trailingMode TrailingIconMode) float32 {
	labelW := measureTextIn(c, e.Label, tok.Typography.UIFont, tok.Typography.Body, s.Semibold, "")
	var inlineDescW, valueW, shortcutW float32
	if e.InlineDescription && e.Description != "" {
		inlineDescW = measureTextIn(c, "  "+e.Description, tok.Typography.UIFont, tok.Typography.Body, s.Regular, "")
	}
	if e.Value != "" {
		valueW = measureTextIn(c, e.Value, tok.Typography.UIFont, tok.Typography.Caption, s.Regular, "")
	}
	if e.Shortcut != nil && e.Shortcut.Hint != "" {
		shortcutW = measureTextIn(c, e.Shortcut.Hint, tok.Typography.UIFont, tok.Typography.Caption, s.Regular, "")
	}
	return menucore.CommandRowWidth(menucore.RowWidthInput{
		MeasuredLabelW:      labelW,
		PrefixWidth:         prefixWidth,
		MeasuredInlineDescW: inlineDescW,
		BadgeW:              menuBadgeWidth(c, tok, e.Badge),
		MeasuredValueW:      valueW,
		MeasuredShortcutW:   shortcutW,
		LeadingSlot:         leadingSlot,
		HasAvatar:           e.Avatar != nil,
		HasPrefix:           e.Prefix != "",
		HasInlineDesc:       e.InlineDescription && e.Description != "",
		HasValue:            e.Value != "",
		HasShortcut:         e.Shortcut != nil && e.Shortcut.Hint != "",
		HasChildren:         len(e.Children) > 0,
		HasTrailingIcon:     e.TrailingIcon != nil,
		HasChecked:          !readers.IsNil(e.Checked),
		HasSelected:         !readers.IsNil(e.Selected),
		Control:             toCoreControl(e.Control),
		TrailingMode:        toCoreTrailingMode(trailingMode),
	})
}

func menuPrefixWidth(c *ui.Context, tok *theme.Tokens, groups []MenuGroup) float32 {
	var prefixWidth float32
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, tok, e.Prefix))
			}
		}
	}
	return prefixWidth
}

func menuCommandLayout(c *ui.Context, tok *theme.Tokens, groups []MenuGroup, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	measure := false
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, tok, e.Prefix))
				measure = true
			}
			if e.Value != "" || e.Control != MenuControlDefault || (e.InlineDescription && e.Description != "") || (e.Badge != nil && badge.BadgeVisible(*e.Badge)) {
				measure = true
			}
		}
	}
	if !measure {
		return
	}
	leadingSlot := menuHasLeadingSlot(groups)
	for _, group := range groups {
		for _, e := range group.Items {
			panelWidth = max(panelWidth, menuCommandRowWidth(c, tok, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
