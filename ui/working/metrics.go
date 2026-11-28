package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strconv"
	"strings"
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

func metricTonePalette(tok themepkg.Tokens, tone MetricTone) (themepkg.Tone, bool) {
	switch tone {
	case MetricToneWarning:
		return tok.Status.Warning, true
	case MetricToneDanger:
		return tok.Status.Danger, true
	case MetricTonePositive:
		return tok.Status.Success, true
	default:
		return themepkg.Tone{}, false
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
	case "elapsed":
		return 56
	case "total":
		return 40
	case "speed":
		return 48
	default:
		return 0
	}
}

func renderMetricGroup(c *ui.Context, m Metric, width float32, valueColor ui.Color) {
	c.Key(m.ID)
	// Reserve digit growth after the whole reading. The label and first
	// digit stay anchored, and the unit sits beside the actual value.
	ui.Row(c).MinWidth(width).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.summary()).Children(func() {
		metricText(c, m.Label).TextColor(c.Theme().TextMuted)
		v := metricText(c, m.displayValue(true)).FontWeight(400)
		if m.Known {
			v.TextColor(valueColor)
		} else {
			v.TextColor(c.Theme().TextMuted)
		}
		if m.Known && m.Unit != "" {
			metricText(c, m.Unit).FontSize(themepkg.FontMicro).TextColor(c.Theme().TextMuted)
		}
		if m.Quality != "" {
			metricText(c, "· "+m.Quality).FontSize(themepkg.FontMicro).TextColor(c.Theme().TextMuted)
		}
	})
}

func measureMetricGroupWidth(c *ui.Context, m Metric) float32 {
	measure := func(text string, size float32) float32 {
		if text == "" {
			return 0
		}
		w, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: 400, Features: "tnum"})
		return float32(math.Ceil(float64(w)))
	}
	total := measure(m.Label, themepkg.FontCaption)
	valW := max(measure(m.displayValue(true), themepkg.FontCaption), metricValueMinWidth(m.ID))
	total += themepkg.SpaceMicro + valW
	if m.Known && m.Unit != "" {
		total += themepkg.SpaceMicro + measure(m.Unit, 11)
	}
	if m.Quality != "" {
		total += themepkg.SpaceMicro + measure("· "+m.Quality, 11)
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
	secondary := themepkg.TokensFor(c.Theme()).Text.Secondary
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
	return ui.Text(c, text).SingleLine().Shrink(0).FontSize(themepkg.FontCaption).FontFeatures("tnum")
}

// MetricsOptions binds a snapshot to its original local slot. Mismatched slots
// display nothing. Settings sends original identity and location intent only;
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
	DetailIDs []string
	Scroll    *ui.ScrollState
	Actions   func()
	Settings  func(MetricsRef, string)
}

func metricProvenance(m Metric, includeDetail bool) string {
	var parts []string
	candidates := []string{m.Source, m.Observed, m.Coverage}
	if includeDetail {
		candidates = append([]string{m.Detail}, candidates...)
	}
	if m.Known && m.AlertNote != "" && m.effectiveTone() == MetricToneDefault {
		candidates = append([]string{m.AlertNote}, candidates...)
	}
	for _, part := range candidates {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

type metricDetailGroup struct {
	title string
	items []descriptions.DescriptionItem
}

func parseMetricPercent(m Metric) (float32, bool) {
	if !m.Known {
		return 0, false
	}
	for _, raw := range []string{m.Value, m.Compact} {
		s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
		if s == "" {
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100 {
			continue
		}
		return float32(v), true
	}
	return 0, false
}

func renderMetricAlertCallout(c *ui.Context, note string, palette themepkg.Tone) {
	if note == "" {
		return
	}
	bar := ui.Column(c).FillWidth().MinWidth(0).Padding(5, 8).Radius(themepkg.RadiusControl).Background(palette.Surface)
	if c.Direction() == ui.RightToLeft {
		bar.BorderWidth(0, 2, 0, 0).BorderColor(palette.Mark)
	} else {
		bar.BorderWidth(0, 0, 0, 2).BorderColor(palette.Mark)
	}
	bar.Children(func() {
		ui.Text(c, note).MinWidth(0).FontSize(themepkg.FontCaption).LineHeight(1.45).TextColor(palette.Text).Selectable()
	})
}

func groupMetricDetails(c *ui.Context, tok themepkg.Tokens, metrics []Metric) []metricDetailGroup {
	var groups []metricDetailGroup
	index := make(map[string]int, len(metrics))
	for _, m := range metrics {
		tone, hasTone := metricTonePalette(tok, m.effectiveTone())
		note := m.diagnosticNote()
		includeDetail := !(hasTone && m.AlertNote == "" && note != "")
		detail := metricProvenance(m, includeDetail)
		if m.Quality != "" {
			if detail != "" {
				detail = m.Quality + " · " + detail
			} else {
				detail = m.Quality
			}
		}
		item := descriptions.DescriptionItem{ID: m.ID, Label: m.Label, Value: m.value(false), Detail: detail}
		if hasTone {
			metric := m
			palette := tone
			callout := note
			item.Content = func() {
				ui.Column(c).FillWidth().MinWidth(0).Gap(themepkg.SpaceMicro).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Justify(ui.End).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).Children(func() {
						if icon := metricToneIcon(metric.effectiveTone()); icon != nil {
							ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
						}
						ui.Text(c, metric.value(false)).FontSize(themepkg.FontLabel).LineHeight(1.5).FontWeight(600).FontFeatures("tnum").TextColor(palette.Text).Selectable()
					})
					renderMetricAlertCallout(c, callout, palette)
				})
			}
		}
		gIdx, ok := index[m.Group]
		if !ok {
			gIdx = len(groups)
			index[m.Group] = gIdx
			groups = append(groups, metricDetailGroup{title: m.Group})
		}
		groups[gIdx].items = append(groups[gIdx].items, item)
	}
	return groups
}

func renderStructuredMetricRow(c *ui.Context, m Metric, tok themepkg.Tokens, indent bool) {
	c.Key("row-" + m.ID)
	palette, hasTone := metricTonePalette(tok, m.effectiveTone())
	labelColor := tok.Text.Secondary
	valueColor := tok.Text.Primary
	if indent {
		labelColor = tok.Text.Muted
		valueColor = tok.Text.Secondary
	}
	if !m.Known {
		valueColor = tok.Text.Muted
	} else if hasTone {
		valueColor = palette.Text
	}
	note := m.diagnosticNote()
	includeDetail := !(hasTone && m.AlertNote == "" && note != "")
	sub := metricProvenance(m, includeDetail)
	if m.Quality != "" {
		if sub != "" {
			sub = m.Quality + " · " + sub
		} else {
			sub = m.Quality
		}
	}
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(themepkg.SpaceMicro)
	col.Children(func() {
		row := ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(themepkg.SpaceControl)
		if indent {
			row.PaddingStart(12)
		}
		row.Children(func() {
			ui.Text(c, m.Label).FontSize(themepkg.FontCaption).TextColor(labelColor).SingleLine().Selectable()
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).Children(func() {
				if hasTone {
					if icon := metricToneIcon(m.effectiveTone()); icon != nil {
						ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
					}
				}
				v := ui.Text(c, m.value(false)).FontSize(themepkg.FontCaption).FontFeatures("tnum").TextColor(valueColor).SingleLine().Selectable()
				if hasTone {
					v.FontWeight(600)
				}
			})
		})
		if sub != "" {
			subEl := ui.Text(c, sub).MinWidth(0).FontSize(themepkg.FontMicro).LineHeight(1.4).TextColor(tok.Text.Muted).Selectable()
			if indent {
				subEl.PaddingStart(12)
			}
		}
		if hasTone {
			renderMetricAlertCallout(c, note, palette)
		}
	})
}

func renderStructuredMetricDetails(c *ui.Context, open, basisOpen *bool, o MetricsOptions, location string, details []Metric, tok themepkg.Tokens) {
	s := o.Snapshot
	sep := tok.Border.Hairline
	lookup := metricLookup{metrics: details}
	consumed := make(map[string]bool, len(details))

	// 1. Header: round title + model/thinking subtitle on left, outcome + close button on right.
	var subtitleParts []string
	for _, id := range []string{"model", "thinking"} {
		if m := lookup.find(id); m != nil && m.Known && m.Value != "" {
			subtitleParts = append(subtitleParts, m.Value)
			consumed[id] = true
		}
	}
	ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Start).Gap(themepkg.SpaceControl).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(themepkg.SpaceHairline).Children(func() {
			ui.Text(c, i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})).FontSize(themepkg.FontBody).FontWeight(600).TextColor(tok.Text.Primary)
			if len(subtitleParts) > 0 {
				ui.Text(c, strings.Join(subtitleParts, " · ")).FontSize(themepkg.FontCaption).TextColor(tok.Text.Muted).Selectable()
			}
		})
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceInline).Children(func() {
			if s.Outcome != "" {
				ui.Text(c, s.Outcome).FontSize(themepkg.FontCaption).TextColor(tok.Text.Muted).SingleLine()
			}
			c.Key("metrics-close")
			closeLabel := i18n.Text(c, "metricsClose", nil)
			cb := button.StyleButton(c, ui.Button(c, ""), button.Style{
				Size: button.Small, Variant: button.Quiet, IconOnly: true,
			}).Size(22, 22).MinHeight(22).Padding(0).Label(closeLabel).Tooltip(closeLabel)
			fg := tok.Text.Muted
			if cb.Hovered() || cb.Pressed() {
				fg = tok.Text.Primary
			}
			cb.Children(func() {
				ui.Icon(c, icons.X()).Size(13, 13).TextColor(fg).AccessHidden(true)
			}).OnClick(func() { *open = false })
		})
	})

	// 2. Hero KPI trio: total / elapsed / speed.
	var heroes []Metric
	for _, id := range []string{"total", "elapsed", "speed"} {
		if m := lookup.find(id); m != nil {
			heroes = append(heroes, *m)
			consumed[id] = true
		}
	}
	if len(heroes) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Padding(10, 0).BorderWidth(1, 0, 1, 0).BorderColor(sep).Gap(themepkg.SpaceInline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Gap(themepkg.SpaceControl).AlignItems(ui.Start).Children(func() {
				for _, m := range heroes {
					c.Key("hero-" + m.ID)
					palette, hasTone := metricTonePalette(tok, m.effectiveTone())
					valColor := tok.Text.Primary
					switch {
					case !m.Known:
						valColor = tok.Text.Muted
					case hasTone:
						valColor = palette.Text
					case m.ID == "speed":
						valColor = tok.Accent.Brand.Text
					}
					ui.Column(c).Basis(0).Grow(1).MinWidth(0).Gap(themepkg.SpaceHairline).Children(func() {
						ui.Text(c, m.Label).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted).SingleLine()
						ui.Text(c, m.displayValue(false)).FontSize(themepkg.FontSection).FontWeight(600).FontFeatures("tnum").TextColor(valColor).SingleLine().Selectable()
						sub := ""
						if m.Known && m.Unit != "" {
							sub = m.Unit
						}
						if m.Quality != "" {
							if sub != "" {
								sub += " · " + m.Quality
							} else {
								sub = m.Quality
							}
						}
						if sub != "" {
							ui.Text(c, sub).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted).SingleLine()
						}
					})
				}
			})
			for _, m := range heroes {
				if palette, hasTone := metricTonePalette(tok, m.effectiveTone()); hasTone {
					if note := m.diagnosticNote(); note != "" {
						c.Key("hero-note-" + m.ID)
						renderMetricAlertCallout(c, note, palette)
					}
				}
			}
		})
	}

	// 3. Token breakdown with parent/child hierarchy.
	tokenOrder := []struct {
		id     string
		indent bool
	}{
		{"input", false},
		{"read", true},
		{"write", true},
		{"output", false},
		{"reasoning", true},
	}
	var tokenRows []struct {
		metric Metric
		indent bool
	}
	for _, spec := range tokenOrder {
		if m := lookup.find(spec.id); m != nil {
			tokenRows = append(tokenRows, struct {
				metric Metric
				indent bool
			}{*m, spec.indent})
			consumed[spec.id] = true
		}
	}
	if len(tokenRows) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Gap(themepkg.SpaceInline).Children(func() {
			ui.Text(c, i18n.Text(c, "metricsTokenBreakdown", nil)).FontSize(themepkg.FontMicro).FontWeight(500).TextColor(tok.Text.Muted)
			for _, tr := range tokenRows {
				renderStructuredMetricRow(c, tr.metric, tok, tr.indent)
			}
		})
	}

	// 4. Cache hit bar with semantic emphasis and diagnostic callout.
	if hit := lookup.find("hit"); hit != nil {
		consumed["hit"] = true
		palette, hasTone := metricTonePalette(tok, hit.effectiveTone())
		valColor := tok.Text.Primary
		barColor := tok.Accent.Brand.Mark
		if !hit.Known {
			valColor = tok.Text.Muted
		} else if hasTone {
			valColor = palette.Text
			barColor = palette.Mark
		}
		pct, hasPct := parseMetricPercent(*hit)
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(themepkg.SpaceInline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(themepkg.SpaceControl).Children(func() {
				ui.Text(c, hit.Label).FontSize(themepkg.FontCaption).TextColor(tok.Text.Secondary).SingleLine().Selectable()
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).Children(func() {
					if hasTone {
						if icon := metricToneIcon(hit.effectiveTone()); icon != nil {
							ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
						}
					}
					ui.Text(c, hit.value(false)).FontSize(themepkg.FontCaption).FontWeight(600).FontFeatures("tnum").TextColor(valColor).SingleLine().Selectable()
				})
			})
			if hasPct {
				ui.Box(c).FillWidth().Height(3).Radius(themepkg.RadiusPill).Background(sep).Clip().AccessHidden(true).Children(func() {
					if pct > 0 {
						ui.Box(c).Height(3).WidthPercent(pct).Radius(themepkg.RadiusPill).Background(barColor)
					}
				})
			}
			if hasTone {
				renderMetricAlertCallout(c, hit.diagnosticNote(), palette)
			}
		})
	}

	// 5. Remaining metrics not already placed above.
	var rest []Metric
	for _, m := range details {
		if !consumed[m.ID] {
			rest = append(rest, m)
		}
	}
	if len(rest) > 0 || s.RequestCount != "" || s.SpeedBasis != "" {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(themepkg.SpaceInline).Children(func() {
			for _, m := range rest {
				renderStructuredMetricRow(c, m, tok, false)
			}
			if s.RequestCount != "" {
				ui.Text(c, i18n.Text(c, "metricsRequests", map[string]any{"count": s.RequestCount})).FontSize(themepkg.FontCaption).TextColor(tok.Text.Muted).Selectable()
			}
			if s.SpeedBasis != "" {
				ui.Collapsible(c, i18n.Text(c, "metricsSpeedBasis", nil), basisOpen, func() {
					ui.Text(c, s.SpeedBasis).FontSize(themepkg.FontCaption).TextColor(tok.Text.Muted).Selectable()
				})
			}
		})
	}

	// 6. Concise provenance metadata (Source / Observed).
	if s.Source != "" || s.Observed != "" {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(themepkg.SpaceMicro).Children(func() {
			if s.Source != "" {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(themepkg.SpaceControl).Children(func() {
					ui.Text(c, i18n.Text(c, "metricsSource", nil)).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted).SingleLine()
					ui.Text(c, s.Source).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted).SingleLine().Selectable()
				})
			}
			if s.Observed != "" {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(themepkg.SpaceControl).Children(func() {
					ui.Text(c, i18n.Text(c, "metricsObserved", nil)).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted).SingleLine()
					ui.Text(c, s.Observed).FontSize(themepkg.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Selectable()
				})
			}
		})
	}

	// 7. Optional settings footer.
	if o.Settings != nil {
		ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Justify(ui.End).Children(func() {
			c.Key("metrics-settings")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
		})
	}
}

func metricDetails(c *ui.Context, anchor ui.Element, open *bool, o MetricsOptions, location string) {
	if *open && (c.WindowHidden() || anchor.IsDisabled() || !anchor.InView()) {
		*open = false
	}
	basisOpen := ui.Local(anchor, "speed-open", func() bool { return false })
	content := func() {
		s := o.Snapshot
		tok := themepkg.TokensFor(c.Theme())
		details := s.Metrics
		if o.DetailIDs != nil {
			details = selectedMetrics(details, o.DetailIDs)
		}
		if o.DetailIDs == nil && location == "round" {
			renderStructuredMetricDetails(c, open, basisOpen, o, location, details, tok)
			return
		}
		title := i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})
		if s.Outcome != "" {
			title = i18n.Text(c, "metricsRoundOutcome", map[string]any{"round": s.Ref.Round, "outcome": s.Outcome})
		}
		sep := tok.Border.Hairline
		ui.Column(c).FillWidth().Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(sep).Children(func() {
			ui.Text(c, title).FontSize(themepkg.FontBody).FontWeight(600)
		})
		groups := groupMetricDetails(c, tok, details)
		showGroupChrome := len(groups) > 1 || (len(groups) == 1 && groups[0].title != "")
		for i, g := range groups {
			c.Key(struct {
				I     int
				Title string
			}{i, g.title})
			sec := ui.Column(c).FillWidth().Gap(2)
			if showGroupChrome && i > 0 {
				sec.Padding(6, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep)
			}
			sec.Children(func() {
				if showGroupChrome && g.title != "" {
					ui.Text(c, g.title).FontSize(themepkg.FontMicro).FontWeight(500).TextColor(c.Theme().TextMuted).Padding(2, 0, 2, 0)
				}
				listLabel := title
				if g.title != "" {
					listLabel = g.title
				}
				descriptions.Descriptions(c, descriptions.Options{Label: listLabel, Items: g.items, Compact: true, ValueEnd: true, LabelWidth: 104})
			})
		}
		if s.RequestCount != "" || s.SpeedBasis != "" {
			ui.Column(c).FillWidth().Gap(themepkg.SpaceInline).Children(func() {
				if s.RequestCount != "" {
					ui.Text(c, i18n.Text(c, "metricsRequests", map[string]any{"count": s.RequestCount})).FontSize(themepkg.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
				}
				if s.SpeedBasis != "" {
					ui.Collapsible(c, i18n.Text(c, "metricsSpeedBasis", nil), basisOpen, func() {
						ui.Text(c, s.SpeedBasis).FontSize(themepkg.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
					})
				}
			})
		}
		if o.Settings != nil {
			ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Justify(ui.End).Children(func() {
				c.Key("metrics-settings")
				button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
			})
		}
	}
	surface.Popover(c, anchor, open, func() {
		// The native overlay scrollbar sits inside the scroll viewport.
		gutter := max(themepkg.SpaceControl, c.Theme().ScrollbarWidth+themepkg.SpaceInline)
		ui.Column(c).FillWidth().MinWidth(0).PaddingEnd(gutter).Gap(themepkg.SpaceControl).Children(content)
	})
}

func metricsDetailButtonWidth(c *ui.Context, label string) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: label, Size: themepkg.FontCaption, Weight: 400})
	return max(float32(52), float32(math.Ceil(float64(w)))+14)
}

func metricsDetailButton(c *ui.Context, open *bool, compact bool, width float32, reduceMotion bool) ui.Element {
	label := i18n.Text(c, "metricsDetails", nil)
	c.Key("metrics-detail")
	if compact {
		b := button.StyleButton(c, ui.Button(c, ""), button.Style{
			Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: reduceMotion,
		}).Size(compactDetailButtonSize, compactDetailButtonSize).MinHeight(compactDetailButtonSize).
			Padding(0).Label(label).Tooltip(label)
		fg := c.Theme().TextMuted
		if b.Hovered() || b.Pressed() || *open {
			fg = c.Theme().Text
		}
		b.Children(func() {
			ui.Icon(c, icons.Info()).Size(13, 13).TextColor(fg).AccessHidden(true)
		})
		return b.OnClick(func() { *open = !*open })
	}
	if width <= 0 {
		width = metricsDetailButtonWidth(c, label)
	}
	b := button.StyleButton(c, ui.Button(c, label), button.Style{
		Size: button.Small, Variant: button.Quiet, ReduceMotion: reduceMotion,
	}).Width(width).Shrink(0).Padding(0, 6).FontSize(themepkg.FontCaption).FontWeight(400)
	if b.Hovered() || b.Pressed() || *open {
		b.TextColor(c.Theme().Text)
	} else {
		b.TextColor(c.Theme().TextMuted)
	}
	return b.OnClick(func() { *open = !*open })
}

const workingMinFullDetailStatusWidth float32 = 120

type workingBarFitState struct {
	barW           float32
	trailingW      float32
	compact        bool
	wantFullDetail bool
	detailKey      string
	detailLang     string
	detailFont     string
	detailW        float32
}

func (f *workingBarFitState) measure(c *ui.Context, detailLabel string) {
	lang := c.Locale()
	font := c.Theme().Font
	if f.detailKey != detailLabel || f.detailLang != lang || f.detailFont != font || f.detailW == 0 {
		f.detailKey, f.detailLang, f.detailFont = detailLabel, lang, font
		f.detailW = metricsDetailButtonWidth(c, detailLabel)
	}
}

func (f *workingBarFitState) needsCompactDetail(padX, borderW, leadingFixed float32, hasTrailing bool) bool {
	if f.barW <= 0 {
		return false
	}
	inner := f.barW - 2*padX - borderW
	trailing := float32(0)
	if hasTrailing && f.trailingW > 0 {
		// Trailing group + 1-DIP hairline divider + two 7-DIP row gaps.
		trailing = f.trailingW + 15
	}
	// Decide compact Details solely from container and fixed-slot geometry so
	// status wording transitions never shift the trailing Details control.
	statusRoom := inner - leadingFixed - 7 - f.detailW - trailing
	return statusRoom < workingMinFullDetailStatusWidth
}

type workingFaceKind uint8

const (
	workingFaceQuiet workingFaceKind = iota
	workingFaceActive
	workingFaceWaiting
	workingFaceFailed
	workingFaceDisconnected
)

type workingFacePalette struct {
	surface  ui.Color
	border   ui.Color
	codexInk ui.Color
	sheen    float32
}

func (a workingFacePalette) mix(b workingFacePalette, t float32) workingFacePalette {
	return workingFacePalette{
		surface:  a.surface.Mix(b.surface, t),
		border:   a.border.Mix(b.border, t),
		codexInk: a.codexInk.Mix(b.codexInk, t),
		sheen:    a.sheen + (b.sheen-a.sheen)*t,
	}
}

func workingFacePaletteFor(tok themepkg.Tokens, kind workingFaceKind) workingFacePalette {
	face := workingFacePalette{
		surface: tok.Surface.Subtle, border: tok.Border.Base, codexInk: tok.Text.Muted,
	}
	switch kind {
	case workingFaceActive:
		face.border = tok.Status.Info.Border
		face.codexInk = workingActiveInk(tok)
		face.sheen = 1
	case workingFaceWaiting:
		face.border = tok.Selection.Border
		face.codexInk = tok.Text.Secondary
	case workingFaceFailed:
		face.border = tok.Status.Danger.Border
		face.codexInk = tok.Status.Danger.Mark
	case workingFaceDisconnected:
		face.border = tok.Status.Warning.Border
		face.codexInk = tok.Status.Warning.Mark
	}
	return face
}

// WorkingBarOptions reserves 28 DIPs when Minimal, otherwise 32 when Docked
// or 36 by default. Visible=false keeps this space empty. Host actions belong outside
// this slot and remain usable after stopping. Status must describe real facts;
// disconnected/inactive consumers supply truthful stale wording and values.
// Activity selects decoration only. All motion uses a shared paint clock;
// values remain caller facts. A snapshot with no metrics renders status only.
type WorkingBarOptions struct {
	MetricsOptions
	Visible bool
	Status  string
	// Execution is an explicit observed task state. Zero retains the legacy
	// Status/AnimateActivity/OrbPhase contract. Explicit execution determines phase
	// and running state instead of OrbPhase. AnimateActivity still gates motion.
	// Waiting uses OrbResting.
	// Status overrides the execution label unless Disconnected is set.
	Execution ExecutionState
	// Disconnected interrupts presentation without changing the execution or
	// snapshot. Reconnection supplies a new authoritative host observation.
	Disconnected bool
	// AnimateActivity permits decoration. Supplied resting/paused phases use
	// the quiet face; this permission never advances host observations.
	AnimateActivity bool
	Activity        WorkingActivityVariant
	ReduceMotion    bool
	// OrbPhase affects the orb and particle variants and does not infer the host status.
	OrbPhase WorkingOrbPhase
	// Docked renders the bar as a 32-DIP top shoulder tray with rounded top
	// corners and no bottom border so it seats flush above a rounded composer card.
	Docked bool
	// Minimal renders a frameless single-line CLI-style status strip without
	// background fill, border, inline metrics, Details button, or Trailing
	// controls, while keeping a reserved one-line slot so content above never
	// shifts or gets covered.
	Minimal bool
	// HideActivity omits the leading decorative activity mark (dot, orb, moon,
	// or ring) for pure text status presentation in Minimal or standard layouts.
	HideActivity bool
	// Trailing renders optional host utility controls inside the trailing edge
	// of the bar, sharing the same semantic surface and border transition.
	Trailing func(*ui.Context)
}

// WorkingBar keeps status prioritized on the leading edge, hides overflowing
// metric groups whole without horizontal scrolling, and anchors the fixed
// Details control at the trailing edge.
func WorkingBar(c *ui.Context, o WorkingBarOptions) ui.Element {
	barH := float32(36)
	switch {
	case o.Minimal:
		barH = 28
	case o.Docked:
		barH = 32
	}
	slot := ui.Box(c).Height(barH).Shrink(0).FillWidth().MinWidth(0)
	if !o.Visible || o.Slot != o.Snapshot.Ref {
		return slot
	}
	return slot.Children(func() {
		// Retain the caller's slot key and scope the mounted content to its round.
		c.Key(o.Snapshot.Ref)
		renderWorkingBar(c, o)
	})
}

func renderWorkingBar(c *ui.Context, o WorkingBarOptions) {
	root := ui.Row(c).Fill().MinWidth(0).AlignItems(ui.Center).Gap(7)
	open := ui.Local(root, "metrics-open", func() bool { return false })
	face := ui.Local(root, "working-face-state", func() workingFaceTransition { return workingFaceTransition{} })
	clock := ui.Local(root, "working-wave-clock", func() workingBarClock { return workingBarClock{} })
	fit := ui.Local(root, "working-bar-fit", func() workingBarFitState { return workingBarFitState{} })
	root.Children(func() {
		phase, running := o.presentation()
		wasHidden := face.hidden
		face.hidden = c.WindowHidden() || (face.ready && !root.InView())
		settling := face.hidden || wasHidden
		animate := workingWindowMotion(c, o.ReduceMotion) && !root.IsDisabled()
		thinking := o.Execution == ExecutionThinking
		wavePeriod := workingWavePeriod
		if thinking {
			wavePeriod = thinkingWavePeriod
		}
		status := o.Status
		if status == "" {
			status = executionLabel(c, o.Execution)
		}
		if o.Disconnected {
			status = i18n.Text(c, "executionDisconnected", nil)
		}
		tok := themepkg.TokensFor(c.Theme())
		secondary := tok.Text.Secondary
		kind := workingFaceQuiet
		switch {
		case o.Disconnected:
			kind = workingFaceDisconnected
		case running:
			kind = workingFaceActive
		case o.Execution == ExecutionFailed:
			kind = workingFaceFailed
		case o.Execution == ExecutionWaiting:
			kind = workingFaceWaiting
		}
		target := workingFacePaletteFor(tok, kind)
		displayed := face.sample(c.Now(), tok.Mode, target, animate && !settling && !o.Minimal && !c.Instant())
		if o.Minimal {
			padX := float32(6)
			if o.Docked {
				padX = 4
			}
			root.Padding(0, padX)
		} else {
			if o.Docked {
				root.Padding(0, 10).Radius(themepkg.RadiusCard, themepkg.RadiusCard, 0, 0).Background(displayed.surface).
					BorderWidth(1, 1, 0, 1).BorderColor(displayed.border)
			} else {
				root.Padding(0, 9).Radius(themepkg.RadiusCard).Background(displayed.surface).Border(1, displayed.border)
			}
			face.paint(c, root, tok, displayed.sheen)
		}
		statusColor := tok.Text.Secondary
		switch {
		case o.Disconnected:
			statusColor = tok.Status.Warning.Text
		case running:
			statusColor = tok.Text.Primary
		case o.Execution == ExecutionFailed:
			statusColor = tok.Status.Danger.Text
		case o.Execution == ExecutionWaiting:
			statusColor = tok.Status.Info.Text
		}
		active := running && o.AnimateActivity
		if !o.HideActivity {
			c.Key("activity")
			workingActivityInBar(c, WorkingActivityOptions{Variant: o.Activity, Active: active, ReduceMotion: o.ReduceMotion || (settling && !active), OrbPhase: phase}, displayed.codexInk, clock, wavePeriod, tok)
		}
		c.Key("status")
		statusMotion := animate && o.AnimateActivity && !o.Disconnected
		animateStatus := statusMotion && (active || !settling)
		transitionStatus := statusMotion && !settling
		hasMetrics := !o.Minimal && len(o.Snapshot.Metrics) > 0
		workingStatusText(c, status, statusColor, active, thinking, animateStatus, transitionStatus, hasMetrics, clock).
			Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(status).FontSize(themepkg.FontBody).FontWeight(500).Role(ui.RoleStatus)
		if o.Minimal {
			*open = false
			return
		}
		if len(o.Snapshot.Metrics) == 0 {
			*open = false
			fit.compact, fit.wantFullDetail = false, false
			if o.Trailing != nil {
				ui.Spacer(c).MinWidth(4)
				c.Key("working-trailing")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					o.Trailing(c)
				})
			}
			return
		}
		padX := float32(9)
		if o.Docked {
			padX = 10
		}
		const borderW float32 = 2
		leadingFixed := float32(0)
		if !o.HideActivity {
			leadingFixed = 28 + 7
		}
		hasTrailing := o.Trailing != nil
		fit.measure(c, i18n.Text(c, "metricsDetails", nil))
		compactDetail := fit.needsCompactDetail(padX, borderW, leadingFixed, hasTrailing)
		fit.compact = compactDetail
		fit.wantFullDetail = !compactDetail
		detailW := fit.detailW
		if compactDetail {
			detailW = compactDetailButtonSize
		}
		svc := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W == fit.barW {
				return
			}
			fit.barW = r.W
			nextCompact := fit.needsCompactDetail(padX, borderW, leadingFixed, hasTrailing)
			fit.wantFullDetail = !nextCompact
			if nextCompact != fit.compact {
				svc.Invalidate()
			}
		})

		ids := o.IDs
		if ids == nil {
			ids = []string{"elapsed", "total", "speed"}
		}
		c.Key(o.Snapshot.Ref)
		metricsRow := ui.Row(c).Basis(detailW).Grow(1).MinWidth(detailW).Shrink(0).Gap(0).Justify(ui.End).AlignItems(ui.Center)
		metricsRow.Children(func() {
			if renderWorkingReadings(c, metricsRow, o.Snapshot.Metrics, ids, secondary, compactDetail, fit) {
				metricsRow.Gap(metricsReadingGap).Basis(detailW + metricsReadingGap).MinWidth(detailW + metricsReadingGap)
				divider := tok.Border.Hairline
				rtl := c.Direction() == ui.RightToLeft
				dividerOffset := detailW + metricsReadingGap/2
				metricsRow.Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W <= detailW+metricsReadingGap+4 {
						return
					}
					x := r.X + r.W - dividerOffset
					if rtl {
						x = r.X + dividerOffset - 1
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 1, H: 14}, divider, 0)
				})
			}
			b := metricsDetailButton(c, open, compactDetail, detailW, o.ReduceMotion)
			metricDetails(c, b, open, o.MetricsOptions, "working")
		})
		if o.Trailing != nil {
			ui.Box(c).Width(1).Height(14).Shrink(0).Background(tok.Border.Hairline).AccessHidden(true)
			c.Key("working-trailing")
			trailingEl := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
				o.Trailing(c)
			})
			trailingEl.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if r.W == fit.trailingW {
					return
				}
				fit.trailingW = r.W
				nextCompact := fit.needsCompactDetail(padX, borderW, leadingFixed, true)
				fit.wantFullDetail = !nextCompact
				if nextCompact != fit.compact {
					svc.Invalidate()
				}
			})
		} else {
			fit.trailingW = 0
		}
	})
}

func metricsRoundDetailButton(c *ui.Context, open *bool, alertTone MetricTone, reduceMotion bool) ui.Element {
	label := i18n.Text(c, "metricsDetails", nil)
	tok := themepkg.TokensFor(c.Theme())
	palette, hasAlert := metricTonePalette(tok, alertTone)
	c.Key("metrics-detail")
	b := button.StyleButton(c, ui.Button(c, ""), button.Style{
		Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: reduceMotion,
	}).Size(compactDetailButtonSize, compactDetailButtonSize).MinHeight(compactDetailButtonSize).
		Shrink(0).Padding(0).Label(label).Tooltip(label)
	fg := tok.Text.Muted
	if hasAlert {
		fg = palette.Mark
		if b.Hovered() || b.Pressed() || *open {
			fg = palette.Text
		}
	} else if b.Hovered() || b.Pressed() || *open {
		fg = tok.Text.Primary
	}
	b.Children(func() {
		ui.Icon(c, icons.ChartNoAxesColumn()).Size(themepkg.IconSmall, themepkg.IconSmall).TextColor(fg).AccessHidden(true)
	})
	if hasAlert {
		dotColor := palette.Mark
		rtl := c.Direction() == ui.RightToLeft
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			const dotSize float32 = 5
			x := r.X + r.W - dotSize - 2
			if rtl {
				x = r.X + 2
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 2, W: dotSize, H: dotSize}, dotColor, dotSize/2)
		})
	}
	return b.OnClick(func() { *open = !*open })
}

func measureRoundText(c *ui.Context, text string, size float32, weight int) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: weight, Features: "tnum"})
	return float32(math.Ceil(float64(w)))
}

func measureRoundMetricWidth(c *ui.Context, m Metric) float32 {
	tone := m.effectiveTone()
	hasPill := tone != MetricToneDefault
	valWeight := 400
	if hasPill {
		valWeight = 500
	}
	total := measureRoundText(c, m.Label, themepkg.FontCaption, 400)
	total += themepkg.SpaceMicro + measureRoundText(c, m.displayValue(true), themepkg.FontCaption, valWeight)
	if m.Known && m.Unit != "" {
		total += themepkg.SpaceMicro + measureRoundText(c, m.Unit, themepkg.FontMicro, 400)
	}
	if m.Quality != "" {
		total += themepkg.SpaceMicro + measureRoundText(c, "· "+m.Quality, themepkg.FontMicro, 400)
	}
	if hasPill {
		if metricToneIcon(tone) != nil {
			total += 12 + themepkg.SpaceMicro
		}
		// 7 DIP horizontal padding on each side + 1 DIP border on each side.
		total += 16
	}
	return total + 1
}

type roundOutcomeKey struct{}
type roundMetricKey struct {
	id         string
	occurrence int
}
type roundSepKey struct{ index int }

func renderRoundMetricItem(c *ui.Context, m Metric, occurrence int, tok themepkg.Tokens) {
	c.Key(roundMetricKey{id: m.ID, occurrence: occurrence})
	tone := m.effectiveTone()
	palette, hasTone := metricTonePalette(tok, tone)
	if hasTone {
		ui.Row(c).Height(22).Shrink(0).Padding(0, 7).Radius(themepkg.RadiusPill).
			Background(palette.Surface).Border(1, palette.Border).
			AlignItems(ui.Center).Gap(themepkg.SpaceMicro).
			Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.tooltip()).Children(func() {
			if icon := metricToneIcon(tone); icon != nil {
				ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
			}
			if m.Label != "" {
				metricText(c, m.Label).TextColor(palette.Text)
			}
			metricText(c, m.displayValue(true)).FontWeight(500).TextColor(palette.Text)
			if m.Known && m.Unit != "" {
				metricText(c, m.Unit).FontSize(themepkg.FontMicro).TextColor(palette.Text)
			}
			if m.Quality != "" {
				metricText(c, "· "+m.Quality).FontSize(themepkg.FontMicro).TextColor(palette.Text)
			}
		})
		return
	}
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).
		Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.tooltip()).Children(func() {
		if m.Label != "" {
			metricText(c, m.Label).TextColor(tok.Text.Muted)
		}
		v := metricText(c, m.displayValue(true)).FontWeight(400)
		if m.Known {
			v.TextColor(tok.Text.Secondary)
		} else {
			v.TextColor(tok.Text.Muted)
		}
		if m.Known && m.Unit != "" {
			metricText(c, m.Unit).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted)
		}
		if m.Quality != "" {
			metricText(c, "· "+m.Quality).FontSize(themepkg.FontMicro).TextColor(tok.Text.Muted)
		}
	})
}

func renderRoundReadings(c *ui.Context, root ui.Element, s MetricsSnapshot, ids []string, tok themepkg.Tokens) {
	slotBudget := ui.Local(root, "round-slot-width", func() float32 { return 0 })
	items := selectedMetrics(s.Metrics, ids)
	slot := ui.Row(c).Basis(0).Grow(1).MinWidth(0).Height(30).Gap(roundReadingSepGap).AlignItems(ui.Center).Justify(ui.End).Clip()

	budget := *slotBudget
	if budget > 0 && (s.Outcome != "" || len(items) > 0) {
		sepW := measureRoundText(c, "·", themepkg.FontCaption, 400)
		normalJoin := roundReadingSepGap + sepW + roundReadingSepGap
		widths := make([]float32, len(items))
		keep := make([]bool, len(items))
		for i, m := range items {
			widths[i] = measureRoundMetricWidth(c, m)
		}
		outcomeW := float32(0)
		if s.Outcome != "" {
			outcomeW = measureRoundText(c, s.Outcome, themepkg.FontCaption, 500) + 1
		}

		// Pass 1 (O(k)): reserve fitting danger then warning pills. Pills never
		// carry "·" separators beside them, so each addition costs widths[i] +
		// roundReadingSepGap (after the first).
		var used float32
		keptCount := 0
		for _, priority := range []MetricTone{MetricToneDanger, MetricToneWarning} {
			for i, m := range items {
				if m.effectiveTone() != priority {
					continue
				}
				add := widths[i]
				if keptCount > 0 {
					add += roundReadingSepGap
				}
				if used+add <= budget {
					keep[i] = true
					used += add
					keptCount++
				}
			}
		}

		// Pass 2: include Outcome if it fits before any reserved pills.
		keepOutcome := false
		if outcomeW > 0 {
			add := outcomeW
			if keptCount > 0 {
				add += roundReadingSepGap
			}
			if used+add <= budget {
				keepOutcome = true
				used += add
				keptCount++
			}
		}

		// Pass 3 (O(k)): fill remaining items in caller order. Precompute the
		// index of the next already-kept pill for each position so adding a
		// non-pill item updates width in O(1).
		hasKeptAfter := make([]bool, len(items))
		seen := false
		for i := len(items) - 1; i >= 0; i-- {
			hasKeptAfter[i] = seen
			if keep[i] {
				seen = true
			}
		}
		prevKeptNormal := keepOutcome
		hasKeptBefore := keepOutcome
		for i, m := range items {
			if keep[i] {
				prevKeptNormal = false // Pass 1 only kept pills.
				hasKeptBefore = true
				continue
			}
			isPill := m.effectiveTone() != MetricToneDefault
			add := widths[i]
			switch {
			case hasKeptBefore && hasKeptAfter[i]:
				// Replacing an existing gap between prev and a following pill:
				// keep the gap to the following pill and add the join from prev.
				if prevKeptNormal && !isPill {
					add += normalJoin
				} else {
					add += roundReadingSepGap
				}
			case hasKeptBefore:
				if prevKeptNormal && !isPill {
					add += normalJoin
				} else {
					add += roundReadingSepGap
				}
			case hasKeptAfter[i]:
				add += roundReadingSepGap
			}
			if used+add <= budget {
				keep[i] = true
				used += add
				prevKeptNormal = !isPill
				hasKeptBefore = true
			}
		}

		slot.Children(func() {
			prevNormal := false
			hasAny := false
			if keepOutcome {
				c.Key(roundOutcomeKey{})
				metricText(c, s.Outcome).FontWeight(500).TextColor(tok.Text.Secondary)
				prevNormal = true
				hasAny = true
			}
			for i, m := range items {
				if !keep[i] {
					continue
				}
				isPill := m.effectiveTone() != MetricToneDefault
				if hasAny && prevNormal && !isPill {
					c.Key(roundSepKey{index: i})
					metricText(c, "·").TextColor(tok.Text.Muted).AccessHidden(true)
				}
				renderRoundMetricItem(c, m, i, tok)
				prevNormal = !isPill
				hasAny = true
			}
		})
	}

	svc := c.Services()
	slot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if r.W == *slotBudget {
			return
		}
		*slotBudget = r.W
		svc.Invalidate()
	})
}

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Caller keys each instance by original ref and retains its snapshot.
// Readings converge cleanly without wrapping or scrolling; flagged readings
// stay prioritized in narrow widths while actions float cleanly without
// shifting or reflowing the trailing readings and detail trigger.
func RoundMetrics(c *ui.Context, o MetricsOptions) ui.Element {
	if !o.Snapshot.Terminal || o.Slot != o.Snapshot.Ref {
		return ui.Element{}
	}
	tok := themepkg.TokensFor(c.Theme())
	key := struct {
		Kind string
		Ref  MetricsRef
	}{"round", o.Snapshot.Ref}
	root := ui.Box(c.Key(key)).Height(36).FillWidth().MinWidth(0).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	open := ui.Local(root, "metrics-open", func() bool { return false })
	restActionsW := ui.Local(root, "round-actions-rest-w", func() float32 { return 0 })
	curActionsW := ui.Local(root, "round-actions-cur-w", func() float32 { return 0 })
	if o.Actions == nil {
		*restActionsW = 0
		*curActionsW = 0
	}
	return root.Children(func() {
		if o.Actions != nil {
			// Built first so keyboard Tab order matches visual order (actions ->
			// details), elevated via ZIndex(2) so hover-expanding labels cover
			// readings cleanly, and clipped before the trailing Details trigger.
			endReserve := compactDetailButtonSize + themepkg.SpaceInline
			ui.Row(c).Absolute().Top(0).Bottom(0).Start(0).End(endReserve).ClipX().ZIndex(2).AlignItems(ui.Center).Children(func() {
				actionsRow := ui.Row(c).AlignItems(ui.Center).Gap(themepkg.SpaceHairline)
				if *restActionsW > 0 && *curActionsW > *restActionsW+1 {
					actionsRow.Background(tok.Surface.Canvas).Radius(themepkg.RadiusControl)
				}
				actionsRow.Children(o.Actions)
				svc := c.Services()
				actionsRow.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					changed := false
					if r.W != *curActionsW {
						wasExpanded := *restActionsW > 0 && *curActionsW > *restActionsW+1
						*curActionsW = r.W
						nowExpanded := *restActionsW > 0 && *curActionsW > *restActionsW+1
						if wasExpanded != nowExpanded {
							changed = true
						}
					}
					if r.W > 0 && (*restActionsW == 0 || r.W < *restActionsW) {
						*restActionsW = r.W
						changed = true
					}
					if changed {
						svc.Invalidate()
					}
				})
			})
		}
		// Base row owns stable readings and detail geometry so expanding
		// hover actions on the leading edge never shift or drop readings.
		base := ui.Row(c).Fill().MinWidth(0).Gap(themepkg.SpaceInline).AlignItems(ui.Center)
		base.Children(func() {
			if o.Actions != nil && *restActionsW > 0 {
				ui.Box(c).Width(*restActionsW).Height(1).Shrink(0).AccessHidden(true)
			}
			ids := o.IDs
			if ids == nil {
				ids = []string{"model", "thinking", "elapsed", "total", "speed", "hit"}
			}
			renderRoundReadings(c, root, o.Snapshot, ids, tok)
			alertTone := snapshotAlertTone(o.Snapshot.Metrics)
			b := metricsRoundDetailButton(c, open, alertTone, false)
			metricDetails(c, b, open, o, "round")
		})
	})
}
