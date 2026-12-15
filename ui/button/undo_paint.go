package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func undoFaceStyle(o Style) buttonface.Style {
	return buttonface.Style{
		Variant:   buttonface.Variant(o.Variant),
		Size:      o.Size,
		IconOnly:  o.IconOnly,
		Pill:      o.Pill,
		Selected:  o.Selected,
		Busy:      o.Busy,
		NoTabStop: o.NoTabStop,
	}
}

func undoOverrideFace(tok *theme.Tokens, style buttonface.Style, variant buttonface.Variant, selected, busy, reduced bool, phase UndoButtonPhase) (s.Attr, bool) {
	if phase == UndoSucceeded {
		dis := buttonface.ResolveActionFace(tok, variant, style.IconOnly, false, true, false, false)
		return s.Of(
			s.Background(s.Transparent),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Status.Success.Text),
			s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
			s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Scale(1)),
			s.Disabled(
				s.Background(dis.Background),
				s.BorderColor(dis.Border),
				s.TextColor(dis.Ink),
				s.Scale(1),
			),
		), true
	}
	if phase == UndoPending && style.IconOnly && variant != buttonface.Primary {
		baseAttr := buttonface.BuildFaceAttr(tok, style, variant, selected, busy, reduced, false, false)
		if tok.Traits.FlatRestingSurfaces {
			return s.Of(
				baseAttr,
				s.Background(tok.Surface.Canvas),
				s.BorderColor(tok.Border.Subtle),
				s.Hover(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Action.GhostBorderHover)),
			), true
		}
		return s.Of(
			baseAttr,
			s.Background(tok.Action.GhostPressed),
			s.Hover(s.Background(tok.Action.GhostPressed)),
		), true
	}
	return s.Attr{}, false
}

type undoPaintCtx struct {
	c           *ui.Context
	m           *undoButtonMount
	state       *UndoButtonState
	style       buttonface.Style
	tokens      ui.Reader[*theme.Tokens]
	reduced     ui.Reader[bool]
	winHidden   ui.Reader[bool]
	winActive   ui.Reader[bool]
	hoveredSig  *ui.Signal[bool]
	pressedDown *bool
}

func drawUndoCanvas(p *ui.Painter, bounds ui.Rect, ctx undoPaintCtx) bool {
	if !paintutil.VisibleOverlap(bounds, p.Visible()) {
		return false
	}
	tok := paintutil.PaintTokens(ctx.tokens.Peek(), p.Theme())
	radius := buttonface.Radius(tok, ctx.style)
	phase := ctx.state.phasePeek()
	pressedDown := *ctx.pressedDown

	switch phase {
	case UndoPending, UndoCommitting, UndoSucceeded:
		if p.Disabled() {
			return false
		}
		fraction := float32(1)
		if phase == UndoPending {
			if ctx.state.duration <= 0 {
				return false
			}
			fraction = min(max(float32(p.Now().Sub(ctx.state.start))/float32(ctx.state.duration), 0), 1)
		}
		color := undoFillColor(tok, ctx.style, phase, pressedDown)
		drawUndoReservoir(p, bounds, radius, fraction, color, !ctx.reduced.Peek())
		strokeBorder := s.Transparent
		if tok.Traits.StrokeElevation {
			strokeBorder = undoOLEDActiveBorder(tok, ctx.style, phase, ctx.hoveredSig.Peek(), pressedDown)
		} else if phase == UndoSucceeded {
			strokeBorder = tok.Status.Success.Border
		}
		if strokeBorder.A > 0 {
			p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
		}
		return phase == UndoPending && fraction < 1 && !ctx.winHidden.Peek() && ctx.winActive.Peek()

	case UndoIdle:
		drainStart, drainDur, drainFrom := ctx.m.drain.RetractTiming()
		if drainStart.IsZero() || drainDur <= 0 {
			return false
		}
		if !paintutil.PaintActive(ctx.c, bounds, p.Visible()) || p.Disabled() || ctx.reduced.Peek() {
			return false
		}
		t := min(max(float32(p.Now().Sub(drainStart))/float32(drainDur), 0), 1)
		if t >= 1 {
			return false
		}
		fraction, fillFade, wellFade := hold.RetractSample(drainFrom, t)
		hovered := ctx.hoveredSig.Peek()
		fadeWellBg := s.Transparent
		fadeWellBorder := s.Transparent
		if ctx.style.IconOnly && ctx.style.Variant != buttonface.Primary && !hovered && !pressedDown {
			if tok.Traits.StrokeElevation {
				fadeWellBorder = tok.Border.Subtle
			} else {
				fadeWellBg = tok.Action.GhostPressed
			}
		}
		if fadeWellBg.A > 0 {
			if well := theme.ScaleAlpha(paintutil.Color(p.Theme(), fadeWellBg), wellFade); well.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, well, 0)
				})
			}
		}
		drawUndoReservoir(p, bounds, radius, fraction, theme.ScaleAlpha(paintutil.Color(p.Theme(), ctx.m.drainColor), fillFade), true)
		strokeBorder := s.Transparent
		if tok.Traits.StrokeElevation && (hovered || pressedDown || (ctx.style.Variant != buttonface.Quiet && !ctx.style.IconOnly)) {
			strokeBorder = undoOLEDActiveBorder(tok, ctx.style, UndoIdle, hovered, pressedDown)
		}
		if strokeBorder.A > 0 {
			p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
		} else if fadeWellBorder.A > 0 {
			if wb := theme.ScaleAlpha(paintutil.Color(p.Theme(), fadeWellBorder), wellFade); wb.A > 0 {
				p.Border(bounds, wb, theme.BorderWidthBase, radius)
			}
		}
		return true
	}
	return false
}

func undoFillColor(tok *theme.Tokens, style buttonface.Style, phase UndoButtonPhase, pressed bool) s.Color {
	color := tok.Selection.SurfacePressed
	if tok.Traits.FlatRestingSurfaces {
		color = tok.Border.Hairline
	}
	switch {
	case phase == UndoSucceeded:
		color = tok.Status.Success.Surface
		if tok.Traits.FlatRestingSurfaces {
			color = tok.Status.Success.SurfaceHover
		}
	case style.Variant == buttonface.Primary:
		color = tok.Action.PrimaryPressed
		if pressed {
			color = tok.Action.PrimaryHover
		}
	case style.Variant == buttonface.Danger:
		color = tok.Action.DangerSurfacePressed
	}
	return color
}

func drawUndoReservoir(p *ui.Painter, bounds ui.Rect, radius, fraction float32, color s.Color, feathered bool) {
	color = paintutil.Color(p.Theme(), color)
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 || color.A == 0 {
		return
	}
	f := min(max(fraction, 0), 1)
	p.Clip(bounds, radius, func() {
		if f >= 1 {
			p.Fill(bounds, color, 0)
			return
		}
		if feathered {
			feather := min(max(bounds.H*0.24, 5), 9)
			totalH := bounds.H + feather
			dy := totalH * (1 - f)
			pStop := feather / totalH
			var stops [4]ui.GradientStop
			stops[0] = ui.GradientStop{At: 0, Color: paintutil.TransparentOf(color)}
			for i := 1; i <= 2; i++ {
				u := float32(i) / 3
				stops[i] = ui.GradientStop{At: u * pStop, Color: theme.ScaleAlpha(color, hold.Smoothstep(u))}
			}
			stops[3] = ui.GradientStop{At: pStop, Color: color}
			p.Transform(ui.Translation(0, dy), func() {
				p.FillGradient(
					ui.Rect{X: bounds.X, Y: bounds.Y - feather, W: bounds.W, H: totalH},
					ui.LinearGradient{Angle: 180, Stops: stops[:]},
					0,
				)
			})
			return
		}
		// A translated solid edge can quantize consecutive frames to the
		// same coverage. Antialias just the pixel crossed by the waterline.
		halfPixel := 0.5 / max(bounds.H*p.Scale(), 1)
		p.FillGradient(bounds, ui.LinearGradient{
			Angle: 180, From: paintutil.TransparentOf(color), To: color,
			Start: 1 - f - halfPixel, End: 1 - f + halfPixel,
		}, 0)
	})
}

func undoOLEDActiveBorder(tok *theme.Tokens, style buttonface.Style, phase UndoButtonPhase, hovered, pressed bool) s.Color {
	if phase == UndoSucceeded {
		return tok.Status.Success.Border
	}
	switch {
	case style.Variant == buttonface.Primary:
		return s.Transparent
	case style.Variant == buttonface.Danger:
		return tok.Action.DangerBorder
	case style.IconOnly || style.Variant == buttonface.Quiet:
		if pressed {
			return tok.Action.GhostBorderPressed
		}
		if hovered {
			return tok.Action.GhostBorderHover
		}
		return tok.Border.Subtle
	default:
		if pressed {
			return tok.Action.SecondaryBorderPressed
		}
		if hovered {
			return tok.Action.SecondaryBorderHover
		}
		return tok.Action.SecondaryBorder
	}
}
