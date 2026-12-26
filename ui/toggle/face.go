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

	ui.DynamicOn(core.widthMemo.Get, func(width float32) {
		var (
			paintState choiceface.SwitchPaintState
			isRTL      bool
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
				ui.Box().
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
									ui.Icon(g).Style(
										s.Width(14),
										s.Height(14),
										s.TextColor(ink.Get),
									).AccessHidden(true)
								})
							})
						}

						ui.Show(func() bool { return currentText.Get() != "" }, func() {
							ui.Text(currentText.Get).Style(
								s.SingleLine(true),
								paintutil.CaptionSize(core.tokens),
								s.TextColor(ink.Get),
							).AccessHidden(true)
						})
					})
				})
			},
			ThumbContent: func(ink ui.Reader[s.Color]) {
				// Apply first-frame theme or disabled thumb correction beneath
				// thumb icons and busy indicators.
				ui.Box().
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
							ui.Icon(icons.LoaderCircle()).Style(
								s.Width(14),
								s.Height(14),
								s.TextColor(ink.Get),
							).AccessHidden(true)
						})
						ui.Show(func() bool { return !core.reduced.Get() }, func() {
							busyArc(ink, trackDisabled, core.reduced)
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
							ui.Icon(g).Style(
								s.Width(14),
								s.Height(14),
								s.TextColor(ink.Get),
							).AccessHidden(true)
						})
					})
				}
			},
		})
		*core.trackEl = track

		c := ui.Current()
		isRTL = ui.Untrack(func() bool { return mount.Direction(c, track) == ui.RightToLeft })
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

func firstFrameSwitchColors(
	core *switchCore,
	p *ui.Painter,
	paintState choiceface.SwitchPaintState,
) (cols choiceface.SwitchColors, dis, busy, ok bool) {
	pt := p.Theme()
	themeMismatch := pt != nil && !paintutil.MatchesNativeTheme(pt, core.tokens.Peek())
	wantDis := p.Disabled() || readers.PeekBool(core.o.Locked)
	if !core.hasSignal {
		wantDis = true
	}
	disMismatch := core.hasSignal && wantDis != paintState.Disabled
	if !themeMismatch && !disMismatch {
		return choiceface.SwitchColors{}, false, false, false
	}
	liveTok := paintutil.PaintTokens(core.tokens.Peek(), pt)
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

func switchWidth(
	c *ui.Context,
	font string,
	captionSize float32,
	onText, offText string,
	hasTrackIcon bool,
	onCache, offCache *textmeasure.Single,
) float32 {
	textWidth := max(
		measureTextIn(c, onCache, onText, font, captionSize),
		measureTextIn(c, offCache, offText, font, captionSize),
	)
	contentWidth := textWidth
	if hasTrackIcon {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
