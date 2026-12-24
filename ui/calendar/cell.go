package calendar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var calendarCellBase = s.Of(
	s.Width(calendarDayCellWidth),
	s.Height(calendarDayCellHeight),
	s.MinWidth(0),
	s.Shrink(1),
	s.Padding(0),
	s.Align(s.Center),
	s.Justify(s.Center),
)

type calendarCellSnap struct {
	hidden       bool
	text         string
	label        string
	role         calendarcore.CellRole
	multiple     bool
	previewStart bool
	today        bool
	outside      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	stop         bool
	col          int
	rtl          bool
}

func (sn *calendarCellSnap) radii(tok *theme.Tokens) [4]float32 {
	radius := tok.Radius.Control
	if sn.multiple && sn.role == calendarcore.CellSelectedSingle {
		radius = tok.Radius.Pill
	}
	return calendarcore.CellRadii(radius, sn.role, sn.previewStart, sn.col, sn.rtl)
}

type calendarFocusRingStyle struct {
	ring, sep s.Color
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
	t := p.Theme()
	ring := paintutil.Color(t, style.ring)
	p.Border(r, ring, style.width, radius)
	if solid {
		inner := ui.Rect{X: r.X + style.width, Y: r.Y + style.width, W: r.W - 2*style.width, H: r.H - 2*style.width}
		if inner.W > 0 && inner.H > 0 {
			sep := paintutil.Color(t, style.sep)
			p.Border(inner, sep, 1.5, max(0, radius-style.width))
		}
	}
}

func paintCalendarTodayDot(p *ui.Painter, r ui.Rect, dotColor s.Color) {
	dotColor = paintutil.Color(p.Theme(), dotColor)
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

func calendarCellResolved(tok theme.Tokens, native *ui.Theme, cfg calendarCellSnap, disabled, hovered, pressed bool) (bg, fg, todayDot s.Color, weight s.Weight, borderAttr s.Attr, solid bool) {
	fg, bg = tok.Text.Primary, s.Transparent
	weight = s.Medium

	switch {
	case disabled:
		fg = tok.Disabled.Text
		if cfg.today {
			todayDot = tok.Disabled.Icon
		}
		switch cfg.role {
		case calendarcore.CellSelectedSingle, calendarcore.CellRangeStart, calendarcore.CellRangeEnd, calendarcore.CellPreviewEnd:
			bg = tok.Selection.Surface
			borderAttr = s.Of(s.BorderWidth(1), s.BorderColor(tok.Disabled.Border))
		case calendarcore.CellRangeMiddle, calendarcore.CellPreviewMiddle:
			bg = tok.Selection.Surface
			if tok.HighContrast {
				borderAttr = s.Of(s.BorderColor(tok.Selection.Border), s.BorderWidth(1, 0, 1, 0))
			} else if tok.Traits.StrokeElevation {
				borderAttr = s.Of(s.BorderColor(tok.Border.Subtle), s.BorderWidth(1, 0, 1, 0))
			}
		}
	case cfg.role == calendarcore.CellSelectedSingle || cfg.role == calendarcore.CellRangeStart || cfg.role == calendarcore.CellRangeEnd:
		solid = true
		weight = s.Semibold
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
			borderAttr = s.Of(s.BorderColor(tok.Selection.Border), s.BorderWidth(1, 0, 1, 0))
		} else if tok.Traits.StrokeElevation {
			borderAttr = s.Of(s.BorderColor(tok.Border.Subtle), s.BorderWidth(1, 0, 1, 0))
		}
	case cfg.role == calendarcore.CellPreviewMiddle:
		bg = tok.Surface.Hover
		if cfg.outside {
			fg = tok.Text.Tertiary
		}
		borderAttr = s.Of(s.BorderStyle(s.Dashed), s.BorderColor(tok.Selection.Outline), s.BorderWidth(theme.BorderWidthBase, 0))
	case cfg.role == calendarcore.CellPreviewEnd:
		bg = tok.Selection.SurfaceHover
		if pressed {
			bg = tok.Selection.SurfacePressed
		}
		fg = tok.Selection.Text
		borderAttr = s.Of(s.BorderStyle(s.Dashed), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Selection.Border))
	default:
		if cfg.today {
			fg = tok.Action.InlineText
			weight = s.Semibold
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

	if cfg.today && !disabled {
		switch cfg.role {
		case calendarcore.CellRangeMiddle, calendarcore.CellPreviewMiddle, calendarcore.CellPreviewEnd:
			overlayBg := theme.Composite(paintutil.Color(native, tok.Surface.Overlay), theme.ContrastPole(paintutil.Color(native, tok.Surface.Canvas)))
			backdrop := theme.Composite(paintutil.Color(native, bg), overlayBg)
			fg = paintutil.FitInk(paintutil.Color(native, tok.Action.InlineText), backdrop, theme.ContrastNormalText, paintutil.Color(native, tok.Selection.Text))
			todayDot, weight = fg, s.Semibold
		}
	}
	return bg, fg, todayDot, weight, borderAttr, solid
}

func buildCalendarCell(
	pulse *choiceface.CellPulse,
	tokens ui.Reader[*theme.Tokens],
	snapMemo ui.Reader[*calendarCellSnap],
	onHover func(bool),
	onClick func(),
) ui.Element {
	b := ui.ButtonBase().
		BaseStyle(calendarCellBase).
		DimDisabled(false).
		FocusRing(false).
		Label(func() string { return snapMemo.Get().label }).
		AccessSelected(func() bool { return snapMemo.Get().role.AccessSelected() }).
		Disabled(func() bool {
			sn := snapMemo.Get()
			return sn.hidden || sn.disabled
		}).
		ReadOnly(func() bool { return snapMemo.Get().readOnly })

	readers.WatchBool(func() bool {
		sn := snapMemo.Get()
		return !sn.hidden && sn.stop
	}, func(stop, _ bool) {
		if b.Valid() {
			b.TabStop(stop)
		}
	})

	b.Style(s.Dynamic(func() s.Attr {
		sn := snapMemo.Get()
		if sn.hidden {
			return s.Of(
				s.Opacity(0),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
			)
		}
		tok := tokens.Get()
		radii := sn.radii(tok)
		restBg, restFg, _, _, restBorder, _ := calendarCellResolved(*tok, tok.Native, *sn, sn.disabled, false, false)
		disBg, disFg, _, _, disBorder, _ := calendarCellResolved(*tok, tok.Native, *sn, true, false, false)

		var hoverAttr, pressAttr s.Attr
		if !sn.disabled && !sn.readOnly {
			if !sn.keyNav {
				hBg, hFg, _, _, _, _ := calendarCellResolved(*tok, tok.Native, *sn, false, true, false)
				hoverAttr = s.Hover(s.Background(hBg), s.TextColor(hFg))
			}
			pBg, pFg, _, _, _, _ := calendarCellResolved(*tok, tok.Native, *sn, false, false, true)
			pressAttr = s.Pressed(s.Background(pBg), s.TextColor(pFg))
		}

		return s.Of(
			s.Opacity(1),
			s.Radius(radii[0], radii[1], radii[2], radii[3]),
			s.Background(restBg),
			s.TextColor(restFg),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			restBorder,
			hoverAttr,
			pressAttr,
			s.Disabled(
				s.Background(disBg),
				s.TextColor(disFg),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				disBorder,
			),
		)
	}))

	b.PassThrough(func() bool { return snapMemo.Get().hidden })
	b.IgnoreInput(func() bool { return snapMemo.Get().hidden })
	b.AccessHidden(func() bool { return snapMemo.Get().hidden })

	b.Draw(func(p *ui.Painter, r ui.Rect) {
		sn := snapMemo.Peek()
		expand := pulse.Peek(b) * 1.25
		if sn.hidden || (!sn.today && expand == 0) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		dis := sn.disabled || p.Disabled()
		hov := !dis && !sn.readOnly && !sn.keyNav && p.Hovered()
		prs := !dis && !sn.readOnly && p.Pressed()
		bg, _, dot, _, _, solid := calendarCellResolved(*tok, p.Theme(), *sn, dis, hov, prs)
		if solid && expand > 0 {
			radii := sn.radii(tok)
			box := ui.Rect{X: r.X - expand, Y: r.Y - expand, W: r.W + 2*expand, H: r.H + 2*expand}
			p.FillRadii(box, radii, bg)
		}
		if dot.A != 0 {
			paintCalendarTodayDot(p, r, dot)
		}
	})

	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		sn := snapMemo.Peek()
		if sn.hidden || sn.disabled || p.Disabled() {
			return
		}
		focused := ui.Untrack(b.Focused)
		focusVis := ui.Untrack(b.FocusVisible)
		if !focused || (!focusVis && !sn.keyNav) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		radii := sn.radii(tok)
		ringRadius := max(radii[0], radii[1], radii[2], radii[3])
		solid := sn.role == calendarcore.CellSelectedSingle || sn.role == calendarcore.CellRangeStart || sn.role == calendarcore.CellRangeEnd
		paintCalendarFocusRing(p, resolveCalendarFocusRingStyle(*tok), r, ringRadius, solid)
	})

	paintutil.RepaintOn(func() any {
		return struct {
			stamp uint64
			snap  *calendarCellSnap
			foc   bool
			vis   bool
		}{
			stamp: paintutil.TokenStamp(tokens.Get()),
			snap:  snapMemo.Get(),
			foc:   b.Focused(),
			vis:   b.FocusVisible(),
		}
	}, b)

	b.Children(func() {
		ui.Text(func() string {
			sn := snapMemo.Get()
			if sn.hidden {
				return ""
			}
			return sn.text
		}).Style(ui.LivePose(func() s.Transform {
			amount := pulse.Get(b)
			if amount == 0 || !snapMemo.Get().role.AccessSelected() {
				return s.Transform{}
			}
			return s.Transform{Scale: 1 + 0.09*amount}
		}), s.Dynamic(func() s.Attr {
			sn := snapMemo.Get()
			tok := tokens.Get()
			_, _, _, weight, _, _ := calendarCellResolved(*tok, tok.Native, *sn, sn.disabled, false, false)
			return s.Of(
				s.FontSize(tok.Typography.Body),
				s.FontWeight(weight),
				s.FontFeatures("tnum"),
			)
		}))
	})

	if onHover != nil {
		b.OnHover(onHover)
	}
	if onClick != nil {
		mount.BindGuardedClick(b, nil, func() {
			sn := snapMemo.Peek()
			if !sn.hidden && !sn.disabled && !sn.readOnly {
				pulse.Play(b)
			}
			onClick()
		})
	}
	return b
}

func calendarSelectionFace(tok theme.Tokens, hovered, pressed bool) s.Color {
	switch {
	case pressed:
		return tok.Selection.SurfacePressed
	case hovered:
		return tok.Selection.SurfaceHover
	default:
		return tok.Selection.Surface
	}
}
