package working

import (
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
type MetricsRef struct {
	// Session identifies the owning conversation or session.
	Session string
	// Thread identifies the owning thread within Session.
	Thread string
	// Round identifies the execution round for this observation or slot.
	// Callers may supply either a positive integer ordinal or an opaque turn
	// identifier; Details popovers format explicit positive integer ordinals as
	// numbered rounds and fall back to a generic current-turn heading for
	// opaque, blank, or overlong identifiers while preserving exact Ref matching.
	Round string
	// Window distinguishes simultaneously open windows displaying the same round.
	Window string
}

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
	// MetricIDHit identifies a hit rate. Supply a ratio in Value and
	// caller-formatted display text in Compact.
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
	// ID uniquely identifies this metric within a [MetricsSnapshot].
	ID string
	// Label is the short human-readable metric name shown beside the value.
	Label string
	// Value is the full value for a known reading. For [MetricIDHit], a
	// number from 0 to 1 sets the progress bar. A trailing percent sign
	// denotes percentage points, as does Unit "%" for numbers above 1.
	// When Compact is supplied for a hit rate, Value only controls progress.
	Value string
	// Compact optionally supplies a shorter inline value for known readings.
	// For [MetricIDHit] it also takes precedence in details and tooltips.
	// For example, Value "0.85" and Compact "85%" show "85%" with 85% fill.
	Compact string
	// Unit is an optional suffix for known readings. A hit rate already
	// formatted with a percent sign does not repeat the "%" unit.
	Unit string
	// Missing is the placeholder text shown when Known is false.
	Missing string
	// Known reports whether the caller has an observed value rather than missing/unavailable data.
	Known bool
	// Quality carries optional caller-supplied data-quality wording such as partial, estimated, or stale.
	Quality string
	// Source identifies the telemetry source shown in the details popover.
	Source string
	// Observed records caller-formatted observation timing shown in the details popover.
	Observed string
	// Coverage records caller-formatted sample coverage shown in the details popover.
	Coverage string
	// Detail carries optional supplementary explanation shown in the details popover and alert tooltips.
	Detail string
	// Group clusters related metrics under a single heading in grouped
	// details. Groups follow first appearance in the selected readings.
	// Each group preserves the selection order of its own readings.
	Group string
	// Tone requests semantic emphasis for a Known reading; ignored when Known is false.
	Tone MetricTone
	// AlertNote carries optional host-supplied diagnostic or comparison context shown in tooltips and details.
	AlertNote string
}

func (m Metric) effectiveTone() MetricTone {
	if !m.Known || m.Tone > MetricTonePositive {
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

func metricTonePalette(tok *theme.Tokens, tone MetricTone) (theme.Tone, bool) {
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

func (m Metric) displayUnit() string {
	if !m.Known || m.ID == MetricIDHit && m.Unit == "%" && strings.HasSuffix(strings.TrimSpace(m.displayValue(true)), "%") {
		return ""
	}
	return m.Unit
}

func (m Metric) value(compact bool) string {
	v := m.displayValue(compact)
	if unit := m.displayUnit(); unit != "" {
		v += " " + unit
	}
	return v
}

func (m Metric) displayValue(compact bool) string {
	v := m.Missing
	if m.Known {
		v = m.Value
		if (compact || m.ID == MetricIDHit) && m.Compact != "" {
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
	// Ref identifies the session, thread, round, and window this snapshot belongs to.
	Ref MetricsRef
	// Metrics lists the caller-owned readings in display order.
	Metrics []Metric
	// Terminal reports whether the host confirmed the round has finished.
	Terminal bool
	// Outcome carries caller-formatted round outcome wording such as completion, failure, or interruption.
	Outcome string
	// Source identifies the snapshot-level telemetry source.
	Source string
	// Observed records the snapshot-level observation time text.
	Observed string
	// Coverage records the snapshot-level coverage text.
	Coverage string
	// RequestCount carries the caller-formatted request count for this snapshot's scope.
	RequestCount string
	// SpeedBasis carries optional explanation of how throughput metrics were calculated.
	SpeedBasis string
}

// MetricStripOptions selects caller IDs in caller order for MetricStrip.
// Scroll is optional window-local state for standalone horizontal strips.
type MetricStripOptions struct {
	// IDs selects and orders the metrics rendered in the strip.
	IDs []string
	// Scroll binds optional horizontal scroll state at mount.
	Scroll *ui.ScrollState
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

// MetricsOptions configures metric selection, details filtering, and host
// actions for Bar and RoundMetrics. OnSettings sends original identity
// and location intent only; location is "working" for Bar and "round"
// for RoundMetrics. A nil callback hides the action. Actions is mounted only by
// RoundMetrics and owns its own dynamic subtree. Details are local to this
// keyed component/ref and never fetch asynchronously.
type MetricsOptions struct {
	// IDs selects and orders inline readings. Nil uses component defaults; an
	// empty slice hides inline readings.
	IDs []string
	// DetailIDs selects and orders the readings in Details independently of
	// IDs. Groups appear once in order of first occurrence, with readings
	// in DetailIDs order within each group. For example, A1, B1, A2 yields
	// A1, A2 under A followed by B1 under B.
	// Nil uses snapshot order in Bar and structured sections in
	// RoundMetrics. An empty slice keeps only the heading and available metadata.
	DetailIDs []string
	// Actions builds optional host controls inside RoundMetrics. Mount expanding
	// buttons synchronously here to track their labels through collapse. Buttons
	// mounted later (for example by a deferred ui.Show) cannot register. The
	// row infers expansion from width only when no registered buttons remain.
	Actions func()
	// OnSettings runs when the user activates the Details settings action.
	OnSettings func(MetricsRef, string)
}

type metricsSource struct {
	snapshot     func() MetricsSnapshot
	peekSnapshot func() MetricsSnapshot
	peekSlot     func() MetricsRef
	o            MetricsOptions
}

// Only identical quality labels can be shared. Keep the original values
// for accessibility, tooltips and the details popover.
func sharedReadingQuality(lookup *metricLookup, ids []string) string {
	var quality string
	for _, id := range ids {
		m := lookup.find(id)
		if m == nil {
			continue
		}
		if m.Quality == "" || quality != "" && quality != m.Quality {
			return ""
		}
		quality = m.Quality
	}
	return quality
}

type reading struct {
	metric                          Metric
	index                           int
	width                           float32
	separator, outcome, hideQuality bool
}

type readingSnapshot struct {
	keys           []string
	byKey          map[string]int
	items          []reading
	hoistedQuality string
}

// Live values change more often than the set of readings. Reuse the
// immutable index while the same IDs occupy the same selected positions.
func (s *readingSnapshot) sameKeys(items []reading) bool {
	if s == nil || len(s.items) != len(items) {
		return false
	}
	for i, r := range items {
		old := &s.items[i]
		if r.metric.ID != old.metric.ID || r.index != old.index || r.outcome != old.outcome {
			return false
		}
	}
	return true
}

func observeReadings(read func() []reading) ui.Reader[*readingSnapshot] {
	return observeReadingsWithHeader(func() ([]reading, string) { return read(), "" })
}

func observeReadingsWithHeader(read func() ([]reading, string)) ui.Reader[*readingSnapshot] {
	var last *readingSnapshot
	return ui.NewMemo(func() *readingSnapshot {
		items, hoisted := read()
		snap := &readingSnapshot{items: items, hoistedQuality: hoisted}
		if last.sameKeys(items) {
			snap.keys, snap.byKey = last.keys, last.byKey
		} else {
			snap.keys = make([]string, len(items))
			snap.byKey = make(map[string]int, len(items))
			for i, r := range items {
				k := keyutil.HashKey("reading-", r.metric.ID, strconv.Itoa(r.index), strconv.FormatBool(r.outcome))
				snap.keys[i], snap.byKey[k] = k, i
			}
		}
		last = snap
		return snap
	})
}

func (s *readingSnapshot) lookup(key string) reading {
	if i, ok := s.byKey[key]; ok {
		return s.items[i]
	}
	return reading{}
}

func measureText(c *ui.Context, text string, size float32, weight s.Weight) float32 {
	if text == "" {
		return 0
	}
	a := s.Of(s.FontSize(size), s.FontWeight(weight), s.FontFeatures("tnum"), s.SingleLine(true))
	return float32(math.Ceil(float64(c.ShapeText(text, a, 0).Width)))
}

func metricWidth(c *ui.Context, t theme.TypographyTokens, m Metric, round, hideQuality bool) float32 {
	weight := s.Weight(400)
	pill := round && m.effectiveTone() != MetricToneDefault
	if pill {
		weight = 500
	}
	total := measureText(c, m.Label, t.Caption, 400)
	value := measureText(c, m.displayValue(true), t.Caption, weight)
	if !round {
		value = max(value, metricValueMinWidth(m.ID))
	}
	total += theme.SpaceMicro + value
	if unit := m.displayUnit(); unit != "" {
		total += theme.SpaceMicro + measureText(c, unit, t.Micro, 400)
	}
	if !hideQuality && m.Quality != "" {
		total += theme.SpaceMicro + measureText(c, "· "+m.Quality, t.Micro, 400)
	}
	if pill {
		if metricToneIcon(m.effectiveTone()) != nil {
			total += 12 + theme.SpaceMicro
		}
		total += 16
	}
	return total + 1
}

func metricText[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(s.SingleLine(true), s.NoShrink(true), s.FontFeatures("tnum"), theme.Style(func(t *theme.Tokens) s.Attr {
		return s.FontSize(t.Typography.Caption)
	}))
}

// Render only the prefix that fits. Stop measuring when the next group
// overflows, even for very long selections.
func renderWorkingReadings(src metricsSource, state *ui.Memo[*barState], fit *ui.Memo[*barFit]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	ids := src.o.IDs
	if ids == nil {
		ids = []string{MetricIDElapsed, MetricIDTotal, MetricIDSpeed}
	}
	items := observeReadingsWithHeader(func() ([]reading, string) {
		f := fit.Get()
		if f.compact || f.budget <= 0 {
			return nil, ""
		}
		snap := src.snapshot()
		t := tokens.Get().Typography
		_ = c.Locale()
		lookup := metricLookup{metrics: snap.Metrics}
		var items []reading
		room := f.budget
		var shared, header string
		if state.Get().kind == workingFaceDisconnected {
			shared = sharedReadingQuality(&lookup, ids)
		}
		for i, id := range ids {
			m := lookup.find(id)
			if m == nil {
				continue
			}
			hideQ := shared != "" && m.Quality == shared
			if hideQ && header == "" {
				room -= measureText(c, "· "+shared, t.Caption, 400) + 1 + theme.SpaceInline
			}
			w := metricWidth(c, t, *m, false, hideQ)
			if w > room {
				break
			}
			if hideQ {
				header = shared
			}
			items = append(items, reading{metric: *m, index: i, width: w, hideQuality: hideQ})
			room -= w + metricGroupGap
		}
		return items, header
	})
	ui.Show(func() bool { return len(items.Get().keys) > 0 }, func() {
		ui.Show(func() bool { return items.Get().hoistedQuality != "" }, func() {
			metricText(func() string { return "· " + items.Get().hoistedQuality }).Style(
				s.MarginEnd(theme.SpaceInline),
				s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })),
			)
		})
		ui.Row().Style(s.Basis(0), s.Grow(1), s.Height(30), s.MinWidth(0), s.Gap(metricGroupGap), s.Align(s.Center), s.Justify(s.End), s.Overflow(s.Clip)).Children(func() {
			renderReadings(items, false, func() bool { return state.Get().kind == workingFaceDisconnected })
		})
		ui.Box().Style(s.Width(metricsReadingGap), s.Height(14), s.NoShrink(true), s.Align(s.Center)).AccessHidden(true).Children(func() {
			ui.Box().Style(s.Width(1), s.Height(14), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })))
		})
	})
}

func renderReadings(items ui.Reader[*readingSnapshot], round bool, stale func() bool) {
	tokens := theme.TokensOf()
	mount.ForStrings(func() []string { return items.Get().keys }, func(k string) {
		item := ui.NewMemoFunc(func() *reading {
			r := items.Get().lookup(k)
			return &r
		}, func(a, b *reading) bool { return *a == *b })
		if item.Peek().outcome {
			metricText(func() string { return item.Get().metric.Value }).Style(s.FontWeight(500), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Secondary })))
			return
		}
		if round {
			ui.Show(func() bool { return item.Get().separator }, func() {
				metricText("·").Style(s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted }))).AccessHidden(true)
			})
		}
		read := func() Metric { return item.Get().metric }
		summary := func() string { return read().summary() }
		tip := func() string { return read().tooltip() }
		pill := func() bool { return round && read().effectiveTone() != MetricToneDefault }
		row := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.Dynamic(func() s.Attr {
			if !pill() {
				return s.MinWidth(item.Get().width)
			}
			pal, _ := metricTonePalette(tokens.Get(), read().effectiveTone())
			return s.Of(s.Height(22), s.PaddingX(7), s.Radius(theme.RadiusPill), s.Background(pal.Surface), s.BorderWidth(1), s.BorderColor(pal.Border))
		})).Role(ui.RoleGroup).Label(summary).Tooltip(tip)
		row.Children(func() {
			ink := func(value bool) s.Color {
				t := tokens.Get()
				m := read()
				if pill() {
					if pal, ok := metricTonePalette(t, m.effectiveTone()); ok {
						return pal.Text
					}
				}
				if value && m.Known && !stale() {
					return t.Text.Secondary
				}
				return t.Text.Muted
			}
			if round {
				ui.Show(func() bool { return read().isAlert() }, func() {
					ui.Icon(func() *ui.SVG { return metricToneIcon(read().effectiveTone()) }).Style(s.Size(12), s.TextColor(func() s.Color {
						pal, _ := metricTonePalette(tokens.Get(), read().effectiveTone())
						return pal.Mark
					})).AccessHidden(true)
				})
			}
			labelInk := s.TextColor(func() s.Color { return ink(false) })
			metricText(func() string { return read().Label }).Style(labelInk).Hidden(func() bool { return round && read().Label == "" })
			metricText(func() string { return read().displayValue(true) }).Style(s.TextColor(func() s.Color { return ink(true) }), s.FontWeight(func() s.Weight {
				if pill() {
					return 500
				}
				return 400
			}))
			micro := paintutil.MicroSize(tokens)
			ui.Show(func() bool { return read().displayUnit() != "" }, func() {
				metricText(func() string { return read().displayUnit() }).Style(micro, labelInk)
			})
			ui.Show(func() bool { r := *item.Get(); return !r.hideQuality && r.metric.Quality != "" }, func() {
				metricText(func() string { return "· " + read().Quality }).Style(micro, labelInk)
			})
		})
	})
}

// MetricStrip draws one horizontally scrolling row of selected readings.
// Supply IDs explicitly. Zero-value options display no readings.
func MetricStrip[V ui.ListValue[Metric]](metrics V, o MetricStripOptions) ui.Element {
	return mountMetricStrip(readers.SplitList[Metric](metrics), o)
}

func mountMetricStrip(list readers.List[Metric], o MetricStripOptions) ui.Element {
	ids := slices.Clone(o.IDs)
	readMetrics := list.Getter()
	c := ui.Current()
	root := ui.Box().Style(s.Height(30), s.Grow(1), s.MinWidth(0))
	tokens := paintutil.ObserveTheme(root)
	return root.Children(func() {
		row := theme.WithTokens(tokens, func() {
			items := observeReadings(func() []reading {
				t := tokens.Get().Typography
				_ = c.Locale()
				selected := selectedMetrics(readMetrics(), ids)
				out := make([]reading, len(selected))
				for i, m := range selected {
					out[i] = reading{metric: m, index: i, width: metricWidth(c, t, m, false, false)}
				}
				return out
			})
			renderReadings(items, false, func() bool { return false })
		}).Style(s.Background(s.Transparent), s.Direction(s.Horizontal), s.Size(s.Fill), s.Overflow(s.ScrollX), s.Gap(metricGroupGap), s.Align(s.Center))
		if o.Scroll != nil {
			row.TrackScroll(o.Scroll)
		}
	})
}
