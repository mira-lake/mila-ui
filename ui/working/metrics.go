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
	"strings"
	"time"
)

const (
	metricGroupGap          float32 = 16
	compactDetailButtonSize float32 = 24
	metricsReadingGap       float32 = 12
)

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
	if *open && (c.WindowHidden() || anchor.IsDisabled() || !anchor.InView()) {
		*open = false
	}
	basisOpen := ui.Local(anchor, "speed-open", func() bool { return false })
	content := func() {
		s := o.Snapshot
		title := i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})
		if s.Outcome != "" {
			title = i18n.Text(c, "metricsRoundOutcome", map[string]any{"round": s.Ref.Round, "outcome": s.Outcome})
		}
		sep := themepkg.TokensFor(c.Theme()).Border.Hairline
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

type workingBarFitState struct {
	barW           float32
	trailingW      float32
	compact        bool
	wantFullDetail bool
	statusKey      string
	statusLang     string
	statusFont     string
	statusActive   bool
	statusW        float32
	detailKey      string
	detailLang     string
	detailFont     string
	detailW        float32
}

func (f *workingBarFitState) measure(c *ui.Context, status string, active bool, detailLabel string) {
	lang := c.Locale()
	font := c.Theme().Font
	if f.statusKey != status || f.statusLang != lang || f.statusFont != font || f.statusActive != active || f.statusW == 0 {
		w, _ := c.MeasureText(0, ui.Span{Text: status, Size: themepkg.FontBody, Weight: 500})
		measured := float32(math.Ceil(float64(w))) + 2
		if active && status != "" && !strings.HasSuffix(status, "...") && !strings.HasSuffix(status, "…") {
			// Reserve space for the animated trailing dots alongside the active word.
			dw, _ := c.MeasureText(0, ui.Span{Text: "...", Size: themepkg.FontBody, Weight: 500})
			measured += float32(math.Ceil(float64(dw))) + 3
		}
		f.statusKey, f.statusLang, f.statusFont, f.statusActive, f.statusW = status, lang, font, active, measured
	}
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
	return leadingFixed+f.statusW+7+f.detailW+trailing > inner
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
	mode   themepkg.AppearanceMode
	kind   workingFaceKind
	from   workingFacePalette
	target workingFacePalette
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
		var displayed workingFacePalette
		if o.Minimal {
			// Minimal CLI strip has no background surface or border to crossfade.
			face.ready, face.mode, face.kind = true, tok.Mode, kind
			face.from, face.target = target, target
			displayed = target
			padX := float32(6)
			if o.Docked {
				padX = 4
			}
			root.Padding(0, padX)
		} else {
			anim := ui.Animation{Duration: 300 * time.Millisecond}
			if !face.ready || face.mode != tok.Mode || !motion {
				face.ready, face.mode, face.kind = true, tok.Mode, kind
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
				root.Padding(0, 10).Radius(themepkg.RadiusCard, themepkg.RadiusCard, 0, 0).Background(displayed.surface).
					BorderWidth(1, 1, 0, 1).BorderColor(displayed.border)
			} else {
				root.Padding(0, 9).Radius(themepkg.RadiusCard).Background(displayed.surface).Border(1, displayed.border)
			}
			if tok.Mode == themepkg.AppearanceDark && displayed.sheen > 0 {
				sheen := tok.Border.Hairline.Alpha(displayed.sheen)
				root.Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W > 20 {
						p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 1, W: r.W - 16, H: 1}, sheen, 0)
					}
				})
			}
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
		fit.measure(c, status, active, i18n.Text(c, "metricsDetails", nil))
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

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Caller keys each instance by original ref and retains its snapshot.
// Summary truncates without wrapping/scrolling; actions and detail stay fixed.
func RoundMetrics(c *ui.Context, o MetricsOptions) ui.Element {
	if !o.Snapshot.Terminal || o.Slot != o.Snapshot.Ref {
		return ui.Element{}
	}
	key := struct {
		Kind string
		Ref  MetricsRef
	}{"round", o.Snapshot.Ref}
	root := ui.Row(c.Key(key)).Height(36).FillWidth().MinWidth(0).Gap(themepkg.SpaceInline).AlignItems(ui.Center)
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
		b := metricsDetailButton(c, open, false, 0, false)
		metricDetails(c, b, open, o, "round")
	})
}
