package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type calendarCellRole uint8

const (
	cellNormal calendarCellRole = iota
	cellSelectedSingle
	cellRangeStart
	cellRangeEnd
	cellRangeMiddle
	cellPreviewMiddle
	cellPreviewEnd
)

type calendarCellConfig struct {
	role         calendarCellRole
	previewStart bool
	today        bool
	outside      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	col          int
	rtl          bool
}

func resolveCalendarCellRole(v CalendarValue, day time.Time, selected, confirmedSpan, previewSpan bool, previewRange DateRange, previewEnd time.Time) (calendarCellRole, bool) {
	if confirmedSpan {
		switch {
		case sameDate(day, v.Start):
			return cellRangeStart, false
		case sameDate(day, v.End):
			return cellRangeEnd, false
		case dateNumber(day) > dateNumber(v.Start) && dateNumber(day) < dateNumber(v.End):
			return cellRangeMiddle, false
		}
	}
	if previewSpan {
		switch {
		case sameDate(day, v.Start):
			if sameDate(day, previewRange.Start) {
				return cellRangeStart, false
			}
			return cellRangeEnd, false
		case sameDate(day, previewEnd):
			return cellPreviewEnd, sameDate(day, previewRange.Start)
		case dateNumber(day) > dateNumber(previewRange.Start) && dateNumber(day) < dateNumber(previewRange.End):
			return cellPreviewMiddle, false
		}
	}
	if selected {
		return cellSelectedSingle, false
	}
	return cellNormal, false
}

func calendarCellRadii(base float32, role calendarCellRole, previewStart bool, col int, rtl bool) [4]float32 {
	roundAll := [4]float32{base, base, base, base}
	roundLeft := [4]float32{base, 0, 0, base}
	roundRight := [4]float32{0, base, base, 0}
	if rtl {
		roundLeft, roundRight = roundRight, roundLeft
	}
	switch role {
	case cellRangeStart:
		if col == 6 {
			return roundAll
		}
		return roundLeft
	case cellRangeEnd:
		if col == 0 {
			return roundAll
		}
		return roundRight
	case cellPreviewEnd:
		if previewStart {
			if col == 6 {
				return roundAll
			}
			return roundLeft
		}
		if col == 0 {
			return roundAll
		}
		return roundRight
	case cellRangeMiddle, cellPreviewMiddle:
		return [4]float32{0, 0, 0, 0}
	default:
		return roundAll
	}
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
	accessSelected := cfg.role == cellSelectedSingle || cfg.role == cellRangeStart || cfg.role == cellRangeEnd || cfg.role == cellRangeMiddle
	baseRadius := tok.Radius.Control
	radii := calendarCellRadii(baseRadius, cfg.role, cfg.previewStart, cfg.col, cfg.rtl)
	b := ui.ButtonBase(c).Size(calendarDayCellWidth, calendarDayCellHeight).MinWidth(0).Shrink(1).Padding(0).Center().
		Radius(radii[0], radii[1], radii[2], radii[3]).
		Label(label).AccessSelected(accessSelected).Disabled(cfg.disabled).ReadOnly(cfg.readOnly).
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
		case cellSelectedSingle, cellRangeStart, cellRangeEnd, cellPreviewEnd:
			bg = tok.Selection.Surface
			b.Border(1, tok.Disabled.Border)
		case cellRangeMiddle, cellPreviewMiddle:
			bg = tok.Selection.Surface
			if tok.HighContrast {
				b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
			} else if tok.Mode == theme.AppearanceBlack {
				b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
			}
		}
	case cfg.role == cellSelectedSingle || cfg.role == cellRangeStart || cfg.role == cellRangeEnd:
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
	case cfg.role == cellRangeMiddle:
		bg = calendarSelectionFace(tok, hovered, pressed)
		fg = tok.Selection.Text
		if tok.HighContrast {
			b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
		} else if tok.Mode == theme.AppearanceBlack {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == cellPreviewMiddle:
		bg = tok.Selection.Surface
		if cfg.outside {
			fg = tok.Text.Tertiary
		}
		if tok.HighContrast {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == cellPreviewEnd:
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
		case cellRangeMiddle, cellPreviewMiddle, cellPreviewEnd:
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
