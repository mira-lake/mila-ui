package chart

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

type sparklinePaintColors struct {
	grid, baseline, cursor, axis, canvas, hover ui.Color
	black                                       bool
}

func (m *sparklinePaint) draw(p *ui.Painter, pace motion.FramePace, r ui.Rect, o SparklineOptions, curve chart.Curve, primary, negColor, lineWash ui.Color, selected int, hasDiverging bool, reduced bool, colors sparklinePaintColors) {
	if reduced {
		m.started, m.cursorStarted = time.Time{}, time.Time{}
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
	}
	if r.W < 1 || r.H < 1 {
		return
	}
	now := p.Now()
	m.paintedAt = now
	dq := sparklineEaseOut(m.started, now, sparklineMotionDuration)
	cq := sparklineEaseOut(m.cursorStarted, now, sparklineCursorDuration)

	p.Clip(r, 0, func() {
		if o.Kind == SparklineBar {
			m.drawBars(p, r, o, primary, negColor, selected, dq, colors)
		} else {
			m.drawLine(p, r, o, curve, primary, lineWash, selected, hasDiverging, dq, cq, colors)
		}
	})

	if dq < 1 || cq < 1 {
		motion.RequestFrame(p, pace)
	}
}

func sparklinePlotRect(r ui.Rect, kind SparklineKind, inline bool) ui.Rect {
	var padX, padY float32
	if kind == SparklineBar {
		padX = min(1.5, r.W*0.08)
		padY = min(2.0, r.H*0.12)
	} else if inline || r.H <= 28 {
		padX = min(4.0, r.W*0.15)
		padY = min(3.8, r.H*0.18)
	} else {
		padX = min(6.0, r.W*0.15)
		padY = min(6.5, r.H*0.18)
	}
	return ui.Rect{
		X: r.X + padX,
		Y: r.Y + padY,
		W: max(0, r.W-2*padX),
		H: max(0, r.H-2*padY),
	}
}

func sparklineDashedLine(p *ui.Painter, x0, x1, y float32, c ui.Color) {
	for x := x0; x < x1; x += 7 {
		p.Line(x, y, min(x+3.5, x1), y, 1, c)
	}
}

type sparklineLayer struct {
	xs, ys    []float32
	linePath  *ui.Path
	areaPath  *ui.Path
	alpha     float32
	lastValid int
	gradient  [2]float32
}

func (s sparklineSamples) paths(path *ui.Path, plot ui.Rect, curve chart.Curve, area bool, scale float32) (*ui.Path, [2]float32) {
	// Match the trend painter's safe native path span. Keep exact crossings
	// when off-screen geometry would exceed the mask's coordinate budget.
	limit := float32(1<<20) / (scale * plot.H)
	for _, y := range s.ys {
		if y < .5-limit || y > .5+limit {
			series := linePaintSeries{xs: s.xs, ys: s.ys, wide: s.wide, path: *path}
			if area {
				series.lows = s.lows
			}
			series.clipPaths(plot, curve, scale)
			*path = series.path
			return series.fill, [2]float32{series.gradientTop, series.gradientBottom}
		}
	}
	chart.LineInto(path, plot, s.xs, s.ys, curve)
	var fill *ui.Path
	if area {
		fill = chart.Area(plot, s.xs, s.lows, s.ys, curve)
	}
	return fill, [2]float32{0, 1}
}

func sparklineLastFiniteIndex(ys []float32) int {
	for i := len(ys) - 1; i >= 0; i-- {
		if !math.IsNaN(float64(ys[i])) {
			return i
		}
	}
	return -1
}

func (m *sparklinePaint) drawLine(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chart.Curve, color, lineWash ui.Color, selected int, hasDiverging bool, dq, cq float32, colors sparklinePaintColors) {
	plot := sparklinePlotRect(r, SparklineLine, o.Inline)
	if len(m.to) == 0 {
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
	curBase := m.fromBase + (m.base-m.fromBase)*dq
	if hasDiverging {
		zy := chart.Y(plot, curBase)
		p.Line(plot.X, zy, plot.X+plot.W, zy, 1, colors.baseline)
	}

	var layersBuf [2]sparklineLayer
	layerCount := 0

	buildLayer := func(samples sparklineSamples, c chart.Curve, pathBuf *ui.Path, alpha float32) {
		last := sparklineLastFiniteIndex(samples.ys)
		if last < 0 || alpha <= 1e-3 {
			return
		}
		var lp, ap *ui.Path
		var gradient [2]float32
		if len(samples.xs) >= 2 {
			ap, gradient = samples.paths(pathBuf, plot, c, o.Area, p.Scale())
			lp = pathBuf
		}
		layersBuf[layerCount] = sparklineLayer{
			xs:        samples.xs,
			ys:        samples.ys,
			linePath:  lp,
			areaPath:  ap,
			alpha:     alpha,
			lastValid: last,
			gradient:  gradient,
		}
		layerCount++
	}

	if dq >= 1 {
		last := sparklineLastFiniteIndex(m.target.ys)
		if last >= 0 {
			var lp, ap *ui.Path
			if len(m.target.xs) >= 2 {
				key := sparklinePathKey{revision: m.revision, plot: plot, curve: curve, area: o.Area, scale: p.Scale()}
				if !m.pathValid || m.pathKey != key {
					m.cachedArea, m.gradient = m.target.paths(&m.path, plot, curve, o.Area, p.Scale())
					m.pathKey, m.pathValid = key, true
				}
				lp, ap = &m.path, m.cachedArea
			}
			layersBuf[0] = sparklineLayer{
				xs:        m.target.xs,
				ys:        m.target.ys,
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
		switch m.mode {
		case sparklineMorphResample:
			gLen := len(m.gridXs)
			m.samples.resize(gLen)
			for i := range gLen {
				m.samples.xs[i] = m.gridXs[i]
				m.samples.ys[i] = m.gridFromY[i] + (m.gridToY[i]-m.gridFromY[i])*dq
				m.samples.lows[i] = m.gridFromLow[i] + (m.gridToLow[i]-m.gridFromLow[i])*dq
			}
			buildLayer(m.samples, chart.CurveLinear, &m.path, 1)

		case sparklineMorphCrossfade:
			buildLayer(m.outgoing, m.fadeCurve, &m.fadePath, 1-dq)
			buildLayer(m.target, curve, &m.path, dq)

		default:
			m.morphPoints(&m.samples, dq)
			buildLayer(m.samples, curve, &m.path, 1)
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
		if selected >= 0 && selected < len(m.to) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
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
			for i := range l.xs {
				if math.IsNaN(float64(l.ys[i])) || l.ys[i] < 0 || l.ys[i] > 1 {
					continue
				}
				isolated := (i == 0 || math.IsNaN(float64(l.ys[i-1]))) && (i == len(l.ys)-1 || math.IsNaN(float64(l.ys[i+1])))
				if isolated {
					d := min(float32(4.4), r.H*0.3)
					ix, iy := chart.X(plot, l.xs[i]), chart.Y(plot, l.ys[i])
					p.Fill(ui.Rect{X: ix - d/2, Y: iy - d/2, W: d, H: d}, color.Alpha(a), d/2)
				}
			}
		}
	}

	renderBody := func() {
		if len(m.to) == 1 && len(layers) == 1 && len(layers[0].xs) == 1 {
			// Settled single-sample series renders one honest centered mark, never a fake line.
			if layers[0].ys[0] < 0 || layers[0].ys[0] > 1 {
				return
			}
			sx, sy := chart.X(plot, layers[0].xs[0]), chart.Y(plot, layers[0].ys[0])
			dot := min(float32(5.6), min(r.W, r.H)*0.42)
			if selected == 0 {
				p.Line(sx, r.Y, sx, r.Y+r.H, 1, colors.cursor)
				drawActiveDot(p, sx, sy, min(8.0, dot+2.2), color, lineWash, colors.canvas)
			} else {
				drawRestingDot(p, sx, sy, dot, color, colors.canvas)
			}
			return
		}

		if selected >= 0 && selected < len(m.to) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
			curY := m.cursorFromY + (m.cursorToY-m.cursorFromY)*cq
			if dq < 1 && m.mode == sparklineMorphPoints && !m.cursorMissing {
				pt := lineMix(m.from[selected], m.to[selected], dq)
				curX, curY = pt.x, pt.y
			}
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
			if m.cursorMissing {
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

	if m.enter && dq < 1 {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * dq, H: r.H}, 0, renderBody)
	} else {
		renderBody()
	}
}

func (m *sparklinePaint) drawBars(p *ui.Painter, r ui.Rect, o SparklineOptions, primary, negColor ui.Color, selected int, dq float32, colors sparklinePaintColors) {
	plot := sparklinePlotRect(r, SparklineBar, o.Inline)
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	n := len(m.to)
	if n == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, colors.grid)
		return
	}
	curBase := m.fromBase + (m.base-m.fromBase)*dq
	baseLineY := chart.Y(plot, max(0, min(1, curBase)))
	baseColor := colors.baseline
	p.Line(plot.X, baseLineY, plot.X+plot.W, baseLineY, 1, baseColor)

	slotW := plot.W / float32(n)
	gap := min(4.0, max(1.2, slotW*0.26))
	if slotW <= 2.5 {
		gap = max(0.4, slotW*0.15)
	}
	barW := max(1.0, slotW-gap)
	if n == 1 {
		barW = min(14.0, plot.W*0.36)
	}

	for i := range n {
		pt := lineMix(m.from[i], m.to[i], dq)
		cx := chart.X(plot, pt.x)
		bx := cx - barW/2
		if selected == i {
			slotX := plot.X + float32(i)*slotW
			p.Fill(ui.Rect{X: slotX, Y: r.Y, W: slotW, H: r.H}, colors.hover, 2.5)
		}
		raw := m.raw[i]
		if math.IsNaN(raw) || math.IsNaN(float64(pt.y)) {
			continue
		}
		// An interval wholly below or above an explicit window has no mark.
		// The displayed zero anchor is already clamped to that window's edge.
		if m.lo > 0 && pt.base <= 0 && pt.y <= 0 || m.hi < 0 && pt.base >= 1 && pt.y >= 1 {
			continue
		}

		bFrac := max(0, min(1, pt.base))
		yFrac := max(0, min(1, pt.y))
		yBase := chart.Y(plot, bFrac)
		yVal := chart.Y(plot, yFrac)
		delta := yVal - yBase

		isNeg := yFrac < bFrac-1e-4 || (math.Abs(float64(yFrac-bFrac)) <= 1e-4 && raw < 0)
		barColor := primary
		if isNeg && negColor != (ui.Color{}) {
			barColor = negColor
		}
		if selected >= 0 && selected != i {
			dim := float32(.58)
			if colors.black {
				dim = .35
			}
			barColor = barColor.Mix(colors.canvas, dim)
		}

		if raw == 0 && math.Abs(float64(delta)) <= 0.6 {
			// True zero renders a 1 DIP baseline hairline so zero never looks missing.
			p.Fill(ui.Rect{X: bx, Y: yBase - 0.6, W: barW, H: 1.2}, barColor, 0.5)
			continue
		}

		var top, h float32
		switch {
		case delta < -0.05:
			h = max(1.8, -delta)
			top = yBase - h
		case delta > 0.05:
			h = max(1.8, delta)
			top = yBase
		case dq >= 1 && raw < 0:
			h = 1.8
			top = yBase
		case dq >= 1 && raw > 0:
			h = 1.8
			top = yBase - h
		default:
			h = 1.2
			top = yBase - 0.6
		}
		radius := min(2.6, min(barW*0.36, h*0.5))
		p.Fill(ui.Rect{X: bx, Y: top, W: barW, H: h}, barColor, radius)
	}
}

func drawRestingDot(p *ui.Painter, x, y, d float32, color, bg ui.Color) {
	ring := d + 2.6
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawActiveDot(p *ui.Painter, x, y, d float32, color, haloColor, bg ui.Color) {
	halo := d + 8.6
	ring := d + 3.8
	p.Fill(ui.Rect{X: x - halo/2, Y: y - halo/2, W: halo, H: halo}, haloColor, halo/2)
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawHollowDot(p *ui.Painter, x, y, d float32, stroke, bg ui.Color) {
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, stroke, d/2)
	inner := max(1.5, d-2.4)
	p.Fill(ui.Rect{X: x - inner/2, Y: y - inner/2, W: inner, H: inner}, bg, inner/2)
}
