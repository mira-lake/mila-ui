package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func readIconProp(fn func() *ui.SVG) *ui.SVG {
	if fn == nil {
		return nil
	}
	return fn()
}

func readColorProp(fn func() s.Color) s.Color {
	if fn == nil {
		return s.Color{}
	}
	return fn()
}

func peekColorProp(fn func() s.Color) (value s.Color) {
	if fn == nil {
		return s.Color{}
	}
	readers.Untrack(func() { value = fn() })
	return value
}

func resolveColorWithTheme(pt *ui.Theme, tok *theme.Tokens, col s.Color) s.Color {
	if col == (s.Color{}) {
		return col
	}
	if pt != nil {
		return pt.Resolve(col)
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
}

const (
	switchThumbStretchRatio float32 = 0.42
	switchMaxStretchTravel  float32 = 0.58
	switchMaxPosOvershoot   float32 = 0.14
)

func measureTextIn(c *ui.Context, cache *textmeasure.Single, text, font string, size float32) float32 {
	if text == "" {
		return 0
	}
	return cache.MeasureIn(c, textmeasure.Key{
		Text: text,
		Font: font,
		Size: size,
	})
}

func mountSwitchFace(core *switchCore, paintTrackFocusRing bool) {
	onReader := readers.Pair[bool]{
		Read:   core.readOn,
		Sample: func() bool { return ui.Untrack(core.readOn) },
	}
	busyReader := readers.FlagOf(core.o.Busy)
	trackDisabled := core.effectiveDisabled
	if core.o.Locked != nil {
		trackDisabled = ui.NewMemo(func() bool {
			return core.effectiveDisabled.Get() || core.o.Locked()
		})
	}
	displayOn := ui.NewMemo(func() bool {
		if core.draggingSig.Get() && !trackDisabled.Get() && !prop.ReadBool(core.o.Busy) {
			return core.dragPosSig.Get() >= 0.5
		}
		return core.readOn()
	})

	currentGlyph := ui.NewMemo(func() *ui.SVG {
		if displayOn.Get() {
			return readIconProp(core.o.OnIcon)
		}
		return readIconProp(core.o.OffIcon)
	})
	currentText := ui.NewMemo(func() string {
		if displayOn.Get() {
			return prop.ReadText(core.o.OnText)
		}
		return prop.ReadText(core.o.OffText)
	})

	// SwitchTrack takes fixed geometry. Only a change in reserved width
	// remounts the track and restarts its animations.
	ui.DynamicOn(core.widthMemo.Get, func(width float32) {
		var (
			paintState                       choiceface.SwitchPaintState
			isRTL                            bool
			trackCorrection, thumbCorrection ui.Element
		)
		track := choiceface.SwitchTrack(core.el, choiceface.SwitchTrackOptions{
			Width:              width,
			Height:             switchTrackHeight,
			ThumbSize:          switchThumbSize,
			OnReader:           onReader,
			PressedReader:      core.pressedSig,
			DraggingReader:     core.draggingSig,
			DragPosReader:      core.dragPosSig,
			BusyReader:         busyReader,
			DisabledReader:     trackDisabled,
			ReduceMotionReader: core.reduced,
			PaintState:         &paintState,
			Colors: func(pos float32, disabled bool) choiceface.SwitchColors {
				tok := core.tokens.Get()
				return computeSwitchColors(
					tok,
					tok.Native,
					pos,
					disabled,
					prop.ReadBool(core.readInvalid),
					readColorProp(core.o.OnColor),
					readColorProp(core.o.OffColor),
				)
			},
			TrackContent: func(ink ui.Reader[s.Color]) {
				// Apply first-frame theme or disabled track correction before
				// track decorations paint so text and icons stay visible.
				trackCorrection = ui.Box().
					Style(s.Position(s.Absolute), s.Insets(0)).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false).
					Draw(func(p *ui.Painter, r ui.Rect) {
						if r.W <= 0 || r.H <= 0 {
							return
						}
						cols, dis, busy, ok := firstFrameSwitchColors(core, p, paintState)
						if !ok {
							return
						}
						trackOnly := choiceface.SwitchColors{
							Track:     cols.Track,
							Edge:      cols.Edge,
							PressGlow: cols.PressGlow,
						}
						choiceface.PaintSwitchFace(p, r, switchThumbSize, paintState, trackOnly, dis, busy, isRTL)
					})

				ui.Show(func() bool {
					if currentText.Get() != "" {
						return true
					}
					return core.o.TrackIcon && currentGlyph.Get() != nil
				}, func() {
					ui.Row().Style(
						s.Position(s.Absolute),
						s.Top(0),
						s.Height(switchTrackHeight),
						s.Gap(4),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							if displayOn.Get() {
								return s.InsetStart(6)
							}
							return s.InsetStart(26)
						}),
					).AccessHidden(true).Children(func() {
						if core.o.TrackIcon {
							ui.Show(func() bool { return currentGlyph.Get() != nil }, func() {
								ui.DynamicOn(currentGlyph.Get, func(g *ui.SVG) {
									if g == nil {
										return
									}
									mountSwitchIcon(core, &paintState, ink, false, g)
								})
							})
						}

						ui.Show(func() bool { return currentText.Get() != "" }, func() {
							mountSwitchTrackText(core, &paintState, ink, currentText)
						})
					})
				})
			},
			ThumbContent: func(ink ui.Reader[s.Color]) {
				// Apply first-frame theme or disabled thumb correction beneath
				// thumb icons and busy indicators.
				thumbCorrection = ui.Box().
					Style(s.Position(s.Absolute), s.Insets(0)).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false).
					Draw(func(p *ui.Painter, r ui.Rect) {
						if r.W <= 0 || r.H <= 0 {
							return
						}
						cols, dis, busy, ok := firstFrameSwitchColors(core, p, paintState)
						if !ok {
							return
						}
						paintFirstFrameThumb(p, r, width, switchTrackHeight, switchThumbSize, paintState, cols, dis, busy, isRTL)
					})

				if core.o.Busy != nil {
					ui.Show(core.o.Busy, func() {
						ui.Show(core.reduced.Get, func() {
							mountSwitchIcon(core, &paintState, ink, true, icons.LoaderCircle())
						})
						ui.Show(func() bool { return !core.reduced.Get() }, func() {
							busyArc(ink, trackDisabled, core.reduced, func(p *ui.Painter) s.Color {
								if cols, _, _, ok := firstFrameSwitchColors(core, p, paintState); ok {
									return cols.ThumbContentInk
								}
								return s.Color{}
							})
						})
					})
				}
				if !core.o.TrackIcon && (core.o.OnIcon != nil || core.o.OffIcon != nil) {
					ui.Show(func() bool {
						return !prop.ReadBool(core.o.Busy) && currentGlyph.Get() != nil
					}, func() {
						ui.DynamicOn(currentGlyph.Get, func(g *ui.SVG) {
							if g == nil {
								return
							}
							mountSwitchIcon(core, &paintState, ink, true, g)
						})
					})
				}
			},
		})
		*core.trackEl = track

		// Discard cached first-frame corrections once the reactive palette
		// catches up. The animated faces repaint independently underneath.
		paintutil.RepaintOn(func() any {
			return struct {
				disabled bool
				stamp    uint64
			}{trackDisabled.Get(), paintutil.TokenStamp(core.tokens.Get())}
		}, trackCorrection, thumbCorrection)

		c := ui.Current()
		isRTL = mount.PeekDirection(c, track) == ui.RightToLeft
		readers.WatchInt(func() int { return int(mount.Direction(c, track)) }, func(next, _ int) {
			isRTL = ui.Direction(next) == ui.RightToLeft
		})

		if paintTrackFocusRing {
			var ringBox ui.Element
			track.Children(func() {
				ringBox = ui.Box().
					Style(paintutil.CanvasStyle).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false).
					Draw(func(p *ui.Painter, r ui.Rect) {
						wantDis := !core.hasSignal || p.Disabled() || readers.PeekBool(core.o.Locked)
						if wantDis || !ui.Untrack(core.el.FocusVisible) || readers.PeekBool(core.o.Busy) {
							return
						}
						tok := paintutil.PaintTokens(core.tokens.Peek(), p.Theme())
						tok.PaintFocusRing(p, r, switchTrackRadius, readers.PeekBool(core.readInvalid))
					})
			})
			type ringSnap struct {
				stamp        uint64
				focusVisible bool
				disabled     bool
				busy         bool
				invalid      bool
			}
			paintutil.RepaintOn(func() any {
				return ringSnap{
					stamp:        paintutil.TokenStamp(core.tokens.Get()),
					focusVisible: core.el.FocusVisible(),
					disabled:     trackDisabled.Get(),
					busy:         prop.ReadBool(core.o.Busy),
					invalid:      prop.ReadBool(core.readInvalid),
				}
			}, ringBox)
		}
	})
}

func watchDecoration(el ui.Element, ink ui.Reader[s.Color], tokens ui.Reader[*theme.Tokens]) {
	ready := false
	var prev, next struct {
		color s.Color
		stamp uint64
	}
	readers.Watch(func() bool {
		next.color = ink.Get()
		if tokens != nil {
			next.stamp = paintutil.TokenStamp(tokens.Get())
		}
		return next == prev
	}, func() {
		if ready && el.Valid() {
			el.Repaint()
		}
		prev, ready = next, true
	})
}

func mountSwitchIcon(
	core *switchCore,
	paintState *choiceface.SwitchPaintState,
	ink ui.Reader[s.Color],
	thumb bool,
	glyph *ui.SVG,
) {
	iconBox := ui.Box().
		Style(s.Width(14), s.Height(14), s.NoShrink(true)).
		AccessHidden(true).
		DimDisabled(false)
	iconBox.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || glyph == nil {
			return
		}
		col := ink.Peek()
		if cols, _, _, ok := firstFrameSwitchColors(core, p, *paintState); ok {
			if thumb {
				col = cols.ThumbContentInk
			} else {
				col = cols.ContentInk
			}
		}
		p.Icon(glyph, r, paintutil.PainterColor(p, nil, col))
	})
	watchDecoration(iconBox, ink, nil)
}

func mountSwitchTrackText(
	core *switchCore,
	paintState *choiceface.SwitchPaintState,
	ink ui.Reader[s.Color],
	currentText *ui.Memo[string],
) {
	c := ui.Current()
	var (
		cachedLocale string
		cachedText   string
		cachedFont   string
		cachedSize   float32
		cachedScale  float32
		cachedLayout *ui.TextLayout
	)
	textEl := ui.Text(currentText.Get).Style(
		s.SingleLine(true),
		paintutil.CaptionSize(core.tokens),
		s.TextColor(s.Transparent),
	).AccessHidden(true).DimDisabled(false)
	textEl.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		txt := currentText.Peek()
		if txt == "" {
			return
		}
		tok := core.tokens.Peek()
		col := ink.Peek()
		if cols, _, _, ok := firstFrameSwitchColors(core, p, *paintState); ok {
			tok = paintutil.PaintTokens(tok, p.Theme())
			col = cols.ContentInk
		}
		font := ""
		if pt := p.Theme(); pt != nil && pt.Font != "" {
			font = pt.Font
		} else if tok != nil && tok.Native != nil {
			font = tok.Native.Font
		}
		size := tok.Typography.Caption
		scale := p.Scale()
		locale := c.Locale()
		if cachedLayout == nil || cachedText != txt || cachedFont != font ||
			cachedSize != size || cachedScale != scale || cachedLocale != locale {
			attrs := s.Of(s.SingleLine(true), s.FontSize(size))
			if font != "" {
				attrs = s.Of(s.Font(font), attrs)
			}
			cachedLayout = p.ShapeText(txt, attrs, 0)
			cachedText, cachedFont, cachedLocale = txt, font, locale
			cachedSize, cachedScale = size, scale
		}
		if cachedLayout != nil {
			p.Text(cachedLayout, r.X, r.Y+(r.H-cachedLayout.Height)/2, paintutil.PainterColor(p, nil, col))
		}
	})
	watchDecoration(textEl, ink, core.tokens)
}

func firstFrameSwitchColors(
	core *switchCore,
	p *ui.Painter,
	paintState choiceface.SwitchPaintState,
) (cols choiceface.SwitchColors, dis, busy, ok bool) {
	pt := p.Theme()
	tok := core.tokens.Peek()
	themeMismatch := pt != nil && !paintutil.SameNativeTheme(tok.Native, pt, ui.Current().WindowActive().Peek())
	wantDis := p.Disabled() || readers.PeekBool(core.o.Locked)
	if !core.hasSignal {
		wantDis = true
	}
	disMismatch := core.hasSignal && wantDis != paintState.Disabled
	if !themeMismatch && !disMismatch {
		return choiceface.SwitchColors{}, false, false, false
	}
	liveTok := paintutil.PainterTokens(pt, tok)
	inv := readers.PeekBool(core.readInvalid)
	busy = readers.PeekBool(core.o.Busy)
	cols = computeSwitchColors(
		liveTok,
		pt,
		paintState.ColorPos,
		wantDis,
		inv,
		peekColorProp(core.o.OnColor),
		peekColorProp(core.o.OffColor),
	)
	return cols, wantDis, busy, true
}

func paintFirstFrameThumb(
	p *ui.Painter,
	r ui.Rect,
	trackW, trackH, thumbSize float32,
	state choiceface.SwitchPaintState,
	cols choiceface.SwitchColors,
	disabled, busy, rtl bool,
) {
	if thumbSize <= 0 {
		return
	}
	inset := (trackH - thumbSize) / 2
	travel := max(float32(0), trackW-thumbSize-2*inset)
	boxDx := thumbContentOffset(state.TravelPos, state.Swell, thumbSize, travel, rtl)
	trackOriginX := r.X - inset
	if rtl {
		trackOriginX = r.X - (trackW - inset - thumbSize)
	}
	trackRect := ui.Rect{
		X: trackOriginX,
		Y: r.Y - inset,
		W: trackW,
		H: trackH,
	}
	thumbOnly := choiceface.SwitchColors{
		Thumb:       cols.Thumb,
		ThumbEdge:   cols.ThumbEdge,
		ThumbRim:    cols.ThumbRim,
		ThumbShadow: cols.ThumbShadow,
	}
	paintThumb := func() {
		choiceface.PaintSwitchFace(p, trackRect, thumbSize, state, thumbOnly, disabled, busy, rtl)
	}
	if boxDx != 0 {
		p.Transform(ui.Translation(-boxDx, 0), paintThumb)
	} else {
		paintThumb()
	}
}

func thumbContentOffset(pos, swell, thumbSize, travel float32, rtl bool) float32 {
	colorPos := max(float32(0), min(float32(1), pos))
	visualPos := max(-switchMaxPosOvershoot, min(1+switchMaxPosOvershoot, pos))
	extraW := min(travel*switchMaxStretchTravel, thumbSize*switchThumbStretchRatio*max(float32(0), swell))
	dx := visualPos*travel + (0.5-colorPos)*extraW
	if rtl {
		return -dx
	}
	return dx
}

func computeSwitchColors(
	tok *theme.Tokens,
	pt *ui.Theme,
	pos float32,
	disabled, invalid bool,
	rawOn, rawOff s.Color,
) choiceface.SwitchColors {
	return choiceface.ResolveSwitchColors(tok, pos, disabled, choiceface.SwitchColorOptions{
		Invalid:  invalid,
		OnColor:  resolveColorWithTheme(pt, tok, rawOn),
		OffColor: resolveColorWithTheme(pt, tok, rawOff),
	})
}
