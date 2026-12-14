package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	RangeFunc func() *LineChartRange
	// Reactive fields override the corresponding static options.
	DisabledFunc, ReduceMotionFunc func() bool
	Label, Description             string
	Value, Change                  string
	Unit                           string
	Width, Height                  float32
	ReadoutWidth                   float32
	Kind                           SparklineKind
	Curve                          SparklineCurve
	Tone                           SparklineTone
	Color                          style.Color
	NegativeColor                  style.Color
	Area                           bool
	Inline                         bool
	ShowValue                      bool
	IncludeZero                    bool
	Static                         bool
	Disabled                       bool
	ReduceMotion                   bool
	Range                          *LineChartRange
	FormatValue                    func(float64) string
	OnInspect                      func(pointID string)
	OnActivate                     func(pointID string)
}

// Sparkline renders a compact trend graphic with optional rolling numeric
// readout and point scrubbing. Caller-owned state stays detached and starts no
// timers or background sampling jobs. A nil state renders in static,
// non-interactive mode without point scrubbing state.
func Sparkline(s *SparklineState, o SparklineOptions) ui.Element {
	c := ui.Current()
	if s == nil {
		s = &SparklineState{}
		o.Static = true
	}
	s.core.EnsureReady()
	s.updates.init()
	tokens := theme.TokensOf()
	disabled := readers.Live(o.Disabled, o.DisabledFunc)
	reduced := motion.Reduced(func() bool { return disabled() || readers.Live(o.ReduceMotion, o.ReduceMotionFunc)() })
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	showReadout := o.ShowValue || o.Value != "" || o.Change != ""
	showHeader := !o.Inline && (o.Label != "" || showReadout)
	plotW, plotH, readoutW := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, o.Inline, showHeader)

	domain := readers.Live(o.Range, o.RangeFunc)
	invalid := func() bool { return !chartcore.ValidRange(coreRange(domain())) }
	curve := chartcore.SparklineCurveToCore(chartcore.SparklineCurve(o.Curve))
	cfg := func() chartcore.SparklineReadoutConfig {
		return chartcore.SparklineReadoutConfig{
			Label:       o.Label,
			Value:       o.Value,
			Change:      o.Change,
			Unit:        o.Unit,
			ShowValue:   o.ShowValue,
			MissingText: i18n.Text("lineMissing", nil),
			EmptyText:   i18n.Text("sparklineEmpty", nil),
		}
	}

	readoutCfg := cfg()
	buildPlot := func(area ui.Element) {
		area.Disabled(disabled)
		area.Children(func() {
			ui.Show(invalid, func() {
				ui.Text(i18n.Text("lineInvalidRange", nil)).Style(style.SingleLine(true), paintutil.DangerCaption(tokens))
			})
		})
		label := o.Label
		if label == "" {
			label = "Sparkline"
		}
		paint := newSparklinePaint()
		var start motionStart
		paint.core.Owner = s
		off := func() bool {
			s.updates.data.Get()
			return disabled() || invalid() || o.Static || len(s.core.Points()) == 0
		}
		guard := bindPlotMotion(area, disabled, reduced, paint.core.StopMotion)
		var xs []float32
		var diverging bool
		ui.Effect(func() {
			s.updates.data.Get()
			s.updates.cursor.Get()
			if guard.paused {
				guard.settle()
			}
			if invalid() {
				guard.settle()
				area.Repaint()
				return
			}
			opts := o
			opts.Range = domain()
			x, y, base, div := paint.geometry(s, opts)
			xs, diverging = x, div
			still := guard.still()
			before := paint.core.Started
			paint.prepare(c.Now(), s, x, y, base, o.Kind, curve, still)
			start.prepare(before, paint.core.Started)
			paint.syncCursor(c.Now(), s.core.SelectedIndex(), still)
			if len(xs) == 0 {
				guard.clear()
			}
			area.Repaint()
		})
		summary := func() string {
			s.updates.data.Get()
			return chartcore.SparklineSummaryReading(s.core.Points(), readoutCfg, format)
		}
		area.Label(func() string {
			if off() {
				if v := summary(); v != "" {
					return label + ": " + v
				}
			}
			return label
		}).Description(o.Description)
		ui.Watch(off, func(v, _ bool) {
			if v {
				area.Role(ui.RoleImage)
			} else {
				area.Role(ui.RoleGroup).Orientation(ui.Horizontal)
			}
		})
		reading := func() string {
			s.updates.cursor.Get()
			if off() {
				return ""
			}
			if i := s.core.SelectedIndex(); i >= 0 {
				return chartcore.SparklinePointReading(s.core.Points()[i], format, o.Unit, readoutCfg.MissingText)
			}
			return summary()
		}
		if o.Static && s.SelectedID() != "" {
			c.Post(func() {
				if area.Valid() && s.SelectedID() != "" {
					s.Inspect("")
					if o.OnInspect != nil {
						o.OnInspect("")
					}
				}
			})
		}
		if !o.Static {
			st := chartcore.NewSparklineSelectState()
			in := plotInput{owner: s, pointer: &st.PlotPointer, updates: &s.updates, disabled: off, spark: true, inspect: o.OnInspect, activate: o.OnActivate, reading: reading,
				navigation: func(k ui.Key) chartcore.KeyAction {
					switch k {
					case ui.KeyUp:
						return chartcore.KeyNext
					case ui.KeyDown:
						return chartcore.KeyPrev
					case ui.KeyPageUp:
						return chartcore.KeyPageUp
					case ui.KeyPageDown:
						return chartcore.KeyPageDown
					}
					return horizontalKeys(k)
				},
				step: func(e plotEvent) (string, bool) {
					res := chartcore.StepSparklineSelection(&st, s.core.SelectedIndex(), xs, func(i int) string { return s.core.Points()[i].ID }, chartcore.SparklineSelectInput{
						Interactive: !e.off, Disabled: off(), FocusLeft: e.blur, Over: e.over, Moved: e.moved, Pressed: e.held, IsTouch: e.touch, PressCanceled: e.cancel, Clicked: e.click, LocalX: e.x, BoundsW: e.w, BoundsH: e.h, Kind: chartcore.SparklineKind(o.Kind), Inline: o.Inline, Key: e.key, KeyActivation: e.enter, Activatable: o.OnActivate != nil,
					})
					s.core.SetSelectedIndex(res.Selected)
					return res.Activated, res.Announce
				},
			}
			in.bind(area)
		}
		if !o.Inline && plotH >= 32 {
			area.Style(style.Justify(style.Center), style.Align(style.Center)).Children(func() {
				ui.Dynamic(func() {
					s.updates.data.Get()
					if len(s.core.Points()) == 0 && !invalid() {
						t := tokens.Get()
						ui.Text(i18n.Text("sparklineEmpty", nil)).Style(style.FontSize(t.Typography.Caption-.5), style.TextColor(t.Text.Muted), style.SingleLine(true))
					}
				})
			})
		}
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if ui.Untrack(invalid) {
				return
			}
			t := *theme.TokensPtrFor(p.Theme())
			primaryColor := p.Theme().Resolve(sparklineColor(t, o))
			negColor := p.Theme().Resolve(o.NegativeColor)
			var lineWash style.Color
			if o.Kind != SparklineBar {
				lineWash = chartDataTone(t, primaryColor).SurfacePressed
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

			start.align(&paint.core.Started, p.Now())
			paint.draw(p, guard, r, o, curve, primaryColor, negColor, lineWash, s.core.SelectedIndex(), diverging, !guard.active(p, r), colors)
		})
	}
	var root ui.Element
	switch {
	case o.Inline && showReadout:
		readoutTrack := style.FitContent()
		if readoutW > 0 {
			readoutTrack = style.Fixed(readoutW)
		}
		root = ui.Box().Style(style.Columns(style.Tracks(style.Fixed(plotW), readoutTrack)), style.Rows(style.Tracks(style.FitContent())), style.GapX(8), style.Align(style.Center))

		if o.Label != "" {
			root.Label(o.Label)
		}

		root.Children(func() {
			area := ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.Width(plotW), style.Height(plotH))
			buildPlot(area)

			readoutRow := ui.Row().Style(style.ColumnStart(2), style.RowStart(1), style.Align(style.Baseline), style.Justify(style.End), style.Gap(5))
			if readoutW > 0 {
				readoutRow.Style(style.Width(style.Fill), style.MinWidth(0))
			} else {
				minW := float32(64)
				if (!o.Static && !o.Disabled) || o.Change != "" {
					minW = 96
				}
				readoutRow.Style(style.MinWidth(minW))
			}
			readoutRow.Children(func() {
				sparklineRenderReadout(s, readoutCfg, format, reduced, true)
			})
		})

	case showHeader:
		grid := ui.Box().Style(style.Rows(style.Tracks(style.FitContent(), style.Fixed(plotH))), style.GapY(8))

		if plotW > 0 {
			grid.Style(style.Width(plotW), style.Columns(style.Tracks(style.Fr(1))))
		} else {
			grid.Style(style.Width(style.Fill), style.MinWidth(0), style.Columns(style.Tracks(style.Fr(1))))
		}
		grid.Children(func() {
			header := ui.Column().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.MinWidth(0), style.Gap(3))

			area := ui.Box().Style(style.ColumnStart(1), style.RowStart(2), style.Height(plotH), style.Width(style.Fill), style.MinWidth(0))
			buildPlot(area)

			header.Children(func() {
				if o.Label != "" {
					ui.Text(o.Label).Style(style.Dynamic(func() style.Attr {
						t := tokens.Get()
						return style.Of(style.FontSize(t.Typography.Caption), style.FontWeight(500), style.TextColor(t.Text.Secondary))
					}), style.SingleLine(true))
				}
				if showReadout || o.Label != "" || len(s.core.Points()) > 0 {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Baseline), style.Gap(6)).Children(func() {
						sparklineRenderReadout(s, readoutCfg, format, reduced, false)
					})
				}
			})
		})
		root = grid

	default:
		root = ui.Box().Style(style.Height(plotH))
		if plotW > 0 {
			root.Style(style.Width(plotW))
		} else {
			root.Style(style.Width(style.Fill), style.MinWidth(0))
		}
		root.Children(func() {
			buildPlot(ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0)))
		})
	}

	return root
}

func sparklineRenderReadout(s *SparklineState, cfg chartcore.SparklineReadoutConfig, format func(float64) string, reduced ui.Reader[bool], inline bool) {
	tokens := theme.TokensOf()
	type reading struct {
		primary, secondary  string
		number              float64
		missing, inspecting bool
	}
	data := ui.NewMemoFunc(func() *reading {
		s.updates.data.Get()
		s.updates.cursor.Get()
		a, b, n, m, i := chartcore.SparklineReadoutStrings(&s.core, cfg, format)
		return &reading{a, b, n, m, i}
	}, func(a, b *reading) bool { return *a == *b })
	ui.Show(func() bool { return data.Get().primary != "" }, func() {
		active := ui.Current().WindowActive()
		value := ui.Row().Style(style.Align(style.Baseline))
		shown := value.InView(ui.InViewOptions{})
		value.Children(func() {
			theme.WithReducedMotion(readers.Func[bool](func() bool { return reduced.Get() || !shown.Get() || !active.Get() }), func() {
				motion.NumericText(func() string { return data.Get().primary }, func() float64 { return data.Get().number }, motion.NumericOptions{
					Tempo: motion.NumericMetric,
				}).Style(style.FontWeight(600), style.FontFeatures("tnum"), style.NoWrap(true), style.Dynamic(func() style.Attr {
					t := tokens.Get()
					size := float32(21)
					if inline {
						size = t.Typography.Label
					}
					color := t.Text.Primary
					if data.Get().missing {
						color = t.Text.Secondary
					}
					return style.Of(style.FontSize(size), style.TextColor(color))
				}))
			})
		})
	})
	ui.Show(func() bool { return data.Get().secondary != "" }, func() {
		ui.Text(func() string { return data.Get().secondary }).Style(style.FontWeight(500), style.FontFeatures("tnum"), style.NoWrap(true), style.Dynamic(func() style.Attr {
			t := tokens.Get()
			size := t.Typography.Caption
			if inline {
				size = 11.5
			}
			color := t.Text.Secondary
			if !data.Get().inspecting {
				switch chartcore.SparklineDeltaSign(data.Get().secondary) {
				case 1:
					color = t.Status.Success.Text
				case -1:
					color = t.Status.Danger.Text
				}
			}
			return style.Of(style.FontSize(size), style.TextColor(color))
		}))
	})
}

func sparklineColor(t theme.Tokens, o SparklineOptions) style.Color {
	if o.Color != (style.Color{}) {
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
