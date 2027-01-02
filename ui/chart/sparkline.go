package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// Chain Element.Disabled on the returned element to disable the sparkline.
type SparklineOptions struct {
	// Label names the sparkline in the card header and accessibility tree.
	Label prop.Text
	// Description provides supplementary accessible context for the sparkline.
	Description prop.Text
	// Value optionally overrides the displayed primary readout text when not inspecting a point.
	Value prop.Text
	// Change optionally displays a secondary delta badge beside the primary value when not inspecting.
	Change prop.Text
	// Unit appends a measurement unit to formatted point values and accessible readings.
	Unit prop.Text
	// Range optionally returns an explicit finite increasing Y-axis domain; nil fits the data automatically.
	Range func() *LineChartRange
	// Tone returns the semantic color intent for the stroke or bars; nil defaults to SparklineAccent.
	Tone func() SparklineTone
	// Color optionally returns an explicit color override for the stroke or bars.
	Color func() style.Color

	// Width sets the plot width in DIPs; non-positive values use the default width for the layout mode.
	Width float32
	// Height sets the plot height in DIPs; non-positive values use the default height for the layout mode.
	Height float32
	// ReadoutWidth reserves a fixed readout column width in DIPs for aligned Inline sparklines.
	ReadoutWidth float32
	// Kind selects SparklineLine (default) or SparklineBar rendering.
	Kind SparklineKind
	// Curve selects smooth, linear, or step interpolation when Kind is SparklineLine.
	Curve SparklineCurve
	// NegativeColor optionally overrides the bar color for negative observations in SparklineBar mode.
	NegativeColor style.Color
	// Area adds a translucent fill wash under SparklineLine curves when true.
	Area bool
	// Inline arranges the plot and readout horizontally in a compact single row when true.
	Inline bool
	// ShowValue renders the latest or inspected formatted value even when Value is nil.
	ShowValue bool
	// IncludeZero extends the fitted SparklineLine Y domain to include zero when true.
	IncludeZero bool
	// Static disables pointer and keyboard scrubbing so the sparkline stays non-interactive.
	Static bool
	// FormatValue formats numeric values for readouts and accessible descriptions; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect reports user inspection changes and clearing on data removal.
	// Direct Inspect calls do not emit callbacks.
	OnInspect func(pointID string)
	// OnActivate is invoked on primary click, Enter, or Space while inspecting a point.
	OnActivate func(pointID string)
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
	s.updates.bind(s, o.OnInspect)
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}

	invalid := func() bool {
		rng, has := readRange(o.Range)
		return !chartcore.ValidRange(rng, has)
	}
	curve := chartcore.SparklineCurveToCore(chartcore.SparklineCurve(o.Curve))
	readoutCfg := func() chartcore.SparklineReadoutConfig {
		return chartcore.SparklineReadoutConfig{
			Label:       prop.ReadText(o.Label),
			Value:       prop.ReadText(o.Value),
			Change:      prop.ReadText(o.Change),
			Unit:        prop.ReadText(o.Unit),
			ShowValue:   o.ShowValue,
			MissingText: i18n.TextFor(c.Locale(), "lineMissing", nil),
			EmptyText:   i18n.TextFor(c.Locale(), "sparklineEmpty", nil),
		}
	}

	buildPlot := func(area ui.Element, effDisabled ui.Reader[bool], showEmptyText func() bool) {
		ui.OnCleanup(func() { area = ui.Element{} })
		area.Children(func() {
			if o.Range != nil {
				ui.Show(invalid, func() {
					ui.Text(i18n.Live(c, "lineInvalidRange")).Style(style.SingleLine(true), paintutil.DangerCaption(tokens))
				})
			}
		})
		paint := newSparklinePaint()
		var start motionStart
		var layout uint64
		inactive := ui.NewMemo(func() bool {
			s.updates.data.Get()
			return len(s.core.Points()) == 0 || invalid()
		})
		if !o.Static {
			area.Disabled(inactive).DimDisabled(false)
		}
		off := ui.NewMemo(func() bool {
			return effDisabled.Get() || o.Static || inactive.Get()
		})
		guard := bindPlotMotion(area, effDisabled, reduced, func() {
			paint.stopMotion()
			start.clear()
		})
		var (
			xs        []float32
			diverging bool
			isInvalid bool
			curColor  style.Color
			curTone   SparklineTone
		)
		ui.Effect(func() {
			s.updates.data.Get()
			s.updates.cursor.Get()
			rng, has := readRange(o.Range)
			if guard.paused {
				guard.settle()
			}
			if !chartcore.ValidRange(rng, has) {
				isInvalid = true
				paint = newSparklinePaint()
				xs = nil
				diverging = false
				guard.settle()
				area.Repaint()
				return
			}
			isInvalid = false
			x, y, base, div := paint.geometry(s, o.Kind, o.IncludeZero, rng, has)
			xs, diverging = x, div
			still := guard.still()
			changed := paint.prepare(start.sample(c.Now()), s, x, y, base, o.Kind, curve, still)
			start.prepare(changed, paint.core.Started)
			if o.Kind != SparklineBar {
				paint.syncCursor(c.Now(), s.core.SelectedIndex(), still)
			}
			if len(xs) == 0 {
				guard.clear()
			}
			area.Repaint()
		})
		ui.Effect(func() {
			tokens.Get()
			if o.Color != nil {
				curColor = o.Color()
			} else {
				curColor = style.Color{}
			}
			if o.Tone != nil {
				curTone = o.Tone()
			} else {
				curTone = SparklineAccent
			}
			area.Repaint()
		})
		summary := func() string {
			s.updates.data.Get()
			s.updates.cursor.Get()
			if i := s.core.SelectedIndex(); i >= 0 {
				return chartcore.SparklinePointReading(s.core.Points()[i], format, prop.ReadText(o.Unit), i18n.TextFor(c.Locale(), "lineMissing", nil))
			}
			return chartcore.SparklineSummaryReading(s.core.Points(), readoutCfg(), format)
		}
		area.Label(func() string {
			label := prop.ReadText(o.Label)
			if label == "" {
				label = "Sparkline"
			}
			if off.Get() {
				if v := summary(); v != "" {
					return label + ": " + v
				}
			}
			return label
		})
		mount.BindDescription(area, o.Description)
		ui.Watch(off.Get, func(v, _ bool) {
			if !area.Valid() {
				return
			}
			if v {
				area.Role(ui.RoleImage)
			} else {
				area.Role(ui.RoleGroup).Orientation(ui.Horizontal)
			}
		})
		reading := func() string {
			if off.Get() {
				return ""
			}
			return summary()
		}
		if o.Static && s.InspectedID() != "" {
			// Supersede the retiring plot before it silently clears pointer inspection.
			host := s.updates.host
			mount.Bind[plotInspection](s, func(old plotInspection) {
				if host == s.updates.host && old.InspectedID() != "" {
					old.Inspect("")
				}
			})
			c.Post(func() {
				if area.Valid() && host == s.updates.host && s.InspectedID() != "" {
					s.Inspect("")
					if o.OnInspect != nil {
						s.updates.call(o.OnInspect, "")
					}
				}
			})
		}
		if !o.Static {
			bindSparklineInput(area, s, o, off, &layout, func(pointer bool) []float32 {
				if isInvalid {
					return nil
				}
				if pointer && o.Kind == SparklineBar && len(paint.core.Samples.Xs) == len(xs) {
					return paint.core.Samples.Xs
				}
				return xs
			}, &paint.unorderedBars, reading)
		}
		if !o.Inline {
			area.Style(style.Justify(style.Center), style.Align(style.Center)).Children(func() {
				ui.Show(func() bool {
					s.updates.data.Get()
					return showEmptyText() && len(s.core.Points()) == 0 && !invalid()
				}, func() {
					ui.Text(i18n.Live(c, "sparklineEmpty")).Style(
						theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(t.Typography.Caption-.5), style.TextColor(t.Text.Muted))
						}),
						style.SingleLine(true),
					)
				})
			})
		}
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if isInvalid {
				return
			}
			t := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			primaryColor := paintutil.Color(p.Theme(), sparklineColor(t, curColor, curTone))
			negColor := paintutil.Color(p.Theme(), o.NegativeColor)
			selected := s.core.SelectedIndex()
			lineWash := sparklineWash(t, primaryColor, o, selected)
			colors := sparklinePaintColors{
				grid: t.Chart.Grid, baseline: t.Chart.Baseline,
				cursor: t.Chart.Cursor, axis: t.Chart.Axis,
				canvas: t.Surface.Canvas, hover: themerecipe.ChartEmphasisSurface(t),
				tok: t,
			}

			active := guard.active(p, r)
			if active {
				start.align(&paint.core.Started, p.Now())
			} else {
				start.clear()
			}
			layout = s.layoutRevision()
			paint.draw(p, guard, r, o, curve, primaryColor, negColor, lineWash, selected, diverging, !active, colors)
		})
	}

	var root ui.Element
	switch {
	case o.Inline && (o.ShowValue || o.Value != nil || o.Change != nil):
		plotW, plotH, readoutW := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, true, false)
		showReadout := ui.NewMemo(func() bool {
			return o.ShowValue || prop.ReadText(o.Value) != "" || prop.ReadText(o.Change) != ""
		})
		readoutTrack := style.FitContent()
		if readoutW > 0 {
			readoutTrack = style.Fixed(readoutW)
		}
		root = ui.Box().Style(
			style.Rows(style.Tracks(style.FitContent())),
			style.Align(style.Center),
			style.Dynamic(func() style.Attr {
				if showReadout.Get() {
					return style.Of(style.Columns(style.Tracks(style.Fixed(plotW), readoutTrack)), style.GapX(8))
				}
				return style.Of(style.Columns(style.Tracks(style.Fixed(plotW))), style.GapX(0))
			}),
		)
		mount.BindLabel(root, o.Label)
		effDisabled := paintutil.EffectiveDisabled(root)
		root.Children(func() {
			area := ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.Width(plotW), style.Height(plotH))
			buildPlot(area, effDisabled, func() bool { return false })

			ui.Show(showReadout, func() {
				readoutRow := ui.Row().Style(style.ColumnStart(2), style.RowStart(1), style.Align(style.Baseline), style.Justify(style.End), style.Gap(5))
				if readoutW > 0 {
					readoutRow.Style(style.Width(style.Fill), style.MinWidth(0))
				} else {
					readoutRow.Style(style.Dynamic(func() style.Attr {
						minW := float32(64)
						if (!o.Static && !effDisabled.Get()) || prop.ReadText(o.Change) != "" {
							minW = 96
						}
						return style.MinWidth(minW)
					}))
				}
				readoutRow.Children(func() {
					sparklineRenderReadout(s, readoutCfg, format, true)
				})
			})
		})

	case !o.Inline && (o.ShowValue || o.Label != nil || o.Value != nil || o.Change != nil):
		plotW, _, _ := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, false, true)
		showReadout := ui.NewMemo(func() bool {
			return o.ShowValue || prop.ReadText(o.Value) != "" || prop.ReadText(o.Change) != ""
		})
		showHeader := ui.NewMemo(func() bool {
			return prop.ReadText(o.Label) != "" || showReadout.Get()
		})
		plotHFor := func(hdr bool) float32 {
			_, h, _ := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, false, hdr)
			return h
		}
		grid := ui.Box().Style(style.Dynamic(func() style.Attr {
			hdr := showHeader.Get()
			h := plotHFor(hdr)
			if hdr {
				return style.Of(style.Rows(style.Tracks(style.FitContent(), style.Fixed(h))), style.GapY(8))
			}
			return style.Of(style.Rows(style.Tracks(style.Fixed(0), style.Fixed(h))), style.GapY(0))
		}))
		if plotW > 0 {
			grid.Style(style.Width(plotW), style.Columns(style.Tracks(style.Fr(1))))
		} else {
			grid.Style(style.Width(style.Fill), style.MinWidth(0), style.Columns(style.Tracks(style.Fr(1))))
		}
		effDisabled := paintutil.EffectiveDisabled(grid)
		grid.Children(func() {
			ui.Show(showHeader, func() {
				header := ui.Column().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.MinWidth(0), style.Gap(3))
				header.Children(func() {
					mount.OptionalText(o.Label, paintutil.SecondaryCaption(tokens), style.FontWeight(500), style.SingleLine(true))
					ui.Show(func() bool {
						s.updates.data.Get()
						return showReadout.Get() || prop.ReadText(o.Label) != "" || len(s.core.Points()) > 0
					}, func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Baseline), style.Gap(6)).Children(func() {
							sparklineRenderReadout(s, readoutCfg, format, false)
						})
					})
				})
			})
			area := ui.Box().Style(
				style.ColumnStart(1),
				style.RowStart(2),
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Height(func() float32 { return plotHFor(showHeader.Get()) }),
			)
			buildPlot(area, effDisabled, func() bool { return plotHFor(showHeader.Get()) >= 32 })
		})
		root = grid

	default:
		plotW, plotH, _ := chartcore.SparklineDefaultDimensions(o.Width, o.Height, o.ReadoutWidth, o.Inline, false)
		root = ui.Box().Style(style.Height(plotH))
		if plotW > 0 {
			root.Style(style.Width(plotW))
		} else {
			root.Style(style.Width(style.Fill), style.MinWidth(0))
		}
		effDisabled := paintutil.EffectiveDisabled(root)
		root.Children(func() {
			buildPlot(ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0)), effDisabled, func() bool { return plotH >= 32 })
		})
	}

	return root
}

func sparklineRenderReadout(s *SparklineState, cfg func() chartcore.SparklineReadoutConfig, format func(float64) string, inline bool) {
	tokens := theme.TokensOf()
	type reading struct {
		primary, secondary  string
		number              float64
		missing, inspecting bool
	}
	data := ui.NewMemoFunc(func() *reading {
		s.updates.data.Get()
		s.updates.cursor.Get()
		a, b, n, m, i := chartcore.SparklineReadoutStrings(&s.core, cfg(), format)
		// The timestamp and inspected value describe one sample. Reset
		// the rolling baseline while inspecting, including on exit.
		if i {
			n = math.NaN()
		}
		return &reading{a, b, n, m, i}
	}, func(a, b *reading) bool {
		return a.primary == b.primary && a.secondary == b.secondary && a.missing == b.missing && a.inspecting == b.inspecting && chartcore.SameValue(a.number, b.number)
	})
	ui.Show(func() bool { return data.Get().primary != "" }, func() {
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

func bindSparklineInput(area ui.Element, s *SparklineState, o SparklineOptions, off ui.Reader[bool], layout *uint64, currentXs func(bool) []float32, unordered *bool, reading func() string) *plotController {
	st := chartcore.NewSparklineSelectState()
	in := plotInput{
		owner: s, paintedLayout: layout, pointer: &st.PlotPointer, updates: &s.updates, disabled: off, spark: true,
		inspect: o.OnInspect, activate: o.OnActivate, reading: reading,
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
			pts := s.core.Points()
			activeXs := currentXs(e.pointerHit())
			if len(activeXs) != len(pts) {
				activeXs = nil
			}
			idAt := func(i int) string {
				if i >= 0 && i < len(pts) {
					return pts[i].ID
				}
				return ""
			}
			res := chartcore.StepSparklineSelection(&st, s.core.SelectedIndex(), activeXs, idAt, chartcore.SparklineSelectInput{
				Unordered: *unordered, Interactive: !e.off && !off.Peek(), Disabled: off.Peek(), FocusLeft: e.blur, Over: e.over, Moved: e.moved, Pressed: e.held, IsTouch: e.touch, PressCanceled: e.cancel, Clicked: e.click, LocalX: e.x, BoundsW: e.w, BoundsH: e.h, Kind: chartcore.SparklineKind(o.Kind), Inline: o.Inline, Key: e.key, KeyActivation: e.enter, Activatable: o.OnActivate != nil,
			})
			s.core.SetSelectedIndex(res.Selected)
			return res.Activated, res.Announce
		},
	}
	return in.bind(area)
}

func sparklineColor(t *theme.Tokens, col style.Color, tone SparklineTone) style.Color {
	if col != (style.Color{}) {
		return col
	}
	switch tone {
	case SparklineSuccess:
		return t.Chart.Live
	case SparklineWarning:
		return t.Chart.Threshold
	case SparklineDanger:
		return t.Status.Danger.Mark
	case SparklineNeutral:
		return t.Chart.Axis
	default:
		return t.Chart.Series[0]
	}
}

func sparklineWash(t *theme.Tokens, color style.Color, o SparklineOptions, selected int) style.Color {
	if o.Kind != SparklineBar && (o.Area || selected >= 0) {
		return chartDataTone(t, color).SurfacePressed
	}
	return style.Color{}
}
