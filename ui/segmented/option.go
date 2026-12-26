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
	optTable      ui.Reader[*optionLookup]
	measureStyle  ui.Reader[*segmentedMeasureStyle]
	layoutPlan    ui.Reader[*segmentedLayoutPlan]
	tokens        ui.Reader[*theme.Tokens]
	dir           ui.Reader[ui.Direction]
	groupDisabled ui.Reader[bool]
}

// bindPressCheck rejects pointer release activation if a non-primary button
// stole capture or native press state was canceled mid-press (for example when
// an ancestor became disabled before the next frame), while permitting
// programmatic focus shifts on enabled controls and immediate keyboard
// activation after an off-element release.
func bindPressCheck(el ui.Element, onPointer func(ui.PointerEvent), onKey func(ui.KeyEvent) bool, onPress func(bool)) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		clearGen        uint64
	)
	scheduleClear := func() {
		clearGen++
		gen := clearGen
		c.Post(func() {
			if *alive && clearGen == gen && !awaitingRelease {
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
		if onPress != nil {
			onPress(down)
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearGen++
			pointerActive = true
			primaryDown = ev.Button == 0
		case ui.PointerCancel:
			clearGen++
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
		clearGen++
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

func segmentedOptionInk(tok *theme.Tokens, active, disabled bool) s.Color {
	if disabled {
		return tok.Disabled.Text
	}
	if active {
		return tok.Text.Primary
	}
	return tok.Text.Secondary
}

func attachOLEDHoverUnderline(
	host ui.Element,
	tokens ui.Reader[*theme.Tokens],
	dir ui.Reader[ui.Direction],
	startInset, endInset float32,
) func(ui.PointerEvent) {
	var hovered, pointerActive, pressed bool
	underlineCanvas, ok := paintutil.PassiveCanvas(host, passiveOverlayStyle)
	if !ok {
		return nil
	}
	showing := func() bool {
		if pointerActive {
			return pressed
		}
		return hovered
	}
	repaintIfChanged := func(was bool) {
		if showing() != was && useStrokeHover(tokens.Peek()) && underlineCanvas.Valid() {
			underlineCanvas.Repaint()
		}
	}
	underlineCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !useStrokeHover(tok) || p.Disabled() || !showing() {
			return
		}
		left, right := startInset, endInset
		if dir != nil && dir.Peek() == ui.RightToLeft {
			left, right = endInset, startInset
		}
		underline := p.Theme().Resolve(tok.Border.Strong)
		p.Fill(ui.Rect{X: r.X + left, Y: r.Y + r.H - 3, W: max(0, r.W-left-right), H: 1}, underline, 0)
	})
	host.OnHover(func(in bool) {
		was := showing()
		hovered = in
		if !in {
			pointerActive = false
			pressed = false
		}
		repaintIfChanged(was)
	})
	return func(ev ui.PointerEvent) {
		was := showing()
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = ev.Button == 0
			pressed = pointerActive
		case ui.PointerMove:
			if !pointerActive || ev.Button != 0 {
				return
			}
			r := host.LayoutBounds()
			pressed = ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
		case ui.PointerRelease, ui.PointerCancel:
			pointerActive = false
			pressed = false
		default:
			return
		}
		repaintIfChanged(was)
	}
}

type menuFeedbackKind uint8

const (
	menuFeedbackNone menuFeedbackKind = iota
	menuFeedbackHover
	menuFeedbackPressed
)

func attachMenuSlotFeedback(
	slot, radio ui.Element,
	activeInk *ui.Signal[bool],
	ctx *optionContext,
	id string,
	menuOpen *ui.Signal[bool],
	effDisabled ui.Reader[bool],
) (func(ui.PointerEvent), func(bool)) {
	underlay, _ := paintutil.PassiveCanvas(slot, paintutil.UnderlayStyle)
	underline, _ := paintutil.PassiveCanvas(slot, passiveOverlayStyle)

	var hovered, pointerActive, pressed, keyPressed bool

	feedbackKind := func() menuFeedbackKind {
		if effDisabled.Peek() {
			return menuFeedbackNone
		}
		if menuOpen.Peek() {
			return menuFeedbackPressed
		}
		if pointerActive {
			if pressed {
				return menuFeedbackPressed
			}
			return menuFeedbackNone
		}
		if keyPressed {
			return menuFeedbackPressed
		}
		if hovered {
			return menuFeedbackHover
		}
		return menuFeedbackNone
	}

	var lastKind menuFeedbackKind
	sync := func(forceRepaint bool) {
		tok := ctx.tokens.Peek()
		kind := feedbackKind()
		stroke := useStrokeHover(tok)
		bright := kind == menuFeedbackPressed || (kind == menuFeedbackHover && stroke)
		if activeInk.Peek() != bright {
			activeInk.Set(bright)
		}
		changed := kind != lastKind
		lastKind = kind
		if !changed && !forceRepaint {
			return
		}
		if forceRepaint {
			if underlay.Valid() {
				underlay.Repaint()
			}
			if underline.Valid() {
				underline.Repaint()
			}
			return
		}
		if stroke {
			if underline.Valid() {
				underline.Repaint()
			}
		} else if ctx.selection.peek() != id && underlay.Valid() {
			underlay.Repaint()
		}
	}

	if underlay.Valid() {
		underlay.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(ctx.tokens.Peek(), p.Theme())
			if p.Disabled() || useStrokeHover(tok) || ctx.selection.peek() == id || r.W <= 0 || r.H <= 0 {
				return
			}
			var fill s.Color
			switch feedbackKind() {
			case menuFeedbackPressed:
				fill = p.Theme().Resolve(tok.Surface.Pressed)
			case menuFeedbackHover:
				fill = p.Theme().Resolve(tok.Surface.Hover)
			default:
				return
			}
			p.Fill(r, fill, innerRadiusFor(tok, ctx.o.Size, ctx.o.Round))
		})
	}

	if underline.Valid() {
		underline.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(ctx.tokens.Peek(), p.Theme())
			if p.Disabled() || !useStrokeHover(tok) || r.W <= 0 || r.H <= 0 || feedbackKind() == menuFeedbackNone {
				return
			}
			underlineCol := p.Theme().Resolve(tok.Border.Strong)
			p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underlineCol, 0)
		})
	}

	slot.OnHover(func(in bool) {
		hovered = in
		if !in {
			pointerActive = false
			pressed = false
		}
		sync(false)
	})

	type feedbackSnap struct {
		stamp uint64
		sel   bool
		open  bool
		dis   bool
	}
	readers.WatchAny(func() any {
		return feedbackSnap{
			stamp: paintutil.TokenStamp(ctx.tokens.Get()),
			sel:   ctx.selection.read() == id,
			open:  menuOpen.Get(),
			dis:   effDisabled.Get(),
		}
	}, func(_, prev any) {
		if prev != nil {
			if effDisabled.Peek() {
				pointerActive = false
				pressed = false
				keyPressed = false
			}
			sync(true)
		}
	})

	onPointer := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = ev.Button == 0
			pressed = pointerActive
			keyPressed = false
		case ui.PointerMove:
			if !pointerActive || ev.Button != 0 {
				return
			}
			r := radio.LayoutBounds()
			pressed = ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
		case ui.PointerRelease, ui.PointerCancel:
			pointerActive = false
			pressed = false
			if ev.Kind == ui.PointerCancel {
				keyPressed = false
			}
		default:
			return
		}
		sync(false)
	}

	onPress := func(down bool) {
		if !down {
			keyPressed = false
		} else if !pointerActive && !effDisabled.Peek() {
			keyPressed = true
		}
		sync(false)
	}

	return onPointer, onPress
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
	onUnderlinePointer := attachOLEDHoverUnderline(item, ctx.tokens, ctx.dir, 8, 8)
	checkPress = bindPressCheck(item, onUnderlinePointer, nil, nil)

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

		textCol := segmentedOptionInk(tok, isSelected, optDisabled)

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
			s.Checked(s.Background(s.Transparent)),
			cursorAttr,
			hoverAttr,
			pressAttr,
			s.Disabled(
				s.Background(s.Transparent),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			),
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
	var onSlotRadioPointer func(ui.PointerEvent)
	var onSlotRadioPress func(bool)
	var suppressNextRadioOpen bool
	activeInk := ui.NewSignal(false)
	inkAttr := s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		dis := effDisabled.Get()
		bright := !dis && (ctx.selection.read() == id || menuOpen.Get() || activeInk.Get())
		return s.Of(
			s.TextColor(segmentedOptionInk(tok, bright, dis)),
			s.Disabled(s.TextColor(tok.Disabled.Text)),
		)
	})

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
			if onSlotRadioPointer != nil {
				onSlotRadioPointer(ev)
			}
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
		}, func(down bool) {
			if onSlotRadioPress != nil {
				onSlotRadioPress(down)
			}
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
			var cursorAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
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
				s.Checked(s.Background(s.Transparent)),
				cursorAttr,
				s.Disabled(
					s.Background(s.Transparent),
					s.Cursor(s.CursorDefault),
				),
			)
		}), inkAttr)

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
				s.Scale(1),
				cursorAttr,
				s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Scale(1)),
				s.FocusVisible(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.Scale(1),
					s.Cursor(s.CursorDefault),
				),
			)
		}), inkAttr)

		readers.WatchFunc(ctx.optTable.Get, func(options, _ *optionLookup) {
			opt, _, _ := options.lookup(id)
			if opt.RenderMenu != nil {
				opt.RenderMenu(parts)
			}
		}, func(a, b *optionLookup) bool { return a == b })
	})

	onSlotRadioPointer, onSlotRadioPress = attachMenuSlotFeedback(slot, radio, activeInk, ctx, id, menuOpen, effDisabled)

	slot.Style(s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		opt := readOpt()
		st := ctx.measureStyle.Get()
		minW := readMinWidth()
		pinnedW := segmentedPinnedWidth(opt, ctx.o.Vertical, ctx.o.Block)
		innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)

		geom := segmentedSlotStyle(ctx.o.Size, st, innerRadius, minW, pinnedW, ctx.o.Block, ctx.o.Vertical)
		return s.Of(
			geom,
			s.Align(s.Stretch),
			s.Gap(0),
			s.Background(s.Transparent),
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
	measureStyle ui.Reader[*segmentedMeasureStyle],
) {
	iconMemo := readers.MemoFunc(func() *ui.SVG { return readOpt().Icon }, func(a, b *ui.SVG) bool { return a == b })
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
			mount.KeyedAny(func() any { return iconMemo.Get() }, func(raw any) {
				svg, _ := raw.(*ui.SVG)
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
