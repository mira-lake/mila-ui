package calendar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	calendarCellBase = s.Of(
		s.Width(calendarDayCellWidth),
		s.Height(calendarDayCellHeight),
		s.MinWidth(0),
		s.Shrink(1),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	calendarCellHiddenAttr = s.Of(
		s.Opacity(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
	)
)

type calendarCellStyleKey struct {
	role         calendarcore.CellRole
	multiple     bool
	previewStart bool
	today        bool
	outside      bool
	subdued      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	edgeCol      int8
	rtl          bool
}

type calendarCellStyleCache struct {
	stamp uint64
	items map[calendarCellStyleKey]s.Attr
}

func (c *calendarCellStyleCache) attr(tok *theme.Tokens, stamp uint64, sn calendarCellSnap) s.Attr {
	if sn.hidden {
		return calendarCellHiddenAttr
	}
	if c.items == nil {
		c.items = make(map[calendarCellStyleKey]s.Attr, 24)
		c.stamp = stamp
	} else if c.stamp != stamp || len(c.items) >= 96 {
		clear(c.items)
		c.stamp = stamp
	}
	var edgeCol int8
	switch sn.col {
	case 0:
		edgeCol = -1
	case 6:
		edgeCol = 1
	}
	key := calendarCellStyleKey{
		role:         sn.role,
		multiple:     sn.multiple && sn.role == calendarcore.CellSelectedSingle,
		previewStart: sn.previewStart && sn.role == calendarcore.CellPreviewEnd,
		today:        sn.today,
		outside:      sn.outside && (sn.role == calendarcore.CellNormal || sn.role == calendarcore.CellPreviewMiddle),
		disabled:     sn.disabled,
		subdued:      sn.subdued,
		readOnly:     sn.readOnly,
		keyNav:       sn.keyNav,
		edgeCol:      edgeCol,
		rtl:          sn.rtl,
	}
	if cached, ok := c.items[key]; ok {
		return cached
	}
	radii := sn.radii(tok)
	restBg, restFg, _, _ := calendarCellColors(tok, tok.Native, sn, sn.disabled, false, false)
	restBorder := calendarCellBorder(tok, sn.role, sn.disabled)
	disBg, disFg, _, _ := calendarCellColors(tok, tok.Native, sn, true, false, false)
	disBorder := calendarCellBorder(tok, sn.role, true)

	var hoverAttr, pressAttr s.Attr
	if !sn.disabled && !sn.readOnly {
		if !sn.keyNav {
			hBg, hFg, _, _ := calendarCellColors(tok, tok.Native, sn, false, true, false)
			hoverAttr = s.Hover(s.Background(hBg), s.TextColor(hFg))
		}
		pBg, pFg, _, _ := calendarCellColors(tok, tok.Native, sn, false, false, true)
		pressAttr = s.Pressed(s.Background(pBg), s.TextColor(pFg))
	}
	attr := s.Of(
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
	c.items[key] = attr
	return attr
}

func (c *calendarCellStyleCache) clear() {
	clear(c.items)
}

type calendarCellSnap struct {
	hidden       bool
	dateNum      int
	text         string
	label        string
	role         calendarcore.CellRole
	multiple     bool
	previewStart bool
	today        bool
	outside      bool
	subdued      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	stop         bool
	col          int
	rtl          bool
}

func (sn calendarCellSnap) radii(tok *theme.Tokens) [4]float32 {
	radius := tok.Radius.Control
	if sn.multiple && sn.role == calendarcore.CellSelectedSingle {
		radius = tok.Radius.Pill
	}
	return calendarcore.CellRadii(radius, sn.role, sn.previewStart, sn.col, sn.rtl)
}

func isSolidCalendarRole(role calendarcore.CellRole) bool {
	return role == calendarcore.CellSelectedSingle || role == calendarcore.CellRangeStart || role == calendarcore.CellRangeEnd
}

func paintCalendarFocusRing(p *ui.Painter, style themerecipe.CalendarFocusPlan, r ui.Rect, radius float32, solid bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	t := p.Theme()
	ring := paintutil.Color(t, style.Ring)
	p.Border(r, ring, style.Width, radius)
	if solid {
		inner := ui.Rect{X: r.X + style.Width, Y: r.Y + style.Width, W: r.W - 2*style.Width, H: r.H - 2*style.Width}
		if inner.W > 0 && inner.H > 0 {
			sep := paintutil.Color(t, style.Separator)
			p.Border(inner, sep, 1.5, max(0, radius-style.Width))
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

func calendarCellWeight(cfg calendarCellSnap, disabled bool) s.Weight {
	if disabled {
		return s.Medium
	}
	if isSolidCalendarRole(cfg.role) || cfg.today {
		return s.Semibold
	}
	return s.Medium
}

func calendarCellBorder(tok *theme.Tokens, role calendarcore.CellRole, disabled bool) s.Attr {
	if disabled {
		switch role {
		case calendarcore.CellSelectedSingle, calendarcore.CellRangeStart, calendarcore.CellRangeEnd, calendarcore.CellPreviewEnd:
			return s.Of(s.BorderWidth(1), s.BorderColor(tok.Disabled.Border))
		case calendarcore.CellRangeMiddle, calendarcore.CellPreviewMiddle:
			return themerecipe.RangeMiddleBorder(tok)
		}
		return s.Attr{}
	}
	switch role {
	case calendarcore.CellRangeMiddle:
		return themerecipe.RangeMiddleBorder(tok)
	case calendarcore.CellPreviewMiddle:
		return s.Of(s.BorderStyle(s.Dashed), s.BorderColor(tok.Selection.Outline), s.BorderWidth(theme.BorderWidthBase, 0))
	case calendarcore.CellPreviewEnd:
		return s.Of(s.BorderStyle(s.Dashed), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Selection.Border))
	default:
		return s.Attr{}
	}
}

func calendarCellColors(tok *theme.Tokens, native *ui.Theme, cfg calendarCellSnap, disabled, hovered, pressed bool) (bg, fg, todayDot s.Color, solid bool) {
	fg, bg = tok.Text.Primary, s.Transparent

	switch {
	case disabled:
		fg = tok.Disabled.Text
		if cfg.today {
			todayDot = tok.Disabled.Icon
		}
		if cfg.role != calendarcore.CellNormal {
			bg = tok.Selection.Surface
		}
	case isSolidCalendarRole(cfg.role):
		solid = true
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
	case cfg.role == calendarcore.CellPreviewMiddle:
		bg = tok.Surface.Hover
		if cfg.outside {
			fg = tok.Text.Tertiary
		}
	case cfg.role == calendarcore.CellPreviewEnd:
		bg = tok.Selection.SurfaceHover
		if pressed {
			bg = tok.Selection.SurfacePressed
		}
		fg = tok.Selection.Text
	default:
		if cfg.today {
			fg = tok.Action.InlineText
			todayDot = tok.Action.InlineText
		} else if cfg.outside {
			fg = tok.Text.Tertiary
		} else if cfg.subdued && !hovered && !pressed {
			fg = tok.Text.Secondary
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
			todayDot = fg
		}
	}
	return bg, fg, todayDot, solid
}

func calendarCellRepaintStamp(tokStamp uint64, sn calendarCellSnap, foc, vis bool) uint64 {
	var bits uint64
	bits |= uint64(sn.role) & 0xF
	bits |= (uint64(sn.col) & 0xF) << 4
	if sn.hidden {
		bits |= 1 << 8
	}
	if sn.multiple {
		bits |= 1 << 9
	}
	if sn.previewStart {
		bits |= 1 << 10
	}
	if sn.today {
		bits |= 1 << 11
	}
	if sn.outside {
		bits |= 1 << 12
	}
	if sn.disabled {
		bits |= 1 << 13
	}
	if sn.readOnly {
		bits |= 1 << 14
	}
	if sn.keyNav {
		bits |= 1 << 15
	}
	if sn.rtl {
		bits |= 1 << 16
	}
	if foc {
		bits |= 1 << 17
	}
	if vis {
		bits |= 1 << 18
	}
	h := stampInit()
	h = stampUint64(h, tokStamp)
	h = stampUint64(h, bits)
	return h
}

func calendarPaintTokens(p *ui.Painter, base *theme.Tokens) *theme.Tokens {
	if p == nil || p.Theme() == nil {
		if base != nil {
			return base
		}
		return theme.TokensPtrFor(nil)
	}
	winActive := true
	if cur := ui.Current(); cur != nil {
		winActive = cur.WindowActive().Peek()
	}
	tok, _ := paintutil.LiveTokens(p, base, nil, winActive)
	return tok
}

func buildCalendarCell(
	pulse *choiceface.CellPulse,
	styleCache *calendarCellStyleCache,
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	snapMemo ui.Reader[calendarCellSnap],
	onHover func(bool),
	captureTarget func() func() bool,
	onClick func(),
) ui.Element {
	alive := mount.Alive()
	b := ui.ButtonBase().
		OnKey(mount.RepeatActivation).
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
			return calendarCellHiddenAttr
		}
		return styleCache.attr(tokens.Get(), tokenStamp.Get(), sn)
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
		tok := calendarPaintTokens(p, tokens.Peek())
		dis := sn.disabled || p.Disabled()
		hov := !dis && !sn.readOnly && !sn.keyNav && p.Hovered()
		prs := !dis && !sn.readOnly && p.Pressed()
		bg, _, dot, solid := calendarCellColors(tok, p.Theme(), sn, dis, hov, prs)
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
		tok := calendarPaintTokens(p, tokens.Peek())
		radii := sn.radii(tok)
		ringRadius := max(radii[0], radii[1], radii[2], radii[3])
		paintCalendarFocusRing(p, themerecipe.CalendarFocus(tok), r, ringRadius, isSolidCalendarRole(sn.role))
	})

	repaintReady := false
	readers.WatchUint64(func() uint64 {
		return calendarCellRepaintStamp(tokenStamp.Get(), snapMemo.Get(), b.Focused(), b.FocusVisible())
	}, func(_, _ uint64) {
		if !repaintReady {
			repaintReady = true
			return
		}
		if b.Valid() {
			b.Repaint()
		}
	})

	b.Children(func() {
		ui.Text(func() string {
			sn := snapMemo.Get()
			if sn.hidden {
				return ""
			}
			return sn.text
		}).Style(
			s.FontFeatures("tnum"),
			s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
			s.FontWeight(func() s.Weight {
				sn := snapMemo.Get()
				return calendarCellWeight(sn, sn.disabled)
			}),
			ui.LivePose(func() s.Transform {
				amount := pulse.Get(b)
				if amount == 0 || !snapMemo.Get().role.AccessSelected() {
					return s.Transform{}
				}
				return s.Transform{Scale: 1 + 0.09*amount}
			}),
		)
	})

	if onHover != nil {
		b.OnHover(onHover)
	}
	if onClick != nil {
		blocked := mount.GuardTargetRelease(b, captureTarget)
		b.OnClick(func() {
			if blocked() {
				return
			}
			before := snapMemo.Peek()
			canPulse := !before.hidden && !before.disabled && !before.readOnly
			onClick()
			if !canPulse || !*alive || !b.Valid() {
				return
			}
			after := snapMemo.Peek()
			if !after.hidden && !after.disabled && !after.readOnly &&
				after.dateNum == before.dateNum &&
				after.role.AccessSelected() {
				pulse.Play(b)
			} else if after.dateNum != before.dateNum || pulse.Peek(b) != 0 {
				pulse.Play(ui.Element{})
			}
		})
	}
	return b
}

func calendarSelectionFace(tok *theme.Tokens, hovered, pressed bool) s.Color {
	switch {
	case pressed:
		return tok.Selection.SurfacePressed
	case hovered:
		return tok.Selection.SurfaceHover
	default:
		return tok.Selection.Surface
	}
}
