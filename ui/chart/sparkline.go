package chart

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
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
	plotPointer
	hovering    bool
	touchActive bool
	keyboard    bool
	waiting     bool
	last        int
}

// Sparkline renders a compact trend graphic with optional rolling numeric
// readout and point scrubbing. Caller-owned state stays detached and starts no
// timers or background sampling jobs. A nil state renders in static,
// non-interactive mode without point scrubbing state.
func Sparkline(c *ui.Context, s *SparklineState, o SparklineOptions) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	format := o.FormatValue
	if format == nil {
		format = lineFormatValue
	}
	t := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	var before string
	activated := ""

	showReadout := o.ShowValue || o.Value != "" || o.Change != ""
	showHeader := !o.Inline && (o.Label != "" || showReadout)

	plotH := o.Height
	if !chartFinitePositive(plotH) {
		switch {
		case o.Inline:
			plotH = 24
		case showHeader:
			plotH = 48
		default:
			plotH = 32
		}
	}
	plotW := o.Width
	if !chartFinitePositive(plotW) {
		if o.Inline {
			plotW = 88
		} else {
			plotW = 0
		}
	}
	readoutW := o.ReadoutWidth
	if !chartFinitePositive(readoutW) {
		readoutW = 0
	}

	invalidRange := !validChartRange(o.Range)

	primaryColor := sparklineColor(t, o)
	var lineWash ui.Color
	if o.Kind != SparklineBar {
		lineWash = chartDataTone(t, primaryColor).SurfacePressed
	}
	negColor := o.NegativeColor
	curve := sparklineNativeCurve(o.Curve)

	initState := func(root ui.Element) {
		if s == nil {
			s = ui.Local(root, "mila.sparkline.fallback", func() SparklineState { return SparklineState{} })
		}
		if !s.ready {
			s.selected, s.ready = -1, true
		}
		before = s.SelectedID()
		if invalidRange && s.selected >= 0 {
			s.selected = -1
		}
	}

	buildPlot := func(area ui.Element) {
		area.Disabled(o.Disabled)
		plotDisabled := o.Disabled || area.IsDisabled()
		if invalidRange {
			s.selected = -1
			area.Children(func() {
				ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).SingleLine()
			})
			return
		}

		paint := ui.Local(area, "mila.sparkline.paint", newSparklinePaint)
		guard, still := bindPlotMotion(c, area)
		plotReduced := reduced || still
		if paint.owner != s {
			*paint = newSparklinePaint()
			paint.owner = s
		}
		xs, yScale, base, hasDiverging := paint.geometry(s, o)
		interactive := !o.Static && !plotDisabled && len(s.points) > 0
		a11yLabel := o.Label
		if a11yLabel == "" {
			a11yLabel = "Sparkline"
		}
		restingSummary := sparklineSummaryReading(c, s, o, format)

		if interactive {
			area.Role(ui.RoleGroup).Orientation(ui.Horizontal).Label(a11yLabel).Description(o.Description)
			activated = sparklineSelect(c, area, s, xs, o.Kind, o.Inline, func(i int) string {
				return sparklinePointReading(c, s.points[i], format, o.Unit)
			}, restingSummary, o.OnActivate != nil)
		} else {
			s.selected = -1
			summary := a11yLabel
			if restingSummary != "" {
				summary = a11yLabel + ": " + restingSummary
			}
			area.Role(ui.RoleImage).Label(summary).Description(o.Description)
		}

		paint.prepare(c.Now(), s, xs, yScale, base, o.Kind, curve, plotReduced)
		selected := s.selected
		if selected >= len(s.points) {
			selected = -1
		}
		paint.syncCursor(c.Now(), selected, plotReduced)
		if len(s.points) == 0 && !o.Inline && plotH >= 32 {
			area.Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "sparklineEmpty", nil)).FontSize(t.Typography.Caption - 0.5).TextColor(t.Text.Muted).SingleLine()
			})
		}
		hoverBg := t.Surface.Hover
		if t.Mode == theme.AppearanceBlack {
			hoverBg = t.Selection.Surface
		}
		colors := sparklinePaintColors{
			grid: t.Chart.Grid, baseline: t.Chart.Baseline,
			cursor: t.Chart.Cursor, axis: t.Chart.Axis,
			canvas: t.Surface.Canvas, hover: hoverBg,
			black: t.Mode == theme.AppearanceBlack,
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
				sparklineRenderReadout(c, s, o, format, primaryColor, reduced, true, t)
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
				if showReadout || o.Label != "" || len(s.points) > 0 {
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(6).Children(func() {
						sparklineRenderReadout(c, s, o, format, primaryColor, reduced, false, t)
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

func sparklineRenderReadout(c *ui.Context, s *SparklineState, o SparklineOptions, format func(float64) string, toneColor ui.Color, reduced, inline bool, t theme.Tokens) {
	primaryText, secondaryText, numericVal, isMissing, inspecting := sparklineReadoutStrings(c, s, o, format)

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
			subColor = sparklineDeltaColor(t, secondaryText)
		}
		ui.Text(c.Key("sparkline-aside"), secondaryText).FontSize(subSize).FontWeight(500).FontFeatures("tnum").NoWrap().TextColor(subColor)
	}
}

func sparklineDeltaColor(t theme.Tokens, change string) ui.Color {
	s := strings.TrimSpace(change)
	if s == "" {
		return t.Text.Secondary
	}
	hasNonZero := false
	for _, r := range s {
		if r >= '1' && r <= '9' {
			hasNonZero = true
			break
		}
	}
	if !hasNonZero {
		return t.Text.Secondary
	}
	switch {
	case strings.HasPrefix(s, "+"), strings.HasPrefix(s, "↑"), strings.HasPrefix(s, "▲"):
		return t.Status.Success.Text
	case strings.HasPrefix(s, "-"), strings.HasPrefix(s, "−"), strings.HasPrefix(s, "↓"), strings.HasPrefix(s, "▼"):
		return t.Status.Danger.Text
	default:
		return t.Text.Secondary
	}
}

func sparklineReadoutStrings(c *ui.Context, s *SparklineState, o SparklineOptions, format func(float64) string) (primary, secondary string, numeric float64, missing, inspecting bool) {
	numeric = math.NaN()
	if s.selected >= 0 && s.selected < len(s.points) {
		p := s.points[s.selected]
		inspecting = true
		secondary = p.Label
		if math.IsNaN(p.Value) {
			primary = i18n.Text(c, "lineMissing", nil)
			missing = true
		} else {
			primary = sparklineFormatWithUnit(format(p.Value), o.Unit)
			numeric = p.Value
		}
		return
	}

	if val, ok := sparklineLatestFinite(s.points); ok {
		numeric = val
	}
	if o.Value != "" {
		primary = o.Value
		secondary = o.Change
		return
	}
	if !math.IsNaN(numeric) {
		primary = sparklineFormatWithUnit(format(numeric), o.Unit)
		secondary = o.Change
		return
	}
	if len(s.points) > 0 {
		primary = i18n.Text(c, "lineMissing", nil)
		missing = true
		return
	}
	if o.ShowValue || o.Label != "" || o.Change != "" {
		primary = "—"
		missing = true
	}
	return
}

func sparklineLatestFinite(points []SparklinePoint) (float64, bool) {
	for i := len(points) - 1; i >= 0; i-- {
		if !math.IsNaN(points[i].Value) {
			return points[i].Value, true
		}
	}
	return 0, false
}

func sparklineFormatWithUnit(val, unit string) string {
	if unit == "" {
		return val
	}
	if unit == "%" || strings.HasPrefix(unit, "/") {
		return val + unit
	}
	return val + " " + unit
}

func sparklinePointReading(c *ui.Context, p SparklinePoint, format func(float64) string, unit string) string {
	val := i18n.Text(c, "lineMissing", nil)
	if !math.IsNaN(p.Value) {
		val = sparklineFormatWithUnit(format(p.Value), unit)
	}
	if p.Label != "" {
		return p.Label + ": " + val
	}
	return val
}

func sparklineSummaryReading(c *ui.Context, s *SparklineState, o SparklineOptions, format func(float64) string) string {
	if o.Value != "" {
		if o.Change != "" {
			return o.Value + " (" + o.Change + ")"
		}
		return o.Value
	}
	if v, ok := sparklineLatestFinite(s.points); ok {
		out := sparklineFormatWithUnit(format(v), o.Unit)
		if o.Change != "" {
			out += " (" + o.Change + ")"
		}
		return out
	}
	if len(s.points) == 0 {
		return i18n.Text(c, "sparklineEmpty", nil)
	}
	return i18n.Text(c, "lineMissing", nil)
}

func sparklineSelect(c *ui.Context, area ui.Element, s *SparklineState, xs []float32, kind SparklineKind, inline bool, describe func(int) string, resting string, activatable bool) string {
	area.Focusable()
	st := ui.Local(area, "mila.sparkline.select", func() sparklineInputState {
		return sparklineInputState{last: -1}
	})
	if st.bind(c, area, s) {
		st.hovering, st.touchActive, st.keyboard, st.last = false, false, false, -1
		st.waiting = st.known
	}
	x, _, over, moved := st.position(area)
	ptype, _, pressed := area.PressedPointer()
	interactive := plotInteractive(c, area)
	allowPress := st.allowPress(pressed, interactive)
	if !interactive {
		if st.clear(s.SelectedID()) || st.touchActive || area.FocusLeft() || area.IsDisabled() {
			s.selected = -1
		}
		st.hovering, st.touchActive, st.keyboard, st.last = false, false, false, -1
		st.waiting = st.known
		if s.selected >= 0 {
			area.Value(describe(s.selected))
		} else if resting != "" {
			area.Value(resting)
		}
		return ""
	}

	n := len(xs)
	if s.selected >= n {
		s.selected = -1
	}
	if s.selected < 0 && st.last >= 0 {
		st.keyboard = false
		st.touchActive = false
		st.last = -1
	}
	if area.FocusLeft() {
		st.keyboard = false
		if !st.hovering && !st.touchActive {
			s.selected = -1
		}
	}

	keyboardActed := false
	move := func(i int) {
		s.selected = max(0, min(n-1, i))
		keyboardActed = true
		st.keyboard = true
	}
	step := max(1, (n+5)/6)

	switch {
	case n == 0:
	case area.Shortcut(0, ui.KeyRight), area.Shortcut(0, ui.KeyUp):
		if s.selected < 0 {
			move(0)
		} else {
			move(s.selected + 1)
		}
	case area.Shortcut(0, ui.KeyLeft), area.Shortcut(0, ui.KeyDown):
		if s.selected < 0 {
			move(n - 1)
		} else {
			move(s.selected - 1)
		}
	case area.Shortcut(0, ui.KeyPageUp):
		if s.selected < 0 {
			move(min(n-1, step))
		} else {
			move(s.selected + step)
		}
	case area.Shortcut(0, ui.KeyPageDown):
		if s.selected < 0 {
			move(max(0, n-1-step))
		} else {
			move(s.selected - step)
		}
	case area.Shortcut(0, ui.KeyHome):
		move(0)
	case area.Shortcut(0, ui.KeyEnd):
		move(n - 1)
	case s.selected >= 0 && area.Shortcut(0, ui.KeyEscape):
		s.selected = -1
		st.keyboard = false
		keyboardActed = true
	}
	if keyboardActed {
		st.inspected = ""
	}

	tapTarget := ""
	keyActivation := activatable && (area.Shortcut(0, ui.KeyEnter) || area.Shortcut(0, ui.KeySpace))
	clicked := area.Clicked() && allowPress && !keyActivation
	canceled := area.PressCanceled() || !allowPress
	bounds := area.LayoutBounds()
	if moved {
		st.waiting = false
	}

	nearestAt := func(localX float32) int {
		plot := sparklinePlotRect(ui.Rect{X: 0, Y: 0, W: bounds.W, H: bounds.H}, kind, inline)
		if plot.W <= 0 {
			return 0
		}
		frac := max(0, min(1, (localX-plot.X)/plot.W))
		return chart.Nearest(xs, frac)
	}

	switch {
	case canceled:
		owned := st.clear(s.SelectedID()) || st.touchActive
		st.touchActive = false
		st.hovering = over
		if owned && !st.keyboard {
			s.selected = -1
		}
	case pressed && ptype == ui.PointerTouch:
		st.touchActive = true
		st.keyboard = false
		if bounds.W > 0 && n > 0 {
			s.selected = nearestAt(x)
			st.inspect(s.SelectedID())
		}
	case st.touchActive && !pressed:
		st.touchActive = false
		st.hovering = over
		tapTarget = s.SelectedID()
		if !st.keyboard {
			s.selected = -1
		}
		st.inspected = ""
	default:
		if over && ptype != ui.PointerTouch {
			if bounds.W > 0 && n > 0 && !keyboardActed && (clicked || moved || (!st.waiting && !st.hovering && !st.keyboard)) {
				s.selected = nearestAt(x)
				st.inspect(s.SelectedID())
				st.keyboard = false
			}
			st.hovering = true
		} else if st.hovering {
			st.hovering = false
			if st.clear(s.SelectedID()) {
				s.selected = -1
			}
		}
	}

	if s.selected >= 0 && describe != nil {
		desc := describe(s.selected)
		area.Value(desc)
		if keyboardActed && s.selected != st.last {
			c.Announce(desc)
		}
	} else if resting != "" {
		area.Value(resting)
	}
	st.last = s.selected
	if clicked {
		st.commit(s.SelectedID())
	}
	if activatable && (keyActivation || clicked) {
		if id := s.SelectedID(); id != "" {
			return id
		}
		return tapTarget
	}
	return ""
}

func (m *sparklinePaint) geometry(s *SparklineState, o SparklineOptions) ([]float32, chart.Linear, float32, bool) {
	hasRange := o.Range != nil
	var rMin, rMax float64
	if hasRange {
		rMin, rMax = o.Range.Min, o.Range.Max
	}
	includeZero := o.IncludeZero || o.Kind == SparklineBar
	if m.geom.valid &&
		m.geom.revision == s.revision &&
		m.geom.kind == o.Kind &&
		m.geom.includeZero == includeZero &&
		m.geom.hasRange == hasRange &&
		(!hasRange || (m.geom.rangeMin == rMin && m.geom.rangeMax == rMax)) &&
		len(m.geom.xs) == len(s.points) {
		return m.geom.xs, m.geom.yScale, m.geom.base, m.geom.diverging
	}

	n := len(s.points)
	xs := slices.Grow(m.geom.xs[:0], n)[:n]
	if n == 1 {
		xs[0] = 0.5
	} else if o.Kind == SparklineBar {
		for i := range n {
			xs[i] = (float32(i) + 0.5) / float32(n)
		}
	} else if n > 1 {
		for i := range n {
			xs[i] = float32(i) / float32(n-1)
		}
	}

	lo, hi, known := 0.0, 0.0, false
	for _, p := range s.points {
		if !lineFinite(p.Value) {
			continue
		}
		if !known {
			lo, hi, known = p.Value, p.Value, true
		} else {
			lo, hi = min(lo, p.Value), max(hi, p.Value)
		}
	}

	switch {
	case hasRange:
		lo, hi = rMin, rMax
	case !known:
		lo, hi = 0, 1
	case lo == hi:
		if lo == 0 {
			lo, hi = 0, 1
		} else if includeZero {
			if lo > 0 {
				lo, hi = 0, lo*1.12
			} else {
				lo, hi = lo*1.12, 0
			}
		} else {
			pad := max(1.0, math.Abs(lo)*0.15)
			lo, hi = lo-pad, hi+pad
		}
	default:
		if includeZero {
			lo = min(lo, 0)
			hi = max(hi, 0)
		}
		pad := (hi - lo) * 0.08
		if !(includeZero && lo == 0) {
			lo -= pad
		}
		if !(includeZero && hi == 0) {
			hi += pad
		}
	}

	y := chart.NewLinear(lo, hi)
	base := max(float32(0), min(float32(1), y.At(0)))
	hasDiverging := known && y.Lo < 0 && y.Hi > 0
	m.geom = sparklineGeomCache{
		valid:       true,
		revision:    s.revision,
		kind:        o.Kind,
		includeZero: includeZero,
		hasRange:    hasRange,
		rangeMin:    rMin,
		rangeMax:    rMax,
		xs:          xs,
		yScale:      y,
		base:        base,
		diverging:   hasDiverging,
	}
	return xs, y, base, hasDiverging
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
		if t.Mode == theme.AppearanceBlack {
			return t.Chart.Series[0]
		}
		return t.Accent.Blue.Mark
	}
}

func sparklineNativeCurve(c SparklineCurve) chart.Curve {
	switch c {
	case SparklineLinear:
		return chart.CurveLinear
	case SparklineStep:
		return chart.CurveStepAfter
	default:
		return chart.CurveMonotone
	}
}
