package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type optionContext struct {
	c              *ui.Context
	o              Options
	selection      segmentSelection
	state          *segState
	tokens         ui.Reader[*theme.Tokens]
	tokStamp       *ui.Memo[uint64]
	avail          *overlay.AvailabilityGate
	pressCancelGen *uint64
	focusTracker   *segFocusTracker
	escGuard       *segEscapeGuard
}

// bindPressCheck rejects pointer release activation if a non-primary button
// stole capture, native press state was canceled mid-press (for example when
// an ancestor became disabled before the next frame), the window hid during
// the press, or handled keyboard navigation/activation superseded the held
// press, while permitting programmatic focus shifts on enabled controls and
// immediate keyboard activation after an off-element release.
func bindPressCheck(
	el ui.Element,
	pressCancelGen *uint64,
	avail *overlay.AvailabilityGate,
	onPointer func(ui.PointerEvent),
	onKey func(ui.KeyEvent) bool,
	onPress func(bool),
) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerDown      bool
		primaryDown      bool
		awaitingRelease  bool
		pressGen         uint64
		releasingPointer bool
		releaseOK        bool
		clearGen         uint64
	)
	scheduleClear := func() {
		clearGen++
		gen := clearGen
		c.Post(func() {
			if *alive && clearGen == gen && !awaitingRelease {
				releasingPointer = false
				releaseOK = false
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
			releasingPointer = false
			releaseOK = false
			pointerDown = true
			primaryDown = ev.Button == 0
			if pressCancelGen != nil {
				pressGen = *pressCancelGen
			}
		case ui.PointerCancel:
			clearGen++
			pointerDown = false
			primaryDown = false
			awaitingRelease = false
			releasingPointer = false
			releaseOK = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			canceled := pressCancelGen != nil && *pressCancelGen != pressGen
			releaseOK = pointerDown && primaryDown && !canceled &&
				(!obsMounted || !awaitingRelease) && !avail.Peek().Hidden
			releasingPointer = pointerDown
			pointerDown = false
			primaryDown = false
			scheduleClear()
		}
		if onPointer != nil {
			onPointer(ev)
		}
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		clearGen++
		releasingPointer = false
		releaseOK = false
		if ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) && pressCancelGen != nil {
			*pressCancelGen++
		}
		if onKey != nil {
			return onKey(ev)
		}
		return false
	})
	return func() bool {
		if !releasingPointer {
			return !avail.Peek().Hidden
		}
		ok := releaseOK
		releasingPointer = false
		releaseOK = false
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

func segmentedOptionInk(tok *theme.Tokens, active, disabled bool) s.Color {
	if disabled {
		return tok.Disabled.Text
	}
	if active {
		return tok.Text.Primary
	}
	return tok.Text.Secondary
}

func (ctx *optionContext) feedbackColors(tok *theme.Tokens) (hover, pressed, hoverInk s.Color) {
	if ctx.o.Recessed {
		_, _, hover, pressed, hoverInk = tok.SegmentedRecess()
		return hover, pressed, hoverInk
	}
	return tok.Surface.Hover, tok.Surface.Pressed, tok.Text.Secondary
}

func menuSlotChrome(st *segmentedMeasureStyle, slotW float32) (leadPad, endGap, trigW, trigPadEnd float32) {
	leadPad = segmentedMenuLeadPad(st.iconOnly, st.padding, st.padY)
	endGap = segmentedMenuContentGap
	trigW = segmentedMenuTriggerWidth(st.size)
	trigPadEnd = max(float32(2), st.padding-2)
	if slotW > 0 {
		if slotW < leadPad+endGap+trigW {
			slack := max(float32(0), slotW-trigW)
			endGap = min(endGap, slack)
			leadPad = min(leadPad, max(float32(0), slack-endGap))
		}
		if slotW < trigW {
			trigW = slotW
			trigPadEnd = min(trigPadEnd, max(float32(0), slotW/4))
		}
	}
	return leadPad, endGap, trigW, trigPadEnd
}

type menuFeedbackKind uint8

const (
	menuFeedbackNone menuFeedbackKind = iota
	menuFeedbackHover
	menuFeedbackPressed
)

func attachMenuSlotFeedback(
	slot, radio ui.Element,
	feedback *ui.Signal[menuFeedbackKind],
	ctx *optionContext,
	id string,
	menuOpen *ui.Signal[bool],
	effDisabled ui.Reader[bool],
) (func(ui.PointerEvent), func(bool)) {
	underlay, _ := paintutil.PassiveCanvas(slot, paintutil.UnderlayStyle)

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

	sync := func(forceRepaint bool) {
		kind := feedbackKind()
		if feedback.Peek() != kind {
			feedback.Set(kind)
		} else if !forceRepaint {
			return
		}
		if forceRepaint || ctx.selection.peek() != id {
			if underlay.Valid() {
				underlay.Repaint()
			}
		}
	}

	if underlay.Valid() {
		underlay.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(ctx.tokens.Peek(), p.Theme())
			if p.Disabled() || ctx.selection.peek() == id || r.W <= 0 || r.H <= 0 {
				return
			}
			hover, pressed, _ := ctx.feedbackColors(tok)
			var fill s.Color
			switch feedback.Peek() {
			case menuFeedbackPressed:
				fill = p.Theme().Resolve(pressed)
			case menuFeedbackHover:
				fill = p.Theme().Resolve(hover)
			default:
				return
			}
			p.Fill(r, fill, innerRadiusFor(tok, ctx.o.Size, ctx.o.Round))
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
	var nextFB, prevFB feedbackSnap
	hasPrevFB := false
	readers.Watch(func() bool {
		nextFB = feedbackSnap{
			stamp: ctx.tokStamp.Get(),
			sel:   ctx.selection.read() == id,
			open:  menuOpen.Get(),
			dis:   effDisabled.Get(),
		}
		return hasPrevFB && nextFB == prevFB
	}, func() {
		first := !hasPrevFB
		prevFB = nextFB
		hasPrevFB = true
		if !first {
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
			a := ctx.avail.Get()
			return !writable || a.Disabled || a.Hidden || readOpt().Disabled
		},
		Sample: func() bool {
			a := ctx.avail.Peek()
			if !writable || a.Disabled || a.Hidden || readers.UntrackValue(readOpt).Disabled {
				return true
			}
			return checkPress != nil && !checkPress()
		},
	}

	item := ctx.selection.radio(id, unavailable)
	checkPress = bindPressCheck(item, ctx.pressCancelGen, ctx.avail, nil, nil, nil)

	ownDisabled := func() bool {
		return !writable || readOpt().Disabled
	}
	if writable {
		ui.Watch(ownDisabled, func(off, prevOff bool) {
			if off && !prevOff {
				ctx.focusTracker.onOptionDisabling(id, item, ui.Element{})
			}
		})
	}
	item.Disabled(ownDisabled).DimDisabled(false)
	if writable {
		ui.Watch(ownDisabled, func(off, prevOff bool) {
			if !off && prevOff {
				ctx.focusTracker.onOptionEnabled(id)
			}
		})
	}
	bindOptionMetadata(item, readOpt, ctx.o)

	if writable && ctx.o.OnChange != nil {
		item.OnChange(func() {
			ctx.o.OnChange(ctx.selection.peek())
		})
	}
	bindInsetFocusRing(item, ctx.tokens, ctx.tokStamp)

	item.Style(s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		opt := readOpt()
		st := ctx.state.style()
		minW := readMinWidth()
		isSelected := ctx.selection.read() == id
		optDisabled := !writable || opt.Disabled

		geom := ctx.slotStyle(opt, st, tok, minW)
		textCol := segmentedOptionInk(tok, isSelected, optDisabled)

		var hoverAttr, pressAttr, cursorAttr s.Attr
		if !optDisabled {
			cursorAttr = s.Cursor(s.CursorPointer)
			pressed := tok.Surface.Pressed
			if !isSelected {
				var hover, ink s.Color
				hover, pressed, ink = ctx.feedbackColors(tok)
				hoverAttr = s.Hover(s.Background(hover), s.TextColor(ink))
			}
			pressAttr = s.Pressed(s.Background(pressed), s.TextColor(tok.Text.Primary))
		}

		return s.Of(
			geom,
			s.Padding(0),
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
		segmentedContent(readOpt, ctx.o, ctx.state, true)
	})
	return item
}

func renderSegmentedMenuOption(
	ctx *optionContext,
	id string,
	readOpt func() SegmentOption,
	menuOpen *ui.Signal[bool],
	readMinWidth func() float32,
) (slot ui.Element, radio ui.Element, trigger ui.Element) {
	ctx.escGuard.ensureKeyTracking()
	writable := ctx.selection.set != nil
	ownDisabled := ui.NewMemo(func() bool {
		return !writable || readOpt().Disabled
	})
	effDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || ctx.avail.Get().Disabled
	})

	// Close menu when option/group becomes disabled or window hides.
	// Read rawVer directly so this watcher runs before the RenderMenu watcher
	// below and never remounts an open popup for an option being disabled.
	ui.Watch(func() bool {
		_ = ctx.state.rawVer.Get()
		return menuOpen.Get() && (effDisabled.Get() || ctx.avail.Get().Hidden)
	}, func(closeMenu, _ bool) {
		if closeMenu {
			if ownDisabled.Peek() {
				ctx.focusTracker.armOpenMenuDisable(id, slot)
			}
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
			ctx.escGuard.onMenuClosed()
			justClosed = true
			ctx.c.Post(func() {
				if *alive {
					justClosed = false
				}
			})
		}
	})

	if writable {
		ui.Watch(ownDisabled.Get, func(off, prevOff bool) {
			if off && !prevOff {
				ctx.focusTracker.onOptionDisabling(id, radio, trigger)
			}
		})
	}
	slot = ui.Row().
		Disabled(ownDisabled).
		DimDisabled(false)
	if writable {
		ui.Watch(ownDisabled.Get, func(off, prevOff bool) {
			if !off && prevOff {
				ctx.focusTracker.onOptionEnabled(id)
			}
		})
	}
	slotSize := slot.Size()

	var checkPress func() bool
	var onSlotRadioPointer func(ui.PointerEvent)
	var onSlotRadioPress func(bool)
	var suppressNextRadioOpen bool
	feedback := ui.NewSignal(menuFeedbackNone)
	inkAttr := s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		dis := effDisabled.Get()
		kind := feedback.Get()
		active := ctx.selection.read() == id || menuOpen.Get() || kind == menuFeedbackPressed
		ink := segmentedOptionInk(tok, active, dis)
		if !dis && !active && kind == menuFeedbackHover {
			_, _, ink = ctx.feedbackColors(tok)
		}
		return s.Of(
			s.TextColor(ink),
			s.Disabled(s.TextColor(tok.Disabled.Text)),
		)
	})

	slot.Children(func() {
		unavailable := readers.Pair[bool]{
			Read: func() bool {
				return effDisabled.Get() || ctx.avail.Get().Hidden
			},
			Sample: func() bool {
				if effDisabled.Peek() || ctx.avail.Peek().Hidden {
					return true
				}
				return checkPress != nil && !checkPress()
			},
		}

		radio = ctx.selection.radio(id, unavailable)
		radio.DimDisabled(false)
		bindOptionMetadata(radio, readOpt, ctx.o)

		checkPress = bindPressCheck(radio, ctx.pressCancelGen, ctx.avail, func(ev ui.PointerEvent) {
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
				suppress := suppressNextRadioOpen
				suppressNextRadioOpen = false
				if unavailable.Peek() {
					return
				}
				if ctx.selection.peek() == id {
					if !suppress && !ctx.avail.Peek().Hidden && !menuOpen.Peek() {
						menuOpen.Set(true)
					}
					return
				}
				if menuOpen.Peek() {
					menuOpen.Set(false)
				}
				ctx.selection.set(id)
				radio.SetChanged()
			})
		}
		bindInsetFocusRing(radio, ctx.tokens, ctx.tokStamp)

		radio.Style(s.Dynamic(func() s.Attr {
			tok := ctx.tokens.Get()
			st := ctx.state.style()
			leadPad, endGap, _, _ := menuSlotChrome(st, slotSize.Get().Width)
			innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
			optDis := ownDisabled.Get()
			var cursorAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
			}
			return s.Of(
				s.Grow(1),
				s.Shrink(1),
				s.MinWidth(0),
				s.MinHeight(ctx.o.Size.Height()),
				s.Padding(st.padY, 0),
				s.PaddingStart(leadPad),
				s.PaddingEnd(endGap),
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
			segmentedContent(readOpt, ctx.o, ctx.state, false)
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
		trigger = parts.Trigger
		parts.Trigger.DimDisabled(false)
		bindInsetFocusRing(parts.Trigger, ctx.tokens, ctx.tokStamp)

		parts.Trigger.Style(s.Dynamic(func() s.Attr {
			tok := ctx.tokens.Get()
			st := ctx.state.style()
			innerRadius := innerRadiusFor(tok, ctx.o.Size, ctx.o.Round)
			_, _, trigW, trigPadEnd := menuSlotChrome(st, slotSize.Get().Width)
			optDis := ownDisabled.Get()
			var cursorAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
			}
			clearFill := s.Background(s.Transparent)
			clearBorder := s.BorderColor(s.Transparent)
			scale := s.Scale(1)
			return s.Of(
				s.Width(trigW),
				s.MaxWidth(s.Percent(100)),
				s.Height(ctx.o.Size.Height()),
				s.MinWidth(0),
				s.MinHeight(0),
				s.NoShrink(true),
				s.Padding(0, 0),
				s.PaddingEnd(trigPadEnd),
				clearFill,
				s.BorderWidth(0),
				clearBorder,
				s.Radius(innerRadius),
				scale,
				cursorAttr,
				s.Hover(clearFill, clearBorder),
				s.Pressed(clearFill, clearBorder, scale),
				s.FocusVisible(clearFill, clearBorder),
				s.Disabled(
					clearFill,
					clearBorder,
					scale,
					s.Cursor(s.CursorDefault),
				),
			)
		}), inkAttr)

		ui.Watch(menuOpen.Get, func(open, prev bool) {
			if prev && !open {
				ctx.focusTracker.confirmOpenMenuClosing(id, slot)
			}
		})
		readers.WatchUint64(ctx.state.rawVer.Get, func(_, _ uint64) {
			if fn := ctx.state.renderMenuOf(id); fn != nil {
				fn(parts)
				ui.Watch(menuOpen.Get, func(open, prev bool) {
					if open {
						ctx.escGuard.onMenuOpened()
					} else if prev {
						ctx.focusTracker.finishOpenMenuClosed(id)
					}
				})
			}
		})
		ui.Watch(menuOpen.Get, func(open, prev bool) {
			if prev && !open {
				ctx.focusTracker.finishOpenMenuClosed(id)
			}
		})
	})

	onSlotRadioPointer, onSlotRadioPress = attachMenuSlotFeedback(slot, radio, feedback, ctx, id, menuOpen, effDisabled)

	slot.Style(s.Dynamic(func() s.Attr {
		tok := ctx.tokens.Get()
		opt := readOpt()
		st := ctx.state.style()
		minW := readMinWidth()

		geom := ctx.slotStyle(opt, st, tok, minW)
		return s.Of(
			geom,
			s.Align(s.Stretch),
			s.Gap(0),
			s.Background(s.Transparent),
		)
	}))

	return slot, radio, trigger
}

func (ctx *optionContext) slotStyle(opt SegmentOption, st *segmentedMeasureStyle, tok *theme.Tokens, minWidth float32) s.Attr {
	o := ctx.o
	pinnedWidth := segmentedEffectivePinnedWidth(opt, st)
	radius := innerRadiusFor(tok, o.Size, o.Round)
	var widthAttr s.Attr
	if pinnedWidth > 0 {
		widthAttr = s.Of(s.Width(pinnedWidth), s.MinWidth(0))
	} else {
		widthAttr = s.MinWidth(minWidth)
	}
	var flexAttr s.Attr
	if o.Block && !o.Vertical {
		flexAttr = s.Of(s.Basis(s.Px(0)), s.Grow(1), s.Shrink(1))
	} else {
		flexAttr = s.NoShrink(true)
	}
	return s.Of(
		s.Overflow(s.Clip),
		s.MaxWidth(s.Percent(100)),
		s.MinHeight(o.Size.Height()),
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
	state *segState,
	withPad bool,
) {
	var curIcon *ui.SVG
	hasIcon := false
	iconVer := readers.VersionMemo(func() bool {
		next := readOpt().Icon
		if hasIcon && next == curIcon {
			return false
		}
		curIcon = next
		hasIcon = true
		return true
	})
	getIcon := func() *ui.SVG {
		iconVer.Get()
		return curIcon
	}
	iconSize := o.Size.IconSize()
	padY := segmentedItemPadY(o.Size)
	row := ui.Row().AccessHidden(true).Style(s.Of(
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.Justify(s.Center),
	))
	if withPad {
		row.Style(s.Dynamic(func() s.Attr {
			st := state.style()
			if o.IconOnly {
				return s.Padding(padY)
			}
			return s.Padding(padY, st.padding)
		}))
	}
	row.Children(func() {
		mount.KeyedAny(func() any { return getIcon() }, func(raw any) {
			svg, _ := raw.(*ui.SVG)
			if svg == nil {
				return
			}
			ui.Icon(svg).Style(s.Size(s.Px(iconSize), s.Px(iconSize)), s.NoShrink(true))
		})
		ui.Show(func() bool { return getIcon() == nil || !o.IconOnly }, func() {
			ui.Text(func() string { return readOpt().Label }).Style(s.Dynamic(func() s.Attr {
				st := state.style()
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
