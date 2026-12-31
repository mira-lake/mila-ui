package choiceface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Cards in a group share contrast checks across selection animation frames.
type cardContrast struct {
	edge, background s.Color
	pass             bool
}

func (c *cardContrast) legible(edge, background s.Color) bool {
	if c.edge != edge || c.background != background {
		c.edge, c.background = edge, background
		c.pass = theme.ContrastRatio(edge, background) >= theme.ContrastNonText
	}
	return c.pass
}

func (g *CardGroup) unselectedFills(tok *theme.Tokens) (s.Color, s.Color) {
	surface := &tok.Surface
	hover, press := surface.Subtle, surface.Base
	// Flat surfaces need pointer feedback that keeps the indicator legible.
	if hover == surface.Canvas && g.hoverContrast.legible(tok.Border.Control, theme.Composite(surface.Hover, surface.Canvas)) {
		hover = surface.Hover
	}
	if press == surface.Canvas && g.pressContrast.legible(tok.Border.Control, theme.Composite(surface.Pressed, surface.Canvas)) {
		press = surface.Pressed
	}
	return hover, press
}

func (g *CardGroup) cardStyle(tok *theme.Tokens, p float32) s.Attr {
	bg, edge := tok.Surface.Canvas, tok.Border.Control
	hover, press := g.unselectedFills(tok)
	hoverEdge, pressEdge, disabledEdge := tok.Border.Strong, tok.Action.SecondaryBorderPressed, tok.Disabled.Border
	z := 0
	switch {
	case !g.Radio:
		bg = bg.Mix(tok.Selection.Surface, p)
		edge = edge.Mix(tok.Selection.Border, p)
		hover = hover.Mix(tok.Selection.SurfaceHover, p)
		press = press.Mix(tok.Selection.SurfacePressed, p)
		hoverEdge = hoverEdge.Mix(tok.Selection.Border, p)
		pressEdge = pressEdge.Mix(tok.Selection.Border, p)
	case p == 1:
		// The moving selection ring replaces the border at rest.
		z = 1
		bg, hover, press = tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
		edge, hoverEdge, pressEdge, disabledEdge = s.Transparent, s.Transparent, s.Transparent, s.Transparent
	}
	return s.Of(
		s.Radius(tok.Radius.Card), s.Background(bg), s.BorderColor(edge),
		s.TextColor(tok.Text.Primary), s.Cursor(s.CursorPointer), s.ZIndex(z),
		s.Hover(s.Background(hover), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(press), s.BorderColor(pressEdge)),
		s.Disabled(s.Background(tok.Disabled.Surface), s.BorderColor(disabledEdge),
			s.TextColor(tok.Text.Muted), s.Cursor(s.CursorDefault)),
	)
}

// Content places decorative elements under the single accessible input.
func (c *Card) Content(progress func() float32, indicator func()) {
	g := c.group
	align := s.Stretch
	if g.Compact {
		align = s.Center
	}
	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.Gap(g.gap), s.Align(align), s.Wrap(g.List)).AccessHidden(true).Children(func() {
		indicator()
		support := s.Dynamic(func() s.Attr {
			tok := g.Tokens.Get()
			return s.Of(s.TextColor(tok.Text.Secondary), s.Disabled(s.TextColor(tok.Disabled.Text)))
		})
		caption := paintutil.CaptionSize(g.Tokens)
		meta := func(o CardOption) string { return o.Meta }
		textColumn := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro))
		if g.List {
			// Reserve room for the title before placing metadata on this line.
			textColumn.Style(s.Basis(2*theme.IconDefault + theme.SpaceInline))
		}
		textColumn.Children(func() {
			c.title(progress)
			c.optional(func(o CardOption) string { return o.Description }, func(text func() ui.Element) {
				size := caption
				if uimath.FinitePositive(g.DescriptionSize) {
					size = s.FontSize(g.DescriptionSize)
				}
				text().Style(s.LineHeight(1.6), size, support)
			})
			c.optional(func(o CardOption) string { return o.DisabledReason }, func(text func() ui.Element) {
				ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
					ui.Icon(icons.Lock()).Style(s.Size(12), s.MarginTop(3), s.NoShrink(true), s.AlignSelf(s.Start), support)
					text().Style(s.MinWidth(0), s.Shrink(1), s.LineHeight(1.6), caption, paintutil.SecondaryText(g.Tokens))
				})
			})
			if !g.List {
				c.optional(meta, func(text func() ui.Element) {
					ui.Spacer()
					text().Style(s.PaddingTop(4), caption, support)
				})
			}
		})
		if g.List {
			c.optional(meta, func(text func() ui.Element) {
				text().Style(s.MaxWidth(s.Percent(30)), caption, support)
			})
		}
	})
}

func (c *Card) optional(field func(CardOption) string, render func(func() ui.Element)) {
	read := func() string { return field(c.Read()) }
	if c.live {
		ui.Show(func() bool { return read() != "" }, func() {
			render(func() ui.Element { return ui.Text(read) })
		})
	} else if text := read(); text != "" {
		render(func() ui.Element { return ui.Text(text) })
	}
}

func (c *Card) title(progress func() float32) {
	g := c.group
	renderTitle := func(icon *ui.SVG, live bool) {
		var attrs []s.Attr
		if g.Compact {
			attrs = []s.Attr{s.FontWeight(s.Medium), paintutil.CaptionSize(g.Tokens), s.SingleLine(true), s.Ellipsis("…")}
		} else {
			attrs = []s.Attr{s.FontWeight(s.Semibold), paintutil.BodySize(g.Tokens)}
		}
		if g.Compact || icon != nil {
			attrs = append(attrs, s.MinWidth(0), s.Shrink(1))
		}
		labelEl := func() {
			if live {
				ui.Text(func() string { return c.Read().Label }).Style(attrs...)
				return
			}
			ui.Text(c.Read().Label).Style(attrs...)
		}
		if icon == nil {
			labelEl()
			return
		}
		if g.List {
			attrs = append(attrs, s.Basis(theme.IconDefault), s.Grow(1))
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center), s.Wrap(g.List)).Children(func() {
			glyph := ui.Icon(icon).Style(s.Size(theme.IconDefault), s.NoShrink(true), s.Dynamic(func() s.Attr {
				tok := g.Tokens.Get()
				ink := tok.Text.Muted.Mix(tok.Selection.Mark, progress())
				return s.Of(s.TextColor(ink), s.Disabled(s.TextColor(tok.Disabled.Icon)))
			}))
			if !g.Compact {
				// Keep the icon beside the first line when the title wraps.
				glyph.Style(s.AlignSelf(s.Start), s.MarginTop(2))
			}
			labelEl()
		})
	}
	if c.live {
		ui.DynamicOn(func() *ui.SVG { return c.Read().Icon }, func(icon *ui.SVG) {
			renderTitle(icon, true)
		})
	} else {
		renderTitle(c.Read().Icon, false)
	}
}
