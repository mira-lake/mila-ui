package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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

func measureTextIn(c *ui.Context, text, font string, size float32) float32 {
	if text == "" {
		return 0
	}
	var m textmeasure.Single
	return m.MeasureIn(c, textmeasure.Key{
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

	var (
		lastPos float32
		lastDis bool
		isRTL   bool
	)
	ui.DynamicOn(core.widthMemo.Get, func(width float32) {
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
			Colors: func(pos float32, disabled bool) choiceface.SwitchColors {
				lastPos = pos
				lastDis = disabled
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

		// Resolve symbolic colors, dynamic ui.Themed updates, and first-frame
		// disabled transitions against the live painter state before coalesced
		// posts commit.
		track.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			pt := p.Theme()
			themeMismatch := pt != nil && !paintutil.MatchesNativeTheme(pt, core.tokens.Peek())
			wantDis := p.Disabled() || readers.PeekBool(core.o.Locked)
			if !core.hasSignal {
				wantDis = true
			}
			disMismatch := core.hasSignal && wantDis != lastDis
			if !themeMismatch && !disMismatch {
				return
			}
			liveTok := paintutil.PaintTokens(core.tokens.Peek(), pt)
			dis := wantDis
			inv := readers.PeekBool(core.readInvalid)
			cols := computeSwitchColors(
				liveTok,
				pt,
				lastPos,
				dis,
				inv,
				peekColorProp(core.o.OnColor),
				peekColorProp(core.o.OffColor),
			)
			if cols.Track.A != 0 {
				p.Fill(r, cols.Track, switchTrackRadius)
			}
			if cols.Edge.A != 0 {
				p.Border(r, cols.Edge, theme.BorderWidthBase, switchTrackRadius)
			}
			inset := (switchTrackHeight - switchThumbSize) / 2
			travel := max(float32(0), r.W-switchThumbSize-2*inset)
			thumbStart := inset + lastPos*travel
			thumbX := r.X + thumbStart
			if isRTL {
				thumbX = r.X + r.W - thumbStart - switchThumbSize
			}
			thumbRect := ui.Rect{
				X: thumbX,
				Y: r.Y + inset,
				W: switchThumbSize,
				H: switchThumbSize,
			}
			if cols.Thumb.A != 0 {
				p.Fill(thumbRect, cols.Thumb, switchThumbSize/2)
			}
			if paintTrackFocusRing && !dis && !readers.PeekBool(core.o.Busy) && core.el.Valid() && ui.Untrack(core.el.FocusVisible) {
				liveTok.PaintFocusRing(p, r, switchTrackRadius, inv)
			}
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
						if p.Disabled() || !ui.Untrack(core.el.FocusVisible) || readers.PeekBool(core.o.Busy) || trackDisabled.Peek() {
							return
						}
						tok := paintutil.PaintTokens(core.tokens.Peek(), p.Theme())
						tok.PaintFocusRing(p, r, switchTrackRadius, readers.PeekBool(core.readInvalid))
					})
			})
			var (
				ringInit  bool
				lastStamp uint64
				lastFlags uint8
				ringRev   uint64
			)
			readers.WatchUint64(func() uint64 {
				stamp := paintutil.TokenStamp(core.tokens.Get())
				var flags uint8
				if core.el.FocusVisible() {
					flags |= 1 << 0
				}
				if trackDisabled.Get() {
					flags |= 1 << 1
				}
				if prop.ReadBool(core.o.Busy) {
					flags |= 1 << 2
				}
				if prop.ReadBool(core.readInvalid) {
					flags |= 1 << 3
				}
				if !ringInit || stamp != lastStamp || flags != lastFlags {
					lastStamp, lastFlags = stamp, flags
					ringRev++
				}
				return ringRev
			}, func(_, _ uint64) {
				if ringInit && ringBox.Valid() {
					ringBox.Repaint()
				}
				ringInit = true
			})
		}
	})
}

func computeSwitchColors(
	tok *theme.Tokens,
	pt *ui.Theme,
	pos float32,
	disabled, invalid bool,
	rawOn, rawOff s.Color,
) choiceface.SwitchColors {
	if disabled {
		return choiceface.SwitchColors{
			Track:           tok.Disabled.Surface,
			Thumb:           tok.Disabled.Icon,
			Edge:            tok.Disabled.Border,
			ContentInk:      tok.Disabled.Text,
			ThumbContentInk: tok.Disabled.Surface,
		}
	}
	onColor := resolveColorWithTheme(pt, tok, rawOn)
	offColor := resolveColorWithTheme(pt, tok, rawOff)
	active, onInk := tok.Action.Primary, tok.Action.OnPrimary
	onThumb := onInk
	inactive, offInk, offThumb := tok.Surface.Inset, tok.Text.Primary, tok.Border.Control
	if tok.Traits.FlatRestingSurfaces {
		if onColor.A == 0 {
			active, onInk, onThumb = tok.Text.Primary, tok.Surface.Canvas, tok.Surface.Canvas
		}
		if offColor.A == 0 {
			inactive, offThumb = tok.Surface.Canvas, tok.Text.Muted
		}
	}
	if onColor.A != 0 || active.A != 255 {
		if onColor.A != 0 {
			active = onColor
		}
		active, onInk = checkbox.StateColorsFor(tok, active)
		onThumb = switchOnThumbColor(*tok, active, onInk)
	}
	if offColor.A != 0 {
		inactive, offInk = checkbox.StateColorsFor(tok, offColor)
		offThumb = switchOnThumbColor(*tok, inactive, offInk)
	}
	trackColor := inactive.Mix(active, pos)
	backdrop := theme.Composite(trackColor, tok.Surface.Canvas)
	ink, thumb := switchInks(backdrop, offInk, offThumb, onInk, onThumb, pos)
	edge := tok.Border.Control.Alpha(1 - pos)
	if offColor.A != 0 {
		edge = s.Transparent
	}
	if invalid {
		edge = tok.Status.Danger.Mark
	}
	thumbRim := tok.Border.Control
	if tok.Traits.StrokeElevation {
		thumbRim = tok.Text.Primary
	}
	var glow s.Color
	var thumbShadow theme.ShadowSpec
	if !tok.Traits.SuppressShadows {
		thumbShadow = tok.Shadow.Subtle
		if invalid {
			glow = tok.Status.Danger.Mark
		} else {
			glow = tok.Border.Strong.Mix(active, pos)
		}
	}
	return choiceface.SwitchColors{
		Track:           trackColor,
		Thumb:           thumb,
		Edge:            edge,
		ContentInk:      ink,
		ThumbContentInk: backdrop,
		ThumbRim:        thumbRim,
		ThumbShadow:     thumbShadow,
		PressGlow:       glow,
	}
}

func switchOnThumbColor(tok theme.Tokens, track, fallbackInk s.Color) s.Color {
	white := tok.Status.Neutral.OnFill
	if theme.ContrastRatio(white, track) >= theme.ContrastNonText {
		return white
	}
	return fallbackInk
}

func switchInks(backdrop, offInk, offThumb, onInk, onThumb s.Color, pos float32) (ink, thumb s.Color) {
	switch pos {
	case 0:
		return offInk, paintutil.FitInk(offThumb, backdrop, theme.ContrastNonText, offInk)
	case 1:
		return onInk, paintutil.FitInk(onThumb, backdrop, theme.ContrastNonText, onInk)
	default:
		return theme.ContrastInk(backdrop, offInk, onInk), paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
	}
}

func switchWidth(c *ui.Context, font string, captionSize float32, onText, offText string, trackIcon bool, onIcon, offIcon *ui.SVG) float32 {
	textWidth := float32(0)
	for _, label := range [2]string{onText, offText} {
		if label == "" {
			continue
		}
		w := measureTextIn(c, label, font, captionSize)
		textWidth = max(textWidth, w)
	}
	contentWidth := textWidth
	if trackIcon && (onIcon != nil || offIcon != nil) {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
