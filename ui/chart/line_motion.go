package chart

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const lineMotionDuration = 280 * time.Millisecond

type linePaintVisual struct {
	color style.Color
	tone  theme.Tone
	fill  *ui.Path
	path  ui.Path
}

// Paint-only finite motion keeps the retained view at rest. The cache holds
// only the current snapshot's paths, never a history of samples or UI elements.
type lineChartPaint struct {
	grid           axisGrid
	core           chartcore.TrendMotionState
	layout         uint64
	painted        []float32
	unordered      bool
	visuals        []linePaintVisual
	readoutIdx     chartcore.TrendReadoutIndex
	sampledAnchors []float32
	crossSegs      []chartcore.Span
	thTops         []float32
	thWidths       []float32
	thHeights      []float32
}

func (m *lineChartPaint) prepare(now time.Time, s *LineChartState, xs []float32, y chartcore.Linear, reduced bool, geometry *chartcore.AreaGeometry) bool {
	changed := m.core.Prepare(now, lineMotionDuration, s, &s.core, xs, y, reduced, geometry)
	m.visuals = chartcore.ResizeSlice(m.visuals, len(m.core.Series))
	return changed
}

func (m *lineChartPaint) draw(p *ui.Painter, q float32, r ui.Rect, o LineChartOptions, area *AreaChartOptions, highlight string, selected int, cursorColor, canvasColor, baselineColor style.Color, black bool, drawZero bool, zeroAt float32, crosshairThresholds []trendThreshold) {
	m.painted = m.core.ToX
	m.unordered = q < 1 && !m.core.Enter
	curve := coreCurve(o.Curve)
	cr := coreRect(r)
	paint := func() {
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			vis := &m.visuals[k]
			if v.PathSettled && v.PathRect == cr && v.PathCurve == curve && v.PathScale == p.Scale() {
				continue
			}
			clip := v.Sample(q, r.H, p.Scale())
			vis.path.Reset()
			if clip {
				if v.Lows != nil {
					vis.fill = clipAreaPaths(vis.fill, &vis.path, cr, v, curve, p.Scale())
				} else {
					vis.fill = nil
					clipLinePaths(&vis.path, cr, v, curve, p.Scale())
				}
			} else {
				if area != nil {
					if vis.fill == nil {
						vis.fill = &ui.Path{}
					} else {
						vis.fill.Reset()
					}
					chartcore.BuildAreaAndLinePaths(uiPathSink{vis.fill}, uiPathSink{&vis.path}, cr, v.Xs, v.Lows, v.Ys, curve)
					v.GradientTop, v.GradientBottom = 0, 1
				} else {
					vis.fill = nil
					chartcore.BuildLinePath(uiPathSink{&vis.path}, cr, v.Xs, v.Ys, curve)
				}
			}
			v.PathRect, v.PathCurve, v.PathScale, v.PathSettled = cr, curve, p.Scale(), q == 1 || m.core.Enter
			if v.PathSettled {
				v.UpdateIsolated()
			}
		}
		if m.unordered {
			for _, v := range m.core.Series {
				if !v.Hidden {
					m.painted = v.Xs
					break
				}
			}
		}
		// Fill all layers first, so overlapping areas never recolor another
		// series' boundary or selected marker.
		if area != nil {
			oledOverlay := black && area.Mode == AreaOverlay
			visibleSeries := 0
			if oledOverlay {
				for _, v := range m.core.Series {
					if !v.Hidden {
						visibleSeries++
					}
				}
			}
			for k, v := range m.core.Series {
				if v.Hidden {
					continue
				}
				vis := &m.visuals[k]
				dimmed := highlight != "" && highlight != v.ID
				if oledOverlay {
					from := vis.tone.Border.Mix(vis.tone.SurfacePressed, .35)
					if area.Gradient {
						from = vis.tone.Border
					}
					if visibleSeries > 1 {
						from = vis.tone.SurfacePressed.Mix(vis.tone.Border, .25)
					}
					if dimmed {
						from = vis.tone.Surface
					}
					to := style.Transparent
					if v.GradientTop != 0 || v.GradientBottom != 1 {
						from, to = from.MixOklab(to, v.GradientTop), from.MixOklab(to, v.GradientBottom)
					}
					p.FillPathGradient(vis.fill, ui.LinearGradient{
						Angle: 180,
						From:  from,
						To:    to,
					})
				} else if area.Gradient {
					from, to := vis.tone.SurfacePressed, vis.tone.Surface
					if area.Mode != AreaOverlay {
						from, to = vis.tone.SurfacePressed, vis.tone.SurfaceHover
					}
					if dimmed {
						from, to = vis.tone.Surface, style.Transparent
					}
					if v.GradientTop != 0 || v.GradientBottom != 1 {
						from, to = from.MixOklab(to, v.GradientTop), from.MixOklab(to, v.GradientBottom)
					}
					p.FillPathGradient(vis.fill, ui.LinearGradient{
						Angle: 180,
						From:  from,
						To:    to,
					})
				} else {
					fill := vis.tone.SurfaceHover
					if area.Mode != AreaOverlay {
						fill = vis.tone.SurfacePressed
					}
					if dimmed {
						fill = vis.tone.Surface
					}
					p.FillPath(vis.fill, fill)
				}
			}
		}
		if area != nil && drawZero {
			zy := min(r.Y+r.H-0.5, max(r.Y+0.5, chart.Y(r, zeroAt)))
			p.Line(r.X, zy, r.X+r.W, zy, 1, baselineColor)
		}
		if selX, ok := m.core.SelectedX(selected, q); ok {
			x := chart.X(r, selX)
			m.drawDashedVLineAvoiding(p, x, r, 1, 3, 3, cursorColor, crosshairThresholds)
		}
		dimAmount := chartcore.LineDimFactor(black)
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			vis := &m.visuals[k]
			color := vis.color
			strokeW := float32(2.25)
			if highlight != "" {
				if highlight == v.ID {
					strokeW = 2.6
				} else {
					color = color.Mix(canvasColor, dimAmount)
					strokeW = 1.75
				}
			}
			p.StrokePath(&vis.path, strokeW, color)
		}
	}
	if m.core.Enter && q < 1 {
		clip := r
		clip.W *= q
		p.Clip(clip, 0, paint)
	} else {
		paint()
	}
}

func (m *lineChartPaint) drawDashedVLineAvoiding(p *ui.Painter, x float32, r ui.Rect, width, dash, gap float32, c style.Color, thresholds []trendThreshold) {
	if len(thresholds) == 0 {
		m.grid.drawDashedVLine(p, x, r.Y, r.Y+r.H, width, dash, gap, c)
		return
	}
	n := len(thresholds)
	m.thTops = chartcore.ResizeSlice(m.thTops, n)
	m.thWidths = chartcore.ResizeSlice(m.thWidths, n)
	m.thHeights = chartcore.ResizeSlice(m.thHeights, n)
	for i, b := range thresholds {
		m.thTops[i], m.thWidths[i], m.thHeights[i] = b.top, b.width, b.height
	}
	m.crossSegs = chartcore.CrosshairAvoidSegments(m.crossSegs, x, coreRect(r), m.thTops, m.thWidths, m.thHeights, thresholdInset, 2)
	for _, seg := range m.crossSegs {
		m.grid.drawDashedVLine(p, x, seg.Lo, seg.Hi, width, dash, gap, c)
	}
}

func (m *lineChartPaint) drawMarkers(p *ui.Painter, q float32, r ui.Rect, o LineChartOptions, highlight string, selected int, canvasColor style.Color, black bool) {
	clip := uiRect(chartcore.LineMarkerBounds(coreRect(r)))
	if m.core.Enter && q < 1 {
		clip.W -= r.W * (1 - q)
	}
	dimAmount := chartcore.LineDimFactor(black)
	p.Clip(clip, 0, func() {
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			vis := &m.visuals[k]
			color := vis.color
			if highlight != "" && highlight != v.ID {
				color = color.Mix(canvasColor, dimAmount)
			}
			draw := func(i int) {
				x, y := chart.X(r, v.Xs[i]), chart.Y(r, v.Ys[i])
				if i == selected {
					p.Fill(ui.Rect{X: x - 7, Y: y - 7, W: 14, H: 14}, vis.tone.SurfacePressed, 7)
					p.Fill(ui.Rect{X: x - 4.5, Y: y - 4.5, W: 9, H: 9}, canvasColor, 4.5)
					p.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, color, 2.75)
				} else {
					p.Fill(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, canvasColor, 3.5)
					p.Fill(ui.Rect{X: x - 2.25, Y: y - 2.25, W: 4.5, H: 4.5}, color, 2.25)
				}
			}
			if v.PathSettled && !o.ShowPoints {
				// Interleave the selected marker in point order, including
				// when it is itself an isolated point.
				next := selected
				for _, i := range v.Isolated {
					if next >= 0 && next < i {
						if v.MarkerVisible(next) {
							draw(next)
						}
						next = -1
					} else if next == i {
						next = -1
					}
					draw(i)
				}
				if v.MarkerVisible(next) {
					draw(next)
				}
				continue
			}
			for i := range v.Xs {
				if v.MarkerVisible(i) && (i == selected || o.ShowPoints || v.IsolatedAt(i)) {
					draw(i)
				}
			}
		}
	})
}
