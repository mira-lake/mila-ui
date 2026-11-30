package compare

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	dividerCoreWidthDIP float32 = 1.5
	dividerCaseWidthDIP float32 = 3.5

	handleRestWidthDIP   float32 = 28
	handleRestHeightDIP  float32 = 28
	handleHoverGrowDIP   float32 = 2
	handlePressShrinkDIP float32 = 1.5

	peekWidthDIP      float32 = 6
	peekHoverWidthDIP float32 = 8
	peekHeightDIP     float32 = 44

	wipeCoreWidthDIP float32 = 2
	wipeCaseWidthDIP float32 = 4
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
	} else if tok.Mode == theme.AppearanceBlack {
		lineCore = tok.Text.Primary
		lineCase = tok.Surface.Canvas
		handleEdge = tok.Border.Strong
	}
	if tok.HighContrast {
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
	edge         EdgeBehavior
	hoverLevel   float32
	pressLevel   float32
	focused      bool
	highContrast bool
	chevronPath  *ui.Path
}

func paintCompareDivider(p *ui.Painter, r ui.Rect, pal comparePalette, params dividerPaintParams) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	edgeT := edgeProximity(params.shown)
	if params.edge == EdgeHide {
		vis := 1 - edgeT
		if vis <= 0.001 {
			if params.focused {
				paintFrameFocusRing(p, r, params.radius, pal.focus, params.highContrast)
			}
			return
		}
		divX := r.X + dividerXFor(params.shown, r.W, params.rtl)
		paintDividerLine(p, r, divX, pal, vis)
		paintCenterHandle(p, r, divX, pal, params.hoverLevel, params.pressLevel, params.focused, params.highContrast, vis, params.chevronPath)
		return
	}

	divX := r.X + dividerXFor(params.shown, r.W, params.rtl)
	lineVis := 1 - edgeT
	if lineVis > 0.001 {
		paintDividerLine(p, r, divX, pal, lineVis)
	}
	if edgeT < 0.999 {
		paintCenterHandle(p, r, divX, pal, params.hoverLevel, params.pressLevel, params.focused && edgeT < 0.5, params.highContrast, 1-edgeT, params.chevronPath)
	}
	if edgeT > 0.001 {
		onLeft := divX <= r.X+r.W*0.5
		paintEdgePeekTab(p, r, onLeft, pal, params.hoverLevel, params.pressLevel, params.focused && edgeT >= 0.5, params.highContrast, edgeT)
	}
}

func paintDividerLine(p *ui.Painter, r ui.Rect, divX float32, pal comparePalette, vis float32) {
	cx := clampPaintX(divX, r.X+dividerCoreWidthDIP*0.5, r.X+r.W-dividerCoreWidthDIP*0.5)
	caseRect := ui.Rect{X: cx - dividerCaseWidthDIP*0.5, Y: r.Y, W: dividerCaseWidthDIP, H: r.H}
	coreRect := ui.Rect{X: cx - dividerCoreWidthDIP*0.5, Y: r.Y, W: dividerCoreWidthDIP, H: r.H}
	p.Fill(caseRect, pal.lineCase.Alpha(vis), 0)
	p.Fill(coreRect, pal.lineCore.Alpha(vis), 0)
}

func paintCenterHandle(p *ui.Painter, r ui.Rect, divX float32, pal comparePalette, hover, press float32, focused, highContrast bool, vis float32, chevronPath *ui.Path) {
	w := handleRestWidthDIP + handleHoverGrowDIP*hover - handlePressShrinkDIP*press
	h := handleRestHeightDIP + handleHoverGrowDIP*hover - handlePressShrinkDIP*press
	if h > r.H-4 {
		h = max(16, r.H-4)
		w = min(w, h)
	}
	halfW := w * 0.5
	cx := clampPaintX(divX, r.X+halfW+2, r.X+r.W-halfW-2)
	cy := r.Y + r.H*0.5
	box := ui.Rect{X: cx - halfW, Y: cy - h*0.5, W: w, H: h}
	radius := min(w, h) * 0.5

	// Subtle outer contrast collar keeps the pill crisp on both white and black content.
	collar := ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}
	p.Fill(collar, pal.lineCase.Alpha(vis), radius+1)

	fill := pal.handleFill
	edge := pal.handleEdge
	ink := pal.handleInk
	if press > 0.01 {
		edge = edge.Mix(ink, press)
	}
	p.Fill(box, fill.Alpha(vis), radius)
	p.Stroke(box, edge.Alpha(vis), radius, theme.BorderWidthBase)

	// Paired outward chevrons expand gently on hover for tactile direction cues.
	spread := float32(3.6) + 1.0*hover - 0.5*press
	chevW := float32(2.6)
	chevH := float32(3.8)
	const strokeW float32 = 1.5

	if chevronPath == nil {
		chevronPath = &ui.Path{}
	}
	chevronPath.Reset()
	chevronPath.MoveTo(cx-spread, cy-chevH)
	chevronPath.LineTo(cx-spread-chevW, cy)
	chevronPath.LineTo(cx-spread, cy+chevH)
	chevronPath.MoveTo(cx+spread, cy-chevH)
	chevronPath.LineTo(cx+spread+chevW, cy)
	chevronPath.LineTo(cx+spread, cy+chevH)
	p.StrokePath(chevronPath, strokeW, ink.Alpha(vis))

	if focused {
		paintCompareFocusRing(p, box, radius, pal.focus, highContrast, vis)
	}
}

func paintEdgePeekTab(p *ui.Painter, r ui.Rect, onLeft bool, pal comparePalette, hover, press float32, focused, highContrast bool, vis float32) {
	tabW := peekWidthDIP + (peekHoverWidthDIP-peekWidthDIP)*hover - 0.5*press
	tabH := min(peekHeightDIP+4*hover, max(20, r.H-12))
	cy := r.Y + r.H*0.5
	var x float32
	if onLeft {
		x = r.X + 2
	} else {
		x = r.X + r.W - tabW - 2
	}
	box := ui.Rect{X: x, Y: cy - tabH*0.5, W: tabW, H: tabH}
	radius := tabW * 0.5

	collar := ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}
	p.Fill(collar, pal.lineCase.Alpha(vis), radius+1)

	edge := pal.peekEdge
	if hover > 0.01 || press > 0.01 {
		edge = edge.Mix(pal.handleInk, max(hover, press))
	}
	p.Fill(box, pal.peekFill.Alpha(vis), radius)
	p.Stroke(box, edge.Alpha(vis), radius, theme.BorderWidthBase)

	// Center vertical grip bar inside the slim edge tab.
	barW := float32(1.5)
	barH := min(tabH*0.44, 18)
	bar := ui.Rect{X: box.X + (box.W-barW)*0.5, Y: cy - barH*0.5, W: barW, H: barH}
	p.Fill(bar, pal.peekMark.Alpha(vis), barW*0.5)

	if focused {
		paintCompareFocusRing(p, box, radius, pal.focus, highContrast, vis)
	}
}

func paintCompareFocusRing(p *ui.Painter, box ui.Rect, radius float32, focus theme.FocusTokens, highContrast bool, vis float32) {
	width := focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	expand := focus.Offset + width
	ring := ui.Rect{X: box.X - expand, Y: box.Y - expand, W: box.W + 2*expand, H: box.H + 2*expand}
	ringRadius := max(0, radius+expand)
	if highContrast && focus.Halo.A > 0 {
		halo := ui.Rect{X: ring.X - 1, Y: ring.Y - 1, W: ring.W + 2, H: ring.H + 2}
		p.Stroke(halo, focus.Halo.Alpha(vis), ringRadius+1, width+2)
	}
	p.Stroke(ring, focus.Ring.Alpha(vis), ringRadius, width)
}

// paintFrameFocusRing renders an inset keyboard focus outline around the
// viewport when SurfaceDrag+EdgeHide hides the handle at 0 or 1.
func paintFrameFocusRing(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens, highContrast bool) {
	width := focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	inset := width * 0.5
	if highContrast && focus.Halo.A > 0 {
		inset += 1
	}
	frame := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
	if frame.W <= 0 || frame.H <= 0 {
		return
	}
	innerRadius := max(0, radius-inset)
	if highContrast && focus.Halo.A > 0 {
		p.Stroke(frame, focus.Halo, innerRadius, width+2)
	}
	p.Stroke(frame, focus.Ring, innerRadius, width)
}

func paintWipeSweepLine(p *ui.Painter, r ui.Rect, shown float32, rtl bool, pal comparePalette) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	vis := smoothstep(0, wipeFadeMargin, shown) * smoothstep(0, wipeFadeMargin, 1-shown)
	if vis <= 0.001 {
		return
	}
	divX := r.X + dividerXFor(shown, r.W, rtl)
	cx := clampPaintX(divX, r.X+wipeCoreWidthDIP*0.5, r.X+r.W-wipeCoreWidthDIP*0.5)
	caseRect := ui.Rect{X: cx - wipeCaseWidthDIP*0.5, Y: r.Y, W: wipeCaseWidthDIP, H: r.H}
	coreRect := ui.Rect{X: cx - wipeCoreWidthDIP*0.5, Y: r.Y, W: wipeCoreWidthDIP, H: r.H}
	p.Fill(caseRect, pal.lineCase.Alpha(vis), 0)
	p.Fill(coreRect, pal.lineCore.Alpha(vis), 0)
}

func clampPaintX(x, lo, hi float32) float32 {
	if hi < lo {
		return (lo + hi) * 0.5
	}
	return float32(math.Max(float64(lo), math.Min(float64(hi), float64(x))))
}
