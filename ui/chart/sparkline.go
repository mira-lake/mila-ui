package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SparklineKind selects the visual mark used by a compact sparkline.
type SparklineKind uint8

const (
	// SparklineLine renders a compact continuous trend curve with optional area wash.
	SparklineLine SparklineKind = iota
	// SparklineBar renders compact baseline-anchored micro-columns.
	SparklineBar
)

// SparklineCurve controls segment interpolation for SparklineLine.
type SparklineCurve uint8

const (
	// SparklineSmooth interpolates monotone cubic segments without overshoot.
	SparklineSmooth SparklineCurve = iota
	// SparklineLinear joins adjacent known samples with straight segments.
	SparklineLinear
	// SparklineStep holds each sample level horizontally until the next observation.
	SparklineStep
)

const (
	_ uint = uint(SparklineLine) - uint(chartcore.SparklineLine)
	_ uint = uint(chartcore.SparklineLine) - uint(SparklineLine)
	_ uint = uint(SparklineBar) - uint(chartcore.SparklineBar)
	_ uint = uint(chartcore.SparklineBar) - uint(SparklineBar)
	_ uint = uint(SparklineSmooth) - uint(chartcore.SparklineSmooth)
	_ uint = uint(chartcore.SparklineSmooth) - uint(SparklineSmooth)
	_ uint = uint(SparklineLinear) - uint(chartcore.SparklineLinear)
	_ uint = uint(chartcore.SparklineLinear) - uint(SparklineLinear)
	_ uint = uint(SparklineStep) - uint(chartcore.SparklineStep)
	_ uint = uint(chartcore.SparklineStep) - uint(SparklineStep)
)

// SparklineTone maps semantic status intent to theme-aware stroke and delta colors.
type SparklineTone uint8

const (
	// SparklineAccent uses the active theme's primary interactive chart accent.
	SparklineAccent SparklineTone = iota
	// SparklineSuccess indicates healthy or improving directional change.
	SparklineSuccess
	// SparklineWarning indicates elevated latency, load, or approaching limits.
	SparklineWarning
	// SparklineDanger indicates error spikes, regressions, or exceeded budgets.
	SparklineDanger
	// SparklineNeutral renders a quiet muted trend when color emphasis is undesirable.
	SparklineNeutral
)

// SparklineOptions configures a compact sparkline's layout, readout, scale,
// and optional inspection or activation callbacks.
type SparklineOptions struct {
	Label, Description string
	Value, Change      string
	Unit               string
	Width, Height      float32
	ReadoutWidth       float32
	Kind               SparklineKind
	Curve              SparklineCurve
	Tone               SparklineTone
	Color              ui.Color
	NegativeColor      ui.Color
	Area               bool
	Inline             bool
	ShowValue          bool
	IncludeZero        bool
	Static             bool
	Disabled           bool
	ReduceMotion       bool
	Range              *LineChartRange
	FormatValue        func(float64) string
	OnInspect          func(pointID string)
	OnActivate         func(pointID string)
}

type sparklineInputState struct {
	core   chartcore.SparklineSelectState
	retire func(plotInspection)
}

// Sparkline renders a compact trend graphic with optional rolling numeric
// readout and point scrubbing. Caller-owned state stays detached and starts no
// timers or background sampling jobs. A nil state renders in static,
// non-interactive mode without point scrubbing state.
func Sparkline(c *ui.Context, s *SparklineState, o SparklineOptions) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	t := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	var before string
	activated := ""

	showReadout := o.ShowValue || o.Value != "" || o.Change != ""
	showHeader := !o.Inline && (o.Label != "" || showReadout)
	plotW, plotH, readoutW := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, o.Inline, showHeader)

	rng, hasRange := coreRange(o.Range)
	invalidRange := !chartcore.ValidRange(rng, hasRange)

	primaryColor := sparklineColor(t, o)
	var lineWash ui.Color
	if o.Kind != SparklineBar {
		lineWash = chartDataTone(t, primaryColor).SurfacePressed
	}
	negColor := o.NegativeColor
	curve := chartcore.SparklineCurveToCore(chartcore.SparklineCurve(o.Curve))

	initState := func(root ui.Element) {
		if s == nil {
			s = ui.Local(root, "mila.sparkline.fallback", func() SparklineState { return SparklineState{} })
		}
		s.core.EnsureReady()
		before = s.SelectedID()
		if invalidRange && s.core.SelectedIndex() >= 0 {
			s.core.SetSelectedIndex(-1)
		}
	}

	readoutCfg := func() chartcore.SparklineReadoutConfig {
		return chartcore.SparklineReadoutConfig{
			Label:       o.Label,
			Value:       o.Value,
			Change:      o.Change,
			Unit:        o.Unit,
			ShowValue:   o.ShowValue,
			MissingText: i18n.Text(c, "lineMissing", nil),
			EmptyText:   i18n.Text(c, "sparklineEmpty", nil),
		}
	}

	buildPlot := func(area ui.Element) {
		area.Disabled(o.Disabled)
		plotDisabled := o.Disabled || area.IsDisabled()
		if invalidRange {
			s.core.SetSelectedIndex(-1)
			area.Children(func() {
				ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).SingleLine()
			})
			return
		}

		paint := ui.Local(area, "mila.sparkline.paint", newSparklinePaint)
		guard, still := bindPlotMotion(c, area)
		plotReduced := reduced || still
		if paint.core.Owner != s {
			*paint = newSparklinePaint()
			paint.core.Owner = s
		}
		xs, yScale, base, hasDiverging := paint.geometry(s, o)
		points := s.core.Points()
		interactive := !o.Static && !plotDisabled && len(points) > 0
		a11yLabel := o.Label
		if a11yLabel == "" {
			a11yLabel = "Sparkline"
		}
		cfg := readoutCfg()
		restingSummary := chartcore.SparklineSummaryReading(points, cfg, format)

		if interactive {
			area.Role(ui.RoleGroup).Orientation(ui.Horizontal).Label(a11yLabel).Description(o.Description)
			activated = sparklineSelect(c, area, s, xs, o.Kind, o.Inline, func(i int) string {
				return chartcore.SparklinePointReading(points[i], format, o.Unit, cfg.MissingText)
			}, restingSummary, o.OnActivate != nil)
		} else {
			s.core.SetSelectedIndex(-1)
			summary := a11yLabel
			if restingSummary != "" {
				summary = a11yLabel + ": " + restingSummary
			}
			area.Role(ui.RoleImage).Label(summary).Description(o.Description)
		}

		paint.prepare(c.Now(), s, xs, yScale, base, o.Kind, curve, plotReduced)
		selected := s.core.SelectedIndex()
		paint.syncCursor(c.Now(), selected, plotReduced)
		if len(points) == 0 && !o.Inline && plotH >= 32 {
			area.Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "sparklineEmpty", nil)).FontSize(t.Typography.Caption - 0.5).TextColor(t.Text.Muted).SingleLine()
			})
		}
		hoverBg := t.Surface.Hover
		if t.Traits.FlatRestingSurfaces {
			hoverBg = t.Selection.Surface
		}
		colors := sparklinePaintColors{
			grid: t.Chart.Grid, baseline: t.Chart.Baseline,
			cursor: t.Chart.Cursor, axis: t.Chart.Axis,
			canvas: t.Surface.Canvas, hover: hoverBg,
			black: t.Traits.FlatRestingSurfaces,
		}
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			active := guard.active(c, r, p.Visible())
			paint.draw(p, interactivePace, r, o, curve, primaryColor, negColor, lineWash, selected, hasDiverging, plotReduced || !active, colors)
		})
	}

	var root ui.Element
	switch {
	case o.Inline && showReadout:
		readoutTrack := ui.FitContent()
		if readoutW > 0 {
			readoutTrack = ui.Fixed(readoutW)
		}
		root = ui.Grid(c).ColumnTracks(ui.Fixed(plotW), readoutTrack).RowTracks(ui.FitContent()).GapX(8).AlignItems(ui.Center).Disabled(o.Disabled)
		initState(root)
		if o.Label != "" {
			root.Label(o.Label)
		}
		rootDisabled := o.Disabled || root.IsDisabled()
		root.Children(func() {
			c.Key("sparkline-plot")
			area := ui.Box(c).ColumnStart(1).RowStart(1).Width(plotW).Height(plotH)
			buildPlot(area)
			c.Key("sparkline-readout")
			readoutRow := ui.Row(c).ColumnStart(2).RowStart(1).AlignItems(ui.Baseline).Justify(ui.End).Gap(5)
			if readoutW > 0 {
				readoutRow.FillWidth().MinWidth(0)
			} else {
				minW := float32(64)
				if (!o.Static && !rootDisabled) || o.Change != "" {
					minW = 96
				}
				readoutRow.MinWidth(minW)
			}
			readoutRow.Children(func() {
				sparklineRenderReadout(c, s, readoutCfg(), format, reduced, true, t)
			})
		})

	case o.Inline:
		area := ui.Box(c).Width(plotW).Height(plotH).Disabled(o.Disabled)
		initState(area)
		buildPlot(area)
		root = area

	case showHeader:
		grid := ui.Grid(c).RowTracks(ui.FitContent(), ui.Fixed(plotH)).GapY(8).Disabled(o.Disabled)
		initState(grid)
		if plotW > 0 {
			grid.Width(plotW).ColumnTracks(ui.Fr(1))
		} else {
			grid.FillWidth().MinWidth(0).ColumnTracks(ui.Fr(1))
		}
		grid.Children(func() {
			// Create header before plot so accessibility tree order matches visual
			// top-to-bottom order, then populate header children after buildPlot
			// updates s.selected on the current frame.
			c.Key("sparkline-header")
			header := ui.Column(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).Gap(3)

			c.Key("sparkline-plot")
			area := ui.Box(c).ColumnStart(1).RowStart(2).Height(plotH).FillWidth().MinWidth(0)
			buildPlot(area)

			header.Children(func() {
				if o.Label != "" {
					ui.Text(c, o.Label).FontSize(t.Typography.Caption).FontWeight(500).TextColor(t.Text.Secondary).SingleLine()
				}
				if showReadout || o.Label != "" || len(s.core.Points()) > 0 {
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(6).Children(func() {
						sparklineRenderReadout(c, s, readoutCfg(), format, reduced, false, t)
					})
				}
			})
		})
		root = grid

	default:
		area := ui.Box(c).Height(plotH).Disabled(o.Disabled)
		initState(area)
		if plotW > 0 {
			area.Width(plotW)
		} else {
			area.FillWidth().MinWidth(0)
		}
		buildPlot(area)
		root = area
	}

	if before != s.SelectedID() && o.OnInspect != nil {
		o.OnInspect(s.SelectedID())
	}
	if activated != "" && o.OnActivate != nil {
		o.OnActivate(activated)
	}
	return root
}

func sparklineRenderReadout(c *ui.Context, s *SparklineState, cfg chartcore.SparklineReadoutConfig, format func(float64) string, reduced, inline bool, t theme.Tokens) {
	primaryText, secondaryText, numericVal, isMissing, inspecting := chartcore.SparklineReadoutStrings(&s.core, cfg, format)

	valSize := float32(21)
	subSize := t.Typography.Caption
	if inline {
		valSize = t.Typography.Label
		subSize = 11.5
	}

	if primaryText != "" {
		color := t.Text.Primary
		if isMissing {
			color = t.Text.Secondary
		}
		// Only the digits' bounds control rolling. The adjacent reading
		// can remain visible after the number has scrolled out of view.
		value := ui.Row(c.Key("sparkline-value")).AlignItems(ui.Baseline)
		value.Children(func() {
			motion.NumericText(c, primaryText, numericVal, motion.NumericOptions{
				Tempo:        motion.NumericMetric,
				ReduceMotion: reduced || !c.WindowActive() || !value.InView(),
			}).FontSize(valSize).FontWeight(600).FontFeatures("tnum").NoWrap().TextColor(color)
		})
	}

	if secondaryText != "" {
		subColor := t.Text.Secondary
		if !inspecting {
			switch chartcore.SparklineDeltaSign(secondaryText) {
			case 1:
				subColor = t.Status.Success.Text
			case -1:
				subColor = t.Status.Danger.Text
			}
		}
		ui.Text(c.Key("sparkline-aside"), secondaryText).FontSize(subSize).FontWeight(500).FontFeatures("tnum").NoWrap().TextColor(subColor)
	}
}

func sparklineSelect(c *ui.Context, area ui.Element, s *SparklineState, xs []float32, kind SparklineKind, inline bool, describe func(int) string, resting string, activatable bool) string {
	area.Focusable()
	st := ui.Local(area, "mila.sparkline.select", func() sparklineInputState {
		return sparklineInputState{core: chartcore.NewSparklineSelectState()}
	})
	rebound, x, _, over, moved, bounds := bindPlotPointer(c, area, &st.core.PlotPointer, &st.retire, s)
	ptype, _, pressed := area.PressedPointer()
	interactive := plotInteractive(c, area)

	var key chartcore.KeyAction
	var keyActivation bool
	if interactive {
		if len(xs) > 0 {
			switch {
			case area.Shortcut(0, ui.KeyRight), area.Shortcut(0, ui.KeyUp):
				key = chartcore.KeyNext
			case area.Shortcut(0, ui.KeyLeft), area.Shortcut(0, ui.KeyDown):
				key = chartcore.KeyPrev
			case area.Shortcut(0, ui.KeyPageUp):
				key = chartcore.KeyPageUp
			case area.Shortcut(0, ui.KeyPageDown):
				key = chartcore.KeyPageDown
			case area.Shortcut(0, ui.KeyHome):
				key = chartcore.KeyHome
			case area.Shortcut(0, ui.KeyEnd):
				key = chartcore.KeyEnd
			case s.core.SelectedIndex() >= 0 && area.Shortcut(0, ui.KeyEscape):
				key = chartcore.KeyEscape
			}
		}
		keyActivation = activatable && (area.Shortcut(0, ui.KeyEnter) || area.Shortcut(0, ui.KeySpace))
	}

	points := s.core.Points()
	res := chartcore.StepSparklineSelection(&st.core, s.core.SelectedIndex(), xs, func(i int) string {
		return points[i].ID
	}, chartcore.SparklineSelectInput{
		Rebound:       rebound,
		Interactive:   interactive,
		Disabled:      area.IsDisabled(),
		FocusLeft:     area.FocusLeft(),
		Over:          over,
		Moved:         moved,
		Pressed:       pressed,
		IsTouch:       ptype == ui.PointerTouch,
		PressCanceled: area.PressCanceled(),
		Clicked:       area.Clicked(),
		LocalX:        x,
		BoundsW:       bounds.W,
		BoundsH:       bounds.H,
		Kind:          chartcore.SparklineKind(kind),
		Inline:        inline,
		Key:           key,
		KeyActivation: keyActivation,
		Activatable:   activatable,
	})
	s.core.SetSelectedIndex(res.Selected)
	if res.Selected >= 0 && describe != nil {
		desc := describe(res.Selected)
		area.Value(desc)
		if res.Announce {
			c.Announce(desc)
		}
	} else if resting != "" {
		area.Value(resting)
	}
	return res.Activated
}

func sparklineColor(t theme.Tokens, o SparklineOptions) ui.Color {
	if o.Color != (ui.Color{}) {
		return o.Color
	}
	switch o.Tone {
	case SparklineSuccess:
		return t.Chart.Live
	case SparklineWarning:
		return t.Chart.Threshold
	case SparklineDanger:
		return t.Status.Danger.Mark
	case SparklineNeutral:
		return t.Chart.Axis
	default:
		if t.Traits.FlatRestingSurfaces {
			return t.Chart.Series[0]
		}
		return t.Accent.Blue.Mark
	}
}
