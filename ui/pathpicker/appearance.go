package pathpicker

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultDialogWidth   float32 = 720
	defaultDialogHeight  float32 = 520
	defaultBrowserHeight float32 = 496
	placesRailWidth      float32 = 192
	narrowBreakpoint     float32 = 560
	entryRowHeight       float32 = 34
	compactRowHeight     float32 = 32
	entryRowGap          float32 = 2
	virtualRowThreshold          = 40
	virtualOverscan              = 6
	defaultMaxSuggest            = 7
	popoverMinWidth      float32 = 340
	popoverMaxHeight     float32 = 360
)

func resolveTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	tok := theme.TokensOf(c)
	if theme.AppearanceOf(c) == nil && appearance != nil && appearance.Theme == c.Theme() {
		tok = appearance.Tokens()
		tok.ReduceTransparency = c.Preferences().ReduceTransparency
	}
	return tok
}

func finitePositive(v, fallback float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return fallback
	}
	return v
}

func neutralFace(tok theme.Tokens, face ui.Color) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Surface.Canvas
	}
	return face
}

func dividerColor(tok theme.Tokens, highContrast bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Hairline
}

func quietBorderColor(tok theme.Tokens, highContrast bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

func compactFocusWidth(tok theme.Tokens) float32 {
	if tok.Focus.Width > theme.BorderWidthStrong {
		return tok.Focus.Width
	}
	return theme.BorderWidthBase
}

func oledControl(tok theme.Tokens, e ui.Element, framed, active bool, radius float32) {
	if tok.Mode != theme.AppearanceBlack {
		return
	}
	edge := ui.Transparent
	if framed {
		edge = tok.Border.Control
	}
	if active {
		edge = tok.Selection.Border
	} else if !e.IsDisabled() && (e.Hovered() || e.Focused() || e.Pressed()) {
		edge = tok.Border.Strong
	}
	width := theme.BorderWidthBase
	if !e.IsDisabled() && e.FocusVisible() {
		edge = tok.Focus.Ring
		width = compactFocusWidth(tok)
	}
	e.Background(tok.Surface.Canvas).BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		paintutil.InsideStroke(e, width, edge, radius)
	}
}

func styleSelectableRow(c *ui.Context, tok theme.Tokens, row ui.Element, active, hovered, pressed, disabled bool) {
	row.Radius(tok.Radius.Control)
	if disabled {
		row.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
		return
	}
	if tok.Mode == theme.AppearanceBlack {
		row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, ui.Transparent)
		if active {
			paintutil.InsideStroke(row, theme.BorderWidthBase, tok.Selection.Border, tok.Radius.Control)
			rtl := c.Direction() == ui.RightToLeft
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				x := r.X + 3
				if rtl {
					x = r.X + r.W - 6
				}
				vPad := min(float32(5), r.H*0.22)
				p.Fill(ui.Rect{X: x, Y: r.Y + vPad, W: 3, H: max(0, r.H-2*vPad)}, tok.Selection.Mark, 1.5)
			})
		} else if hovered || pressed {
			paintutil.InsideStroke(row, theme.BorderWidthBase, tok.Border.Strong, tok.Radius.Control)
		}
		return
	}
	tok.ApplyInteractiveIn(c, row, active, hovered, pressed)
}

func stylePlacesRow(tok theme.Tokens, row ui.Element, active, hovered, pressed, disabled bool) {
	row.Radius(tok.Radius.Control)
	if disabled {
		row.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
		return
	}
	if tok.Mode == theme.AppearanceBlack {
		row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, ui.Transparent)
		if active {
			paintutil.InsideStroke(row, theme.BorderWidthBase, tok.Border.Control, tok.Radius.Control)
		} else if hovered || pressed {
			paintutil.InsideStroke(row, theme.BorderWidthBase, tok.Border.Strong, tok.Radius.Control)
		}
		return
	}
	switch {
	case pressed:
		row.Background(tok.Surface.Pressed).Border(theme.BorderWidthBase, ui.Transparent)
	case active:
		row.Background(tok.Surface.Hover).Border(theme.BorderWidthBase, tok.Border.Subtle)
	case hovered:
		row.Background(tok.Surface.Hover).Border(theme.BorderWidthBase, ui.Transparent)
	default:
		row.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
	}
}

func forwardChevron(dir ui.Direction) *ui.SVG {
	if dir == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}
