package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mountToggleGroupItem(
	c *ui.Context,
	key string,
	o ToggleGroupOptions,
	itemsDyn bool,
	itemHeight, iconSize float32,
	tokens ui.Reader[*theme.Tokens],
	reduced, groupDis, rtlReader ui.Reader[bool],
	pace ui.Reader[motion.FramePace],
	lookupEntry, peekEntry func(string) toggleIndexedItem,
) {
	initEntry := peekEntry(key)
	readEntry := func() toggleIndexedItem { return lookupEntry(key) }

	readOn := func() bool {
		return readToggleReader(readEntry().item.On)
	}
	readItemDisabled := func() bool {
		it := readEntry().item
		return it.Disabled || !toggleItemWritable(it.On)
	}
	peekItemDisabled := func() bool {
		it := peekEntry(key).item
		return it.Disabled || !toggleItemWritable(it.On)
	}

	btn := ui.Row().
		BaseStyle(toggleItemBaseStyle).
		Focusable().
		Role(ui.RoleToggleButton).
		Group().
		DimDisabled(false).
		FocusRing(false)

	btn.Checked(readOn)
	btn.Disabled(readItemDisabled)

	if itemsDyn {
		btn.Label(func() string { return readEntry().item.Label }).
			Description(func() string { return readEntry().item.Description })
		if o.IconOnly {
			btn.Tooltip(func() string { return readEntry().item.Label })
		}
	} else {
		btn.Label(initEntry.item.Label).
			Description(initEntry.item.Description)
		if o.IconOnly {
			btn.Tooltip(initEntry.item.Label)
		}
	}

	if !o.IconOnly {
		btn.TooltipTruncated()
	}

	disProbe := paintutil.DisabledProbe(btn)
	var capture func() func() bool
	if itemsDyn {
		capture = func() func() bool {
			start, _ := peekEntry(key).item.On.(*ui.Signal[bool])
			return func() bool { return start != nil && peekEntry(key).item.On == start }
		}
	}
	blocked := mount.GuardTargetRelease(btn, capture)
	btn.OnClick(func() {
		if blocked() || mount.DisabledSync(btn, disProbe) || peekItemDisabled() {
			return
		}
		it := peekEntry(key).item
		sig, ok := it.On.(*ui.Signal[bool])
		if !ok || sig == nil {
			return
		}
		next := !sig.Peek()
		sig.Set(next)
		btn.SetChanged()
		if o.OnChange != nil {
			o.OnChange(it.ID, next)
		}
	})

	var pressedSig *ui.Signal[bool]
	var pointerActive, pointerPressed, keyPressed bool
	syncPressed := func() {
		if pressedSig != nil {
			pressedSig.Set(pointerPressed || keyPressed)
		}
	}
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	paintutil.HoverLayer(btn, 0, func(in bool) {
		hoveredSig.Set(in)
		if !in && pointerPressed {
			pointerPressed = false
			syncPressed()
		}
	}, nil)
	if !o.IconOnly {
		pressedSig = ui.NewSignal(false).OwnedWrite()
		mount.ObservePress(btn, func(down bool) {
			if down {
				keyPressed = true
			} else {
				pointerActive = false
				pointerPressed = false
				keyPressed = false
			}
			syncPressed()
		})
		btn.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					pointerActive = true
					pointerPressed = true
					keyPressed = false
				} else {
					pointerActive = false
					pointerPressed = false
				}
			case ui.PointerMove:
				if !pointerActive || ev.Button != 0 {
					return
				}
				r := btn.LayoutBounds()
				pointerPressed = ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			case ui.PointerRelease, ui.PointerCancel:
				pointerActive = false
				pointerPressed = false
			default:
				return
			}
			syncPressed()
		})
	}
	readPressed := func() bool {
		return pressedSig != nil && pressedSig.Get()
	}
	peekPressed := func() bool {
		return pressedSig != nil && pressedSig.Peek()
	}

	btn.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		it := readEntry().item
		on := readToggleReader(it.On)
		innerRadius := buttonface.Radius(tok, buttonface.Style{Size: o.Size})
		padX, _, fontSize := toggleGroupMetrics(tok, o.Size)
		strokeElevation := toggleGroupStrokeChrome(tok)
		light := tok.Mode == theme.AppearanceLight
		trackBg := tok.Surface.Inset

		activeFill := toggleGroupActiveFill(tok, tok.Native)
		ink := tok.Text.Muted
		if on {
			ink = tok.Text.Primary
			if light && !tok.HighContrast && toggleGroupActiveInkFits(tok, activeFill, !o.IconOnly) {
				ink = tok.Action.InlineHover
			}
		}

		var hoverAttr, focusVisAttr s.Attr
		if !on {
			highlightInk := tok.Text.Primary
			if strokeElevation {
				highlightInk = tok.Text.Secondary
				hoverAttr = s.Hover(s.TextColor(highlightInk))
			} else if light {
				hoverBg := tok.Surface.Canvas
				if hoverBg == trackBg {
					hoverBg = tok.Surface.Raised
				}
				hoverAttr = s.Hover(s.Background(hoverBg), s.TextColor(highlightInk))
			} else {
				hoverAttr = s.Hover(s.Background(tok.Action.GhostHover), s.TextColor(highlightInk))
			}
			focusVisAttr = s.FocusVisible(s.TextColor(highlightInk))
		} else {
			hoverAttr = s.Hover(s.Background(s.Transparent))
		}

		sizeAttr := s.Of(s.MinWidth(itemHeight), s.Height(itemHeight), s.Padding(0, padX))
		if o.IconOnly && it.Icon != nil {
			sizeAttr = s.Of(s.Width(itemHeight), s.Height(itemHeight), s.Padding(0), s.NoShrink(true))
		}

		return s.Of(
			sizeAttr,
			s.Radius(innerRadius),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Shadow(s.BoxShadow{}),
			s.FontSize(fontSize),
			s.FontWeight(s.Medium),
			s.TextColor(ink),
			s.Cursor(s.CursorPointer),
			hoverAttr,
			focusVisAttr,
			s.Disabled(
				s.Background(s.Transparent),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			),
		)
	}))

	gate := overlay.TrackAvailability(btn, nil, nil)
	faceMotion := &toggleFaceMotion{}

	computeTarget := func(tok *theme.Tokens, gDis bool) toggleFaceTarget {
		entry := readEntry()
		rtl := rtlReader.Get()
		on := readToggleReader(entry.item.On)
		prevOn := readToggleReader(entry.prevOn)
		nextOn := readToggleReader(entry.nextOn)
		return toggleFaceTarget{
			prevID:      entry.prevID,
			nextID:      entry.nextID,
			on:          on,
			prevOn:      prevOn,
			nextOn:      nextOn,
			overlapNext: nextOn && (gDis || entry.nextOk),
			rtl:         rtl,
			radius:      buttonface.Radius(tok, buttonface.Style{Size: o.Size}),
		}
	}

	var fill, ringOverlay ui.Element
	btn.Children(func() {
		fill = ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		paintutil.RepaintOnWindowState(fill)

		fill.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			native := p.Theme()
			if native == nil {
				native = tok.Native
			}
			tgt := faceMotion.next
			tgt.radius = buttonface.Radius(tok, buttonface.Style{Size: o.Size})
			itemDis := p.Disabled() || peekItemDisabled() || groupDis.Peek()
			settle := reduced.Peek() || !gate.Peek().InView || itemDis || faceMotion.needSettle
			faceMotion.needSettle = false
			now := p.Now()
			faceMotion.sync(now, tgt, settle)
			moving := faceMotion.advance(now)
			if faceMotion.curOpacity > .001 {
				box, radii := faceMotion.geometry(r)
				joinLeft := faceMotion.target.on && ((faceMotion.target.prevOn && !faceMotion.target.rtl) || (faceMotion.target.nextOn && faceMotion.target.rtl))
				joinRight := faceMotion.target.on && ((faceMotion.target.nextOn && !faceMotion.target.rtl) || (faceMotion.target.prevOn && faceMotion.target.rtl))

				strokeElevation := toggleGroupStrokeChrome(tok)
				trackBg := paintutil.Color(native, tok.Surface.Inset)
				if p.Disabled() && groupDis.Peek() {
					trackBg = paintutil.Color(native, tok.Disabled.Surface)
				}
				activeFill := toggleGroupActiveFill(tok, native)
				activeEdge := paintutil.Color(native, tok.Selection.Border)
				if strokeElevation {
					activeEdge = paintutil.Color(native, tok.Text.Primary)
				}
				if p.Disabled() {
					activeFill, activeEdge = paintutil.Color(native, tok.Disabled.Border), paintutil.Color(native, tok.Disabled.Border)
					if strokeElevation {
						activeFill, activeEdge = paintutil.Color(native, tok.Disabled.Surface), paintutil.Color(native, tok.Disabled.Icon)
					}
				}
				paintToggleCapsule(p, box, radii, trackBg, activeFill, activeEdge, faceMotion.curOpacity, joinLeft, joinRight)
				if !o.IconOnly && !itemDis && faceMotion.target.on {
					hov := hoveredSig.Peek()
					prs := peekPressed()
					if hov || prs {
						feedbackFill := toggleGroupActiveInteractionFill(tok, native, activeFill, hov, prs)
						paintToggleActiveFeedback(p, r, box, radii, trackBg, feedbackFill, faceMotion.curOpacity, joinLeft, joinRight)
					}
				}
			}
			if moving && !itemDis && paintutil.PaintActive(c, r, p.Visible()) {
				motion.RequestFrame(p, pace.Peek())
			}
		})

		content := ui.Row().Style(s.MinWidth(0), s.Shrink(1),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, contentGap, _ := toggleGroupMetrics(tok, o.Size)
				it := readEntry().item
				var pressAttr s.Attr
				if !reduced.Get() && !readItemDisabled() && !groupDis.Get() {
					pressScale := float32(.965)
					if o.IconOnly && it.Icon != nil {
						pressScale = .93
					}
					pressAttr = s.GroupPressed(s.Scale(pressScale))
				}
				return s.Of(
					s.ZIndex(1),
					s.Gap(contentGap),
					s.Align(s.Center),
					s.Justify(s.Center),
					pressAttr,
				)
			}),
		).AccessHidden(true)

		content.Children(func() {
			if itemsDyn {
				ui.Icon(func() *ui.SVG { return readEntry().item.Icon }).
					Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).
					AccessHidden(true).
					Hidden(func() bool { return readEntry().item.Icon == nil })
				ui.Text(func() string { return readEntry().item.Label }).
					Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).
					AccessHidden(true).
					Hidden(func() bool { return o.IconOnly && readEntry().item.Icon != nil })
			} else {
				if initEntry.item.Icon != nil {
					ui.Icon(initEntry.item.Icon).
						Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).
						AccessHidden(true)
				}
				if !o.IconOnly || initEntry.item.Icon == nil {
					ui.Text(initEntry.item.Label).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).AccessHidden(true)
				}
			}
		})

		ringOverlay = ui.Box().
			Style(toggleRingOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		ringOverlay.Draw(func(p *ui.Painter, r ui.Rect) {
			if p.Disabled() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			tgt := faceMotion.next
			on := tgt.on
			focusVisible := ui.Untrack(btn.FocusVisible)
			oledHoverBorder := toggleGroupStrokeChrome(tok) && !on && hoveredSig.Peek()
			if !oledHoverBorder && !focusVisible {
				return
			}
			innerRadius := buttonface.Radius(tok, buttonface.Style{Size: o.Size})
			if oledHoverBorder {
				p.Border(r, tok.Action.GhostBorderHover, theme.BorderWidthBase, innerRadius)
			}
			if !focusVisible {
				return
			}
			joinedRun := on && (tgt.prevOn || tgt.nextOn)
			native := p.Theme()
			if native == nil {
				native = tok.Native
			}
			activeFill := toggleGroupActiveFill(tok, native)
			focusBackdrop := activeFill
			if !o.IconOnly && on {
				hov := hoveredSig.Peek()
				prs := peekPressed()
				if hov || prs {
					focusBackdrop = toggleGroupActiveInteractionFill(tok, native, activeFill, hov, prs)
				}
			}
			focusColor := paintutil.Color(native, tok.Focus.Ring)
			textPrimary := paintutil.Color(native, tok.Text.Primary)
			if on && theme.ContrastRatio(focusColor, focusBackdrop) < theme.ContrastNonText &&
				theme.ContrastRatio(textPrimary, focusBackdrop) >= theme.ContrastNonText {
				focusColor = textPrimary
			}
			focusWidth := tok.Focus.Width
			if focusWidth <= 0 {
				focusWidth = theme.BorderWidthStrong
			}
			if joinedRun && !toggleGroupStrokeChrome(tok) {
				barW := max(float32(12), min(r.W-12, 24))
				p.Fill(ui.Rect{
					X: r.X + (r.W-barW)/2,
					Y: r.Y + r.H - 3.5,
					W: barW,
					H: focusWidth,
				}, focusColor, 1)
				return
			}
			const inset = theme.SpaceHairline
			p.Border(ui.Rect{
				X: r.X + inset,
				Y: r.Y + inset,
				W: max(float32(0), r.W-2*inset),
				H: max(float32(0), r.H-2*inset),
			}, focusColor, focusWidth, theme.NestedRadius(innerRadius, inset))
		})
	})

	type itemWatchState struct {
		tokStamp uint64
		tgt      toggleFaceTarget
		reduced  bool
		inView   bool
		hovered  bool
		pressed  bool
		focusVis bool
		disabled bool
		groupDis bool
	}
	readers.WatchAny(func() any {
		tok := tokens.Get()
		gDis := groupDis.Get()
		return itemWatchState{
			tokStamp: paintutil.TokenStamp(tok),
			tgt:      computeTarget(tok, gDis),
			reduced:  reduced.Get(),
			inView:   gate.Get().InView,
			hovered:  hoveredSig.Get(),
			pressed:  readPressed(),
			focusVis: btn.FocusVisible(),
			disabled: readItemDisabled() || gDis,
			groupDis: gDis,
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(itemWatchState)
		faceMotion.next = next.tgt
		prev, hasPrev := prevRaw.(itemWatchState)
		if !hasPrev {
			return
		}
		if !next.inView || next.disabled || next.groupDis {
			faceMotion.needSettle = true
			faceMotion.moving = false
		}
		inViewNeedsRepaint := next.inView != prev.inView && (faceMotion.moving || faceMotion.needSettle || (faceMotion.inited && next.tgt != faceMotion.target))
		activeFeedbackChanged := !o.IconOnly && (next.hovered != prev.hovered || next.pressed != prev.pressed) && (next.tgt.on || prev.tgt.on)
		if fill.Valid() && (next.tokStamp != prev.tokStamp || next.tgt != prev.tgt || next.reduced != prev.reduced || inViewNeedsRepaint || next.disabled != prev.disabled || next.groupDis != prev.groupDis || activeFeedbackChanged) {
			fill.Repaint()
		}
		if ringOverlay.Valid() && (next.tokStamp != prev.tokStamp || next.hovered != prev.hovered || (next.pressed != prev.pressed && (next.focusVis || prev.focusVis)) || next.focusVis != prev.focusVis || next.tgt != prev.tgt || next.disabled != prev.disabled) {
			ringOverlay.Repaint()
		}
	})
}
