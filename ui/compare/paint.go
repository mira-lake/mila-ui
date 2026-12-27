package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveComparePalette(tok *theme.Tokens, disabled bool) themerecipe.CompareDividerPlan {
	return themerecipe.CompareDivider(tok, disabled)
}

type dividerPaintParams struct {
	shown       float32
	railHidden  bool
	handleOnly  bool
	radius      float32
	rtl         bool
	edge        comparecore.EdgeBehavior
	hoverLevel  float32
	pressLevel  float32
	focused     bool
	chevronPath *ui.Path
}

func fromUIRect(r ui.Rect) comparecore.Rect {
	return comparecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func toUIRect(r comparecore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func paintCompareDivider(p *ui.Painter, r ui.Rect, pal themerecipe.CompareDividerPlan, params dividerPaintParams) {
	focusWidth := pal.Focus.Width
	if focusWidth <= 0 {
		focusWidth = theme.BorderWidthStrong
	}
	layout := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:     fromUIRect(r),
		Shown:      params.shown,
		HandleOnly: params.handleOnly,
		RailHidden: params.railHidden,
		Radius:     params.radius,
		RTL:        params.rtl,
		Edge:       params.edge,
		Hover:      params.hoverLevel,
		Press:      params.pressLevel,
		Focused:    params.focused,
		// Focus.Halo is already cleared by CompareDivider when the theme omits a halo.
		HighContrast: pal.Focus.Halo.A > 0,
		FocusWidth:   focusWidth,
		FocusOffset:  pal.Focus.Offset,
		FocusHasHalo: pal.Focus.Halo.A > 0,
	})
	if layout.FrameFocus.Visible {
		paintFocusRing(p, layout.FrameFocus, pal.Focus)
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

func paintDividerLine(p *ui.Painter, line comparecore.DividerLineLayout, pal themerecipe.CompareDividerPlan) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.LineCase)
	lineCore := paintutil.Color(t, pal.LineCore)
	p.Fill(toUIRect(line.CaseRect), lineCase.Alpha(line.Alpha), 0)
	p.Fill(toUIRect(line.CoreRect), lineCore.Alpha(line.Alpha), 0)
}

func paintCenterHandle(p *ui.Painter, h comparecore.CenterHandleLayout, pal themerecipe.CompareDividerPlan, chevronPath *ui.Path) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.LineCase)
	handleFill := paintutil.Color(t, pal.HandleFill)
	handleEdge := paintutil.Color(t, pal.HandleEdge)
	handleInk := paintutil.Color(t, pal.HandleInk)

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
		paintFocusRing(p, h.Focus, pal.Focus)
	}
}

func paintEdgePeekTab(p *ui.Painter, tab comparecore.EdgePeekLayout, pal themerecipe.CompareDividerPlan) {
	t := p.Theme()
	lineCase := paintutil.Color(t, pal.LineCase)
	peekFill := paintutil.Color(t, pal.PeekFill)
	peekEdge := paintutil.Color(t, pal.PeekEdge)
	peekMark := paintutil.Color(t, pal.PeekMark)
	handleInk := paintutil.Color(t, pal.HandleInk)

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
		paintFocusRing(p, tab.Focus, pal.Focus)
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

func paintWipeSweepLine(p *ui.Painter, r ui.Rect, shown float32, rtl bool, pal themerecipe.CompareDividerPlan) {
	line := comparecore.ComputeWipeSweepLine(fromUIRect(r), shown, rtl)
	if !line.Visible {
		return
	}
	paintDividerLine(p, line, pal)
}
