package calendar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type calendarCellConfig struct {
	role         calendarcore.CellRole
	previewStart bool
	today        bool
	outside      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	col          int
	rtl          bool
}

type calendarFocusRingStyle struct {
	ring, sep ui.Color
	width     float32
}

func resolveCalendarFocusRingStyle(tok theme.Tokens) calendarFocusRingStyle {
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	sep := tok.Action.OnPrimary
	if tok.Mode != theme.AppearanceLight {
		sep = tok.Surface.Canvas
	}
	return calendarFocusRingStyle{ring: tok.Focus.Ring, sep: sep, width: width}
}

func paintCalendarFocusRing(p *ui.Painter, style calendarFocusRingStyle, r ui.Rect, radius float32, solid bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	p.Stroke(r, style.ring, radius, style.width)
	if solid {
		inner := ui.Rect{X: r.X + style.width, Y: r.Y + style.width, W: r.W - 2*style.width, H: r.H - 2*style.width}
		if inner.W > 0 && inner.H > 0 {
			p.Stroke(inner, style.sep, max(0, radius-style.width), 1.5)
		}
	}
}

func paintCalendarTodayDot(p *ui.Painter, r ui.Rect, dotColor ui.Color) {
	if r.W <= 0 || r.H <= 0 || dotColor.A == 0 {
		return
	}
	const dot = float32(3.5)
	p.Fill(ui.Rect{
		X: r.X + (r.W-dot)/2,
		Y: r.Y + r.H - dot - 4,
		W: dot,
		H: dot,
	}, dotColor, dot/2)
}

func calendarCell(c *ui.Context, tok theme.Tokens, text, label string, cfg calendarCellConfig) ui.Element {
	radii := calendarcore.CellRadii(tok.Radius.Control, cfg.role, cfg.previewStart, cfg.col, cfg.rtl)
	b := ui.ButtonBase(c).Size(calendarDayCellWidth, calendarDayCellHeight).MinWidth(0).Shrink(1).Padding(0).Center().
		Radius(radii[0], radii[1], radii[2], radii[3]).
		Label(label).AccessSelected(cfg.role.AccessSelected()).Disabled(cfg.disabled).ReadOnly(cfg.readOnly).
		FocusRing(false)

	hovered := !cfg.readOnly && !cfg.keyNav && b.Hovered()
	pressed := !cfg.readOnly && b.Pressed()
	fg, bg := tok.Text.Primary, ui.Transparent
	weight := 500
	solid := false
	var todayDot ui.Color

	switch {
	case b.IsDisabled():
		fg = tok.Disabled.Text
		if cfg.today {
			todayDot = tok.Disabled.Icon
		}
		switch cfg.role {
		case calendarcore.CellSelectedSingle, calendarcore.CellRangeStart, calendarcore.CellRangeEnd, calendarcore.CellPreviewEnd:
			bg = tok.Selection.Surface
			b.Border(1, tok.Disabled.Border)
		case calendarcore.CellRangeMiddle, calendarcore.CellPreviewMiddle:
			bg = tok.Selection.Surface
			if tok.HighContrast {
				b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
			} else if tok.Traits.StrokeElevation {
				b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
			}
		}
	case cfg.role == calendarcore.CellSelectedSingle || cfg.role == calendarcore.CellRangeStart || cfg.role == calendarcore.CellRangeEnd:
		solid = true
		weight = 600
		fg = tok.Action.OnPrimary
		switch {
		case pressed:
			bg = tok.Action.PrimaryPressed
		case hovered:
			bg = tok.Action.PrimaryHover
		default:
			bg = tok.Action.Primary
		}
		if cfg.today {
			todayDot = tok.Action.OnPrimary
		}
	case cfg.role == calendarcore.CellRangeMiddle:
		bg = calendarSelectionFace(tok, hovered, pressed)
		fg = tok.Selection.Text
		if tok.HighContrast {
			b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
		} else if tok.Traits.StrokeElevation {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == calendarcore.CellPreviewMiddle:
		bg = tok.Selection.Surface
		if cfg.outside {
			fg = tok.Text.Tertiary
		}
		if tok.HighContrast {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == calendarcore.CellPreviewEnd:
		bg = tok.Selection.SurfaceHover
		if pressed {
			bg = tok.Selection.SurfacePressed
		}
		fg = tok.Selection.Text
		b.Border(1, tok.Selection.Border)
	default:
		if cfg.today {
			fg = tok.Action.InlineText
			weight = 600
			todayDot = tok.Action.InlineText
		} else if cfg.outside {
			fg = tok.Text.Tertiary
		}
		switch {
		case pressed:
			bg = tok.Surface.Pressed
		case hovered:
			bg = tok.Surface.Hover
		}
	}

	if cfg.today && !b.IsDisabled() {
		switch cfg.role {
		case calendarcore.CellRangeMiddle, calendarcore.CellPreviewMiddle, calendarcore.CellPreviewEnd:
			overlay := theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas))
			backdrop := theme.Composite(bg, overlay)
			fg = paintutil.FitInk(tok.Action.InlineText, backdrop, theme.ContrastNormalText, tok.Selection.Text)
			todayDot, weight = fg, 600
		}
	}

	b.Background(bg).TextColor(fg)
	if todayDot.A != 0 {
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			paintCalendarTodayDot(p, r, todayDot)
		})
	}
	if !b.IsDisabled() && b.Focused() && (b.FocusVisible() || cfg.keyNav) {
		ringRadius := max(radii[0], radii[1], radii[2], radii[3])
		ringStyle := resolveCalendarFocusRingStyle(tok)
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			paintCalendarFocusRing(p, ringStyle, r, ringRadius, solid)
		})
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(tok.Typography.Body).FontWeight(weight).FontFeatures("tnum").TextColor(fg)
	})
	return b
}

func calendarSelectionFace(tok theme.Tokens, hovered, pressed bool) ui.Color {
	switch {
	case pressed:
		return tok.Selection.SurfacePressed
	case hovered:
		return tok.Selection.SurfaceHover
	default:
		return tok.Selection.Surface
	}
}
