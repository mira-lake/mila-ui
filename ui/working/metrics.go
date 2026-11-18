package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/surface"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"time"
)

const workingStatusWidth float32 = 92

// MetricsRef identifies the original observation and its local ending slot.
// Window must distinguish simultaneously open windows.
type MetricsRef struct{ Session, Thread, Round, Window string }

// Metric is a caller-formatted exact value. ID is stable and unique in a
// snapshot. Missing distinguishes unknown, unavailable and end-only data.
// Quality carries partial/estimated/stale wording; none is inferred by the UI.
type Metric struct {
	ID, Label, Value, Compact, Unit, Missing    string
	Known                                       bool
	Quality, Source, Observed, Coverage, Detail string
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
// Scroll is optional window-local state; only this strip can scroll.
type MetricStripOptions struct {
	Metrics    []Metric
	IDs        []string
	Scroll     *ui.ScrollState
	fitContent bool
	edgeFill   ui.Color
}

func selectedMetrics(metrics []Metric, ids []string) []Metric {
	result := make([]Metric, 0, len(ids))
	for _, id := range ids {
		for _, m := range metrics {
			if m.ID == id {
				result = append(result, m)
				break
			}
		}
	}
	return result
}

// MetricStrip draws one horizontally scrolling row with quiet labels and clear values. It performs
// no calculations and never owns adjacent actions or detail controls.
func MetricStrip(c *ui.Context, o MetricStripOptions) ui.Element {
	row := ui.ScrollHorizontal(c).TrackScroll(o.Scroll).Height(30).MinWidth(0).Gap(16).AlignItems(ui.Center)
	if o.fitContent {
		row.ScrollSnap(ui.SnapMandatory)
	} else {
		row.Grow(1)
	}
	return row.Children(func() {
		for _, m := range selectedMetrics(o.Metrics, o.IDs) {
			c.Key(m.ID)
			summary := m.summary()
			group := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(themepkg.SpaceMicro).Role(ui.RoleGroup).Label(summary)
			if o.fitContent {
				group.SnapAlign(ui.Start)
			}
			if o.edgeFill.A == 255 {
				// Keep the description available without popping up a tooltip
				// from a group that might be covered at the scroll edge.
				group.Description(summary)
				// Cover partial groups with the same opaque face as the bar.
				// Their native text and scroll targets keep their layout.
				group.DrawOver(func(p *ui.Painter, r ui.Rect) {
					clip := p.Visible()
					// Use the current native clip, including during paint-only
					// scrolling. An oversized reading must still be readable
					// by panning across it.
					// Snap animation can leave a subpixel offset at rest.
					halfPixel := .5 / p.Scale()
					if r.W <= clip.W && (clip.X-r.X > halfPixel || r.X+r.W-(clip.X+clip.W) > halfPixel) {
						p.Fill(r, o.edgeFill, 0)
					}
				})
			} else {
				group.Tooltip(summary)
			}
			group.Children(func() {
				metricText(c, m.Label).TextColor(c.Theme().TextMuted)
				value := m.Missing
				if m.Known {
					value = m.Value
					if m.Compact != "" {
						value = m.Compact
					}
				}
				v := metricText(c, value).FontWeight(500).TextColor(c.Theme().Text).TextAlign(ui.End)
				switch m.ID {
				case "elapsed":
					v.MinWidth(56)
				case "total":
					v.MinWidth(40)
				case "speed":
					v.MinWidth(48)
				}
				if m.Known && m.Unit != "" {
					metricText(c, m.Unit).TextColor(c.Theme().TextMuted)
				}
				if m.Quality != "" {
					metricText(c, "· "+m.Quality).TextColor(c.Theme().TextMuted)
				}
			})
		}
	})
}

func metricText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).SingleLine().Shrink(0).FontSize(themepkg.FontCaption).FontFeatures("tnum")
}

// MetricsOptions binds a snapshot to its original local slot. Mismatched slots
// display nothing. Settings sends original identity and location intent only;
// nil means no settings action. Actions builds caller controls immediately.
// Details are local to this keyed component/ref and never fetch asynchronously.
type MetricsOptions struct {
	Snapshot MetricsSnapshot
	Slot     MetricsRef
	IDs      []string
	Scroll   *ui.ScrollState
	Actions  func()
	Settings func(MetricsRef, string)
}

func metricProvenance(m Metric) string {
	var parts []string
	for _, part := range []string{m.Detail, m.Source, m.Observed, m.Coverage} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

func metricDetails(c *ui.Context, anchor ui.Element, open *bool, o MetricsOptions, location string) {
	basisOpen := ui.Local(anchor, "speed-open", func() bool { return false })
	surface.Popover(c, anchor, open, func() {
		s := o.Snapshot
		title := i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})
		if s.Outcome != "" {
			title = i18n.Text(c, "metricsRoundOutcome", map[string]any{"round": s.Ref.Round, "outcome": s.Outcome})
		}
		ui.Text(c, title).FontWeight(600)
		items := make([]descriptions.DescriptionItem, 0, len(s.Metrics))
		for _, m := range s.Metrics {
			detail := metricProvenance(m)
			if m.Quality != "" {
				if detail != "" {
					detail = m.Quality + " · " + detail
				} else {
					detail = m.Quality
				}
			}
			items = append(items, descriptions.DescriptionItem{ID: m.ID, Label: m.Label, Value: m.value(false), Detail: detail})
		}
		descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: title, Items: items, Compact: true, ValueEnd: true, LabelWidth: 104})
		if s.RequestCount != "" {
			ui.Text(c, i18n.Text(c, "metricsRequests", map[string]any{"count": s.RequestCount})).Selectable()
		}
		if s.SpeedBasis != "" {
			ui.Collapsible(c, i18n.Text(c, "metricsSpeedBasis", nil), basisOpen, func() { ui.Text(c, s.SpeedBasis).Selectable() })
		}
		if o.Settings != nil {
			c.Key("metrics-settings")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
		}
	})
}
func metricsDetailButton(c *ui.Context, open *bool) ui.Element {
	c.Key("metrics-detail")
	return button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsDetails", nil)), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).Width(52).Shrink(0).Padding(0, 6).OnClick(func() { *open = !*open })
}

// WorkingBarOptions controls a reserved 36 DIP slot. Visible=false removes
// Working content/focus while retaining geometry. Host actions belong outside
// this slot and remain usable after stopping. Status must describe real facts;
// disconnected/inactive consumers supply truthful stale wording and values.
// Activity selects decoration only. All motion uses a shared paint clock;
// values remain caller facts. A snapshot with no metrics renders status only.
type WorkingBarOptions struct {
	MetricsOptions
	Visible bool
	Status  string
	// Execution is an explicit observed task state. Zero retains the legacy
	// Status/AnimateActivity/OrbPhase contract. Status may override its label.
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
}

// WorkingBar keeps status, the scrolling metrics and fixed detail in one row.
func WorkingBar(c *ui.Context, o WorkingBarOptions) ui.Element {
	slot := ui.Box(c).Height(36).Shrink(0).FillWidth().MinWidth(0)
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
	root.Children(func() {
		phase, running := o.presentation()
		motion := c.WindowActive() && !o.ReduceMotion && !c.Preferences().ReduceMotion
		status := o.Status
		if status == "" {
			status = executionLabel(c, o.Execution)
		}
		if o.Disconnected {
			status = i18n.Text(c, "executionDisconnected", nil)
		}
		target := float32(0)
		if running {
			target = 1
		}
		face := target
		if motion {
			face = root.AnimateTo("working-face", target, ui.Animation{Duration: 300 * time.Millisecond})
		} else {
			root.Jump("working-face", target)
		}
		theme := c.Theme()
		quietSurface := theme.Surface.Mix(theme.Background, .72)
		activeSurface := theme.Surface.Mix(theme.Accent, .065)
		quietBorder := theme.Border.Mix(theme.Background, .55)
		activeBorder := theme.Border.Mix(theme.Accent, .42)
		barSurface := quietSurface.Mix(activeSurface, face)
		root.Padding(0, 9).Radius(8).Background(barSurface).Border(1, quietBorder.Mix(activeBorder, face))
		c.Key("activity")
		WorkingActivity(c, WorkingActivityOptions{Variant: o.Activity, Active: running && o.AnimateActivity, ReduceMotion: o.ReduceMotion, OrbPhase: phase})
		c.Key("status")
		statusColor := themepkg.Colors(c.Theme().Dark).Secondary
		if running {
			statusColor = theme.Text.Mix(statusColor, .25)
		}
		if o.Disconnected {
			statusColor = theme.Warning.Mix(statusColor, .2)
		}
		workingStatusText(c, status, statusColor, running && o.AnimateActivity, motion && o.AnimateActivity && !o.Disconnected).Width(workingStatusWidth).Shrink(0).SingleLine().Ellipsis("…").Tooltip(status).FontSize(themepkg.FontBody).FontWeight(500).Role(ui.RoleStatus)
		if len(o.Snapshot.Metrics) == 0 {
			*open = false
			return
		}
		ids := o.IDs
		if ids == nil {
			ids = []string{"elapsed", "total", "speed"}
		}
		c.Key(o.Snapshot.Ref)
		ui.Row(c).Grow(1).MinWidth(0).Gap(12).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			MetricStrip(c, MetricStripOptions{Metrics: o.Snapshot.Metrics, IDs: ids, Scroll: o.Scroll, fitContent: true, edgeFill: barSurface})
			b := metricsDetailButton(c, open)
			metricDetails(c, b, open, o.MetricsOptions, "working")
		})
	})
}

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Caller keys each instance by original ref and retains its snapshot.
// Summary truncates without wrapping/scrolling; actions and detail stay fixed.
func RoundMetrics(c *ui.Context, o MetricsOptions) ui.Element {
	if !o.Snapshot.Terminal || o.Slot != o.Snapshot.Ref {
		return ui.Element{}
	}
	root := ui.Row(c).Height(36).FillWidth().MinWidth(0).Gap(themepkg.SpaceInline).AlignItems(ui.Center)
	root.Key(struct {
		Kind string
		Ref  MetricsRef
	}{"round", o.Snapshot.Ref})
	open := ui.Local(root, "metrics-open", func() bool { return false })
	return root.Children(func() {
		if o.Actions != nil {
			o.Actions()
		}
		ids := o.IDs
		if ids == nil {
			ids = []string{"model", "thinking", "elapsed", "total", "speed", "hit"}
		}
		var parts []string
		for _, m := range selectedMetrics(o.Snapshot.Metrics, ids) {
			parts = append(parts, m.summary())
		}
		if o.Snapshot.Outcome != "" {
			parts = append([]string{o.Snapshot.Outcome}, parts...)
		}
		ui.Text(c, strings.Join(parts, " · ")).SingleLine().TextAlign(ui.End).Grow(1).MinWidth(0).FontSize(themepkg.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
		b := metricsDetailButton(c, open)
		metricDetails(c, b, open, o, "round")
	})
}
