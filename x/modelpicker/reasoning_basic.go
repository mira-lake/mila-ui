package modelpicker

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BasicSliderOptions configures the neutral discrete reasoning effort
// bar used by models without a custom level renderer. Disable the slider by
// chaining Disabled on the returned element or an ancestor; reduced motion
// follows theme.WithReducedMotion.
type BasicSliderOptions struct {
	// Label supplies the accessible name for the discrete reasoning slider control.
	Label prop.Text
	// DefaultID optionally marks the default stop below its label when a
	// different stop is selected. It never changes the selection.
	DefaultID prop.Text
	// OnChange runs with the newly selected stop ID after user interaction.
	OnChange func(id string)
}

var (
	// Use a bounded ease-out duration rather than a velocity-carrying spring so
	// fast flick-and-release drags snap smoothly without flinging the handle
	// outside the track bounds.
	basicReasoningGlideAnim  = ui.Animation{Duration: theme.DurationNormal}
	basicReasoningHandleAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.28}}
)

type basicReasoningPaintScratch struct {
	ticks []slidercore.ReasoningTick
}

// BasicSlider selects one discrete reasoning effort stop from levels
// using RoleSlider input, keyboard navigation (ArrowLeft/ArrowRight/Home/End),
// and accessibility semantics. It renders a neutral rounded track, a flush
// tonal progress fill, circular tick dots at each stop, and a vertical pill
// handle. When maxed out at the final stop of a multi-stop scale, a neutral
// monochrome pixel field runs an accelerating directional pulse stream inside
// the filled track. When levels is statically empty it renders nothing and
// returns a zero ui.Element; dynamic catalogs hide cleanly when empty.
func BasicSlider[V ui.ListValue[Level]](selected *ui.Signal[string], levels V, o BasicSliderOptions) ui.Element {
	return mountBasicSlider(selected, readers.ListOf[Level](levels), o)
}

func mountBasicSlider(selected *ui.Signal[string], source readers.List[Level], o BasicSliderOptions) ui.Element {
	c := ui.Current()
	readLevels := reasoningLevels(source)
	levelsDyn, initLevels := source.Live != nil, readers.UntrackValue(readLevels)
	if !levelsDyn && len(initLevels) == 0 {
		return ui.Element{}
	}

	selSig := selected
	if selSig == nil {
		selSig = ui.NewSignal("").OwnedWrite()
	}
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(BarGap),
	)
	if levelsDyn {
		root.Hidden(func() bool { return len(readLevels()) == 0 })
	}
	rootDisReader := sliderface.ObserveLayoutDisabled(root)

	var control ui.Element
	paintScratch := &basicReasoningPaintScratch{}
	pixels := &basicReasoningPixelField{}

	var (
		dragFracActive bool
		dragRawFrac    float32
		hoverOver      bool
		hoverX, hoverY float32
	)

	root.Children(func() {
		initSel := selSig.Peek()
		initIdx := findReasoningIndex(initLevels, initSel)
		initFrac := slidercore.ReasoningSelectionFraction(initIdx, len(initLevels))
		paintCount := len(initLevels)
		paintHasSel := initIdx >= 0
		paintAtMax := paintHasSel && len(initLevels) > 1 && initIdx == len(initLevels)-1

		fracAnim := ui.NewAnimated(initFrac, basicReasoningGlideAnim)
		handleAnim := ui.NewAnimated(slidercore.BasicReasoningHandleRest, basicReasoningHandleAnim)

		var (
			e            ui.Element
			baseTokens   ui.Reader[*theme.Tokens]
			tokens       ui.Reader[*theme.Tokens]
			disReader    ui.Reader[bool]
			availability *overlay.AvailabilityGate
			isDisabled   func() bool
			rtlReader    ui.Reader[bool]
			draggingSig  *ui.Signal[bool]
			selectID     func(string)
		)

		e, baseTokens, tokens, disReader, availability, isDisabled, rtlReader, draggingSig, selectID = mountReasoningTrack(
			c, selSig, readLevels, levelsDyn,
			o.Label, slidercore.BasicReasoningTrackInset, o.OnChange,
			reasoningTrackHooks{
				transitions: []*ui.Animated{fracAnim, handleAnim},
				onDragChange: func(dragging bool, localX, width float32) {
					if dragging && paintCount > 1 && width > 2*slidercore.BasicReasoningTrackInset {
						dragFracActive = true
						dragRawFrac = slidercore.BasicReasoningDragFraction(localX, width, slidercore.BasicReasoningTrackInset, rtlReader.Peek())
						fracAnim.Jump(dragRawFrac)
					} else {
						dragFracActive = false
					}
					if e.Valid() {
						e.Repaint()
					}
				},
				onHoverMove: func(over bool, x, y float32) {
					hoverOver, hoverX, hoverY = over, x, y
					if pixels.shouldPaint() && e.Valid() {
						dis := isDisabled()
						a := availability.Peek()
						still := reduced.Peek() || dis || a.Hidden || a.Inactive
						pixels.prepare(c.Now(), paintHasSel, paintAtMax, still, rtlReader.Peek(), hoverOver, hoverX, hoverY)
						e.Repaint()
					}
				},
			},
		)
		control = e

		pacer := mount.NewFramePacer(c, e)
		paintutil.RepaintOnWindowState(e)

		// Pure-paint repaint trigger for glide and handle height animations.
		animInit := false
		readers.WatchUint64(func() uint64 {
			return uint64(math.Float32bits(fracAnim.Get()))<<32 | uint64(math.Float32bits(handleAnim.Get()))
		}, func(_, _ uint64) {
			if animInit {
				e.Repaint()
			}
			animInit = true
		})

		var (
			curCount   int
			curHasSel  bool
			curAtMax   bool
			curFrac    float32
			curDrag    bool
			curDis     bool
			curReduced bool
			curInView  bool
			curWinHid  bool
			curWinAct  bool
			curRTL     bool
			visualInit bool
		)
		readers.WatchFunc(func() uint64 {
			curLevels := readLevels()
			idx := findReasoningIndex(curLevels, selSig.Get())
			hasSel := idx >= 0
			atMax := hasSel && len(curLevels) > 1 && idx == len(curLevels)-1
			dis := disReader.Get()
			drag := draggingSig.Get() && !dis
			red := reduced.Get()
			a := availability.Get()
			iv, wh, wa := a.InView, a.Hidden, !a.Inactive
			rtl := rtlReader.Get()
			fv := e.FocusVisible()
			tokStamp := paintutil.TokenStamp(tokens.Get())

			curCount = len(curLevels)
			curHasSel = hasSel
			curAtMax = atMax
			curFrac = slidercore.ReasoningSelectionFraction(idx, len(curLevels))
			curDrag = drag
			curDis = dis
			curReduced = red
			curInView = iv
			curWinHid = wh
			curWinAct = wa
			curRTL = rtl

			h := uint64(14695981039346656037)
			h = sliderface.HashMix(h, uint64(len(curLevels)))
			h = sliderface.HashMix(h, uint64(idx+1))
			h = sliderface.HashMix(h, sliderface.HashBoolBits(hasSel, atMax, drag, red, iv, wh, wa, rtl, fv))
			h = sliderface.HashMix(h, tokStamp)
			return h
		}, func(nonDisKey, prevKey uint64) {
			paintCount = curCount
			paintHasSel = curHasSel
			paintAtMax = curAtMax

			still := curReduced || curDis || curWinHid || !curWinAct
			snap := still || !curInView

			if curDrag && dragFracActive {
				if fracAnim.Peek() != dragRawFrac || !ui.Untrack(fracAnim.Settled) {
					fracAnim.Jump(dragRawFrac)
				}
			} else if snap {
				if fracAnim.Peek() != curFrac || !ui.Untrack(fracAnim.Settled) {
					fracAnim.Jump(curFrac)
				}
			} else if fracAnim.Target() != curFrac {
				fracAnim.Animate(curFrac, basicReasoningGlideAnim)
			}

			targetHandleH := slidercore.BasicReasoningHandleRest
			if curDrag && !snap {
				targetHandleH = slidercore.BasicReasoningHandleDrag
			}
			if snap {
				if handleAnim.Peek() != slidercore.BasicReasoningHandleRest || !ui.Untrack(handleAnim.Settled) {
					handleAnim.Jump(slidercore.BasicReasoningHandleRest)
				}
			} else if handleAnim.Target() != targetHandleH {
				handleAnim.Animate(targetHandleH, basicReasoningHandleAnim)
			}

			pixels.prepare(c.Now(), curHasSel, curAtMax, snap, curRTL, hoverOver, hoverX, hoverY)
			if snap {
				pacer.Cancel()
			}
			needRepaint := visualInit && nonDisKey != prevKey
			visualInit = true
			if needRepaint && !curWinHid && curInView {
				e.Repaint()
			}
		}, nil)

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			a := availability.Peek()
			if a.Hidden || !paintutil.VisibleOverlap(r, p.Visible()) {
				pacer.Cancel()
				return
			}
			levelCount := paintCount
			if levelCount == 0 {
				pacer.Cancel()
				return
			}
			hasSelection := paintHasSel
			paintDisabled := p.Disabled()
			tok := paintutil.PaintTokens(baseTokens.Peek(), p.Theme())
			style := resolveBasicReasoningStyle(tok, p.Theme(), paintDisabled)
			trackRadius := min(tok.Radius.Panel, BarTrackHeight/2)
			rtl := rtlReader.Peek()

			frac := max(float32(0), min(float32(1), fracAnim.Peek()))
			handleH := handleAnim.Peek()
			if paintDisabled {
				handleH = slidercore.BasicReasoningHandleRest
			}

			geom := slidercore.ComputeReasoningTrack(
				sliderface.ToCoreRect(r),
				BarTrackHeight,
				0,
				slidercore.BasicReasoningTrackInset,
				frac,
				rtl, hasSelection, true,
			)
			trackRect := sliderface.FromCoreRect(geom.TrackRect)

			// 1. Neutral rounded track surface.
			p.Fill(trackRect, style.trackSurface, trackRadius)

			// 2. Flush tonal progress fill + maxed-out neutral pixel-field effect,
			//    both clipped cleanly inside the rounded track.
			atMax := paintAtMax
			paintStill := reduced.Peek() || paintDisabled || a.Hidden || a.Inactive
			pixels.prepare(p.Now(), hasSelection, atMax, paintStill, rtl, hoverOver, hoverX, hoverY)
			pixelPainted := false
			if hasSelection && geom.HasFill {
				fillRect := sliderface.FromCoreRect(geom.FillRect)
				p.Clip(trackRect, trackRadius, func() {
					fillRadius := min(trackRadius, fillRect.W/2)
					p.Fill(fillRect, style.fillColor, fillRadius)
					if pixels.shouldPaint() {
						pixelPainted = true
						pixels.baseInk, pixels.litInk, pixels.intensity, pixels.maxAlpha = basicPixelPalette(
							style.light, style.flatResting, style.secondary, style.primary, style.disabledIcon, paintDisabled,
						)
						paused := paintDisabled || reduced.Peek() || a.Inactive
						pixels.paint(p, pacer, trackRect, fillRect, r.Y, paused, pace.Peek())
					}
				})
			}
			if !pixelPainted {
				pacer.Cancel()
			}

			// 3. Theme-aware outer rim drawn over the flush fill.
			p.Border(trackRect, style.trackRim, theme.BorderWidthBase, trackRadius)

			// 4. Circular stop ticks along the exact inset stop centers.
			paintScratch.ticks = slidercore.AppendReasoningTicks(paintScratch.ticks[:0], geom, levelCount, slidercore.BasicReasoningTickSize, frac, rtl, hasSelection)
			for _, tk := range paintScratch.ticks {
				dotColor := style.tickUnfilled
				if tk.InFill {
					dotColor = style.tickFilled
				}
				p.Fill(sliderface.FromCoreRect(tk.Rect), dotColor, tk.Radius)
			}

			// 5. Prominent narrow vertical pill handle (4 DIP wide, 15->19 DIP tall).
			if hasSelection {
				handleRect := sliderface.FromCoreRect(slidercore.BasicReasoningHandleRect(geom, slidercore.BasicReasoningHandleWidth, handleH))
				p.Fill(handleRect, style.handleColor, slidercore.BasicReasoningHandleWidth/2)
			}

			// 6. Keyboard focus outline around the rounded track.
			if ui.Untrack(e.FocusVisible) && !paintDisabled && !a.Inactive {
				sliderface.PaintFocus(p, trackRect, trackRadius, style.focus)
			}
		})

		// 7. Adaptive stop labels / compact active readout below the track.
		ownTrackDis := ui.NewMemo(func() bool { return disReader.Get() && !rootDisReader.Get() })
		mountReasoningLabels(c, e, tokens, ownTrackDis, isDisabled, reasoningLabelStyle{
			inset:     slidercore.BasicReasoningTrackInset,
			edgePull:  slidercore.BasicReasoningEdgePull,
			defaultID: o.DefaultID,
		}, selSig, readLevels, selectID)
	})
	return control
}

type basicReasoningStyle struct {
	trackSurface s.Color
	trackRim     s.Color
	fillColor    s.Color
	handleColor  s.Color
	tickUnfilled s.Color
	tickFilled   s.Color
	disabledIcon s.Color
	secondary    s.Color
	primary      s.Color
	focus        theme.FocusTokens
	light        bool
	flatResting  bool
}

func resolveBasicReasoningStyle(tok *theme.Tokens, native *ui.Theme, disabled bool) basicReasoningStyle {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	res := func(c s.Color) s.Color { return paintutil.Color(native, c) }
	focus := tok.Focus
	focus.Ring = res(focus.Ring)
	focus.Halo = res(focus.Halo)
	st := basicReasoningStyle{
		trackSurface: res(tok.Surface.Inset),
		trackRim:     res(tok.Border.Control),
		fillColor:    res(tok.Status.Neutral.SurfacePressed),
		handleColor:  res(tok.Text.Primary),
		tickUnfilled: res(tok.Border.Control),
		tickFilled:   res(tok.Text.Muted),
		disabledIcon: res(tok.Disabled.Icon),
		secondary:    res(tok.Text.Secondary),
		primary:      res(tok.Text.Primary),
		focus:        focus,
		light:        tok.Mode == theme.AppearanceLight,
		flatResting:  tok.Traits.FlatRestingSurfaces,
	}
	if tok.HighContrast {
		st.tickUnfilled, st.tickFilled = res(tok.Text.Secondary), res(tok.Text.Primary)
	}
	if st.light {
		st.fillColor = res(tok.Border.Control)
		st.tickFilled = res(tok.Surface.Overlay)
	}
	if disabled {
		st.trackSurface, st.trackRim = res(tok.Disabled.Surface), res(tok.Disabled.Border)
		st.fillColor, st.handleColor = res(tok.Disabled.Border), res(tok.Disabled.Icon)
		st.tickUnfilled, st.tickFilled = res(tok.Disabled.Border), res(tok.Disabled.Icon)
	}
	return st
}
