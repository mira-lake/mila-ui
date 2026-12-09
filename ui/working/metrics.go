package working

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	metricGroupGap          float32 = 16
	compactDetailButtonSize float32 = 24
	metricsReadingGap       float32 = 12
	roundReadingSepGap      float32 = 6
)

// MetricTone selects caller-supplied semantic emphasis for a known reading.
// The zero value keeps the reading quiet; the UI never infers tone from values
// or applies warning or danger styling to unknown readings (Known == false).
type MetricTone uint8

const (
	// MetricToneDefault renders a quiet neutral reading.
	MetricToneDefault MetricTone = iota
	// MetricToneWarning highlights a notable degradation such as a cache hit drop.
	MetricToneWarning
	// MetricToneDanger highlights a severe anomaly or drop.
	MetricToneDanger
	// MetricTonePositive highlights a favorable reading when explicitly requested.
	MetricTonePositive
)

// MetricsRef identifies the original observation and its local ending slot.
// Window must distinguish simultaneously open windows.
type MetricsRef struct{ Session, Thread, Round, Window string }

const (
	// MetricIDModel identifies the model reading.
	MetricIDModel = "model"
	// MetricIDThinking identifies the thinking reading.
	MetricIDThinking = "thinking"
	// MetricIDElapsed identifies the elapsed reading.
	MetricIDElapsed = "elapsed"
	// MetricIDTotal identifies the total reading.
	MetricIDTotal = "total"
	// MetricIDSpeed identifies the speed reading.
	MetricIDSpeed = "speed"
	// MetricIDHit identifies the hit reading.
	MetricIDHit = "hit"
	// MetricIDInput identifies the input reading.
	MetricIDInput = "input"
	// MetricIDRead identifies the read reading.
	MetricIDRead = "read"
	// MetricIDWrite identifies the write reading.
	MetricIDWrite = "write"
	// MetricIDOutput identifies the output reading.
	MetricIDOutput = "output"
	// MetricIDReasoning identifies the reasoning reading.
	MetricIDReasoning = "reasoning"
)

// Metric is a caller-formatted exact value. ID is stable and unique in a
// snapshot. Missing distinguishes unknown, unavailable and end-only data.
// Quality carries partial/estimated/stale wording; none is inferred by the UI.
// Group optionally clusters related rows in the details popover; empty values
// render as a single unlabelled list.
// Tone requests semantic emphasis for a Known reading; unknown readings always
// render quiet regardless of Tone. AlertNote carries optional host-supplied
// comparison or diagnostic context shown in tooltips and the details popover.
type Metric struct {
	ID, Label, Value, Compact, Unit, Missing    string
	Known                                       bool
	Quality, Source, Observed, Coverage, Detail string
	Group                                       string
	Tone                                        MetricTone
	AlertNote                                   string
}

func (m Metric) effectiveTone() MetricTone {
	if !m.Known {
		return MetricToneDefault
	}
	return m.Tone
}

func (m Metric) isAlert() bool {
	t := m.effectiveTone()
	return t == MetricToneWarning || t == MetricToneDanger
}

func (m Metric) diagnosticNote() string {
	if !m.Known {
		return ""
	}
	if m.AlertNote != "" {
		return m.AlertNote
	}
	if m.isAlert() {
		return m.Detail
	}
	return ""
}

func (m Metric) tooltip() string {
	tip := m.summary()
	if note := m.diagnosticNote(); note != "" {
		tip += "\n" + note
	}
	return tip
}

func metricTonePalette(tok theme.Tokens, tone MetricTone) (theme.Tone, bool) {
	switch tone {
	case MetricToneWarning:
		return tok.Status.Warning, true
	case MetricToneDanger:
		return tok.Status.Danger, true
	case MetricTonePositive:
		return tok.Status.Success, true
	default:
		return theme.Tone{}, false
	}
}

func metricToneIcon(tone MetricTone) *ui.SVG {
	switch tone {
	case MetricToneWarning:
		return icons.TriangleAlert()
	case MetricToneDanger:
		return icons.CircleAlert()
	default:
		return nil
	}
}

func snapshotAlertTone(metrics []Metric) MetricTone {
	tone := MetricToneDefault
	for _, m := range metrics {
		switch m.effectiveTone() {
		case MetricToneDanger:
			return MetricToneDanger
		case MetricToneWarning:
			tone = MetricToneWarning
		}
	}
	return tone
}

func (m Metric) value(compact bool) string {
	v := m.Missing
	if m.Known {
		v = m.Value
		if compact && m.Compact != "" {
			v = m.Compact
		}
		if m.Unit != "" {
			v += " " + m.Unit
		}
	}
	return v
}

func (m Metric) displayValue(compact bool) string {
	v := m.Missing
	if m.Known {
		v = m.Value
		if compact && m.Compact != "" {
			v = m.Compact
		}
	}
	return v
}

func (m Metric) summary() string {
	v := m.Label + " " + m.value(true)
	if m.Quality != "" {
		v += " · " + m.Quality
	}
	return v
}

// MetricsSnapshot is an immutable caller-owned observation. Terminal is true
// only on native confirmation of a real round ending, never an intermediate
// reply or pending plan. Outcome is caller text (including failure/interruption).
// RequestCount and SpeedBasis preserve the same request scope as the values.
type MetricsSnapshot struct {
	Ref                                                           MetricsRef
	Metrics                                                       []Metric
	Terminal                                                      bool
	Outcome, Source, Observed, Coverage, RequestCount, SpeedBasis string
}

// MetricStripOptions selects caller IDs in caller order. nil selects the given
// defaults in the containing component; an empty slice means all off.
// Scroll is optional window-local state for standalone horizontal strips.
type MetricStripOptions struct {
	Metrics []Metric
	IDs     []string
	Scroll  *ui.ScrollState
}

func selectedMetrics(metrics []Metric, ids []string) []Metric {
	lookup := metricLookup{metrics: metrics}
	result := make([]Metric, 0, len(ids))
	for _, id := range ids {
		if m := lookup.find(id); m != nil {
			result = append(result, *m)
		}
	}
	return result
}

// metricLookup resolves IDs against one build's snapshot.
type metricLookup struct {
	metrics []Metric
	scanned int
	index   map[string]*Metric
}

func (l *metricLookup) find(id string) *Metric {
	// Let short selections scan without allocating. Index only after eight
	// snapshots' worth of comparisons, with a floor for small snapshots.
	if l.index == nil && l.scanned >= max(512, 8*len(l.metrics)) {
		l.index = make(map[string]*Metric, len(l.metrics))
		// Match the linear scan's first occurrence.
		for i := len(l.metrics) - 1; i >= 0; i-- {
			l.index[l.metrics[i].ID] = &l.metrics[i]
		}
	}
	if l.index != nil {
		return l.index[id]
	}
	for i := range l.metrics {
		if l.metrics[i].ID == id {
			l.scanned += i + 1
			return &l.metrics[i]
		}
	}
	l.scanned += len(l.metrics)
	return nil
}

func metricValueMinWidth(id string) float32 {
	switch id {
	case MetricIDElapsed:
		return 56
	case MetricIDTotal:
		return 40
	case MetricIDSpeed:
		return 48
	default:
		return 0
	}
}

func renderMetricGroup(c *ui.Context, m Metric, width float32, valueColor ui.Color) {
	tok := theme.TokensOf(c)
	c.Key("metric-" + keyPart(m.ID))
	// Reserve digit growth after the whole reading. The label and first
	// digit stay anchored, and the unit sits beside the actual value.
	ui.Row(c).MinWidth(width).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.summary()).Children(func() {
		metricText(c, m.Label).TextColor(c.Theme().TextMuted)
		v := metricText(c, m.displayValue(true)).FontWeight(400)
		if m.Known {
			v.TextColor(valueColor)
		} else {
			v.TextColor(c.Theme().TextMuted)
		}
		if m.Known && m.Unit != "" {
			metricText(c, m.Unit).FontSize(tok.Typography.Micro).TextColor(c.Theme().TextMuted)
		}
		if m.Quality != "" {
			metricText(c, "· "+m.Quality).FontSize(tok.Typography.Micro).TextColor(c.Theme().TextMuted)
		}
	})
}

func measureMetricGroupWidth(c *ui.Context, m Metric) float32 {
	tok := theme.TokensOf(c)
	measure := func(text string, size float32) float32 {
		if text == "" {
			return 0
		}
		w, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: 400, Features: "tnum"})
		return float32(math.Ceil(float64(w)))
	}
	total := measure(m.Label, tok.Typography.Caption)
	valW := max(measure(m.displayValue(true), tok.Typography.Caption), metricValueMinWidth(m.ID))
	total += theme.SpaceMicro + valW
	if m.Known && m.Unit != "" {
		total += theme.SpaceMicro + measure(m.Unit, tok.Typography.Micro)
	}
	if m.Quality != "" {
		total += theme.SpaceMicro + measure("· "+m.Quality, tok.Typography.Micro)
	}
	return total + 1
}

// renderWorkingReadings builds the fitting prefix in caller order. Each build
// uses current data and text metrics with the last committed slot budget.
func renderWorkingReadings(c *ui.Context, row ui.Element, metrics []Metric, ids []string, valueColor ui.Color, compactDetail bool, fit *workingBarFitState) bool {
	slotBudget := ui.Local(row, "metric-slot-width", func() float32 { return 0 })
	lookup := metricLookup{metrics: metrics}
	var slot ui.Element
	var used, nextWidth float32
	for _, id := range ids {
		m := lookup.find(id)
		if m == nil {
			continue
		}
		if !slot.Valid() {
			slot = ui.Row(c).Basis(0).Grow(1).MinWidth(0).Height(30).Gap(metricGroupGap).AlignItems(ui.Center).Justify(ui.End).Clip()
		}
		if compactDetail {
			break
		}
		width := measureMetricGroupWidth(c, *m)
		end := used + width
		if used > 0 {
			end += metricGroupGap
		}
		if end > *slotBudget {
			nextWidth = end
			break
		}
		slot.Children(func() { renderMetricGroup(c, *m, width, valueColor) })
		used = end
	}
	if !slot.Valid() {
		return false
	}
	hasVisible := used > 0
	svc := c.Services()
	slot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		budget := r.W
		if !hasVisible {
			budget = max(0, r.W-metricsReadingGap)
		}
		if compactDetail && fit != nil && fit.wantFullDetail {
			// Adjust for the wider full-text Details button before the next pass so
			// narrow-to-wide resizes settle in at most two builds.
			budget = max(0, budget-(fit.detailW-compactDetailButtonSize))
		}
		if budget == *slotBudget {
			return
		}
		*slotBudget = budget
		// A resize changes the prefix only if the last visible reading no
		// longer fits or the first overflowing reading now fits.
		if budget < used || (nextWidth > 0 && budget >= nextWidth) {
			svc.Invalidate()
		}
	})
	return hasVisible
}

// MetricStrip draws one horizontally scrolling row with quiet labels and
// subdued regular-weight values. It performs no calculations and never owns
// adjacent actions or detail controls.
func MetricStrip(c *ui.Context, o MetricStripOptions) ui.Element {
	row := ui.ScrollHorizontal(c).Height(30).Grow(1).MinWidth(0).Gap(metricGroupGap).AlignItems(ui.Center)
	if o.Scroll != nil {
		row.TrackScroll(o.Scroll)
	}
	secondary := theme.TokensOf(c).Text.Secondary
	return row.Children(func() {
		for _, m := range selectedMetrics(o.Metrics, o.IDs) {
			renderMetricGroup(c, m, measureMetricGroupWidth(c, m), secondary)
		}
	})
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func metricText(c *ui.Context, text string) ui.Element {
	tok := theme.TokensOf(c)
	return ui.Text(c, text).SingleLine().Shrink(0).FontSize(tok.Typography.Caption).FontFeatures("tnum")
}

// MetricsOptions binds a snapshot to its original local slot. Mismatched slots
// display nothing. OnSettings sends original identity and location intent only;
// location is "working" for WorkingBar and "round" for RoundMetrics. A nil
// callback hides the action. Actions builds caller controls immediately.
// Details are local to this keyed component/ref and never fetch asynchronously.
type MetricsOptions struct {
	Snapshot MetricsSnapshot
	Slot     MetricsRef
	IDs      []string
	// DetailIDs selects and orders the readings in Details independently of
	// IDs. Nil uses snapshot order in WorkingBar and structured sections in
	// RoundMetrics. An empty slice keeps only the heading and available metadata.
	DetailIDs  []string
	Scroll     *ui.ScrollState
	Actions    func()
	OnSettings func(MetricsRef, string)
}
