package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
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

	checkClick := bindClickFocusCheck(btn)
	btn.OnClick(func() {
		if groupDis.Peek() || peekItemDisabled() || !checkClick() {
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

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	paintutil.HoverLayer(btn, 0, hoveredSig.Set, nil)

	btn.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		it := readEntry().item
		on := readToggleReader(it.On)
		innerRadius := buttonface.Radius(tok, buttonface.Style{Size: o.Size})
		padX, _, fontSize := toggleGroupMetrics(tok, o.Size)
		strokeElevation := tok.Traits.StrokeElevation
		light := tok.Mode == theme.AppearanceLight
		trackBg := tok.Surface.Inset

		activeFill := toggleGroupActiveFill(tok, tok.Native)
		ink := tok.Text.Muted
		if on {
			ink = tok.Text.Primary
			if light && !tok.HighContrast && theme.ContrastRatio(paintutil.Color(tok.Native, tok.Action.InlineHover), activeFill) >= theme.ContrastNormalText {
				ink = tok.Action.InlineHover
			}
		}

		var hoverAttr, focusVisAttr s.Attr
		if !on {
			if strokeElevation {
				hoverAttr = s.Hover(s.TextColor(tok.Text.Primary))
			} else if light {
				hoverBg := tok.Surface.Canvas
				if hoverBg == trackBg {
					hoverBg = tok.Surface.Raised
				}
				hoverAttr = s.Hover(s.Background(hoverBg), s.TextColor(tok.Text.Primary))
			} else {
				hoverAttr = s.Hover(s.Background(tok.Action.GhostHover), s.TextColor(tok.Text.Primary))
			}
			focusVisAttr = s.FocusVisible(s.TextColor(tok.Text.Primary))
		} else {
			hoverAttr = s.Hover(s.Background(s.Transparent))
		}

		sizeAttr := s.Of(s.MinWidth(itemHeight), s.Height(itemHeight), s.Padding(0, padX))
		if o.IconOnly && it.Icon != nil {
			sizeAttr = s.Of(s.Width(itemHeight), s.Height(itemHeight), s.Padding(0))
		}

		return s.Of(
			sizeAttr,
			s.NoShrink(true),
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

	inView := btn.InView(ui.InViewOptions{})
	faceMotion := &toggleFaceMotion{}

	computeTarget := func(trackDeps bool) toggleFaceTarget {
		var entry toggleIndexedItem
		var tok *theme.Tokens
		var rtl, gDis, on, prevOn, nextOn bool
		if trackDeps {
			entry = readEntry()
			tok = tokens.Get()
			rtl = rtlReader.Get()
			gDis = groupDis.Get()
			on = readToggleReader(entry.item.On)
			prevOn = readToggleReader(entry.prevOn)
			nextOn = readToggleReader(entry.nextOn)
		} else {
			entry = peekEntry(key)
			tok = tokens.Peek()
			rtl = rtlReader.Peek()
			gDis = groupDis.Peek()
			on = peekToggleReader(entry.item.On)
			prevOn = peekToggleReader(entry.prevOn)
			nextOn = peekToggleReader(entry.nextOn)
		}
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

	faceMotion.next = computeTarget(false)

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
			settle := reduced.Peek() || !inView.Peek() || itemDis || faceMotion.needSettle
			faceMotion.needSettle = false
			now := p.Now()
			faceMotion.sync(now, tgt, settle)
			moving := faceMotion.advance(now)
			if faceMotion.curOpacity > .001 {
				box, radii := faceMotion.geometry(r)
				joinLeft := faceMotion.target.on && ((faceMotion.target.prevOn && !faceMotion.target.rtl) || (faceMotion.target.nextOn && faceMotion.target.rtl))
				joinRight := faceMotion.target.on && ((faceMotion.target.nextOn && !faceMotion.target.rtl) || (faceMotion.target.prevOn && faceMotion.target.rtl))

				strokeElevation := tok.Traits.StrokeElevation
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
			}
			if moving && !itemDis && paintutil.PaintActive(c, r, p.Visible()) {
				motion.RequestFrame(p, pace.Peek())
			}
		})

		content := ui.Row().Style(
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
					Style(s.SingleLine(true)).
					AccessHidden(true).
					Hidden(func() bool { return o.IconOnly && readEntry().item.Icon != nil })
			} else {
				if initEntry.item.Icon != nil {
					ui.Icon(initEntry.item.Icon).
						Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).
						AccessHidden(true)
				}
				if !o.IconOnly || initEntry.item.Icon == nil {
					ui.Text(initEntry.item.Label).Style(s.SingleLine(true)).AccessHidden(true)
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
			oledHoverBorder := tok.Traits.StrokeElevation && !on && hoveredSig.Peek()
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
			focusColor := paintutil.Color(native, tok.Focus.Ring)
			textPrimary := paintutil.Color(native, tok.Text.Primary)
			if on && !tok.Traits.StrokeElevation && theme.ContrastRatio(focusColor, activeFill) < theme.ContrastNonText &&
				theme.ContrastRatio(textPrimary, activeFill) >= theme.ContrastNonText {
				focusColor = textPrimary
			}
			focusWidth := tok.Focus.Width
			if focusWidth <= 0 {
				focusWidth = theme.BorderWidthStrong
			}
			if joinedRun && !tok.Traits.StrokeElevation {
				barW := max(float32(12), min(r.W-12, 24))
				p.Fill(ui.Rect{
					X: r.X + (r.W-barW)/2,
					Y: r.Y + r.H - 3.5,
					W: barW,
					H: focusWidth,
				}, focusColor, 1)
				return
			}
			ringRadius := theme.NestedRadius(innerRadius, 1)
			p.Border(ui.Rect{
				X: r.X + 1.5,
				Y: r.Y + 1.5,
				W: max(float32(0), r.W-3),
				H: max(float32(0), r.H-3),
			}, focusColor, focusWidth, ringRadius)
		})
	})

	type itemWatchState struct {
		tokStamp   uint64
		tgt        toggleFaceTarget
		reduced    bool
		inView     bool
		hovered    bool
		focusVis   bool
		disabled   bool
		groupDis   bool
		strokeElev bool
	}
	var (
		cur, prev itemWatchState
		inited    bool
		watchInit bool
		rev       uint64
	)
	readers.WatchUint64(func() uint64 {
		tok := tokens.Get()
		gDis := groupDis.Get()
		next := itemWatchState{
			tokStamp:   paintutil.TokenStamp(tok),
			tgt:        computeTarget(true),
			reduced:    reduced.Get(),
			inView:     inView.Get(),
			hovered:    hoveredSig.Get(),
			focusVis:   btn.FocusVisible(),
			disabled:   readItemDisabled() || gDis,
			groupDis:   gDis,
			strokeElev: tok.Traits.StrokeElevation,
		}
		if !inited || next != cur {
			inited = true
			cur = next
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		next := cur
		faceMotion.next = next.tgt
		if !watchInit {
			watchInit = true
			prev = next
			return
		}
		if !next.inView || next.disabled || next.groupDis {
			faceMotion.needSettle = true
			faceMotion.moving = false
		}
		inViewNeedsRepaint := next.inView != prev.inView && (faceMotion.moving || faceMotion.needSettle || (faceMotion.inited && next.tgt != faceMotion.target))
		if fill.Valid() && (next.tokStamp != prev.tokStamp || next.tgt != prev.tgt || next.reduced != prev.reduced || inViewNeedsRepaint || next.disabled != prev.disabled || next.groupDis != prev.groupDis || next.strokeElev != prev.strokeElev) {
			fill.Repaint()
		}
		if ringOverlay.Valid() && (next.tokStamp != prev.tokStamp || next.hovered != prev.hovered || next.focusVis != prev.focusVis || next.tgt != prev.tgt || next.disabled != prev.disabled || next.strokeElev != prev.strokeElev) {
			ringOverlay.Repaint()
		}
		prev = next
	})
}
