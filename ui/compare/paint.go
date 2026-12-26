package compare

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type comparePalette struct {
	lineCore   s.Color
	lineCase   s.Color
	handleFill s.Color
	handleEdge s.Color
	handleInk  s.Color
	peekFill   s.Color
	peekEdge   s.Color
	peekMark   s.Color
	focus      theme.FocusTokens
}

func resolveComparePalette(tok *theme.Tokens, disabled bool) comparePalette {
	if disabled {
		return comparePalette{
			lineCore:   tok.Disabled.Border,
			lineCase:   tok.Disabled.Surface,
			handleFill: tok.Disabled.Surface,
			handleEdge: tok.Disabled.Border,
			handleInk:  tok.Disabled.Icon,
			peekFill:   tok.Disabled.Surface,
			peekEdge:   tok.Disabled.Border,
			peekMark:   tok.Disabled.Icon,
			focus:      tok.Focus,
		}
	}

	lineCore := tok.Text.Primary
	lineCase := tok.Surface.OverlayOpaque
	handleEdge := tok.Border.Floating
	if tok.Mode == theme.AppearanceDark {
		lineCase = tok.Surface.Scrim
	} else if tok.Traits.FlatRestingSurfaces {
		lineCase = tok.Surface.Canvas
	}
	if tok.Traits.StrongBorders {
		handleEdge = tok.Border.Strong
	}

	return comparePalette{
		lineCore:   lineCore,
		lineCase:   lineCase,
		handleFill: tok.Surface.Overlay,
		handleEdge: handleEdge,
		handleInk:  tok.Text.Primary,
		peekFill:   tok.Surface.Overlay,
		peekEdge:   handleEdge,
		peekMark:   tok.Text.Secondary,
		focus:      tok.Focus,
	}
}

type dividerPaintParams struct {
	shown        float32
	railHidden   bool
	handleOnly   bool
	radius       float32
	rtl          bool
	edge         comparecore.EdgeBehavior
	hoverLevel   float32
	pressLevel   float32
	focused      bool
	highContrast bool
	chevronPath  *ui.Path
}

func fromUIRect(r ui.Rect) comparecore.Rect {
	return comparecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func toUIRect(r comparecore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func paintCompareDivider(p *ui.Painter, r ui.Rect, pal comparePalette, params dividerPaintParams) {
	focusWidth := pal.focus.Width
	if focusWidth <= 0 {
		focusWidth = theme.BorderWidthStrong
	}
	layout := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:       fromUIRect(r),
		Shown:        params.shown,
		HandleOnly:   params.handleOnly,
		RailHidden:   params.railHidden,
		Radius:       params.radius,
		RTL:          params.rtl,
		Edge:         params.edge,
		Hover:        params.hoverLevel,
		Press:        params.pressLevel,
		Focused:      params.focused,
		HighContrast: params.highContrast,
		FocusWidth:   focusWidth,
		FocusOffset:  pal.focus.Offset,
		FocusHasHalo: pal.focus.Halo.A > 0,
	})
	if layout.FrameFocus.Visible {
		paintFocusRing(p, layout.FrameFocus, pal.focus)
	}
	if layout.Line.Visible {
		paintDividerLine(p, layout.Line, pal)
	}
	if layout.Handle.Visible {
		paintCenterHandle(p, layout.Handle, pal, params.chevronPath)
	}
	if layout.Peek.Visible {
		paintEdgePeekTab(p, layout.Peek, pal)
	}
}

func paintDividerLine(p *ui.Painter, line comparecore.DividerLineLayout, pal comparePalette) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.lineCase)
	lineCore := paintutil.Color(t, pal.lineCore)
	p.Fill(toUIRect(line.CaseRect), lineCase.Alpha(line.Alpha), 0)
	p.Fill(toUIRect(line.CoreRect), lineCore.Alpha(line.Alpha), 0)
}

func paintCenterHandle(p *ui.Painter, h comparecore.CenterHandleLayout, pal comparePalette, chevronPath *ui.Path) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.lineCase)
	handleFill := paintutil.Color(t, pal.handleFill)
	handleEdge := paintutil.Color(t, pal.handleEdge)
	handleInk := paintutil.Color(t, pal.handleInk)

	p.Fill(toUIRect(h.Collar), lineCase.Alpha(h.Alpha), h.CollarRadius)

	edge := handleEdge
	if h.PressMix > 0.01 {
		edge = edge.Mix(handleInk, h.PressMix)
	}
	box := toUIRect(h.Box)
	p.Fill(box, handleFill.Alpha(h.Alpha), h.Radius)
	p.Border(box, edge.Alpha(h.Alpha), theme.BorderWidthBase, h.Radius)

	if chevronPath == nil {
		chevronPath = &ui.Path{}
	}
	chevronPath.Reset()
	for _, chev := range h.Chevrons {
		chevronPath.MoveTo(chev[0].X, chev[0].Y)
		chevronPath.LineTo(chev[1].X, chev[1].Y)
		chevronPath.LineTo(chev[2].X, chev[2].Y)
	}
	p.StrokePath(chevronPath, h.ChevronStroke, handleInk.Alpha(h.Alpha))

	if h.Focus.Visible {
		paintFocusRing(p, h.Focus, pal.focus)
	}
}

func paintEdgePeekTab(p *ui.Painter, tab comparecore.EdgePeekLayout, pal comparePalette) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.lineCase)
	peekFill := paintutil.Color(t, pal.peekFill)
	peekEdge := paintutil.Color(t, pal.peekEdge)
	peekMark := paintutil.Color(t, pal.peekMark)
	handleInk := paintutil.Color(t, pal.handleInk)

	p.Fill(toUIRect(tab.Collar), lineCase.Alpha(tab.Alpha), tab.CollarRadius)

	edge := peekEdge
	if tab.EdgeMix > 0 {
		edge = edge.Mix(handleInk, tab.EdgeMix)
	}
	box := toUIRect(tab.Box)
	p.Fill(box, peekFill.Alpha(tab.Alpha), tab.Radius)
	p.Border(box, edge.Alpha(tab.Alpha), theme.BorderWidthBase, tab.Radius)
	p.Fill(toUIRect(tab.Bar), peekMark.Alpha(tab.Alpha), tab.BarRadius)

	if tab.Focus.Visible {
		paintFocusRing(p, tab.Focus, pal.focus)
	}
}

func paintFocusRing(p *ui.Painter, ring comparecore.FocusRingLayout, focus theme.FocusTokens) {
	t := p.Theme()
	ringColor := paintutil.Color(t, focus.Ring)
	haloColor := paintutil.Color(t, focus.Halo)
	if ring.Alpha < 1 {
		ringColor = ringColor.Alpha(ring.Alpha)
		haloColor = haloColor.Alpha(ring.Alpha)
	}
	if ring.HasHalo {
		p.Border(toUIRect(ring.Halo), haloColor, ring.HaloWidth, ring.HaloRadius)
	}
	p.Border(toUIRect(ring.Ring), ringColor, ring.RingWidth, ring.RingRadius)
}

func paintWipeSweepLine(p *ui.Painter, r ui.Rect, shown float32, rtl bool, pal comparePalette) {
	line := comparecore.ComputeWipeSweepLine(fromUIRect(r), shown, rtl)
	if !line.Visible {
		return
	}
	paintDividerLine(p, line, pal)
}
