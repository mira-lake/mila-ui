package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// compactBadge places a small decorative badge on a known surface. Inline
// badge slots have no cutout; overlays keep any explicit host cutout.
func compactBadge(bo badge.Options, disabled, reduced bool, cutout *s.Color) badge.Options {
	bo.Size = badge.BadgeSmall
	bo.Decorative = true
	bo.Disabled = bo.Disabled || disabled
	bo.ReduceMotion = bo.ReduceMotion || reduced
	if cutout == nil {
		bo.NoCutout = true
	} else if bo.CutoutColor.A == 0 && !bo.NoCutout {
		bo.CutoutColor = *cutout
	}
	return bo
}

func invokeItemCallbacks(id string, onClick func(), onAction func(string)) {
	if onClick != nil {
		onClick()
	}
	if onAction != nil && id != "" {
		onAction(id)
	}
}

func formatToolbarBadgeSummary(c *ui.Context, bo badge.Options) string {
	return toolbarcore.FormatBadgeSummary(badge.AccessibleSummaryIn(c, bo), badge.BadgeDisplayText(bo), bo.Label)
}

func accessibleDescription(c *ui.Context, description string, iconBadge, trailingBadge *badge.Options, filterValue string, avatar *badge.PresenceAvatarOptions) string {
	var presenceStatus, iconSummary, trailingSummary string
	var trailingHasLabel bool
	if avatar != nil && !avatar.Invisible && avatar.Presence != badge.PresenceNone {
		presenceStatus = avatar.StatusLabel
		if presenceStatus == "" {
			presenceStatus = badge.PresenceTextIn(c, avatar.Presence)
		}
	}
	if iconBadge != nil {
		iconSummary = formatToolbarBadgeSummary(c, *iconBadge)
	}
	if trailingBadge != nil {
		trailingHasLabel = trailingBadge.Label != ""
		trailingSummary = formatToolbarBadgeSummary(c, *trailingBadge)
	}
	return toolbarcore.AccessibleDescription(description, presenceStatus, iconSummary, trailingSummary, trailingHasLabel, filterValue)
}

func itemTooltipText(item Item, iconOnly bool) string {
	var hint string
	if item.Shortcut != nil {
		hint = item.Shortcut.Hint
	}
	return toolbarcore.TooltipText(item.Tooltip, item.Label, hint, iconOnly)
}

// attachPrimaryPressGuard ensures only a genuine primary-button press (or
// keyboard activation) on el can authorize a click/change, isolating el from
// secondary-button press capture on siblings and zero-frame disables.
func attachPrimaryPressGuard(
	c *ui.Context,
	el ui.Element,
	alive *bool,
	canActivate func() bool,
	pressedSig *ui.Signal[bool],
) (allowClick func() bool, resetOnKey func()) {
	return attachPrimaryPressGuardWithSuppress(c, el, alive, canActivate, pressedSig, nil)
}

func attachPrimaryPressGuardWithSuppress(
	c *ui.Context,
	el ui.Element,
	alive *bool,
	canActivate func() bool,
	pressedSig *ui.Signal[bool],
	suppressRelease *ui.Signal[bool],
) (allowClick func() bool, resetOnKey func()) {
	var primDown, blocked bool
	if pressedSig != nil {
		el.OnHover(func(in bool) {
			if !in && pressedSig.Peek() {
				pressedSig.Set(false)
			}
		})
	}
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeySpace || k.Key == ui.KeyEnter || k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
			blocked = false
		}
		return false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				if canActivate != nil && !canActivate() {
					primDown = false
					blocked = true
					if pressedSig != nil {
						pressedSig.Set(false)
					}
					c.Post(func() {
						if *alive {
							blocked = false
						}
					})
					return
				}
				primDown = true
				blocked = false
				if pressedSig != nil {
					pressedSig.Set(true)
				}
			} else {
				primDown = false
				if pressedSig != nil {
					pressedSig.Set(false)
				}
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				if pressedSig != nil {
					pressedSig.Set(false)
				}
				if !primDown || (canActivate != nil && !canActivate()) {
					blocked = true
					if suppressRelease != nil {
						suppressRelease.Set(true)
					}
					c.Post(func() {
						if *alive {
							blocked = false
							if suppressRelease != nil && suppressRelease.Peek() {
								suppressRelease.Set(false)
							}
						}
					})
				}
				primDown = false
			}
		case ui.PointerCancel:
			primDown = false
			blocked = false
			if pressedSig != nil {
				pressedSig.Set(false)
			}
		}
	})
	allowClick = func() bool {
		if blocked {
			blocked = false
			return false
		}
		if canActivate != nil && !canActivate() {
			return false
		}
		return true
	}
	resetOnKey = func() { blocked = false }
	return allowClick, resetOnKey
}

func decorateAccessibility(c *ui.Context, elem ui.Element, readItem func() Item, readIconOnly func() bool) {
	elem.Label(func() string { return readItem().accessibleLabel() })
	elem.Tooltip(func() string {
		return itemTooltipText(readItem(), readIconOnly())
	})
	elem.Description(func() string {
		it := readItem()
		return accessibleDescription(c, it.Description, it.IconBadge, it.Badge, it.filterValue(), nil)
	})
	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		sc := readItem().Shortcut
		if sc != nil {
			elem.KeyShortcuts(sc.Modifiers, sc.Key)
		} else {
			elem.KeyShortcuts(0, 0)
		}
	})
}

func renderInlineItemBody(
	elem ui.Element,
	readItem func() Item,
	cutout ui.Reader[s.Color],
	readSize func() theme.ControlSize,
	readDisabled func() bool,
	readPressed func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	readIcon := ui.NewMemo(func() *ui.SVG { return readItem().Icon })
	hasIcon := ui.NewMemo(func() bool { return readIcon.Get() != nil })
	hasCorner := ui.NewMemo(func() bool {
		it := readItem()
		corner, _, _ := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
		return corner != nil
	})
	hasIconCorner := ui.NewMemo(func() bool { return hasIcon.Get() && hasCorner.Get() })
	hasIconPlain := ui.NewMemo(func() bool { return hasIcon.Get() && !hasCorner.Get() })

	showText := ui.NewMemo(func() bool {
		it := readItem()
		return (it.ShowLabel || it.Icon == nil) && it.Label != ""
	})
	isSwitchMemo := ui.NewMemo(func() bool { return itemMeta(readItem()).IsSwitch() })
	hasFallback := ui.NewMemo(func() bool {
		it := readItem()
		_, fb, _ := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
		return fb != nil
	})
	filterValMemo := ui.NewMemo(func() string { return readItem().filterValue() })
	hasFilterVal := ui.NewMemo(func() bool { return filterValMemo.Get() != "" })
	hasTrailingBadge := ui.NewMemo(func() bool {
		if hasFilterVal.Get() {
			return false
		}
		it := readItem()
		_, _, tr := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
		return tr != nil
	})
	hasSubmenu := ui.NewMemo(func() bool { return itemMeta(readItem()).HasSubmenu() })

	renderGlyph := func() {
		ui.Box().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				sz := readSize().IconSize()
				return s.Of(s.Width(sz), s.Height(sz))
			}),
		).AccessHidden(true).Children(func() {
			ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Dynamic(func() s.Attr {
					sz := readSize().IconSize()
					return s.Of(s.Width(sz), s.Height(sz))
				})).AccessHidden(true)
			})
		})
	}

	elem.Children(func() {
		ui.Show(hasIconCorner, func() {
			badge.BadgeBox(func() badge.Options {
				it := readItem()
				corner, _, _ := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
				if corner == nil {
					return badge.Options{Invisible: true}
				}
				co := cutout.Get()
				return compactBadge(*corner, readDisabled(), reduced.Get(), &co)
			}, renderGlyph)
		})
		ui.Show(hasIconPlain, func() {
			renderGlyph()
		})
		ui.Show(showText, func() {
			ui.Text(func() string { return readItem().Label }).
				Style(s.MaxLines(1), s.NoShrink(true)).
				AccessHidden(isSwitchMemo.Get)
		})
		ui.Show(hasFallback, func() {
			badge.Badge(func() badge.Options {
				it := readItem()
				_, fb, _ := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
				if fb == nil {
					return badge.Options{Invisible: true}
				}
				return compactBadge(*fb, readDisabled(), reduced.Get(), nil)
			})
		})
		ui.Show(hasFilterVal, func() {
			filterCounter(filterValMemo.Get, readDisabled, tokens)
		})
		ui.Show(hasTrailingBadge, func() {
			badge.Badge(func() badge.Options {
				it := readItem()
				_, _, tr := resolveItemBadges(it, itemMeta(it).ClassifyBadges())
				if tr == nil {
					return badge.Options{Invisible: true}
				}
				return compactBadge(*tr, readDisabled(), reduced.Get(), nil)
			})
		})
		ui.Show(hasSubmenu, func() {
			ui.Icon(icons.ChevronDown()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
			).AccessHidden(true)
		})
		ui.Show(isSwitchMemo, func() {
			checkedReader := ui.NewMemo(func() bool { return readers.Flag(readItem().Checked) })
			pressedReader := ui.NewMemo(readPressed)
			disReader := ui.NewMemo(readDisabled)
			ui.DynamicOn(readSize, func(sz theme.ControlSize) {
				renderCompactSwitchTrack(elem, cutout, checkedReader, pressedReader, sz, disReader, reduced, tokens)
			})
		})
	})
}

func renderInlineActionOrToggle(
	c *ui.Context,
	alive *bool,
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	readChrome func() bool,
	readSize func() theme.ControlSize,
	readFontSize func() float32,
	readOnAction func() func(string),
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canActivate func() bool,
	isToggle bool,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	pressedSig := ui.NewSignal(false).OwnedWrite()

	var elem ui.Element
	if isToggle {
		initChecked := ui.Untrack(func() bool { return readers.Flag(readItem().Checked) })
		localSig := ui.NewSignal(initChecked).OwnedWrite()
		ui.Watch(func() bool { return readers.Flag(readItem().Checked) }, func(next, _ bool) {
			if localSig.Peek() != next {
				localSig.Set(next)
			}
		})
		unavail := ui.NewMemo(func() bool {
			return readNativeDisabled() || readBusy() || !readers.Writable(readItem().Checked)
		})
		elem = choiceinput.Toggle(localSig, unavail)
		allowClick, _ := attachPrimaryPressGuard(c, elem, alive, func() bool {
			return canActivate() && !unavail.Peek()
		}, pressedSig)
		elem.OnClick(func() {
			if !allowClick() {
				return
			}
			it := ui.Untrack(readItem)
			if itemMeta(it).Unavailable() || len(it.Children) > 0 {
				return
			}
			sig, ok := it.Checked.(*ui.Signal[bool])
			if !ok || sig == nil {
				return
			}
			next := !sig.Peek()
			sig.Set(next)
			localSig.Set(next)
			elem.SetChanged()
			invokeItemCallbacks(it.ID, it.OnClick, ui.Untrack(readOnAction))
		})
	} else {
		elem = ui.ButtonBase()
		allowClick, _ := attachPrimaryPressGuard(c, elem, alive, func() bool {
			return canActivate() && !ui.Untrack(readNativeDisabled) && !ui.Untrack(readBusy)
		}, pressedSig)
		elem.OnClick(func() {
			if !allowClick() {
				return
			}
			it := ui.Untrack(readItem)
			if itemMeta(it).Unavailable() || len(it.Children) > 0 {
				return
			}
			invokeItemCallbacks(it.ID, it.OnClick, ui.Untrack(readOnAction))
		})
	}

	elem.OnHover(hoveredSig.Set)
	iconOnlyMemo := ui.NewMemo(func() bool { return itemMeta(readItem()).IsInlineIconOnly() })
	toggledMemo := ui.NewMemo(func() bool {
		if !isToggle {
			return false
		}
		return readers.Flag(readItem().Checked)
	})
	cutout := applyInlineToolbarFace(
		elem,
		readItem,
		readWidth,
		iconOnlyMemo.Get,
		toggledMemo.Get,
		func() bool { return false },
		hoveredSig.Get,
		pressedSig.Get,
		readNativeDisabled,
		readVisualDisabled,
		readBusy,
		readChrome,
		readSize,
		readFontSize,
		reduced,
		tokens,
	)
	decorateAccessibility(c, elem, readItem, iconOnlyMemo.Get)
	renderInlineItemBody(elem, readItem, cutout, readSize, func() bool { return readVisualDisabled() || readBusy() }, pressedSig.Get, reduced, tokens)
	return elem
}

func renderInlineMenuTrigger(
	c *ui.Context,
	alive *bool,
	openSig *ui.Signal[bool],
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	readChrome func() bool,
	readSize func() theme.ControlSize,
	readFontSize func() float32,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canOpen func() bool,
	onBlock func(),
) *ui.MenuParts {
	parts := ui.MenuBase(openSig)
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

	iconOnlyMemo := ui.NewMemo(func() bool { return itemMeta(readItem()).IsInlineIconOnly() })
	cutout := applyInlineToolbarFace(
		trig,
		readItem,
		readWidth,
		iconOnlyMemo.Get,
		func() bool { return false },
		openSig.Get,
		hoveredSig.Get,
		func() bool { return false },
		readNativeDisabled,
		readVisualDisabled,
		readBusy,
		readChrome,
		readSize,
		readFontSize,
		reduced,
		tokens,
	)
	decorateAccessibility(c, trig, readItem, iconOnlyMemo.Get)
	renderInlineItemBody(trig, readItem, cutout, readSize, func() bool { return readVisualDisabled() || readBusy() }, func() bool { return false }, reduced, tokens)
	return parts
}

func renderInlineSwitch(
	c *ui.Context,
	alive *bool,
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	readChrome func() bool,
	readSize func() theme.ControlSize,
	readFontSize func() float32,
	readOnAction func() func(string),
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canActivate func() bool,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	pressedSig := ui.NewSignal(false).OwnedWrite()

	initChecked := ui.Untrack(func() bool { return readers.Flag(readItem().Checked) })
	localSig := ui.NewSignal(initChecked).OwnedWrite()
	ui.Watch(func() bool { return readers.Flag(readItem().Checked) }, func(next, _ bool) {
		if localSig.Peek() != next {
			localSig.Set(next)
		}
	})
	nativeUnavail := ui.NewMemo(func() bool {
		return readNativeDisabled() || readBusy() || !readers.Writable(readItem().Checked)
	})
	visualUnavail := ui.NewMemo(func() bool {
		return readVisualDisabled() || readBusy() || !readers.Writable(readItem().Checked)
	})
	elem := choiceinput.Switch(localSig, nativeUnavail)
	allowClick, _ := attachPrimaryPressGuard(c, elem, alive, func() bool {
		return canActivate() && !nativeUnavail.Peek()
	}, pressedSig)
	elem.OnClick(func() {
		if !allowClick() {
			return
		}
		it := ui.Untrack(readItem)
		if itemMeta(it).Unavailable() || len(it.Children) > 0 {
			return
		}
		sig, ok := it.Checked.(*ui.Signal[bool])
		if !ok || sig == nil {
			return
		}
		next := !sig.Peek()
		sig.Set(next)
		localSig.Set(next)
		elem.SetChanged()
		invokeItemCallbacks(it.ID, it.OnClick, ui.Untrack(readOnAction))
	})
	elem.OnHover(hoveredSig.Set)
	elem.DimDisabled(false).Disabled(nativeUnavail.Get).Busy(readBusy)

	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		tokens.Get().ConfigureFocusRing(elem, false).FocusRingOffset(1)
	})

	faceMemo := ui.NewMemoFunc(func() toolbarcore.InlineFaceResult[s.Color] {
		tok := tokens.Get()
		it := readItem()
		return toolbarcore.ResolveSwitchFace(uiColorOps(tok), inlineFacePalette(tok), toolbarcore.SwitchFaceInput{
			Subtle:      it.Variant == VariantSubtle,
			Unavailable: visualUnavail.Get(),
			Hovered:     hoveredSig.Get(),
			Pressed:     pressedSig.Get(),
			Chrome:      readChrome(),
			DarkMode:    tok.Mode == theme.AppearanceDark,
		})
	}, nil)

	elem.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := readSize()
		pad, gap := toolbarSizeSpacing(tok, sz)
		face := faceMemo.Get()
		attrs := []s.Attr{
			s.Width(readWidth()),
			s.Height(sz.Height()),
			s.Padding(0, pad),
			s.Gap(gap),
			s.NoShrink(true),
			s.Radius(tok.Radius.Control),
			s.FontSize(readFontSize()),
			s.FontWeight(s.Medium),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(face.Background),
			s.TextColor(face.Text),
		}
		ov := []s.Attr{s.Background(face.Background), s.TextColor(face.Text)}
		if face.ApplyBorder {
			attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(face.Border))
			ov = append(ov, s.BorderColor(face.Border))
		}
		ovAttr := s.Of(ov...)
		attrs = append(attrs, s.Hover(ovAttr), s.Pressed(ovAttr), s.Disabled(ovAttr))
		return s.Of(attrs...)
	}))

	cutout := ui.NewMemo(func() s.Color { return faceMemo.Get().Cutout })
	decorateAccessibility(c, elem, readItem, func() bool { return false })
	renderInlineItemBody(elem, readItem, cutout, readSize, visualUnavail.Get, pressedSig.Get, reduced, tokens)
	return elem
}

func renderCompactSwitchTrack(
	owner ui.Element,
	cutout ui.Reader[s.Color],
	on ui.Reader[bool],
	pressed ui.Reader[bool],
	size theme.ControlSize,
	disabled ui.Reader[bool],
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	trackW, trackH, thumbSz := toolbarcore.SwitchTrackDims(coreSize(size))
	choiceface.SwitchTrack(owner, choiceface.SwitchTrackOptions{
		Width:              trackW,
		Height:             trackH,
		ThumbSize:          thumbSz,
		OnReader:           on,
		PressedReader:      pressed,
		DisabledReader:     disabled,
		ReduceMotionReader: reduced,
		Colors: func(pos float32, dis bool) choiceface.SwitchColors {
			tok := tokens.Get()
			if dis {
				return choiceface.SwitchColors{
					Track: tok.Disabled.Surface,
					Thumb: tok.Disabled.Icon,
					Edge:  tok.Disabled.Border,
				}
			}
			host := paintutil.TokenColor(tok, cutout.Get())
			offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
			offThumb, onThumb := tok.Text.Secondary, tok.Action.OnPrimary
			if tok.Traits.FlatRestingSurfaces {
				offTrack, onTrack = tok.Surface.Canvas, tok.Text.Primary
				offThumb, onThumb = tok.Text.Muted, tok.Surface.Canvas
			}
			rim := tok.Border.Control
			if tok.Traits.StrokeElevation {
				rim = tok.Text.Primary
			}
			var shadow theme.ShadowSpec
			if !tok.Traits.SuppressShadows {
				shadow = tok.Shadow.Subtle
			}
			track := offTrack.Mix(onTrack, pos)
			backdrop := theme.Composite(track, host)
			thumb := offThumb.Mix(onThumb, pos)
			if theme.ContrastRatio(thumb, backdrop) < theme.ContrastNonText {
				thumb = paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
			}
			var glow s.Color
			if !tok.Traits.SuppressShadows {
				glow = tok.Border.Strong.Mix(onTrack, pos)
			}
			return choiceface.SwitchColors{
				Track:       track,
				Thumb:       thumb,
				Edge:        tok.Border.Control.Alpha(1 - pos),
				ThumbRim:    rim,
				ThumbShadow: shadow,
				PressGlow:   glow,
			}
		},
	})
}
