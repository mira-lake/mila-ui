package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type entryRenderSnap struct {
	entry          Entry
	submenu        bool
	subSide        *ui.Signal[ui.Side]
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
	subOpen ui.Reader[bool],
	reduced ui.Reader[bool],
	beforeChildren func() *menuHoldBinding,
) {
	disabledReader := ui.NewMemo(func() bool { return snap.Get().disabled })
	checkedValReader := ui.NewMemo(func() bool {
		sn := snap.Get()
		return readers.Flag(sn.entry.Checked)
	})
	selection := func() (selected, separateFocus bool) {
		sn := snap.Get()
		if sn.disabled || !readers.IsNil(sn.entry.Checked) || readers.IsNil(sn.entry.Selected) {
			return false, false
		}
		return sn.entry.Selected.Get(), sn.entry.Avatar != nil && !sn.submenu
	}
	// Action menus retain their open highlight. In a cascading dropdown
	// hover opens a panel but Enter stays on its trigger until focus moves.
	side := snap.Peek().subSide
	opensLeft := func() bool {
		if side != nil {
			if actual := side.Get(); actual != 0 {
				return actual == ui.SideLeft
			}
		}
		return dirReader.Get() == ui.RightToLeft
	}
	retainHighlight := subOpen
	if side != nil {
		retainHighlight = nil
	}
	highlightedReader := ui.NewMemo(func() bool {
		return !disabledReader.Get() && (item.Focused() || readers.Flag(retainHighlight))
	})
	onPath := func() bool {
		return side != nil && subOpen.Get() && !disabledReader.Get() && !highlightedReader.Get() && !readers.Flag(pressed)
	}

	type entryVisualSnap struct {
		face          themerecipe.MenuEntryPlan
		backdrop      menucore.InkBackdrop
		fitSupporting bool
	}
	visReader := readers.MemoFunc(func() *entryVisualSnap {
		tok := tokens.Get()
		pal := entryVisualPalette(tok)
		sn := snap.Get()
		dis := sn.disabled
		sel := !dis && readers.IsNil(sn.entry.Checked) && readers.Flag(sn.entry.Selected)
		hi := highlightedReader.Get()
		if hi && !item.Focused() {
			pal.SurfaceHover = toRGBA8(tok.Surface.Hover)
		}
		pr := !dis && readers.Flag(pressed)

		isVisHidden := sn.entry.Control == ControlVisibility && !readers.IsNil(sn.entry.Checked) && !readers.Flag(sn.entry.Checked)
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
		if onPath() {
			visIn.PathSurface = toRGBA8(tok.Surface.Subtle)
		}
		if sn.entry.Highlight != nil {
			visIn.HasHighlight = true
			rawHBg = resolveColor(tok, sn.entry.Highlight.Background)
			rawHText = resolveColor(tok, sn.entry.Highlight.Text)
			visIn.HighlightBg = toRGBA8(rawHBg)
			visIn.HighlightText = toRGBA8(rawHText)
		}
		face, backdrop := themerecipe.MenuEntry(tok, pal, visIn, rawHBg, rawHText)
		return &entryVisualSnap{
			face: face, backdrop: backdrop,
			fitSupporting: menucore.FitSupportingInk(sel, hi, pr, dis),
		}
	}, func(a, b *entryVisualSnap) bool { return *a == *b })

	styleMenuItemReactive(item, tokens, disabledReader, pressed, retainHighlight, selection, func(tok *theme.Tokens) s.Attr {
		vis := visReader.Get()
		attrs := []s.Attr{
			s.Gap(menucore.ItemGap),
			s.MinHeight(36),
			s.FontSize(tok.Typography.Body),
			s.Align(s.Center),
			s.TextColor(vis.face.Foreground),
			vis.face.Background,
		}
		return s.Of(attrs...)
	})

	item.Label(func() string { return snap.Get().entry.Label })

	if !snap.Peek().customDesc {
		// Keep one accessible string on the retained row. DescribedBy
		// associations outlive conditional text nodes in the native tree.
		item.Description(func() string {
			sn := snap.Get()
			e := sn.entry
			var presenceStatus string
			if e.Avatar != nil && e.Avatar.Presence != badge.PresenceNone && !e.Avatar.Invisible {
				presenceStatus = e.Avatar.StatusLabel
				if presenceStatus == "" {
					presenceStatus = i18n.BadgePresenceTextIn(c, uint8(e.Avatar.Presence))
				}
			}
			badgeDesc := menucore.AccessibleMetaSummary(e.Value, presenceStatus, menuBadgeSummary(c, e.IconBadge), menuBadgeSummary(c, e.Badge), sn.searchCategory)
			d, _ := menucore.ResolveAccessibleDescription(e.Description, badgeDesc, true)
			return d
		})
	}

	cutoutReader := func() s.Color { return visReader.Get().face.Cutout }
	backdropReader := func() menucore.InkBackdrop { return visReader.Get().backdrop }
	fitSupportingReader := readers.Func[bool](func() bool { return visReader.Get().fitSupporting })
	iconColorReader := func() s.Color { return visReader.Get().face.IconColor }
	checkInkReader := func() s.Color { return visReader.Get().face.CheckInk }
	secondaryColor := func() s.Color { return visReader.Get().face.Secondary }
	descriptionColor := func() s.Color { return visReader.Get().face.Description }

	iconBadgePlaceReader := ui.NewMemo(func() int {
		sn := snap.Get()
		e := sn.entry
		return int(iconBadgePlacement(e))
	})

	item.Children(func() {
		var held *menuHoldBinding
		if beforeChildren != nil {
			held = beforeChildren()
		}

		if side != nil {
			ui.Show(onPath, func() {
				ui.Box().PassThrough(true).AccessHidden(true).Style(
					s.Position(s.Absolute), s.Insets(0), s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(func() s.Color { return tokens.Get().Border.Frame }),
					s.Radius(func() float32 { return tokens.Get().Radius.Control }),
				)
				ui.Box().PassThrough(true).AccessHidden(true).Style(
					s.Position(s.Absolute), s.Width(theme.BorderWidthStrong),
					s.Top(theme.SpaceInline), s.Bottom(theme.SpaceInline),
					s.Radius(theme.RadiusPill), s.Background(func() s.Color { return tokens.Get().Text.Faint }),
					s.Dynamic(func() s.Attr {
						if opensLeft() != (dirReader.Get() == ui.RightToLeft) {
							return s.InsetStart(0)
						}
						return s.InsetEnd(0)
					}),
				)
			})
		}

		// Leading slot: either wrapped in badge.Box or rendered directly.
		leading := func() {
			renderEntryLeadingSlot(item, snap, tokens, iconColorReader, checkInkReader, cutoutReader, checkedValReader, pressed, highlightedReader, disabledReader, reduced)
		}
		mount.KeyedInt(func() int {
			if menucore.IconBadgePlacement(iconBadgePlaceReader.Get()) == menucore.IconBadgeLeading {
				return 2
			}
			if snap.Get().leadingSlot {
				return 1
			}
			return 0
		}, func(mode int) {
			if mode == 0 {
				return
			}
			if mode == 1 {
				leading()
				return
			}
			mountMenuBadge(func() badge.Item {
				sn := snap.Get()
				if sn.entry.IconBadge == nil {
					return badge.Item{}
				}
				bo := *sn.entry.IconBadge
				if sn.entry.Avatar != nil && sn.entry.Avatar.Shape == badge.AvatarCircle {
					bo.Overlap = badge.Circular
				}
				bo.Size = badge.Small
				bo.Decorative = true
				if bo.CutoutColor.A == 0 && !bo.NoCutout {
					bo.CutoutColor = cutoutReader()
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
				s.Gap(func() float32 {
					if snap.Get().entry.Prefix != "" {
						return menucore.CommandGap
					}
					return theme.SpaceInline
				}),
			).Children(func() {
				ui.Show(func() bool { return snap.Get().entry.Prefix != "" }, func() {
					// Keep the measured column independent of label length. Reserve
					// a quarter of the available line for the gap and label.
					ui.Row().Style(
						s.NoShrink(true), s.MinWidth(0), s.MaxWidth(s.Percent(75)),
						s.Align(s.Center),
						s.Width(func() float32 { return snap.Get().prefixWidth }),
					).AccessHidden(true).Children(func() {
						ui.Text(func() string { return snap.Get().entry.Prefix }).Style(
							s.MinWidth(0), s.Ellipsis("…"),
							s.SingleLine(true),
							s.Font(func() string { return tokens.Get().Typography.MonoFont }),
							paintutil.CaptionSize(tokens),
							s.TextColor(func() s.Color {
								ink := secondaryColor()
								e := snap.Get().entry
								if held == nil || e.Danger || held.readStart().IsZero() {
									return ink
								}
								tok := tokens.Get()
								if hl := e.Highlight; hl != nil && (resolveColor(tok, hl.Background).A > 0 || resolveColor(tok, hl.Text).A > 0) {
									return ink
								}
								down := readers.Flag(pressed)
								wash := themerecipe.MenuHold(tok, holdPalette(tok), menucore.HoldColorSpec{Pressed: down})
								return themerecipe.MenuHoldPrefix(tok, ink, fromRGBA8(wash.Fill), down)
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
							{Text: "  " + e.Description, Style: s.Of(s.FontWeight(s.Regular), s.TextColor(secondaryColor()))},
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
				item.Group()
				ui.Text(func() string { return snap.Get().entry.Description }).Style(
					s.FontWeight(s.Regular),
					s.LineHeight(1.5),
					paintutil.CaptionSize(tokens),
					// A pointer can remain over an account after keyboard focus leaves it.
					s.Dynamic(func() s.Attr {
						base := s.TextColor(descriptionColor())
						sel, separate := selection()
						if !separate || sel || highlightedReader.Get() || readers.Flag(pressed) {
							return base
						}
						tok := tokens.Get()
						bg := tok.MenuRowSurface(false, true, false)
						if bg == tok.Surface.Hover {
							return base
						}
						ink := paintutil.FitInk(descriptionColor(), bg, theme.ContrastNormalText, tok.Text.Primary)
						return s.Of(base, s.GroupHover(s.TextColor(ink)))
					}),
				).AccessHidden(true)
			})
		})

		// Watch the presence of optional, noninteractive columns together.
		// Their text and badge values stay live while the layout is stable.
		type columns struct {
			fallback, category, badge, value, shortcut bool
		}
		mount.KeyedAny(func() any {
			sn := snap.Get()
			e := &sn.entry
			return columns{
				fallback: menucore.IconBadgePlacement(iconBadgePlaceReader.Get()) == menucore.IconBadgeFallback,
				category: sn.searchCategory != "",
				badge:    e.Badge != nil && badge.Visible(*e.Badge),
				value:    e.Value != "",
				shortcut: e.Shortcut != nil && e.Shortcut.Hint != "",
			}
		}, func(v any) {
			show := v.(columns)
			if show.fallback {
				mountMenuBadge(func() badge.Item { return inlineBadge(snap.Get().entry.IconBadge) }, disabledReader, nil)
			}
			if show.category {
				badge.Text(func() string { return snap.Get().searchCategory }, badge.Options{
					Tone:       func() badge.Tone { return badge.Neutral },
					Size:       badge.Small,
					Decorative: true,
					NoCutout:   true,
				}).Disabled(disabledReader.Get)
			}
			if show.badge {
				mountMenuBadge(func() badge.Item { return inlineBadge(snap.Get().entry.Badge) }, disabledReader, nil)
			}
			if show.value {
				ui.Text(func() string { return snap.Get().entry.Value }).Style(
					s.FontFeatures("tnum"),
					s.MinWidth(0), s.MaxWidth(s.Percent(25)), s.Ellipsis("…"),
					s.SingleLine(true),
					paintutil.CaptionSize(tokens),
					s.TextColor(secondaryColor),
				).AccessHidden(true)
			}
			if show.shortcut {
				ui.Text(func() string {
					if sc := snap.Get().entry.Shortcut; sc != nil {
						return sc.Hint
					}
					return ""
				}).Style(
					s.MinWidth(0), s.MaxWidth(s.Percent(50)), s.Ellipsis("…"),
					s.SingleLine(true),
					paintutil.CaptionSize(tokens),
					s.TextColor(secondaryColor),
				).AccessHidden(true)
			}
		})

		// Trailing inline control: Switch, Visibility, or Radio/Avatar Checkmark.
		mount.KeyedInt(func() int {
			e := snap.Get().entry
			hasChk := !readers.IsNil(e.Checked)
			hasSel := !readers.IsNil(e.Selected)
			if hasChk && e.Control == ControlSwitch {
				return 1
			}
			if hasChk && e.Control == ControlVisibility {
				return 2
			}
			if (hasSel && !hasChk) || (e.Avatar != nil && hasChk) {
				return 3
			}
			return 0
		}, func(kind int) {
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
							s.TextColor(checkInkReader),
						)
					})
				})
			}
		})

		// Trailing submenu chevron or decorative TrailingIcon.
		mount.KeyedInt(func() int {
			sn := snap.Get()
			return int(menucore.ResolveTrailingPresentation(
				toCoreTrailingMode(sn.trailingMode),
				sn.submenu,
				sn.entry.TrailingIcon != nil,
				highlightedReader.Get(),
				sn.disabled,
			))
		}, func(raw int) {
			switch menucore.TrailingPresentation(raw) {
			case menucore.TrailingSubmenuChevron:
				chevronMemo := memoIcon(func() *ui.SVG {
					if opensLeft() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				})
				ui.Dynamic(func() {
					ui.Icon(chevronMemo.Get()).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						s.TextColor(iconColorReader),
					).AccessHidden(true)
				})
			case menucore.TrailingReserveOnly:
				ui.Box().Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
			case menucore.TrailingGlyph:
				trailIconReader := memoIcon(func() *ui.SVG { return snap.Get().entry.TrailingIcon })
				var trailInk s.Color
				var hasTrailInk bool
				trailInkRev := readers.VersionMemo(func() bool {
					tok := tokens.Get()
					pal := entryVisualPalette(tok)
					sn := snap.Get()
					vis := visReader.Get()
					next := fromRGBA8(menucore.ResolveTrailingIconInk(
						toCoreTrailingMode(sn.trailingMode),
						pal.SurfaceOverlay,
						pal.DisabledIcon,
						pal.TextMuted,
						toRGBA8(vis.face.Foreground),
						vis.backdrop,
						pal.SelectionText,
						vis.fitSupporting,
						highlightedReader.Get(),
						sn.disabled,
					))
					if hasTrailInk && next == trailInk {
						return false
					}
					trailInk = next
					hasTrailInk = true
					return true
				})
				trailInkReader := func() s.Color {
					_ = trailInkRev.Get()
					return trailInk
				}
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
	})
}

func renderEntryLeadingSlot(
	item ui.Element,
	snap ui.Reader[*entryRenderSnap],
	tokens ui.Reader[*theme.Tokens],
	iconColor func() s.Color,
	checkInk func() s.Color,
	cutout func() s.Color,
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
			s.TextColor(iconColor),
		).AccessHidden(true).Children(func() {
			// Classify leading slot kind so inline CheckboxBox stays mounted
			// across checked toggles and animates smoothly without remounting.
			mount.KeyedInt(func() int {
				e := snap.Get().entry
				hasChk := !readers.IsNil(e.Checked)
				switch {
				case hasChk && e.Control == ControlCheckbox:
					return 1
				case hasChk && e.Control == ControlDefault && checkedVal.Get():
					return 2
				case hasChk && e.Control == ControlDefault && e.Avatar == nil && e.Icon == nil:
					return 3
				case e.Icon != nil:
					return 4
				default:
					return 0
				}
			}, func(kind int) {
				switch kind {
				case 1:
					renderMenuInlineCheckbox(item, tokens, checkedVal, pressed, highlighted, disabled, reduced)
				case 2:
					menuGlyph(staticSVGReader{icons.Check()}, theme.IconDefault, checkInk, highlighted, tokens)
				case 3:
					menuGlyph(staticSVGReader{icons.Square()}, theme.IconDefault, iconColor, highlighted, tokens)
				case 4:
					svgReader := memoIcon(func() *ui.SVG { return snap.Get().entry.Icon })
					menuGlyph(svgReader, theme.IconDefault, iconColor, highlighted, tokens)
				}
			})
		})
	})
}

func menuCommandWidth(c *menuMeasure, tok *theme.Tokens, command string) float32 {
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

func menuBadgeSummary(c *ui.Context, b *badge.Item) string {
	if b == nil {
		return ""
	}
	return i18n.BadgeAccessibleSummaryIn(c, badge.Visible(*b), b.Label, badge.DisplayText(*b), uint8(b.Presence), b.Dot)
}

func inlineBadge(b *badge.Item) badge.Item {
	if b == nil {
		return badge.Item{}
	}
	item := *b
	item.Size = badge.Small
	item.Decorative = true
	item.NoCutout = true
	return item
}

func mountMenuBadge(read func() badge.Item, disabled ui.Reader[bool], target func()) {
	mount.KeyedAny(func() any { return menuBadgeStaticKeyOf(read()) }, func(v any) {
		count := func() int { return read().Count }
		opts := menuBadgeOptionsFrom(v.(menuBadgeStaticKey), read)
		var el ui.Element
		if target == nil {
			el = badge.Count(count, opts)
		} else {
			el = badge.Box(count, opts, target)
		}
		if !readers.IsNil(disabled) {
			el.Disabled(disabled.Get)
		}
	})
}

func menuBadgeWidth(c *menuMeasure, tok *theme.Tokens, o *badge.Item) float32 {
	if o == nil {
		return 0
	}
	visible := badge.Visible(*o)
	if !visible {
		return 0
	}
	text := badge.DisplayText(*o)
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

func menuCategoryBadgeWidth(c *menuMeasure, tok *theme.Tokens, category string) float32 {
	if category == "" {
		return 0
	}
	w := measureTextIn(c, category, tok.Typography.UIFont, 10, s.Semibold, "")
	return menucore.CategoryBadgeWidth(w)
}

func normalizeEntry(e Entry) Entry {
	if len(e.Children) > 0 {
		e.Control = ControlDefault
		e.Checked = nil
		e.Selected = nil
	}
	return e
}

func iconBadgePlacement(e Entry) menucore.IconBadgePlacement {
	if e.IconBadge == nil || !badge.Visible(*e.IconBadge) {
		return menucore.IconBadgeNone
	}
	check := menucore.EntryHasLeadingSlot(false, false, !readers.IsNil(e.Checked), toCoreControl(e.Control))
	anchored := check && (e.Control == ControlCheckbox || readers.Flag(e.Checked))
	return menucore.ResolveIconBadgePlacement(true, e.Avatar != nil, e.Icon != nil, false, check, anchored)
}

func menuCommandRowWidth(c *menuMeasure, tok *theme.Tokens, e Entry, prefixWidth float32, leadingSlot bool, trailingMode TrailingIconMode) float32 {
	e = normalizeEntry(e)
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
	badgeW := menuBadgeWidth(c, tok, e.Badge)
	if iconBadgePlacement(e) == menucore.IconBadgeFallback {
		if badgeW > 0 {
			badgeW += menucore.ItemGap
		}
		badgeW += menuBadgeWidth(c, tok, e.IconBadge)
	}
	return menucore.CommandRowWidth(menucore.RowWidthInput{
		MeasuredLabelW:      labelW,
		PrefixWidth:         prefixWidth,
		MeasuredInlineDescW: inlineDescW,
		BadgeW:              badgeW,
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

func menuPrefixWidth(c *menuMeasure, tok *theme.Tokens, groups []MenuGroup) float32 {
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

func menuCommandLayout(c *menuMeasure, tok *theme.Tokens, groups []MenuGroup, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	measure := false
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, tok, e.Prefix))
				measure = true
			}
			if e.IconBadge != nil || e.Value != "" || (e.Shortcut != nil && e.Shortcut.Hint != "") || e.Control != ControlDefault || (e.InlineDescription && e.Description != "") || (e.Badge != nil && badge.Visible(*e.Badge)) {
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
