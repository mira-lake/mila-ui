package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sparklinePaintColors struct {
	grid, baseline, cursor, axis, canvas, hover style.Color
	tok                                         *theme.Tokens
}

func (m *sparklinePaint) draw(p *ui.Painter, guard *plotMotion, r ui.Rect, o SparklineOptions, curve chartcore.Curve, primary, negColor, lineWash style.Color, selected int, hasDiverging bool, reduced bool, colors sparklinePaintColors) {
	if reduced {

		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
	}
	if r.W < 1 || r.H < 1 {
		return
	}
	now := p.Now()
	m.core.MarkPainted(now)
	dq := chartcore.EaseOutCubic(m.core.Started, now, sparklineMotionDuration)
	cq := chartcore.EaseOutCubic(m.core.CursorStarted, now, sparklineCursorDuration)

	if reduced {
		dq, cq = 1, 1
	}
	if dq >= 1 && !m.pathValid {
		m.trimPaintBuffers()
	}
	p.Clip(r, 0, func() {
		if o.Kind == SparklineBar {
			m.movingBars = dq < 1 && !m.core.Enter
			m.drawBars(p, r, o, primary, negColor, selected, dq, colors)
		} else {
			m.drawLine(p, r, o, curve, primary, lineWash, selected, hasDiverging, dq, cq, colors)
		}
	})

	if dq < 1 || cq < 1 {
		guard.next(p)
	} else if !m.core.Started.IsZero() {
		m.core.StopMotion()
	}
}

func sparklineDashedLine(p *ui.Painter, x0, x1, y float32, c style.Color) {
	v := p.Visible()
	x0, x1, ok := dashSpan(x0, x1, v.X, v.W, 7)
	if !ok {
		return
	}
	for i := 0; i < min(16384, int(math.Ceil(float64(x1-x0)/7))); i++ {
		x := x0 + float32(i)*7
		p.Line(x, y, min(x+3.5, x1), y, 1, c)
	}
}

type sparklineLayer struct {
	xs, ys    []float32
	isolated  []int
	linePath  *ui.Path
	areaPath  *ui.Path
	alpha     float32
	lastValid int
	gradient  [2]float32
}

func sparklineSamplePaths(s chartcore.SparklineSamples, path, areaBuf *ui.Path, plot ui.Rect, curve chartcore.Curve, area bool, scale float32) (*ui.Path, [2]float32) {
	cr := coreRect(plot)
	path.Reset()
	if s.NeedsClip(plot.H, scale) {
		if area {
			if areaBuf == nil {
				areaBuf = &ui.Path{}
			} else {
				areaBuf.Reset()
			}
			top, bottom := chartcore.ClipAreaPaths(uiPathSink{areaBuf}, uiPathSink{path}, cr, s.Xs, s.Ys, s.Lows, s.Wide, curve, scale)
			return areaBuf, [2]float32{top, bottom}
		}
		chartcore.ClipLinePath(uiPathSink{path}, cr, s.Xs, s.Ys, s.Wide, curve, scale)
		return nil, [2]float32{0, 1}
	}
	if area {
		if areaBuf == nil {
			areaBuf = &ui.Path{}
		} else {
			areaBuf.Reset()
		}
		chartcore.BuildAreaAndLinePaths(uiPathSink{areaBuf}, uiPathSink{path}, cr, s.Xs, s.Lows, s.Ys, curve)
		return areaBuf, [2]float32{0, 1}
	}
	chartcore.BuildLinePath(uiPathSink{path}, cr, s.Xs, s.Ys, curve)
	return nil, [2]float32{0, 1}
}

func (m *sparklinePaint) drawLine(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chartcore.Curve, color, lineWash style.Color, selected int, hasDiverging bool, dq, cq float32, colors sparklinePaintColors) {
	plot := uiRect(chartcore.SparklinePlotRect(coreRect(r), chartcore.SparklineLine, o.Inline))
	if len(m.core.To) == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, colors.grid)
		return
	}
	if !o.Inline && r.H >= 20 {
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, colors.baseline)
	}
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	curBase := m.core.InterpolateBase(dq)
	if hasDiverging {
		zy := chart.Y(plot, curBase)
		p.Line(plot.X, zy, plot.X+plot.W, zy, 1, colors.baseline)
	}

	var layersBuf [2]sparklineLayer
	layerCount := 0

	buildLayer := func(samples *chartcore.SparklineSamples, c chartcore.Curve, pathBuf, areaBuf *ui.Path, alpha float32, updateStats bool) {
		if updateStats {
			samples.UpdateStats()
		}
		last := samples.LastValid
		if last < 0 || alpha <= 1e-3 {
			return
		}
		var lp, ap *ui.Path
		var gradient [2]float32
		if len(samples.Xs) >= 2 {
			ap, gradient = sparklineSamplePaths(*samples, pathBuf, areaBuf, plot, c, o.Area, p.Scale())
			if samples.StrokeVisible {
				lp = pathBuf
			}
		}
		layersBuf[layerCount] = sparklineLayer{
			xs:        samples.Xs,
			ys:        samples.Ys,
			isolated:  samples.Isolated,
			linePath:  lp,
			areaPath:  ap,
			alpha:     alpha,
			lastValid: last,
			gradient:  gradient,
		}
		layerCount++
	}

	if dq >= 1 {
		last := m.core.Target.LastValid
		if last >= 0 {
			var lp, ap *ui.Path
			if len(m.core.Target.Xs) >= 2 {
				key := chartcore.SparklinePathKey{Revision: m.core.Revision, Plot: coreRect(plot), Curve: curve, Area: o.Area, Scale: p.Scale()}
				if !m.pathValid || m.pathKey != key {
					m.cachedArea, m.gradient = sparklineSamplePaths(m.core.Target, &m.path, &m.areaPath, plot, curve, o.Area, p.Scale())
					m.pathKey, m.pathValid = key, true
				}
				if m.core.Target.StrokeVisible {
					lp = &m.path
				}
				ap = m.cachedArea
			}
			layersBuf[0] = sparklineLayer{
				xs:        m.core.Target.Xs,
				ys:        m.core.Target.Ys,
				isolated:  m.core.Target.Isolated,
				linePath:  lp,
				areaPath:  ap,
				alpha:     1,
				lastValid: last,
				gradient:  m.gradient,
			}
			layerCount = 1
		}
	} else {
		m.pathValid = false
		switch m.core.Mode {
		case chartcore.SparklineMorphResample:
			m.core.SampleResampled(dq)
			buildLayer(&m.core.Samples, chartcore.CurveLinear, &m.path, &m.areaPath, 1, true)

		case chartcore.SparklineMorphCrossfade:
			buildLayer(&m.core.Outgoing, m.core.FadeCurve, &m.fadePath, &m.fadeAreaPath, 1-dq, false)
			buildLayer(&m.core.Target, curve, &m.path, &m.areaPath, dq, false)

		default:
			m.core.MorphPoints(&m.core.Samples, dq)
			buildLayer(&m.core.Samples, curve, &m.path, &m.areaPath, 1, true)
		}
	}

	layers := layersBuf[:layerCount]
	if len(layers) == 0 {
		// All observations are missing; show dashed baseline and optional missing cursor.
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 20 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, colors.grid)
		if selected >= 0 && selected < len(m.core.To) {
			curX, _ := m.core.CursorPosition(selected, 1, cq)
			cx := chart.X(plot, curX)
			cy := chart.Y(plot, curBase)
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, colors.cursor)
			drawHollowDot(p, cx, cy, min(7.5, r.H*0.36), colors.axis, colors.canvas)
		}
		return
	}

	strokeW := float32(2.15)
	if o.Inline || r.H <= 28 {
		strokeW = 1.85
	}

	paintLayers := func(factor float32) {
		for _, l := range layers {
			a := l.alpha * factor
			if a <= 1e-3 {
				continue
			}
			if len(l.xs) == 1 {
				if l.ys[0] < 0 || l.ys[0] > 1 {
					continue
				}
				sx, sy := chart.X(plot, l.xs[0]), chart.Y(plot, l.ys[0])
				dot := min(float32(5.6), min(r.W, r.H)*0.42)
				drawRestingDot(p, sx, sy, dot, color.Alpha(a), colors.canvas)
				continue
			}
			paintPaths := func() {
				if l.areaPath != nil {
					p.FillPathGradient(l.areaPath, ui.LinearGradient{
						Angle: 180,
						From:  lineWash.Alpha(a * (1 - l.gradient[0])),
						To:    lineWash.Alpha(a * (1 - l.gradient[1])),
					})
				}
				if l.linePath != nil {
					p.StrokePath(l.linePath, strokeW, color.Alpha(a))
				}
			}
			if m.core.Geom.HasRange {
				p.Clip(ui.Rect{X: r.X, Y: plot.Y, W: r.W, H: plot.H}, 0, paintPaths)
			} else {
				paintPaths()
			}
			for _, i := range l.isolated {
				d := min(float32(4.4), r.H*0.3)
				ix, iy := chart.X(plot, l.xs[i]), chart.Y(plot, l.ys[i])
				p.Fill(ui.Rect{X: ix - d/2, Y: iy - d/2, W: d, H: d}, color.Alpha(a), d/2)
			}
		}
	}

	renderBody := func() {
		if len(m.core.To) == 1 && len(layers) == 1 && len(layers[0].xs) == 1 && !(selected == 0 && m.core.CursorMissing) {
			alpha := layers[0].alpha
			if layers[0].ys[0] < 0 || layers[0].ys[0] > 1 {
				return
			}
			sx, sy := chart.X(plot, layers[0].xs[0]), chart.Y(plot, layers[0].ys[0])
			dot := min(float32(5.6), min(r.W, r.H)*0.42)
			if selected == 0 {
				p.Line(sx, r.Y, sx, r.Y+r.H, 1, colors.cursor)
				drawActiveDot(p, sx, sy, min(8.0, dot+2.2), color.Alpha(alpha), lineWash.Alpha(alpha), colors.canvas)
			} else {
				drawRestingDot(p, sx, sy, dot, color.Alpha(alpha), colors.canvas)
			}
			return
		}

		if selected >= 0 && selected < len(m.core.To) {
			curX, curY := m.core.CursorPosition(selected, dq, cq)
			cx := chart.X(plot, curX)
			leftW := max(0, min(r.W, cx-r.X))
			rightW := max(0, r.W-leftW)
			if leftW > 0 {
				p.Clip(ui.Rect{X: r.X, Y: r.Y, W: leftW, H: r.H}, 0, func() { paintLayers(1) })
			}
			if rightW > 0 {
				p.Clip(ui.Rect{X: r.X + leftW, Y: r.Y, W: rightW, H: r.H}, 0, func() { paintLayers(0.28) })
			}
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, colors.cursor)
			if m.core.CursorMissing {
				cy := chart.Y(plot, curBase)
				drawHollowDot(p, cx, cy, min(7.6, r.H*0.36), colors.axis, colors.canvas)
			} else if curY >= 0 && curY <= 1 {
				cy := chart.Y(plot, curY)
				dot := float32(8.0)
				if o.Inline || r.H <= 28 {
					dot = min(6.0, r.H*0.34)
				}
				drawActiveDot(p, cx, cy, dot, color, lineWash, colors.canvas)
			}
			return
		}

		paintLayers(1)
		if r.W >= 36 && r.H >= 16 {
			dot := float32(4.4)
			if o.Inline || r.H <= 28 {
				dot = 3.6
			}
			for _, l := range layers {
				if len(l.xs) >= 2 && l.lastValid >= 0 && l.alpha > 1e-3 && l.ys[l.lastValid] >= 0 && l.ys[l.lastValid] <= 1 {
					lx, ly := chart.X(plot, l.xs[l.lastValid]), chart.Y(plot, l.ys[l.lastValid])
					drawRestingDot(p, lx, ly, dot, color.Alpha(l.alpha), colors.canvas)
				}
			}
		}
	}

	if m.core.Enter && dq < 1 {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * dq, H: r.H}, 0, renderBody)
	} else {
		renderBody()
	}
}

func (m *sparklinePaint) drawBars(p *ui.Painter, r ui.Rect, o SparklineOptions, primary, negColor style.Color, selected int, dq float32, colors sparklinePaintColors) {
	plot := chartcore.SparklinePlotRect(coreRect(r), chartcore.SparklineBar, o.Inline)
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	if len(m.core.To) == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, colors.grid)
		return
	}
	layout := chartcore.ProjectSparklineBars(m.barMarks, &m.core, coreRect(r), plot, selected, dq)
	m.barMarks = layout.Marks
	p.Line(plot.X, layout.BaselineY, plot.X+plot.W, layout.BaselineY, 1, colors.baseline)
	if layout.HasHighlight {
		p.Fill(uiRect(layout.HighlightRect), colors.hover, 2.5)
	}
	for _, mark := range layout.Marks {
		barColor := primary
		if mark.Negative && negColor != (style.Color{}) {
			barColor = negColor
		}
		barColor = themerecipe.ChartSparklineBarFill(colors.tok, barColor, mark.Dimmed)
		p.Fill(uiRect(mark.Rect), barColor, mark.Radius)
	}
}

func drawRestingDot(p *ui.Painter, x, y, d float32, color, bg style.Color) {
	ring := d + 2.6
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawActiveDot(p *ui.Painter, x, y, d float32, color, haloColor, bg style.Color) {
	halo := d + 8.6
	ring := d + 3.8
	p.Fill(ui.Rect{X: x - halo/2, Y: y - halo/2, W: halo, H: halo}, haloColor, halo/2)
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawHollowDot(p *ui.Painter, x, y, d float32, stroke, bg style.Color) {
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, stroke, d/2)
	inner := max(1.5, d-2.4)
	p.Fill(ui.Rect{X: x - inner/2, Y: y - inner/2, W: inner, H: inner}, bg, inner/2)
}
