package holdbutton

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func holdFaceStyle(o button.Style) buttonface.Style {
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

func holdOverrideFace(tok *theme.Tokens, style buttonface.Style, variant buttonface.Variant, selected, busy, reduced, done bool, mode holdVisualMode, retractCrossfade bool) (s.Attr, bool) {
	if done {
		bg := tok.Status.Success.Surface
		ink := tok.Status.Success.Text
		borderW := theme.BorderWidthBase
		borderCol := tok.Status.Success.Border
		if variant == buttonface.Quiet {
			borderW = 0
			borderCol = s.Transparent
		} else if mode == holdVisualSettle && variant == buttonface.Danger {
			borderCol = s.Transparent
		}
		dis := buttonface.ResolveActionFace(tok, variant, style.IconOnly, false, true, false, false)
		return s.Of(
			s.Background(bg),
			s.TextColor(ink),
			s.BorderWidth(borderW),
			s.BorderColor(borderCol),
			s.Hover(s.Background(bg), s.BorderColor(borderCol)),
			s.Pressed(s.Background(bg), s.BorderColor(borderCol), s.Scale(1)),
			s.Disabled(
				s.Background(dis.Background),
				s.TextColor(dis.Ink),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(dis.Border),
				s.Scale(1),
			),
		), true
	}

	if mode == holdVisualActive {
		baseAttr := buttonface.BuildFaceAttr(tok, style, variant, selected, busy, reduced, false, false)
		switch variant {
		case buttonface.Danger:
			base := tok.Action.DangerSurface
			return s.Of(
				baseAttr,
				s.Background(base),
				s.BorderColor(s.Transparent),
				s.Hover(s.Background(base), s.BorderColor(s.Transparent)),
				s.Pressed(s.Background(base), s.BorderColor(s.Transparent)),
			), true
		case buttonface.Primary:
			base := tok.Action.Primary
			return s.Of(
				baseAttr,
				s.Background(base),
				s.Hover(s.Background(base)),
				s.Pressed(s.Background(base)),
			), true
		}
	}

	if mode == holdVisualRetract {
		baseAttr := buttonface.BuildFaceAttr(tok, style, variant, selected, busy, reduced, false, false)
		var extraBg, extraEdge s.Attr
		if retractCrossfade {
			extraBg = s.Of(
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Transparent)),
				s.Pressed(s.Background(s.Transparent)),
			)
		}
		if variant == buttonface.Danger {
			extraEdge = s.Of(
				s.BorderColor(s.Transparent),
				s.Hover(s.BorderColor(s.Transparent)),
				s.Pressed(s.BorderColor(s.Transparent)),
			)
		}
		if extraBg != (s.Attr{}) || extraEdge != (s.Attr{}) {
			return s.Of(baseAttr, extraBg, extraEdge), true
		}
	}

	return s.Attr{}, false
}

func resolveHoldColors(tok *theme.Tokens, native *ui.Theme, style buttonface.Style, selected, hovered bool) (base, fill, edge, strokeBorder s.Color) {
	if native == nil {
		native = tok.Native
	}
	base = buttonface.ResolveActionFace(tok, style.Variant, style.IconOnly, selected, false, hovered, false).Background
	fill = tok.Selection.SurfacePressed
	edge = s.Color{}
	strokeBorder = s.Transparent
	switch style.Variant {
	case buttonface.Danger:
		base = tok.Action.DangerSurface
		strokeBorder = tok.Action.DangerBorder
		fill = tok.Action.DangerSurfaceHover
		if tok.Traits.FlatRestingSurfaces {
			fill = tok.Action.DangerSurfacePressed
		}
		edge = tok.Status.Danger.Mark
	case buttonface.Primary:
		base = tok.Action.Primary
		fill = tok.Action.PrimaryPressed
	}
	return paintutil.Color(native, base), paintutil.Color(native, fill), paintutil.Color(native, edge), paintutil.Color(native, strokeBorder)
}

type holdPaintCtx struct {
	c                   *ui.Context
	alive               *bool
	m                   *holdButtonMotion
	style               buttonface.Style
	tokens              ui.Reader[*theme.Tokens]
	reduced             ui.Reader[bool]
	pace                ui.Reader[motion.FramePace]
	winHidden           ui.Reader[bool]
	winActive           ui.Reader[bool]
	confirmed           *ui.Signal[bool]
	hoveredSig          *ui.Signal[bool]
	visualModeSig       *ui.Signal[holdVisualMode]
	retractCrossfadeSig *ui.Signal[bool]
	binding             *hold.Binding
	peekBusy            func() bool
}

func drawHoldCanvas(p *ui.Painter, bounds ui.Rect, ctx holdPaintCtx) {
	if !paintutil.VisibleOverlap(bounds, p.Visible()) {
		return
	}
	tok := paintutil.PaintTokens(ctx.tokens.Peek(), p.Theme())
	selected := readers.PeekBool(ctx.style.Selected)
	radius := buttonface.Radius(tok, ctx.style)

	start := ctx.binding.Start().Peek()
	if !start.IsZero() {
		if p.Disabled() || ctx.confirmed.Peek() || ctx.peekBusy() {
			return
		}
		dur := ctx.binding.Duration()
		if dur <= 0 {
			return
		}
		_, fill, edge, strokeBorder := resolveHoldColors(tok, p.Theme(), ctx.style, selected, ctx.hoveredSig.Peek())
		fraction := min(max(float32(p.Now().Sub(start))/float32(dur), 0), 1)
		hold.PaintFill(p, bounds, radius, fraction, fill, edge, s.Color{}, fraction < 1, !ctx.reduced.Peek())
		if strokeBorder.A > 0 {
			p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
		}
		if fraction < 1 && !ctx.winHidden.Peek() && ctx.winActive.Peek() {
			motion.RequestFrame(p, ctx.pace.Peek())
		}
		return
	}

	m := ctx.m
	if !m.confirmStart.IsZero() {
		if !ctx.confirmed.Peek() || p.Disabled() || ctx.reduced.Peek() || !paintutil.PaintActive(ctx.c, bounds, p.Visible()) {
			return
		}
		t := min(max(float32(p.Now().Sub(m.confirmStart))/float32(holdConfirmSettleDuration), 0), 1)
		danger := ctx.style.Variant == buttonface.Danger
		doneBorder := paintutil.Color(p.Theme(), tok.Status.Success.Border)
		dangerBorder := paintutil.Color(p.Theme(), tok.Action.DangerBorder)
		if t >= 1 {
			if danger {
				p.Border(bounds, doneBorder, theme.BorderWidthBase, radius)
			}
			m.confirmStart = time.Time{}
			ctx.c.Post(func() {
				if *ctx.alive && m.confirmStart.IsZero() && ctx.visualModeSig.Peek() == holdVisualSettle {
					ctx.visualModeSig.Set(holdVisualIdle)
				}
			})
			return
		}
		rem := 1 - t
		wash := theme.ScaleAlpha(m.fill, rem*rem)
		if wash.A > 0 {
			p.Clip(bounds, radius, func() {
				p.Fill(bounds, wash, 0)
			})
		}
		if danger {
			p.Border(bounds, dangerBorder.Mix(doneBorder, t), theme.BorderWidthBase, radius)
		}
		motion.RequestFrame(p, ctx.pace.Peek())
		return
	}

	retractStart, retractDur, retractFrom := m.retract.RetractTiming()
	if retractStart.IsZero() || retractDur <= 0 {
		return
	}
	if !paintutil.PaintActive(ctx.c, bounds, p.Visible()) || p.Disabled() || ctx.reduced.Peek() {
		return
	}
	t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
	target := buttonface.ResolveActionFace(tok, ctx.style.Variant, ctx.style.IconOnly, selected, false, ctx.hoveredSig.Peek(), false)
	targetBase := paintutil.Color(p.Theme(), target.Background)
	targetEdge := paintutil.Color(p.Theme(), target.Border)
	strokeBorder := s.Transparent
	if ctx.style.Variant == buttonface.Danger {
		strokeBorder = paintutil.Color(p.Theme(), tok.Action.DangerBorder)
	}
	if t >= 1 {
		if m.crossfadeBase && targetBase.A > 0 {
			p.Clip(bounds, radius, func() {
				p.Fill(bounds, targetBase, 0)
			})
		}
		if targetEdge.A > 0 {
			p.Border(bounds, targetEdge, theme.BorderWidthBase, radius)
		}
		m.retract.Clear()
		m.crossfadeBase = false
		ctx.c.Post(func() {
			if *ctx.alive && ctx.visualModeSig.Peek() == holdVisualRetract {
				ctx.retractCrossfadeSig.Set(false)
				ctx.visualModeSig.Set(holdVisualIdle)
			}
		})
		return
	}
	if m.crossfadeBase {
		bg := m.base.Mix(targetBase, t*t)
		if bg.A > 0 {
			p.Clip(bounds, radius, func() {
				p.Fill(bounds, bg, 0)
			})
		}
	}
	fraction, fillFade, edgeFade := hold.RetractSample(retractFrom, t)
	hold.PaintFill(
		p, bounds, radius, fraction,
		theme.ScaleAlpha(m.fill, fillFade),
		theme.ScaleAlpha(m.edge, edgeFade),
		s.Color{},
		true,
		true,
	)
	if strokeBorder.A > 0 {
		p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
	}
	motion.RequestFrame(p, ctx.pace.Peek())
}
