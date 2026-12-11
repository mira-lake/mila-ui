package chart

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChartMode places visible series side by side (BarGrouped, the default),
// stacks positive and negative values separately (BarStacked), or shows each
// nonnegative part as a share of its category’s visible total (BarNormalized).
type BarChartMode uint8

const (
	BarGrouped BarChartMode = iota
	BarStacked
	BarNormalized
)

const (
	_ uint = uint(BarGrouped) - uint(chartcore.BarGrouped)
	_ uint = uint(chartcore.BarGrouped) - uint(BarGrouped)
	_ uint = uint(BarStacked) - uint(chartcore.BarStacked)
	_ uint = uint(chartcore.BarStacked) - uint(BarStacked)
	_ uint = uint(BarNormalized) - uint(chartcore.BarNormalized)
	_ uint = uint(chartcore.BarNormalized) - uint(BarNormalized)
)

// BarChartOptions configures chart presentation and caller callbacks.
type BarChartOptions struct {
	Label, Description, Unit           string
	Height                             float32
	Mode                               BarChartMode
	Horizontal                         bool
	Segmented                          bool // Draws stacked/normalized bars as gapped rounded blocks with a minimum visible segment floor and zero-day slots.
	HideLabel                          bool // Omits the visible title and unit header while preserving Label and Unit for assistive readings.
	HideValueAxis                      bool // Omits numeric value axis ticks, gridlines and baseline rules while retaining category labels.
	HideHelp                           bool // Omits the visible footer inspection caption while preserving assistive keyboard instructions.
	ShowShares                         bool // Appends visible nonnegative percentage shares to stacked bar readouts.
	SortReadoutByValue                 bool // Orders visible series descending in the category readout and omits zero-value series on complete categories.
	HideLegend, Disabled, ReduceMotion bool
	Loading                            bool
	Error                              string
	HighlightSeriesID                  string          // External series ID to emphasize across categories; built-in legend hover takes precedence while active.
	Range                              *LineChartRange // Overrides the axis of grouped and stacked bars.
	NegativeColor                      ui.Color
	FormatValue                        func(float64) string
	OnInspect, OnActivate              func(categoryID string)
	OnVisibilityChange                 func(seriesID string, visible bool)
}

type barPointerState struct {
	owned bool
	x, y  float32
}

// BarChart composes native Plot/Band/Rect marks and trend legend/readouts.
// Inspection uses native focus/shortcuts and nearest-category lookup along the
// category axis. No sampling job is started. Passing a nil state returns an
// empty element.
func BarChart(c *ui.Context, state *BarChartState, o BarChartOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	s := &state.core.Trend
	s.EnsureReady()
	if !chartcore.FinitePositive(o.Height) {
		o.Height = 250
	}
	if o.Mode == BarNormalized {
		o.Range = nil
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	t := theme.TokensOf(c)
	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	before := state.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	axisFit := ui.Local(root, "bar-axis-fit", func() plotAxisFit { return plotAxisFit{} })
	root.Children(func() {
		points := s.Points()
		seriesList := s.Series()
		hasData := len(points) > 0 && len(seriesList) > 0
		headerLabel, headerUnit := o.Label, o.Unit
		if o.HideLabel {
			headerLabel, headerUnit = "", ""
		}
		highlighted := ""
		if hasData {
			targetLegend := ""
			if len(state.core.Targets) > 0 && o.Mode != BarNormalized {
				targetLegend = chartcore.TargetsLegendLabel(state.core.Targets, i18n.Text(c, "barTarget", nil))
			}
			highlighted = chartHeaderWithTarget(c, s, state.seriesColors, headerLabel, headerUnit, o.HideLegend, o.Disabled, reduceMotion, targetLegend, o.OnVisibilityChange)
		} else if headerLabel != "" || headerUnit != "" {
			chartHeader(c, s, state.seriesColors, headerLabel, headerUnit, true, o.Disabled, reduceMotion)
		}
		if highlighted == "" && o.HighlightSeriesID != "" && s.SeriesVisible(o.HighlightSeriesID) {
			highlighted = o.HighlightSeriesID
		}
		chartStatus(c, t, o.Loading, o.Error)
		if !hasData {
			axisFit.reset()
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		rng, hasRange := coreRange(o.Range)
		if !chartcore.ValidRange(rng, hasRange) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		mode := chartcore.BarMode(o.Mode)
		g := state.core.BarGeometry(mode)
		if !g.Valid || (o.Mode == BarNormalized && len(state.core.Targets) > 0) {
			ui.Text(c, i18n.Text(c, "barInvalidData", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		value, ticks := state.core.BarScale(g, mode, o.HideValueAxis, rng, hasRange, o.FormatValue)
		categories := state.core.Categories
		uiCatLeft, uiCatBottom := state.uiCategoryTicks()
		band := categories.Band
		plotW := axisFit.estimatedWidth(c, root, o.Horizontal)
		var sourceBottomTicks, bottomTicks []chartcore.Tick
		var bottomUITicks []chart.Tick
		var bottomWidths []float32
		var axis chart.Axes
		if o.Horizontal {
			if !o.HideValueAxis {
				sourceBottomTicks = ticks
				bottomTicks, bottomUITicks, bottomWidths = axisFit.fitNumericBottom(c, state, ticks, plotW)
			}
			axis = chart.Axes{Left: uiCatLeft, Bottom: bottomUITicks}
		} else {
			sourceBottomTicks = categories.Bottom
			bottomTicks, bottomUITicks, bottomWidths = axisFit.fitCategories(c, state, state.core.CategoriesRev, categories.Bottom, uiCatBottom, plotW)
			var leftTicks []chart.Tick
			if !o.HideValueAxis {
				leftTicks = axisFit.cachedUITicks(ticks)
			}
			axis = chart.Axes{Left: leftTicks, Bottom: bottomUITicks}
		}
		axisFontSize, axisColor := t.Typography.Micro, t.Chart.Axis
		axis.Label = func(side chart.Side, tick chart.Tick) {
			text := ui.Text(c, tick.Label).NoWrap().FontSize(axisFontSize).TextColor(axisColor).FontFeatures("tnum")
			if o.Horizontal && side == chart.Left {
				text.MaxWidth(88).SingleLine()
			}
		}
		helpKey := "lineInspectHelp"
		if o.Horizontal {
			helpKey = "barInspectVerticalHelp"
		}
		plotDescription := o.Description
		if o.HideHelp && !o.Disabled {
			hint := i18n.Text(c, helpKey, nil)
			if plotDescription == "" {
				plotDescription = hint
			} else {
				plotDescription = plotDescription + ". " + hint
			}
		}
		reverseStack := !o.Horizontal && g != nil && g.Mode != chartcore.AreaOverlay
		c.Key("plot")
		var dockReadout *chartReadout
		plot := chart.Plot(c, axis, func(area ui.Element) {
			area.Key("bar-plot").Role(ui.RoleGroup).Label(o.Label).Description(plotDescription).Disabled(o.Disabled)
			guard, still := bindPlotMotion(c, area)
			segmentedStacked := o.Segmented && o.Mode != BarGrouped
			segLayout := ui.Local(area, "bar-seg-layout", func() chartcore.BarSegmentedLayout { return chartcore.BarSegmentedLayout{} })
			snapLayout := segLayout.ConsumeSnap()
			if !segmentedStacked {
				segLayout.ClearCache()
			}
			markMotion := ui.Local(area, "bar-mark-motion", func() barMarkMotion { return barMarkMotion{} })
			markMotion.prepare(c, guard, chartcore.BarMotionKey{
				Owner:      state,
				Revision:   state.core.Revision,
				Visibility: s.Visibility(),
				Mode:       mode,
				Horizontal: o.Horizontal,
				Segmented:  segmentedStacked,
				DomLo:      value.Lo,
				DomHi:      value.Hi,
			}, reduceMotion || still, snapLayout)
			orderCache := ui.Local(area, "bar-readout-order", func() chartcore.BarReadoutOrderCache { return chartcore.BarReadoutOrderCache{} })
			readoutLayout := ui.Local(area, "bar.readout-layout", func() chartcore.BarReadoutLayoutState { return chartcore.BarReadoutLayoutState{} })
			cachedReadoutIdx := -1
			var cachedReadout chartReadout
			thresholdColor := t.Chart.Threshold
			readoutFor := func(i int) chartReadout {
				if cachedReadoutIdx == i {
					return cachedReadout
				}
				var targetRow chartcore.ReadoutRowMetrics
				var targetColor ui.Color
				var hasTarget bool
				if target, ok := state.core.Target(points[i].ID); ok {
					targetRow = chartcore.ReadoutRowMetrics{Label: barTargetLabel(c, target), Value: format(target.Value)}
					targetColor = thresholdColor
					hasTarget = true
				}
				cachedReadoutIdx = i
				cachedReadout = buildBarReadoutModel(c, state, orderCache, g, i, format, o, targetRow, targetColor, hasTarget, reverseStack)
				return cachedReadout
			}
			reading := func(i int) string {
				return readoutFor(i).accessibleText()
			}
			var pointer barPointerState
			activated, pointer = barSelect(c, area, state, categories.Centers, reading, o.Horizontal, o.OnActivate != nil)
			selected := s.SelectedIndex()
			drawBarPlotBackdrop(
				c, area, axisFit, segLayout, readoutLayout, guard,
				ticks, sourceBottomTicks, bottomTicks, bottomWidths,
				value, band, len(points), selected, segmentedStacked, o.Horizontal, o.HideValueAxis, t,
			)
			emphasizedSeriesID, barTops := renderBarMarksAndFootprints(
				c, area, state, s, g, value, band, segLayout, markMotion,
				selected, highlighted, segmentedStacked, pointer, format, o, t,
			)
			dockReadout = renderBarReadout(
				c, area, readoutLayout, orderCache, band, s,
				emphasizedSeriesID, barTops, readoutFor, o.Horizontal,
			)
		}).Height(o.Height).FillWidth().MinWidth(0).GapX(10).GapY(8)
		if o.HideValueAxis {
			plot.Padding(6, 4, 4, 4)
		} else {
			plot.Padding(8, 14, 6, 4)
		}
		if dockReadout != nil {
			width := plot.LayoutBounds().W
			if width == 0 {
				width, _ = c.Size()
			}
			c.Key("docked-bar-readout")
			ui.Box(c).FillWidth().AlignItems(ui.Center).IgnoreInput(true).Children(func() {
				panel := ui.Column(c).Width(min(dockReadout.preferredWidth, width*.97)).MaxWidthPercent(100).MinWidth(0)
				dockReadout.render(c, panel)
			})
		}
		visible, known := s.HasVisibleAndKnown()
		if !visible {
			ui.Text(c, i18n.Text(c, "lineAllHidden", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !known {
			ui.Text(c, i18n.Text(c, "lineAllMissing", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !o.Disabled && !o.HideHelp {
			ui.Text(c, i18n.Text(c, helpKey, nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		}
	})
	if before != state.SelectedID() && o.OnInspect != nil {
		o.OnInspect(state.SelectedID())
	}
	if activated != "" {
		o.OnActivate(activated)
	}
	return root
}

func drawBarPlotBackdrop(
	c *ui.Context,
	area ui.Element,
	axisFit *plotAxisFit,
	segLayout *chartcore.BarSegmentedLayout,
	readoutLayout *chartcore.BarReadoutLayoutState,
	guard *plotMotion,
	ticks, sourceBottomTicks, bottomTicks []chartcore.Tick,
	bottomWidths []float32,
	value chartcore.Linear,
	band chartcore.Band,
	numPoints, selected int,
	segmentedStacked, horizontal, hideValueAxis bool,
	t theme.Tokens,
) {
	services := c.Services()
	winW, _ := c.Size()
	baselineColor, gridColor, hoverColor := t.Chart.Baseline, t.Chart.Grid, t.Surface.Hover
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		// Marks animate through native element transitions. A late
		// disable rebuilds them once to settle their geometry.
		guard.disabledAtPaint(c)
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		needsInvalidate := false
		if !c.WindowHidden() {
			if len(sourceBottomTicks) > 0 &&
				axisFit.observePlotWidth(r, winW, horizontal, bottomTicks, func(w float32) []chartcore.Tick {
					return chartcore.SelectCategoryTicks(sourceBottomTicks, bottomWidths, w)
				}) {
				needsInvalidate = true
			}
			if segmentedStacked {
				actualExtent := r.H
				if horizontal {
					actualExtent = r.W
				}
				if segLayout.Observe(actualExtent, horizontal) {
					needsInvalidate = true
				}
			}
			if readoutLayout.Observe(coreRect(r)) {
				needsInvalidate = true
			}
		}
		if needsInvalidate {
			services.Invalidate()
		}
		p.Clip(r, 0, func() {
			if !hideValueAxis {
				if horizontal {
					drawAxisGridV(p, r, ticks, baselineColor, gridColor)
				} else {
					drawAxisGridH(p, r, ticks, baselineColor, gridColor)
				}
				if value.Lo < 0 && value.Hi > 0 {
					if horizontal {
						x := chart.X(r, value.At(0))
						p.Line(x, r.Y, x, r.Y+r.H, 1, baselineColor)
					} else {
						y := chart.Y(r, value.At(0))
						p.Line(r.X, y, r.X+r.W, y, 1, baselineColor)
					}
				}
			}
			// Subtle hover/focus highlight band behind the inspected category.
			if selected >= 0 && selected < numPoints {
				p.Fill(uiRect(chartcore.BarHighlightBand(coreRect(r), band.Band(selected), horizontal)), hoverColor, 6)
			}
		})
	})
}

func renderBarMarksAndFootprints(
	c *ui.Context,
	area ui.Element,
	state *BarChartState,
	s *chartcore.TrendState,
	g *chartcore.AreaGeometry,
	value chartcore.Linear,
	band chartcore.Band,
	segLayout *chartcore.BarSegmentedLayout,
	markMotion *barMarkMotion,
	selected int,
	highlighted string,
	segmentedStacked bool,
	pointer barPointerState,
	format func(float64) string,
	o BarChartOptions,
	t theme.Tokens,
) (emphasizedSeriesID string, barTops []chartcore.BarFootprint) {
	points := s.Points()
	seriesList := s.Series()
	visible := s.VisibleCount()
	mode := chartcore.BarMode(o.Mode)

	var segCategories []chartcore.SegmentedCategorySpans
	if segmentedStacked {
		segCategories = segLayout.Categories(state, &state.core, g, mode, o.Horizontal, value)
	}

	bounds := area.LayoutBounds()
	settlingRemain := markMotion.core.SettlingRemaining(c.Now())
	if pointer.owned && settlingRemain > 0 {
		// Schedule one bounded wakeup when a stationary pointer is over
		// a transitioning bar so segment emphasis recovers upon settle.
		c.After(settlingRemain)
	}
	canEmphasize := pointer.owned && selected >= 0 && selected < len(points) &&
		bounds.W > 0 && bounds.H > 0 && settlingRemain == 0
	var ptrCat, ptrVal float32
	if canEmphasize {
		ptrCat, ptrVal = chartcore.BarPointerCoords(pointer.x, pointer.y, bounds.W, bounds.H, o.Horizontal)
	}

	trackFootprints := !o.Horizontal && selected >= 0 && selected < len(points)
	if trackFootprints {
		barTops = state.core.ResetBarTops()
	}

	state.syncBarCacheRevision()
	useCachedLabels := o.FormatValue == nil
	thresholdColor := t.Chart.Threshold
	zeroOutside := value.At(0) < 0 || value.At(0) > 1

	c.Key("bar-marks")
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Clip().IgnoreInput(true).Children(func() {
		slot := 0
		for k, series := range seriesList {
			if s.SeriesHidden(series.ID) {
				continue
			}
			for i, p := range points {
				var numeric chartcore.Span
				isZeroHairline := false
				if segmentedStacked {
					sc := segCategories[i]
					if !sc.Visible[k] {
						continue
					}
					numeric = sc.Spans[k]
					if trackFootprints {
						barTops[i].YHi = max(barTops[i].YHi, numeric.Hi)
					}
				} else {
					lo, hi := g.Low[k][i], g.High[k][i]
					if !chartcore.IsFinite(lo) || !chartcore.IsFinite(hi) {
						continue
					}
					numeric = value.Span(lo, hi)
					// Clip numeric geometry before construction; inspection keeps raw values.
					numeric.Lo = chartcore.Clamp01(numeric.Lo)
					numeric.Hi = chartcore.Clamp01(numeric.Hi)
					if trackFootprints {
						barTops[i].YHi = max(barTops[i].YHi, numeric.Hi)
					}
					if series.Values[i] == 0 && zeroOutside {
						continue
					}
					isZeroHairline = hi == lo && series.Values[i] == 0
				}
				category := band.Band(i)
				if o.Mode == BarGrouped && visible > 1 {
					category = chartcore.GroupedCategorySpan(category, slot, visible)
				}
				if canEmphasize && i == selected && chartcore.HitTestBarMark(ptrCat, ptrVal, category, numeric, isZeroHairline) {
					emphasizedSeriesID = series.ID
				}
				x, y := chartcore.ProjectBarMarkSpans(category, numeric, o.Horizontal)
				color := barSeriesColor(s, state.seriesColors, t, k, series.Values[i], o.NegativeColor)
				if highlighted != "" && highlighted != series.ID {
					color = color.Mix(t.Surface.Canvas, .78)
				}
				if selected >= 0 && selected != i {
					color = color.Mix(t.Surface.Canvas, .24)
				}
				c.Key(state.barMarkKeyFor(k, i, p.ID, series.ID))
				var barLabel string
				if useCachedLabels {
					barLabel = state.barMarkDefaultLabelFor(k, i, p.Label, series.Label, series.Values[i])
				} else {
					barLabel = p.Label + ", " + series.Label + ": " + format(series.Values[i])
				}
				mark := chart.Rect(c, uiSpan(x), uiSpan(y)).Background(color).Label(barLabel)
				barRadius := t.Radius.Control
				var ends chartcore.BarStackEnds
				if i < len(state.core.StackEnds) {
					ends = state.core.StackEnds[i]
				}
				corners := chartcore.BarMarkCorners(mode, o.Horizontal, segmentedStacked, series.Values[i], k, ends)
				switch {
				case corners.TopLeft && corners.TopRight && corners.BottomRight && corners.BottomLeft:
					mark.Radius(barRadius)
				case corners.TopLeft || corners.TopRight || corners.BottomRight || corners.BottomLeft:
					var tl, tr, br, bl float32
					if corners.TopLeft {
						tl = barRadius
					}
					if corners.TopRight {
						tr = barRadius
					}
					if corners.BottomRight {
						br = barRadius
					}
					if corners.BottomLeft {
						bl = barRadius
					}
					mark.Radius(tl, tr, br, bl)
				}
				markMotion.apply(mark, 280*time.Millisecond)
				if isZeroHairline {
					// A baseline hairline reports true zero without inventing height.
					if o.Horizontal {
						mark.Width(1).Margin(0, 0, 0, -.5)
					} else {
						mark.Height(1).Margin(-.5, 0, 0, 0)
					}
				}
			}
			slot++
		}
		if segmentedStacked {
			for i, p := range points {
				sc := segCategories[i]
				if !sc.ZeroSlot {
					continue
				}
				x, y := chartcore.ProjectBarMarkSpans(band.Band(i), sc.ZeroSpan, o.Horizontal)
				slotColor := t.Chart.Grid
				if selected >= 0 && selected != i {
					slotColor = slotColor.Mix(t.Surface.Canvas, .24)
				}
				c.Key(barEmptyKey{pointID: p.ID})
				zeroMark := chart.Rect(c, uiSpan(x), uiSpan(y)).Background(slotColor).Radius(theme.RadiusPill).
					Label(p.Label + ": " + format(0))
				markMotion.apply(zeroMark, theme.DurationSlow)
			}
		}
		for i, point := range points {
			target, ok := state.core.Target(point.ID)
			if !ok {
				continue
			}
			at := value.At(target.Value)
			if at < 0 || at > 1 {
				continue
			}
			x, y := chartcore.ProjectBarMarkSpans(band.Band(i), chartcore.Span{Lo: at, Hi: at}, o.Horizontal)
			c.Key(barTargetKey{pointID: point.ID})
			var mark ui.Element
			if o.Horizontal {
				mark = chart.Rect(c, uiSpan(x), uiSpan(y)).Width(2).Margin(0, 0, 0, -1)
			} else {
				mark = chart.Rect(c, uiSpan(x), uiSpan(y)).Height(2).Margin(-1, 0, 0, 0)
			}
			isHoriz := o.Horizontal
			mark.Draw(func(p *ui.Painter, r ui.Rect) {
				scale := max(float32(1), p.Scale())
				thick := max(1/scale, float32(math.Round(float64(2*scale)))/scale)
				if isHoriz {
					x := float32(math.Round(float64(r.X*scale))) / scale
					p.Fill(ui.Rect{X: x, Y: r.Y, W: thick, H: r.H}, thresholdColor, thick/2)
					return
				}
				y := float32(math.Round(float64(r.Y*scale))) / scale
				p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, thresholdColor, thick/2)
			})
			mark.Label(barTargetLabel(c, target) + ": " + format(target.Value))
			markMotion.apply(mark, 280*time.Millisecond)
		}
	})
	return emphasizedSeriesID, barTops
}

func renderBarReadout(
	c *ui.Context,
	area ui.Element,
	readoutLayout *chartcore.BarReadoutLayoutState,
	orderCache *chartcore.BarReadoutOrderCache,
	band chartcore.Band,
	s *chartcore.TrendState,
	emphasizedSeriesID string,
	barTops []chartcore.BarFootprint,
	readoutFor func(int) chartReadout,
	horizontal bool,
) *chartReadout {
	selected := s.SelectedIndex()
	if selected < 0 || selected >= len(s.Points()) {
		readoutLayout.Active = false
		orderCache.Clear()
		return nil
	}
	readout := readoutFor(selected)
	readout.applyEmphasis(emphasizedSeriesID)
	minW := float32(readoutMinWidth)
	if readout.compact {
		minW = readoutCompactMinWidth
	}
	readout.measure(c, minW)
	if !barFloatingReadout(c, area, readoutLayout, band.Band(selected), horizontal, readout, barTops) {
		return &readout
	}
	return nil
}

func barTargetLabel(c *ui.Context, t chartcore.BarTarget) string {
	if t.Label != "" {
		return t.Label
	}
	return i18n.Text(c, "barTarget", nil)
}

type barSelectionState struct {
	core   chartcore.BarSelectState
	retire func(plotInspection)
}

// Reuse native focus/commands and nearest-point lookup for either orientation,
// remembering absolute pointer movement so layout changes do not
// masquerade as mouse input after a keyboard choice.
func barSelect(c *ui.Context, area ui.Element, state *BarChartState, positions []float32, describe func(int) string, horizontal, activatable bool) (string, barPointerState) {
	area.Focusable()
	// Clickable native elements also take Space by default. A chart activates
	// only through a pointer click or Enter, not button-style Space presses.
	area.Shortcut(0, ui.KeySpace)
	st := ui.Local(area, "bar.selection", func() barSelectionState { return barSelectionState{} })
	rebound, x, y, over, moved, bounds := bindPlotPointer(c, area, &st.core.PlotPointer, &st.retire, state)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)

	var key chartcore.KeyAction
	if interactive {
		next, previous := ui.KeyRight, ui.KeyLeft
		if horizontal {
			next, previous = ui.KeyDown, ui.KeyUp
		}
		switch {
		case area.Shortcut(0, next):
			key = chartcore.KeyNext
		case area.Shortcut(0, previous):
			key = chartcore.KeyPrev
		case area.Shortcut(0, ui.KeyHome):
			key = chartcore.KeyHome
		case area.Shortcut(0, ui.KeyEnd):
			key = chartcore.KeyEnd
		case state.core.Trend.SelectedIndex() >= 0 && area.Shortcut(0, ui.KeyEscape):
			key = chartcore.KeyEscape
		}
	}
	points := state.core.Trend.Points()
	res := chartcore.StepBarSelection(&st.core, state.core.Trend.SelectedIndex(), positions, func(i int) string {
		return points[i].ID
	}, chartcore.BarSelectInput{
		Rebound:       rebound,
		CategoriesRev: state.core.CategoriesRev,
		Horizontal:    horizontal,
		Interactive:   interactive,
		Over:          over,
		Moved:         moved,
		Held:          held,
		Pressed:       area.Pressed(),
		PressedInside: area.PressedInside(),
		Clicked:       area.Clicked(),
		LocalX:        x,
		LocalY:        y,
		BoundsW:       bounds.W,
		BoundsH:       bounds.H,
		Key:           key,
		Activatable:   activatable,
	})
	state.core.Trend.SetSelectedIndex(res.Selected)
	if res.Selected >= 0 {
		reading := describe(res.Selected)
		area.Value(reading)
		if res.Announce {
			c.Announce(reading)
		}
	}
	ptrState := barPointerState{owned: res.PointerOwned, x: x, y: y}
	if interactive && activatable && res.Selected >= 0 && area.Shortcut(0, ui.KeyEnter) {
		return state.SelectedID(), ptrState
	}
	return res.Activated, ptrState
}
