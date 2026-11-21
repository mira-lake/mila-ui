package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/surface"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"time"
)

const metricGroupGap float32 = 16

// MetricsRef identifies the original observation and its local ending slot.
// Window must distinguish simultaneously open windows.
type MetricsRef struct{ Session, Thread, Round, Window string }

// Metric is a caller-formatted exact value. ID is stable and unique in a
// snapshot. Missing distinguishes unknown, unavailable and end-only data.
// Quality carries partial/estimated/stale wording; none is inferred by the UI.
// Group optionally clusters related rows in the details popover; empty values
// render as a single unlabelled list.
type Metric struct {
	ID, Label, Value, Compact, Unit, Missing    string
	Known                                       bool
	Quality, Source, Observed, Coverage, Detail string
	Group                                       string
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
			metricText(c, m.Unit).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		if m.Quality != "" {
			metricText(c, "· "+m.Quality).FontSize(11).TextColor(c.Theme().TextMuted)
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

func fitMetricCount(availW float32, widths []float32, gap float32) int {
	if availW <= 0 || len(widths) == 0 {
		return 0
	}
	used := float32(0)
	for i, w := range widths {
		next := used + w
		if i > 0 {
			next += gap
		}
		if next > availW {
			return i
		}
		used = next
	}
	return len(widths)
}

// MetricStrip draws one horizontally scrolling row with quiet labels and
// subdued regular-weight values. It performs no calculations and never owns
// adjacent actions or detail controls.
func MetricStrip(c *ui.Context, o MetricStripOptions) ui.Element {
	row := ui.ScrollHorizontal(c).Height(30).Grow(1).MinWidth(0).Gap(metricGroupGap).AlignItems(ui.Center)
	if o.Scroll != nil {
		row.TrackScroll(o.Scroll)
	}
	secondary := themepkg.Colors(c.Theme().Dark).Secondary
	return row.Children(func() {
		for _, m := range selectedMetrics(o.Metrics, o.IDs) {
			renderMetricGroup(c, m, measureMetricGroupWidth(c, m), secondary)
		}
	})
}

type metricFitState struct {
	availW   float32
	measured bool
	synced   bool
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
// nil means no settings action. Actions builds caller controls immediately.
// Details are local to this keyed component/ref and never fetch asynchronously.
type MetricsOptions struct {
	Snapshot MetricsSnapshot
	Slot     MetricsRef
	IDs      []string
	// DetailIDs selects and orders the readings in Details independently of
	// IDs. Nil shows all readings in snapshot order. An empty slice hides the
	// reading groups and keeps the round heading and available metadata.
	DetailIDs []string
	Scroll    *ui.ScrollState
	Actions   func()
	Settings  func(MetricsRef, string)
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

type metricDetailGroup struct {
	title string
	items []descriptions.DescriptionItem
}

func groupMetricDetails(metrics []Metric) []metricDetailGroup {
	var groups []metricDetailGroup
	index := make(map[string]int, len(metrics))
	for _, m := range metrics {
		detail := metricProvenance(m)
		if m.Quality != "" {
			if detail != "" {
				detail = m.Quality + " · " + detail
			} else {
				detail = m.Quality
			}
		}
		item := descriptions.DescriptionItem{ID: m.ID, Label: m.Label, Value: m.value(false), Detail: detail}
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

func metricDetails(c *ui.Context, anchor ui.Element, open *bool, o MetricsOptions, location string) {
	if c.WindowHidden() || anchor.IsDisabled() || !anchor.InView() {
		*open = false
	}
	basisOpen := ui.Local(anchor, "speed-open", func() bool { return false })
	content := func() {
		s := o.Snapshot
		title := i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})
		if s.Outcome != "" {
			title = i18n.Text(c, "metricsRoundOutcome", map[string]any{"round": s.Ref.Round, "outcome": s.Outcome})
		}
		sep := c.Theme().Border.Alpha(.55)
		ui.Column(c).FillWidth().Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(sep).Children(func() {
			ui.Text(c, title).FontSize(themepkg.FontBody).FontWeight(600)
		})
		details := s.Metrics
		if o.DetailIDs != nil {
			details = selectedMetrics(details, o.DetailIDs)
		}
		groups := groupMetricDetails(details)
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
					ui.Text(c, g.title).FontSize(11).FontWeight(500).TextColor(c.Theme().TextMuted).Padding(2, 0, 2, 0)
				}
				listLabel := title
				if g.title != "" {
					listLabel = g.title
				}
				descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: listLabel, Items: g.items, Compact: true, ValueEnd: true, LabelWidth: 104})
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
				button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
			})
		}
	}
	surface.Popover(c, anchor, open, func() {
		// The native overlay scrollbar sits inside the scroll viewport.
		gutter := max(themepkg.SpaceControl, c.Theme().ScrollbarWidth+themepkg.SpaceInline)
		ui.Column(c).FillWidth().MinWidth(0).PaddingEnd(gutter).Gap(themepkg.SpaceControl).Children(content)
	})
}

func metricsDetailButton(c *ui.Context, open *bool) ui.Element {
	c.Key("metrics-detail")
	b := button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsDetails", nil)), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).Width(52).Shrink(0).Padding(0, 6).FontSize(themepkg.FontCaption).FontWeight(400)
	if b.Hovered() || b.Pressed() || *open {
		b.TextColor(c.Theme().Text)
	} else {
		b.TextColor(c.Theme().TextMuted)
	}
	return b.OnClick(func() { *open = !*open })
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

type workingFaceTransition struct {
	ready  bool
	hidden bool
	dark   bool
	kind   workingFaceKind
	from   workingFacePalette
	target workingFacePalette
}

func workingFacePaletteFor(theme *ui.Theme, secondary ui.Color, kind workingFaceKind) workingFacePalette {
	switch kind {
	case workingFaceActive:
		return workingFacePalette{
			surface:  theme.Surface.Mix(theme.Background, .66).Mix(theme.Accent, .018),
			border:   theme.Border.Mix(theme.Background, .42).Mix(theme.Accent, .10),
			codexInk: theme.Accent.Mix(theme.Text, .65),
			sheen:    1,
		}
	case workingFaceWaiting:
		// Very faint cool tint — noticeably subtler than Working in both dark
		// and light modes — setting user-reply waiting apart from neutral
		// terminal states without demanding attention.
		return workingFacePalette{
			surface:  theme.Surface.Mix(theme.Background, .66).Mix(theme.Accent, .015),
			border:   theme.Border.Mix(theme.Background, .42).Mix(theme.Accent, .07),
			codexInk: theme.TextMuted.Mix(theme.Text, .35).Mix(theme.Accent, .25),
		}
	case workingFaceFailed:
		return workingFacePalette{
			surface:  theme.Surface.Mix(theme.Background, .68).Mix(theme.Danger, .016),
			border:   theme.Border.Mix(theme.Background, .44).Mix(theme.Danger, .15),
			codexInk: theme.Danger.Mix(secondary, .25),
		}
	case workingFaceDisconnected:
		return workingFacePalette{
			surface:  theme.Surface.Mix(theme.Background, .68).Mix(theme.Warning, .016),
			border:   theme.Border.Mix(theme.Background, .44).Mix(theme.Warning, .15),
			codexInk: theme.Warning.Mix(secondary, .25),
		}
	default:
		return workingFacePalette{
			surface:  theme.Surface.Mix(theme.Background, .72),
			border:   theme.Border.Mix(theme.Background, .55),
			codexInk: theme.TextMuted.Mix(theme.Surface, .15),
		}
	}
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
	// Docked renders the bar as a 32-DIP top shoulder tray with rounded top
	// corners and no bottom border so it seats flush above a rounded composer card.
	Docked bool
	// Trailing renders optional host utility controls inside the trailing edge
	// of the bar, sharing the same semantic surface and border transition.
	Trailing func(*ui.Context)
}

// WorkingBar keeps status prioritized on the leading edge, hides overflowing
// metric groups whole without horizontal scrolling, and anchors the fixed
// Details control at the trailing edge.
func WorkingBar(c *ui.Context, o WorkingBarOptions) ui.Element {
	barH := float32(36)
	if o.Docked {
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
	root.Children(func() {
		phase, running := o.presentation()
		wasHidden := face.hidden
		face.hidden = c.WindowHidden() || (face.ready && !root.InView())
		settling := face.hidden || wasHidden
		animate := c.WindowActive() && !o.ReduceMotion && !c.Preferences().ReduceMotion
		motion := !settling && animate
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
		theme := c.Theme()
		secondary := themepkg.Colors(theme.Dark).Secondary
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
		target := workingFacePaletteFor(theme, secondary, kind)
		anim := ui.Animation{Duration: 300 * time.Millisecond}
		var displayed workingFacePalette
		if !face.ready || face.dark != theme.Dark || !motion {
			face.ready, face.dark, face.kind = true, theme.Dark, kind
			face.from, face.target = target, target
			root.Jump("working-face-t", 1)
			displayed = target
		} else if face.kind != kind || face.target != target {
			curT := root.AnimateTo("working-face-t", 1, anim)
			cur := face.from.mix(face.target, curT)
			face.kind, face.from, face.target = kind, cur, target
			root.Jump("working-face-t", 0)
			t := root.AnimateTo("working-face-t", 1, anim)
			displayed = face.from.mix(face.target, t)
		} else {
			t := root.AnimateTo("working-face-t", 1, anim)
			displayed = face.from.mix(face.target, t)
		}
		if o.Docked {
			root.Padding(0, 10).Radius(10, 10, 0, 0).Background(displayed.surface).
				BorderWidth(1, 1, 0, 1).BorderColor(displayed.border)
		} else {
			root.Padding(0, 9).Radius(8).Background(displayed.surface).Border(1, displayed.border)
		}
		if theme.Dark && displayed.sheen > 0 {
			sheen := ui.RGBA(255, 255, 255, .045*displayed.sheen)
			root.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W > 20 {
					p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 1, W: r.W - 16, H: 1}, sheen, 0)
				}
			})
		}
		statusColor := theme.Text.Mix(secondary, .28)
		switch {
		case o.Disconnected:
			statusColor = theme.Warning.Mix(secondary, .12)
		case running:
			statusColor = theme.Text
		case o.Execution == ExecutionFailed:
			statusColor = theme.Danger.Mix(secondary, .12)
		case o.Execution == ExecutionWaiting:
			statusColor = theme.Text.Mix(secondary, .14).Mix(theme.Focus, .12)
		}
		c.Key("activity")
		active := running && o.AnimateActivity
		workingActivityInBar(c, WorkingActivityOptions{Variant: o.Activity, Active: active, ReduceMotion: o.ReduceMotion || (settling && !active), OrbPhase: phase}, displayed.codexInk, clock, wavePeriod)
		c.Key("status")
		statusMotion := animate && o.AnimateActivity && !o.Disconnected
		animateStatus := statusMotion && (active || !settling)
		transitionStatus := statusMotion && !settling
		workingStatusText(c, status, statusColor, active, thinking, animateStatus, transitionStatus, len(o.Snapshot.Metrics) > 0, clock).
			Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(status).FontSize(themepkg.FontBody).FontWeight(500).Role(ui.RoleStatus)
		if len(o.Snapshot.Metrics) == 0 {
			*open = false
			if o.Trailing != nil {
				ui.Spacer(c).MinWidth(4)
				c.Key("working-trailing")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					o.Trailing(c)
				})
			}
			return
		}
		ids := o.IDs
		if ids == nil {
			ids = []string{"elapsed", "total", "speed"}
		}
		selected := selectedMetrics(o.Snapshot.Metrics, ids)
		widths := make([]float32, len(selected))
		for i, m := range selected {
			widths[i] = measureMetricGroupWidth(c, m)
		}
		c.Key(o.Snapshot.Ref)
		minRow := float32(52)
		if len(selected) > 0 {
			// Reserve 52 DIP Details + 12 DIP gap so a collapsed 0-DIP metric slot
			// never pushes Details outside narrow hosts (e.g., 190/230 DIP).
			minRow = 64
		}
		metricsRow := ui.Row(c).Basis(minRow).Grow(1).MinWidth(minRow).Shrink(0).Gap(12).Justify(ui.End).AlignItems(ui.Center)
		fit := ui.Local(metricsRow, "metric-fit", func() metricFitState { return metricFitState{} })
		visible := 0
		if len(selected) > 0 && fit.measured {
			visible = fitMetricCount(fit.availW, widths, metricGroupGap)
		}
		fit.synced = true
		if visible > 0 {
			divider := theme.Border.Mix(theme.Background, .35)
			rtl := c.Direction() == ui.RightToLeft
			metricsRow.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 68 {
					return
				}
				x := r.X + r.W - 58
				if rtl {
					x = r.X + 57
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 1, H: 14}, divider, 0)
			})
		}
		metricsRow.Children(func() {
			if len(selected) > 0 {
				slot := ui.Row(c).Basis(0).Grow(1).MinWidth(0).Height(30).Gap(metricGroupGap).AlignItems(ui.Center).Justify(ui.End).Clip()
				svc := c.Services()
				slot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					need := fitMetricCount(r.W, widths, metricGroupGap)
					changed := !fit.measured || need != visible
					fit.availW, fit.measured = r.W, true
					if changed && fit.synced {
						fit.synced = false
						svc.Invalidate()
					}
				})
				slot.Children(func() {
					for i, m := range selected[:visible] {
						renderMetricGroup(c, m, widths[i], secondary)
					}
				})
			}
			b := metricsDetailButton(c, open)
			metricDetails(c, b, open, o.MetricsOptions, "working")
		})
		if o.Trailing != nil {
			ui.Box(c).Width(1).Height(14).Shrink(0).Background(theme.Border.Mix(theme.Background, .35)).AccessHidden(true)
			c.Key("working-trailing")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
				o.Trailing(c)
			})
		}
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
