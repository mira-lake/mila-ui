package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type optionContext struct {
	c             *ui.Context
	o             Options
	selection     segmentSelection
	optTable      *ui.Memo[*optionLookup]
	measureStyle  *ui.Memo[*segmentedMeasureStyle]
	layoutPlan    *ui.Memo[*segmentedLayoutPlan]
	tokens        ui.Reader[*theme.Tokens]
	groupDisabled ui.Reader[bool]
}

// bindPressCheck rejects pointer release activation if a non-primary button
// stole capture or native press state was canceled mid-press (for example when
// an ancestor became disabled before the next frame), while permitting
// programmatic focus shifts on enabled controls and immediate keyboard
// activation after an off-element release.
func bindPressCheck(el ui.Element, onPointer func(ui.PointerEvent), onKey func(ui.KeyEvent) bool) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	el.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
		if onPointer != nil {
			onPointer(ev)
		}
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		pointerActive = false
		primaryDown = false
		if onKey != nil {
			return onKey(ev)
		}
		return false
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease)
		primaryDown = false
		awaitingRelease = false
		return ok
	}
}

func bindOptionMetadata(el ui.Element, readOpt func() SegmentOption, o Options) {
	el.Label(func() string { return readOpt().Label })
	el.Description(func() string { return readOpt().Description })
	el.Tooltip(func() string {
		opt := readOpt()
		if o.IconOnly || segmentedPinnedWidth(opt, o.Vertical, o.Block) > 0 {
			return opt.Label
		}
		return ""
	})
}

func useStrokeHover(tok *theme.Tokens) bool {
	return tok.Traits.StrokeElevation
}

func attachOLEDHoverUnderline(host ui.Element, tokens ui.Reader[*theme.Tokens], trackPress bool) func(ui.PointerEvent) {
	var hovered, pressed bool
	underlineCanvas, ok := paintutil.PassiveCanvas(host, passiveOverlayStyle)
	if !ok {
		return nil
	}
	underlineCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !useStrokeHover(tok) || p.Disabled() || (!hovered && !pressed) {
			return
		}
		underline := p.Theme().Resolve(tok.Border.Strong)
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underline, 0)
	})
	host.OnHover(func(in bool) {
		hovered = in
		if useStrokeHover(tokens.Peek()) {
			underlineCanvas.Repaint()
		}
	})
	if !trackPress {
		return nil
	}
	return func(ev ui.PointerEvent) {
		if !useStrokeHover(tokens.Peek()) {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = true
				underlineCanvas.Repaint()
			}
		case ui.PointerRelease, ui.PointerCancel:
			if pressed {
				pressed = false
				underlineCanvas.Repaint()
			}
		}
	}
}

func renderSegmentedPlainOption(
	ctx *optionContext,
	id string,
	readOpt func() SegmentOption,
	readMinWidth func() float32,
) ui.Element {
	writable := ctx.selection.set != nil
	var checkPress func() bool
	unavailable := readers.Pair[bool]{
		Read: func() bool {
			return !writable || ctx.groupDisabled.Get() || readOpt().Disabled
		},
		Sample: func() bool {
			if !writable || ctx.groupDisabled.Peek() || readers.UntrackValue(readOpt).Disabled {
				return true
			}
			return checkPress != nil && !checkPress()
		},
	}

	item := ctx.selection.radio(id, unavailable)
	onUnderlinePointer := attachOLEDHoverUnderline(item, ctx.tokens, true)
	checkPress = bindPressCheck(item, onUnderlinePointer, nil)

	item.Disabled(func() bool {
		return !writable || readOpt().Disabled
	}).DimDisabled(false)
	bindOptionMetadata(item, readOpt, ctx.o)

	if writable && ctx.o.OnChange != nil {
		item.OnChange(func() {
			ctx.o.OnChange(ctx.selection.peek())
		})
	}
	bindInsetFocusRing(item, ctx.tokens)

	padY := segmentedItemPadY(ctx.o.Size)
	item.Style(s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		opt := readOpt()
		st := ctx.measureStyle.Get()
		minW := readMinWidth()
		pinnedW := segmentedPinnedWidth(opt, ctx.o.Vertical, ctx.o.Block)
		innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
		isSelected := ctx.selection.read() == id
		optDisabled := !writable || opt.Disabled

		geom := segmentedSlotStyle(ctx.o.Size, st, innerRadius, minW, pinnedW, ctx.o.Block, ctx.o.Vertical)
		padAttr := s.Padding(padY, st.padding)
		if ctx.o.IconOnly {
			padAttr = s.Padding(padY)
		}

		textCol := tok.Text.Muted
		if isSelected {
			textCol = tok.Text.Primary
		}

		var hoverAttr, pressAttr, cursorAttr s.Attr
		if !optDisabled {
			cursorAttr = s.Cursor(s.CursorPointer)
			if useStrokeHover(tok) {
				hoverAttr = s.Hover(s.TextColor(tok.Text.Primary))
				pressAttr = s.Pressed(s.TextColor(tok.Text.Primary))
			} else {
				if !isSelected {
					hoverAttr = s.Hover(s.Background(tok.Surface.Hover))
				}
				pressAttr = s.Pressed(s.Background(tok.Surface.Pressed), s.TextColor(tok.Text.Primary))
			}
		}

		return s.Of(
			geom,
			padAttr,
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Transparent),
			s.TextColor(textCol),
			s.Checked(s.Background(s.Transparent), s.TextColor(textCol)),
			cursorAttr,
			hoverAttr,
			pressAttr,
			s.Disabled(s.Background(s.Transparent), s.TextColor(textCol)),
		)
	}))

	item.Children(func() {
		segmentedContent(readOpt, ctx.o, ctx.measureStyle)
	})
	return item
}

func renderSegmentedMenuOption(
	ctx *optionContext,
	id string,
	readOpt func() SegmentOption,
	menuOpen *ui.Signal[bool],
	readMinWidth func() float32,
) (slot ui.Element, radio ui.Element) {
	writable := ctx.selection.set != nil
	ownDisabled := ui.NewMemo(func() bool {
		return !writable || readOpt().Disabled
	})
	effDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || ctx.groupDisabled.Get()
	})

	// Close menu when option/group becomes disabled or window hides.
	ui.Watch(func() bool { return menuOpen.Get() && (effDisabled.Get() || ctx.c.WindowHidden().Get()) }, func(closeMenu, _ bool) {
		if closeMenu {
			menuOpen.Set(false)
		}
	})

	// Track whether the menu was open before PointerPress so clicking the
	// already-selected radio body while the menu is open lets outside-press
	// dismiss it without immediately reopening on PointerRelease/OnClick.
	alive := mount.Alive()
	wasMenuOpen := menuOpen.Peek()
	justClosed := false
	ui.Watch(menuOpen.Get, func(cur, prev bool) {
		wasMenuOpen = cur
		if prev && !cur {
			justClosed = true
			ctx.c.Post(func() {
				if *alive {
					justClosed = false
				}
			})
		}
	})

	slot = ui.Row().
		Disabled(ownDisabled).
		DimDisabled(false)

	var checkPress func() bool
	var suppressNextRadioOpen bool

	slot.Children(func() {
		unavailable := readers.Pair[bool]{
			Read: func() bool {
				return effDisabled.Get()
			},
			Sample: func() bool {
				if effDisabled.Peek() {
					return true
				}
				return checkPress != nil && !checkPress()
			},
		}

		radio = ctx.selection.radio(id, unavailable)
		radio.DimDisabled(false)
		bindOptionMetadata(radio, readOpt, ctx.o)

		checkPress = bindPressCheck(radio, func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 && (menuOpen.Peek() || wasMenuOpen || justClosed) {
					suppressNextRadioOpen = true
				}
			case ui.PointerRelease:
				if ev.Button == 0 && suppressNextRadioOpen {
					r := radio.LayoutBounds()
					inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
					if !inBounds {
						suppressNextRadioOpen = false
						return
					}
					ctx.c.Post(func() {
						if *alive {
							suppressNextRadioOpen = false
						}
					})
				}
			case ui.PointerCancel:
				suppressNextRadioOpen = false
			}
		}, func(ui.KeyEvent) bool {
			suppressNextRadioOpen = false
			return false
		})

		if writable {
			if ctx.o.OnChange != nil {
				radio.OnChange(func() {
					ctx.o.OnChange(ctx.selection.peek())
				})
			}
			radio.OnClick(func() {
				if unavailable.Peek() {
					suppressNextRadioOpen = false
					return
				}
				if suppressNextRadioOpen {
					suppressNextRadioOpen = false
					return
				}
				if ctx.selection.peek() == id {
					if !ctx.c.WindowHidden().Peek() && !menuOpen.Peek() {
						menuOpen.Set(true)
					}
					return
				}
				ctx.selection.set(id)
				radio.SetChanged()
			})
		}
		bindInsetFocusRing(radio, ctx.tokens)

		padY := segmentedItemPadY(ctx.o.Size)
		radio.Style(s.Dynamic(func() s.Attr {
			tok := ctx.tokens.Get()
			st := ctx.measureStyle.Get()
			leadPad := segmentedMenuLeadPad(ctx.o.IconOnly, st.padding, padY)
			innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
			optDis := ownDisabled.Get()
			isSelected := ctx.selection.read() == id
			openNow := menuOpen.Get()
			ink := tok.Text.Muted
			if isSelected || (!optDis && openNow) {
				ink = tok.Text.Primary
			}
			var cursorAttr, pressAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
				pressAttr = s.Pressed(s.TextColor(tok.Text.Primary))
			}
			return s.Of(
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(ctx.o.Size.Height()),
				s.Padding(padY, 0),
				s.PaddingStart(leadPad),
				s.PaddingEnd(segmentedMenuContentGap),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(innerRadius),
				s.Font(st.font.family),
				s.FontSize(st.font.size),
				s.FontWeight(segmentedFontWeight),
				s.Background(s.Transparent),
				s.TextColor(ink),
				s.Checked(s.Background(s.Transparent), s.TextColor(ink)),
				cursorAttr,
				pressAttr,
				s.Disabled(s.Background(s.Transparent), s.TextColor(ink)),
			)
		}))

		radio.Children(func() {
			segmentedContent(readOpt, ctx.o, ctx.measureStyle)
		})

		menuLabelFn := func() string {
			opt := readOpt()
			if opt.MenuLabel != "" {
				return opt.MenuLabel
			}
			return opt.Label
		}
		parts := button.MenuButton(menuOpen, menuLabelFn, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     ctx.o.Size,
				IconOnly: true,
			},
			Icon: icons.ChevronDown,
		})
		parts.Trigger.DimDisabled(false)
		bindInsetFocusRing(parts.Trigger, ctx.tokens)

		trigW := segmentedMenuTriggerWidth(ctx.o.Size)
		parts.Trigger.Style(s.Dynamic(func() s.Attr {
			tok := ctx.tokens.Get()
			st := ctx.measureStyle.Get()
			innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
			trigPadEnd := max(float32(2), st.padding-2)
			optDis := ownDisabled.Get()
			isSelected := ctx.selection.read() == id
			openNow := menuOpen.Get()
			ink := tok.Text.Muted
			if isSelected || (!optDis && openNow) {
				ink = tok.Text.Primary
			}
			var cursorAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
			}
			return s.Of(
				s.Width(trigW),
				s.Height(ctx.o.Size.Height()),
				s.MinWidth(0),
				s.MinHeight(0),
				s.NoShrink(true),
				s.Padding(0, 0),
				s.PaddingEnd(trigPadEnd),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(innerRadius),
				s.TextColor(ink),
				cursorAttr,
				s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
				s.FocusVisible(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(ink)),
			)
		}))

		ui.Watch(ctx.optTable.Get, func(options, _ *optionLookup) {
			opt, _, _ := options.lookup(id)
			if opt.RenderMenu != nil {
				opt.RenderMenu(parts)
			}
		})
	})

	attachOLEDHoverUnderline(slot, ctx.tokens, false)

	slot.Style(s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		opt := readOpt()
		st := ctx.measureStyle.Get()
		minW := readMinWidth()
		pinnedW := segmentedPinnedWidth(opt, ctx.o.Vertical, ctx.o.Block)
		innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
		isSelected := ctx.selection.read() == id
		optDis := ownDisabled.Get()

		geom := segmentedSlotStyle(ctx.o.Size, st, innerRadius, minW, pinnedW, ctx.o.Block, ctx.o.Vertical)
		var hoverAttr, pressAttr s.Attr
		if !optDis && !useStrokeHover(tok) {
			if !isSelected {
				hoverAttr = s.Hover(s.Background(tok.Surface.Hover))
			}
			pressAttr = s.Pressed(s.Background(tok.Surface.Pressed))
		}
		return s.Of(
			geom,
			s.Align(s.Stretch),
			s.Gap(0),
			s.Background(s.Transparent),
			hoverAttr,
			pressAttr,
		)
	}))

	return slot, radio
}

func segmentedSlotStyle(
	sz theme.ControlSize,
	st *segmentedMeasureStyle,
	radius, minWidth, pinnedWidth float32,
	block, vertical bool,
) s.Attr {
	var widthAttr s.Attr
	if pinnedWidth > 0 {
		widthAttr = s.Of(s.Width(pinnedWidth), s.MinWidth(0))
	} else {
		widthAttr = s.MinWidth(minWidth)
	}
	var flexAttr s.Attr
	if block && !vertical {
		flexAttr = s.Of(s.Basis(s.Px(0)), s.Grow(1), s.Shrink(1))
	} else {
		flexAttr = s.NoShrink(true)
	}
	return s.Of(
		s.MaxWidth(s.Percent(100)),
		s.MinHeight(sz.Height()),
		s.Radius(radius),
		s.Font(st.font.family),
		s.FontSize(st.font.size),
		s.FontWeight(segmentedFontWeight),
		widthAttr,
		flexAttr,
	)
}

func segmentedContent(
	readOpt func() SegmentOption,
	o Options,
	measureStyle *ui.Memo[*segmentedMeasureStyle],
) {
	iconMemo := ui.NewMemo(func() *ui.SVG { return readOpt().Icon })
	iconSize := o.Size.IconSize()
	ui.Row().
		AccessHidden(true).
		Style(s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).
		Children(func() {
			ui.DynamicOn(iconMemo.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Size(s.Px(iconSize), s.Px(iconSize)), s.NoShrink(true))
			})
			ui.Show(func() bool { return iconMemo.Get() == nil || !o.IconOnly }, func() {
				ui.Text(func() string { return readOpt().Label }).Style(s.Dynamic(func() s.Attr {
					st := measureStyle.Get()
					opt := readOpt()
					clip := segmentedPinnedWidth(opt, o.Vertical, o.Block) > 0
					var clipAttr s.Attr
					if clip {
						clipAttr = s.Of(s.SingleLine(true), s.Ellipsis("…"))
					}
					return s.Of(
						s.Font(st.font.family),
						s.FontSize(st.font.size),
						s.FontWeight(segmentedFontWeight),
						s.MinWidth(0),
						s.Shrink(1),
						s.TextAlign(s.Center),
						clipAttr,
					)
				}))
			})
		})
}
