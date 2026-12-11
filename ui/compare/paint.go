package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type comparePalette struct {
	lineCore   ui.Color
	lineCase   ui.Color
	handleFill ui.Color
	handleEdge ui.Color
	handleInk  ui.Color
	peekFill   ui.Color
	peekEdge   ui.Color
	peekMark   ui.Color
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

	lineCore := tok.Surface.Overlay
	lineCase := tok.Surface.ScrimSubtle
	handleEdge := tok.Border.Floating
	if tok.Mode == theme.AppearanceDark {
		lineCore = tok.Text.Primary
		lineCase = tok.Surface.Scrim
	} else if tok.Traits.FlatRestingSurfaces {
		lineCore = tok.Text.Primary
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
	p.Fill(toUIRect(line.CaseRect), pal.lineCase.Alpha(line.Alpha), 0)
	p.Fill(toUIRect(line.CoreRect), pal.lineCore.Alpha(line.Alpha), 0)
}

func paintCenterHandle(p *ui.Painter, h comparecore.CenterHandleLayout, pal comparePalette, chevronPath *ui.Path) {
	p.Fill(toUIRect(h.Collar), pal.lineCase.Alpha(h.Alpha), h.CollarRadius)

	edge := pal.handleEdge
	if h.PressMix > 0.01 {
		edge = edge.Mix(pal.handleInk, h.PressMix)
	}
	box := toUIRect(h.Box)
	p.Fill(box, pal.handleFill.Alpha(h.Alpha), h.Radius)
	p.Stroke(box, edge.Alpha(h.Alpha), h.Radius, theme.BorderWidthBase)

	if chevronPath == nil {
		chevronPath = &ui.Path{}
	}
	chevronPath.Reset()
	for _, chev := range h.Chevrons {
		chevronPath.MoveTo(chev[0].X, chev[0].Y)
		chevronPath.LineTo(chev[1].X, chev[1].Y)
		chevronPath.LineTo(chev[2].X, chev[2].Y)
	}
	p.StrokePath(chevronPath, h.ChevronStroke, pal.handleInk.Alpha(h.Alpha))

	if h.Focus.Visible {
		paintFocusRing(p, h.Focus, pal.focus)
	}
}

func paintEdgePeekTab(p *ui.Painter, tab comparecore.EdgePeekLayout, pal comparePalette) {
	p.Fill(toUIRect(tab.Collar), pal.lineCase.Alpha(tab.Alpha), tab.CollarRadius)

	edge := pal.peekEdge
	if tab.EdgeMix > 0 {
		edge = edge.Mix(pal.handleInk, tab.EdgeMix)
	}
	box := toUIRect(tab.Box)
	p.Fill(box, pal.peekFill.Alpha(tab.Alpha), tab.Radius)
	p.Stroke(box, edge.Alpha(tab.Alpha), tab.Radius, theme.BorderWidthBase)
	p.Fill(toUIRect(tab.Bar), pal.peekMark.Alpha(tab.Alpha), tab.BarRadius)

	if tab.Focus.Visible {
		paintFocusRing(p, tab.Focus, pal.focus)
	}
}

func paintFocusRing(p *ui.Painter, ring comparecore.FocusRingLayout, focus theme.FocusTokens) {
	ringColor := focus.Ring
	haloColor := focus.Halo
	if ring.Alpha < 1 {
		ringColor = ringColor.Alpha(ring.Alpha)
		haloColor = haloColor.Alpha(ring.Alpha)
	}
	if ring.HasHalo {
		p.Stroke(toUIRect(ring.Halo), haloColor, ring.HaloRadius, ring.HaloWidth)
	}
	p.Stroke(toUIRect(ring.Ring), ringColor, ring.RingRadius, ring.RingWidth)
}

func paintWipeSweepLine(p *ui.Painter, r ui.Rect, shown float32, rtl bool, pal comparePalette) {
	line := comparecore.ComputeWipeSweepLine(fromUIRect(r), shown, rtl)
	if !line.Visible {
		return
	}
	paintDividerLine(p, line, pal)
}
