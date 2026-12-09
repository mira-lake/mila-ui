package chart

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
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
	s := &state.trend
	if !s.ready {
		s.ready = true
		s.selected = -1
	}
	if !chartFinitePositive(o.Height) {
		o.Height = 250
	}
	if o.Mode == BarNormalized {
		o.Range = nil
	}
	format := o.FormatValue
	if format == nil {
		format = lineFormatValue
	}
	t := theme.TokensOf(c)
	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	axisFit := ui.Local(root, "bar-axis-fit", func() plotAxisFit { return plotAxisFit{} })
	root.Children(func() {
		hasData := len(s.data.Points) > 0 && len(s.data.Series) > 0
		headerLabel, headerUnit := o.Label, o.Unit
		if o.HideLabel {
			headerLabel, headerUnit = "", ""
		}
		highlighted := ""
		if hasData {
			targetLegend := ""
			if len(state.targets) > 0 && o.Mode != BarNormalized {
				targetLegend = barTargetsLegendLabel(c, state.targets)
			}
			highlighted = chartHeaderWithTarget(c, s, headerLabel, headerUnit, o.HideLegend, o.Disabled, reduceMotion, targetLegend, o.OnVisibilityChange)
		} else if headerLabel != "" || headerUnit != "" {
			chartHeaderWithCallback(c, s, headerLabel, headerUnit, true, o.Disabled, reduceMotion, nil)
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
		if !validChartRange(o.Range) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		g := state.barGeometry(o.Mode)
		if !g.valid || (o.Mode == BarNormalized && len(state.targets) > 0) {
			ui.Text(c, i18n.Text(c, "barInvalidData", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		value, ticks := state.barScale(g, o)
		categories := state.categories
		band := categories.band
		plotW := axisFit.estimatedWidth(c, root, o.Horizontal)
		var sourceBottomTicks, bottomTicks []chart.Tick
		var bottomWidths []float32
		var axis chart.Axes
		if o.Horizontal {
			if !o.HideValueAxis {
				sourceBottomTicks = ticks
				bottomTicks, bottomWidths = axisFit.fitNumericBottom(c, state, ticks, plotW)
			}
			axis = chart.Axes{Left: categories.left, Bottom: bottomTicks}
		} else {
			sourceBottomTicks = categories.bottom
			bottomTicks, bottomWidths = axisFit.fitCategories(c, state, state.categoriesRev, categories.bottom, plotW)
			var leftTicks []chart.Tick
			if !o.HideValueAxis {
				leftTicks = ticks
			}
			axis = chart.Axes{Left: leftTicks, Bottom: bottomTicks}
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
		reverseStack := !o.Horizontal && g != nil && g.mode != AreaOverlay
		c.Key("plot")
		var dockReadout *chartReadout
		plot := chart.Plot(c, axis, func(area ui.Element) {
			area.Key("bar-plot").Role(ui.RoleGroup).Label(o.Label).Description(plotDescription).Disabled(o.Disabled)
			guard, still := bindPlotMotion(c, area)
			segmentedStacked := o.Segmented && o.Mode != BarGrouped
			segLayout := ui.Local(area, "bar-seg-layout", func() barSegmentedLayout { return barSegmentedLayout{} })
			snapLayout := segLayout.snapNext
			segLayout.snapNext = false
			if !segmentedStacked {
				segLayout.clearCache()
			}
			motion := ui.Local(area, "bar-mark-motion", func() barMarkMotion { return barMarkMotion{} })
			motion.prepare(c, guard, barMotionKey{
				owner:      state,
				revision:   state.revision,
				visibility: state.trend.visibility,
				mode:       o.Mode,
				horizontal: o.Horizontal,
				segmented:  segmentedStacked,
				domLo:      value.Lo,
				domHi:      value.Hi,
			}, reduceMotion || still, snapLayout)
			orderCache := ui.Local(area, "bar-readout-order", func() barReadoutOrderCache { return barReadoutOrderCache{} })
			readoutLayout := ui.Local(area, "bar.readout-layout", func() barReadoutLayoutState { return barReadoutLayoutState{} })
			cachedReadoutIdx := -1
			var cachedReadout chartReadout
			thresholdColor := t.Chart.Threshold
			readoutFor := func(i int) chartReadout {
				if cachedReadoutIdx == i {
					return cachedReadout
				}
				var targetRow *readoutRow
				if target, ok := state.target(s.data.Points[i].ID); ok {
					targetRow = &readoutRow{label: barTargetLabel(c, target), value: format(target.Value), color: thresholdColor}
				}
				cachedReadoutIdx = i
				cachedReadout = buildBarReadoutModel(c, state, orderCache, g, i, format, o, targetRow, reverseStack)
				return cachedReadout
			}
			reading := func(i int) string {
				return readoutFor(i).accessibleText()
			}
			var pointer barPointerState
			activated, pointer = barSelect(c, area, state, categories.centers, reading, o.Horizontal, o.OnActivate != nil)
			selected := s.selected
			drawBarPlotBackdrop(
				c, area, axisFit, segLayout, readoutLayout, guard,
				ticks, sourceBottomTicks, bottomTicks, bottomWidths,
				value, band, s, selected, segmentedStacked, o.Horizontal, o.HideValueAxis, t,
			)
			emphasizedSeriesID, barTops := renderBarMarksAndFootprints(
				c, area, state, s, g, value, band, segLayout, motion,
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
		visible, known := false, false
		for _, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			visible = true
			for _, v := range series.Values {
				if !math.IsNaN(v) {
					known = true
					break
				}
			}
		}
		if !visible {
			ui.Text(c, i18n.Text(c, "lineAllHidden", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !known {
			ui.Text(c, i18n.Text(c, "lineAllMissing", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !o.Disabled && !o.HideHelp {
			ui.Text(c, i18n.Text(c, helpKey, nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		}
	})
	if before != s.SelectedID() && o.OnInspect != nil {
		o.OnInspect(s.SelectedID())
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
	segLayout *barSegmentedLayout,
	readoutLayout *barReadoutLayoutState,
	guard *plotMotion,
	ticks, sourceBottomTicks, bottomTicks []chart.Tick,
	bottomWidths []float32,
	value chart.Linear,
	band chart.Band,
	s *LineChartState,
	selected int,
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
				axisFit.observePlotWidth(r, winW, horizontal, bottomTicks, func(w float32) []chart.Tick {
					return selectCategoryTicks(sourceBottomTicks, bottomWidths, w)
				}) {
				needsInvalidate = true
			}
			if segmentedStacked {
				actualExtent := r.H
				if horizontal {
					actualExtent = r.W
				}
				if segLayout.observe(actualExtent, horizontal) {
					needsInvalidate = true
				}
			}
			if readoutLayout.observe(r) {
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
			if selected >= 0 && selected < len(s.data.Points) {
				cat := band.Band(selected)
				pad := (cat.Hi - cat.Lo) * .16
				if horizontal {
					y0 := chart.Y(r, min(1, 1-cat.Lo+pad))
					y1 := chart.Y(r, max(0, 1-cat.Hi-pad))
					p.Fill(ui.Rect{X: r.X, Y: y0, W: r.W, H: max(0, y1-y0)}, hoverColor, 6)
				} else {
					x0 := chart.X(r, max(0, cat.Lo-pad))
					x1 := chart.X(r, min(1, cat.Hi+pad))
					p.Fill(ui.Rect{X: x0, Y: r.Y, W: max(0, x1-x0), H: r.H}, hoverColor, 6)
				}
			}
		})
	})
}

func renderBarMarksAndFootprints(
	c *ui.Context,
	area ui.Element,
	state *BarChartState,
	s *LineChartState,
	g *areaChartGeometry,
	value chart.Linear,
	band chart.Band,
	segLayout *barSegmentedLayout,
	markMotion *barMarkMotion,
	selected int,
	highlighted string,
	segmentedStacked bool,
	pointer barPointerState,
	format func(float64) string,
	o BarChartOptions,
	t theme.Tokens,
) (emphasizedSeriesID string, barTops []barFootprint) {
	visible := 0
	for _, series := range s.data.Series {
		if !s.hidden[series.ID] {
			visible++
		}
	}

	var segCategories []segmentedCategorySpans
	if segmentedStacked {
		segCategories = segLayout.categories(state, g, o.Mode, o.Horizontal, value)
	}

	bounds := area.LayoutBounds()
	settlingRemain := markMotion.settlingRemaining(c.Now())
	if pointer.owned && settlingRemain > 0 {
		// Schedule one bounded wakeup when a stationary pointer is over
		// a transitioning bar so segment emphasis recovers upon settle.
		c.After(settlingRemain)
	}
	canEmphasize := pointer.owned && selected >= 0 && selected < len(s.data.Points) &&
		bounds.W > 0 && bounds.H > 0 && settlingRemain == 0
	var ptrCat, ptrVal float32
	if canEmphasize {
		if o.Horizontal {
			ptrCat = pointer.y / bounds.H
			ptrVal = pointer.x / bounds.W
		} else {
			ptrCat = pointer.x / bounds.W
			ptrVal = 1 - pointer.y/bounds.H
		}
	}

	numPoints := len(s.data.Points)
	trackFootprints := !o.Horizontal && selected >= 0 && selected < numPoints
	if trackFootprints {
		if cap(state.barTops) < numPoints {
			state.barTops = make([]barFootprint, numPoints)
		} else {
			state.barTops = state.barTops[:numPoints]
		}
		for i := range numPoints {
			cat := band.Band(i)
			state.barTops[i] = barFootprint{xLo: cat.Lo, xHi: cat.Hi}
		}
		barTops = state.barTops
	}

	state.syncBarCacheRevision()
	useCachedLabels := o.FormatValue == nil
	thresholdColor := t.Chart.Threshold
	zeroOutside := value.At(0) < 0 || value.At(0) > 1

	c.Key("bar-marks")
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Clip().IgnoreInput(true).Children(func() {
		slot := 0
		for k, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			for i, p := range s.data.Points {
				var numeric chart.Span
				isZeroHairline := false
				if segmentedStacked {
					sc := segCategories[i]
					if !sc.visible[k] {
						continue
					}
					numeric = sc.spans[k]
					if trackFootprints {
						barTops[i].yHi = max(barTops[i].yHi, numeric.Hi)
					}
				} else {
					lo, hi := g.low[k][i], g.high[k][i]
					if !lineFinite(lo) || !lineFinite(hi) {
						continue
					}
					numeric = value.Span(lo, hi)
					// Clip numeric geometry before construction; inspection keeps raw values.
					numeric.Lo = max(0, min(1, numeric.Lo))
					numeric.Hi = max(0, min(1, numeric.Hi))
					if trackFootprints {
						barTops[i].yHi = max(barTops[i].yHi, numeric.Hi)
					}
					if series.Values[i] == 0 && zeroOutside {
						continue
					}
					isZeroHairline = hi == lo && series.Values[i] == 0
				}
				category := band.Band(i)
				if o.Mode == BarGrouped && visible > 1 {
					width := (category.Hi - category.Lo) / float32(visible)
					gap := .06 * width
					category = chart.Span{Lo: category.Lo + float32(slot)*width + gap, Hi: category.Lo + float32(slot+1)*width - gap}
				}
				if canEmphasize && i == selected && !isZeroHairline && numeric.Hi > numeric.Lo &&
					ptrCat >= category.Lo && ptrCat <= category.Hi &&
					ptrVal >= numeric.Lo && ptrVal <= numeric.Hi {
					emphasizedSeriesID = series.ID
				}
				x, y := category, numeric
				if o.Horizontal {
					x, y = numeric, chart.Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}
				}
				color := barSeriesColor(s, t, series, series.Values[i], o.NegativeColor)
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
				mark := chart.Rect(c, x, y).Background(color).Label(barLabel)
				barRadius := t.Radius.Control
				if segmentedStacked && series.Values[i] != 0 {
					mark.Radius(barRadius)
				} else if series.Values[i] != 0 {
					roundPos := o.Mode == BarGrouped || state.stackEnds[i].positive == k+1
					roundNeg := o.Mode == BarGrouped || state.stackEnds[i].negative == k+1
					if series.Values[i] > 0 && roundPos {
						if o.Horizontal {
							mark.Radius(0, barRadius, barRadius, 0)
						} else {
							mark.Radius(barRadius, barRadius, 0, 0)
						}
					} else if series.Values[i] < 0 && roundNeg {
						if o.Horizontal {
							mark.Radius(barRadius, 0, 0, barRadius)
						} else {
							mark.Radius(0, 0, barRadius, barRadius)
						}
					}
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
			for i, p := range s.data.Points {
				sc := segCategories[i]
				if !sc.zeroSlot {
					continue
				}
				category := band.Band(i)
				x, y := category, sc.zeroSpan
				if o.Horizontal {
					x, y = sc.zeroSpan, chart.Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}
				}
				slotColor := t.Chart.Grid
				if selected >= 0 && selected != i {
					slotColor = slotColor.Mix(t.Surface.Canvas, .24)
				}
				c.Key(barEmptyKey{pointID: p.ID})
				zeroMark := chart.Rect(c, x, y).Background(slotColor).Radius(theme.RadiusPill).
					Label(p.Label + ": " + format(0))
				markMotion.apply(zeroMark, theme.DurationSlow)
			}
		}
		for i, point := range s.data.Points {
			target, ok := state.target(point.ID)
			if !ok {
				continue
			}
			at := value.At(target.Value)
			if at < 0 || at > 1 {
				continue
			}
			category := band.Band(i)
			c.Key(barTargetKey{pointID: point.ID})
			var mark ui.Element
			if o.Horizontal {
				mark = chart.Rect(c, chart.Span{Lo: at, Hi: at}, chart.Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}).Width(2).Margin(0, 0, 0, -1)
			} else {
				mark = chart.Rect(c, category, chart.Span{Lo: at, Hi: at}).Height(2).Margin(-1, 0, 0, 0)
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
	readoutLayout *barReadoutLayoutState,
	orderCache *barReadoutOrderCache,
	band chart.Band,
	s *LineChartState,
	emphasizedSeriesID string,
	barTops []barFootprint,
	readoutFor func(int) chartReadout,
	horizontal bool,
) *chartReadout {
	if s.selected < 0 || s.selected >= len(s.data.Points) {
		readoutLayout.active = false
		orderCache.clear()
		return nil
	}
	readout := readoutFor(s.selected)
	readout.applyEmphasis(emphasizedSeriesID)
	minW := float32(readoutMinWidth)
	if readout.compact {
		minW = readoutCompactMinWidth
	}
	readout.measure(c, minW)
	if !barFloatingReadout(c, area, readoutLayout, band.Band(s.selected), horizontal, readout, barTops) {
		return &readout
	}
	return nil
}

func barTargetLabel(c *ui.Context, t BarChartTarget) string {
	if t.Label != "" {
		return t.Label
	}
	return i18n.Text(c, "barTarget", nil)
}

func barTargetsLegendLabel(c *ui.Context, targets []BarChartTarget) string {
	if len(targets) == 0 {
		return ""
	}
	shared := targets[0].Label
	if shared != "" {
		for _, target := range targets[1:] {
			if target.Label != shared {
				shared = ""
				break
			}
		}
	}
	if shared != "" {
		return shared
	}
	return i18n.Text(c, "barTarget", nil)
}

type barSelectionState struct {
	plotPointer
	categoriesRev uint64
	horizontal    bool
	ready         bool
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
	s := &state.trend
	rebound := st.bind(c, area, s)
	x, y, over, moved := st.position(area)
	_, _, held := area.PressedPointer()
	if !rebound && st.ready && (st.categoriesRev != state.categoriesRev || st.horizontal != horizontal) {
		// Category additions/removals/reorders or orientation flips reassign
		// coordinates, so an in-flight pointer capture must not activate a
		// different category on release.
		st.canceled = st.canceled || st.held || held
	}
	st.categoriesRev = state.categoriesRev
	st.horizontal = horizontal
	st.ready = true
	interactive := plotInteractive(c, area)
	allowPress := st.allowPress(held, interactive)
	if !interactive {
		if st.clear(s.SelectedID()) {
			s.selected = -1
		}
		if s.selected >= 0 {
			area.Value(describe(s.selected))
		}
		return "", barPointerState{}
	}
	old := s.selected
	keyboard := false
	move := func(i int) {
		s.selected = max(0, min(len(positions)-1, i))
		keyboard = true
	}
	next, previous := ui.KeyRight, ui.KeyLeft
	if horizontal {
		next, previous = ui.KeyDown, ui.KeyUp
	}
	switch {
	case area.Shortcut(0, next):
		if s.selected < 0 {
			move(0)
		} else {
			move(s.selected + 1)
		}
	case area.Shortcut(0, previous):
		if s.selected < 0 {
			move(len(positions) - 1)
		} else {
			move(s.selected - 1)
		}
	case area.Shortcut(0, ui.KeyHome):
		move(0)
	case area.Shortcut(0, ui.KeyEnd):
		move(len(positions) - 1)
	case s.selected >= 0 && area.Shortcut(0, ui.KeyEscape):
		s.selected = -1
		keyboard = true
	}
	bounds := area.LayoutBounds()
	position, extent := x, bounds.W
	if horizontal {
		position, extent = y, bounds.H
	}
	pressed := area.Pressed() && area.PressedInside()
	clicked := area.Clicked() && allowPress
	pointer := -1
	if allowPress && over && extent > 0 && (moved || pressed || clicked) {
		pointer = chart.Nearest(positions, position/extent)
	}
	switch {
	case keyboard:
		st.inspected = ""
	case pointer >= 0 && (moved || pressed):
		s.selected = pointer
		st.inspect(s.SelectedID())
	case !over:
		if st.clear(s.SelectedID()) {
			s.selected = -1
		}
	}
	if s.selected >= 0 {
		reading := describe(s.selected)
		area.Value(reading)
		if keyboard && old != s.selected {
			c.Announce(reading)
		}
	}
	if clicked {
		st.commit(s.SelectedID())
	}
	ptrState := barPointerState{
		owned: allowPress && over && st.inspected != "" && st.inspected == s.SelectedID(),
		x:     x,
		y:     y,
	}
	if activatable && s.selected >= 0 && area.Shortcut(0, ui.KeyEnter) {
		return s.SelectedID(), ptrState
	}
	if activatable && clicked {
		// A key can move inspection while the pointer is held. Activation
		// still follows the category at the pointer when the click completes.
		if pointer >= 0 {
			return s.data.Points[pointer].ID, ptrState
		}
		return s.SelectedID(), ptrState
	}
	return "", ptrState
}

func (s *BarChartState) barScale(g *areaChartGeometry, o BarChartOptions) (chart.Linear, []chart.Tick) {
	if o.Mode == BarNormalized {
		return normalizedScale()
	}
	lo, hi := g.lo, g.hi
	for _, target := range s.targets {
		lo, hi = min(lo, target.Value), max(hi, target.Value)
	}
	if o.HideValueAxis && o.Range == nil {
		if lo == hi {
			hi = lo + 1
		} else {
			pad := (hi - lo) * .04
			if lo < 0 && !math.IsInf(lo-pad, 0) {
				lo -= pad
			}
			if hi > 0 && !math.IsInf(hi+pad, 0) {
				hi += pad
			}
		}
		return chart.NewLinear(lo, hi), nil
	}
	if lo == hi {
		hi = lo + 1
	} else {
		pad := (hi - lo) * .1
		if lo < 0 {
			lo -= pad
		}
		if hi > 0 {
			hi += pad
		}
	}
	return finishLinearScale(lo, hi, o.Range, o.FormatValue)
}
