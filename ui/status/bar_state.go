package status

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarStatusID identifies one discrete status category in a [Bar] or [BarLegend].
// Built-in constants cover common service states; callers may also define custom
// identifiers alongside matching [BarStatus] entries.
type BarStatusID string

const (
	// BarOperational represents healthy, normal service operation.
	BarOperational BarStatusID = "operational"
	// BarDegraded represents elevated latency, partial capacity, or non-fatal degradation.
	BarDegraded BarStatusID = "degraded"
	// BarOutage represents a service interruption or critical failure.
	BarOutage BarStatusID = "outage"
	// BarMaintenance represents planned maintenance or intentional downtime.
	BarMaintenance BarStatusID = "maintenance"
	// BarUnknown represents missing telemetry, uncollected periods, or unrecognized states.
	BarUnknown BarStatusID = "unknown"
)

// BarTone selects the semantic theme color family for a [BarStatus] when Color
// is left transparent.
type BarTone uint8

const (
	// BarToneNeutral maps to tok.Status.Neutral.
	BarToneNeutral BarTone = iota
	// BarToneSuccess maps to tok.Status.Success.
	BarToneSuccess
	// BarToneWarning maps to tok.Status.Warning.
	BarToneWarning
	// BarToneDanger maps to tok.Status.Danger.
	BarToneDanger
	// BarToneInfo maps to tok.Status.Info.
	BarToneInfo
)

// BarStyle selects the visual silhouette of segments in a [Bar] and swatches
// in a [BarLegend].
type BarStyle uint8

const (
	// BarStyleStrip renders tall, slender capsule-rounded vertical strips.
	BarStyleStrip BarStyle = iota
	// BarStyleBlock renders shorter rounded rectangular blocks suited for
	// compact horizontal bands.
	BarStyleBlock
)

// BarStatus defines one status category's localized display label, visual tone
// or explicit seed color, and severity rank for multi-service rollups.
type BarStatus struct {
	ID       BarStatusID
	Label    string
	Tone     BarTone
	Color    ui.Color
	Severity int
}

// BarSegment is one ordered discrete status interval in a [Bar].
// Supply a stable non-empty ID so live updates smoothly transition the bar's
// color in place without replaying an entrance animation.
type BarSegment struct {
	ID          string
	Label       string
	Status      BarStatusID
	Description string
}

// BarInspection coordinates bidirectional status highlighting across one or
// more [Bar] strips and [BarLegend] views. Retain one value per window or
// grouped view; passing nil to [Bar] uses component-local inspection state.
//
// Hovering or focusing a legend item temporarily spotlights matching segments
// across connected bars; clicking a legend item pins that spotlight until
// clicked again or cleared with Escape. Hovering or focusing a segment inside
// a connected [Bar] softly illuminates its status in the legend.
type BarInspection struct {
	pinned           BarStatusID
	hasPinned        bool
	legendHover      BarStatusID
	legendHoverOwner uint64
	legendFocus      BarStatusID
	legendFocusOwner uint64
	barHover         BarStatusID
	barHoverOwner    uint64
	barFocus         BarStatusID
	barFocusOwner    uint64
	suppressFocus    bool
	lastLegendFocus  BarStatusID
	hasLastFocus     bool
}

// ActiveStatus returns the status currently spotlighted by legend hover,
// keyboard focus, or pinning, or an empty ID when no legend spotlight is active.
func (s *BarInspection) ActiveStatus() BarStatusID {
	if s == nil {
		return ""
	}
	if s.legendHover != "" {
		return s.legendHover
	}
	if s.legendFocus != "" && !s.suppressFocus {
		return s.legendFocus
	}
	if s.hasPinned {
		return s.pinned
	}
	return ""
}

// Pinned returns the pinned status ID, or an empty ID when nothing is pinned.
func (s *BarInspection) Pinned() BarStatusID {
	if s == nil || !s.hasPinned {
		return ""
	}
	return s.pinned
}

// SetPinned pins id for legend spotlight filtering, or clears the pin when id
// is empty.
func (s *BarInspection) SetPinned(id BarStatusID) {
	if s == nil {
		return
	}
	if id == "" {
		s.hasPinned = false
		s.pinned = ""
		return
	}
	s.pinned = id
	s.hasPinned = true
	s.suppressFocus = false
}

// Clear removes any pinned status spotlight.
func (s *BarInspection) Clear() {
	if s == nil {
		return
	}
	s.hasPinned = false
	s.pinned = ""
}

func (s *BarInspection) togglePin(id BarStatusID) {
	if s == nil || id == "" {
		return
	}
	s.suppressFocus = false
	if s.hasPinned && s.pinned == id {
		s.hasPinned = false
		s.pinned = ""
		return
	}
	s.pinned = id
	s.hasPinned = true
}

func (s *BarInspection) hasDismissibleLegendState() bool {
	if s == nil {
		return false
	}
	return s.hasPinned || (s.legendFocus != "" && !s.suppressFocus)
}

func (s *BarInspection) clearOnEscape() bool {
	if s == nil {
		return false
	}
	changed := s.hasPinned || (s.legendFocus != "" && !s.suppressFocus)
	s.hasPinned = false
	s.pinned = ""
	if s.legendFocus != "" {
		s.suppressFocus = true
	}
	return changed
}

func (s *BarInspection) reconcile(valid map[BarStatusID]int) {
	if s == nil {
		return
	}
	if s.hasPinned {
		if _, ok := valid[s.pinned]; !ok {
			s.hasPinned = false
			s.pinned = ""
		}
	}
}

func (s *BarInspection) barActive() BarStatusID {
	if s == nil {
		return ""
	}
	if s.barHover != "" {
		return s.barHover
	}
	return s.barFocus
}

func (s *BarInspection) legendHighlight() (id BarStatusID, filterActive bool) {
	if s == nil {
		return "", false
	}
	if active := s.ActiveStatus(); active != "" {
		return active, true
	}
	return s.barActive(), false
}

func (s *BarInspection) setBarHover(c *ui.Context, owner uint64, id BarStatusID) {
	if s == nil {
		return
	}
	if id != "" {
		if s.barHover != id || s.barHoverOwner != owner {
			s.barHover = id
			s.barHoverOwner = owner
			c.Invalidate()
		}
		return
	}
	if s.barHoverOwner == owner {
		if s.barHover != "" {
			s.barHover = ""
			c.Invalidate()
		}
		s.barHoverOwner = 0
	}
}

func (s *BarInspection) setBarFocus(c *ui.Context, owner uint64, id BarStatusID) {
	if s == nil {
		return
	}
	if id != "" {
		if s.barFocus != id || s.barFocusOwner != owner {
			s.barFocus = id
			s.barFocusOwner = owner
			c.Invalidate()
		}
		return
	}
	if s.barFocusOwner == owner {
		if s.barFocus != "" {
			s.barFocus = ""
			c.Invalidate()
		}
		s.barFocusOwner = 0
	}
}

func (s *BarInspection) setLegendHover(c *ui.Context, owner uint64, id BarStatusID) {
	if s == nil {
		return
	}
	if id != "" {
		if s.legendHover != id || s.legendHoverOwner != owner {
			s.legendHover = id
			s.legendHoverOwner = owner
			c.Invalidate()
		}
		return
	}
	if s.legendHoverOwner == owner {
		if s.legendHover != "" {
			s.legendHover = ""
			c.Invalidate()
		}
		s.legendHoverOwner = 0
	}
}

func (s *BarInspection) setLegendFocus(c *ui.Context, owner uint64, id BarStatusID) {
	if s == nil {
		return
	}
	if id != "" {
		if !s.hasLastFocus || s.lastLegendFocus != id {
			s.suppressFocus = false
		}
		s.lastLegendFocus = id
		s.hasLastFocus = true
		if s.legendFocus != id || s.legendFocusOwner != owner {
			s.legendFocus = id
			s.legendFocusOwner = owner
			c.Invalidate()
		}
		return
	}
	if s.legendFocusOwner == owner {
		if s.legendFocus != "" {
			s.legendFocus = ""
			c.Invalidate()
		}
		s.legendFocusOwner = 0
		s.hasLastFocus = false
		s.suppressFocus = false
	}
}

func (s *BarInspection) releaseOwner(owner uint64) bool {
	if s == nil || owner == 0 {
		return false
	}
	changed := false
	if s.barHoverOwner == owner {
		if s.barHover != "" {
			changed = true
		}
		s.barHover = ""
		s.barHoverOwner = 0
	}
	if s.barFocusOwner == owner {
		if s.barFocus != "" {
			changed = true
		}
		s.barFocus = ""
		s.barFocusOwner = 0
	}
	if s.legendHoverOwner == owner {
		if s.legendHover != "" {
			changed = true
		}
		s.legendHover = ""
		s.legendHoverOwner = 0
	}
	if s.legendFocusOwner == owner {
		if s.legendFocus != "" {
			changed = true
		}
		s.legendFocus = ""
		s.legendFocusOwner = 0
		s.hasLastFocus = false
		s.suppressFocus = false
	}
	return changed
}

type barWindowEntry struct {
	rect      ui.Rect
	available bool
}

type barWindowTooltipKey struct{}

type barWindowTooltipState struct {
	preferOwner uint64
	bars        map[uint64]barWindowEntry
}

func (w *barWindowTooltipState) setBar(owner uint64, rect ui.Rect, available bool) {
	if w == nil || owner == 0 {
		return
	}
	if w.bars == nil {
		w.bars = make(map[uint64]barWindowEntry, 4)
	}
	w.bars[owner] = barWindowEntry{rect: rect, available: available}
}

func (w *barWindowTooltipState) barAt(wx, wy float32, exclude uint64) uint64 {
	if w == nil || len(w.bars) == 0 {
		return 0
	}
	for id, entry := range w.bars {
		if id == exclude || !entry.available || entry.rect.W <= 0 || entry.rect.H <= 0 {
			continue
		}
		if wx >= entry.rect.X && wx <= entry.rect.X+entry.rect.W &&
			wy >= entry.rect.Y && wy <= entry.rect.Y+entry.rect.H {
			return id
		}
	}
	return 0
}

func (w *barWindowTooltipState) removeBar(owner uint64) bool {
	if w == nil || owner == 0 {
		return false
	}
	delete(w.bars, owner)
	if w.preferOwner == owner {
		w.preferOwner = 0
		return true
	}
	return false
}

type barInspectionMountKey struct {
	insp    *BarInspection
	winTip  *barWindowTooltipState
	ownerID uint64
}

// DefaultBarStatuses returns the built-in five-state vocabulary localized for
// the active window locale: Operational, Degraded, Outage, Maintenance, and
// Unknown, with severity ordered Outage > Degraded > Maintenance > Unknown > Operational.
func DefaultBarStatuses(c *ui.Context) []BarStatus {
	return []BarStatus{
		{ID: BarOperational, Label: i18n.Text(c, "statusBarOperational", nil), Tone: BarToneSuccess, Severity: 0},
		{ID: BarDegraded, Label: i18n.Text(c, "statusBarDegraded", nil), Tone: BarToneWarning, Severity: 30},
		{ID: BarOutage, Label: i18n.Text(c, "statusBarOutage", nil), Tone: BarToneDanger, Severity: 40},
		{ID: BarMaintenance, Label: i18n.Text(c, "statusBarMaintenance", nil), Tone: BarToneInfo, Severity: 20},
		{ID: BarUnknown, Label: i18n.Text(c, "statusBarUnknown", nil), Tone: BarToneNeutral, Severity: 10},
	}
}

// ResolveBarTone resolves the contrast-verified theme [theme.Tone] for st under
// tok. Non-transparent explicit seed colors pass through [theme.ToneFromSeed];
// transparent colors map via st.Tone to tok.Status.*.
func ResolveBarTone(tok theme.Tokens, st BarStatus) theme.Tone {
	if st.Color.A > 0 {
		return theme.ToneFromSeed(st.Color, tok.Mode, tok.HighContrast)
	}
	switch st.Tone {
	case BarToneSuccess:
		return tok.Status.Success
	case BarToneWarning:
		return tok.Status.Warning
	case BarToneDanger:
		return tok.Status.Danger
	case BarToneInfo:
		return tok.Status.Info
	default:
		return tok.Status.Neutral
	}
}

// CountBarSegments counts segments per status ID using statuses (or built-in
// defaults when statuses is empty). Segments whose status is absent from the
// dictionary are counted under [BarUnknown].
func CountBarSegments(segments []BarSegment, statuses []BarStatus) map[BarStatusID]int {
	counts := make(map[BarStatusID]int, max(len(statuses), 5))
	valid := make(map[BarStatusID]struct{}, max(len(statuses), 5))
	if len(statuses) == 0 {
		valid[BarOperational] = struct{}{}
		valid[BarDegraded] = struct{}{}
		valid[BarOutage] = struct{}{}
		valid[BarMaintenance] = struct{}{}
		valid[BarUnknown] = struct{}{}
	} else {
		for _, st := range statuses {
			if st.ID != "" {
				valid[st.ID] = struct{}{}
			}
		}
	}
	for _, seg := range segments {
		if _, ok := valid[seg.Status]; ok {
			counts[seg.Status]++
		} else {
			counts[BarUnknown]++
		}
	}
	return counts
}

type resolvedBarStatus struct {
	status BarStatus
	tone   theme.Tone
}

type barStatusTable struct {
	list     []resolvedBarStatus
	index    map[BarStatusID]int
	fallback resolvedBarStatus
}

type barStatusCache struct {
	ready       bool
	locale      string
	mode        theme.AppearanceMode
	hc          bool
	statusMarks [5]ui.Color
	custom      []BarStatus
	table       barStatusTable
}

func statusMarksKey(tok theme.Tokens) [5]ui.Color {
	return [5]ui.Color{
		tok.Status.Neutral.Mark,
		tok.Status.Info.Mark,
		tok.Status.Success.Mark,
		tok.Status.Warning.Mark,
		tok.Status.Danger.Mark,
	}
}

func equalBarStatuses(a, b []BarStatus) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (cache *barStatusCache) get(c *ui.Context, tok theme.Tokens, custom []BarStatus) barStatusTable {
	locale := c.Locale()
	marks := statusMarksKey(tok)
	if cache.ready && cache.locale == locale && cache.mode == tok.Mode && cache.hc == tok.HighContrast &&
		cache.statusMarks == marks && equalBarStatuses(cache.custom, custom) {
		return cache.table
	}
	cache.ready = true
	cache.locale = locale
	cache.mode = tok.Mode
	cache.hc = tok.HighContrast
	cache.statusMarks = marks
	if len(custom) == 0 {
		cache.custom = cache.custom[:0]
	} else {
		cache.custom = append(cache.custom[:0], custom...)
	}
	cache.table = resolveBarStatusTable(c, tok, custom)
	return cache.table
}

func resolveBarStatusTable(c *ui.Context, tok theme.Tokens, custom []BarStatus) barStatusTable {
	source := custom
	if len(source) == 0 {
		source = DefaultBarStatuses(c)
	}
	table := barStatusTable{
		list:  make([]resolvedBarStatus, 0, len(source)),
		index: make(map[BarStatusID]int, len(source)),
		fallback: resolvedBarStatus{
			status: BarStatus{
				ID:       BarUnknown,
				Label:    i18n.Text(c, "statusBarUnknown", nil),
				Tone:     BarToneNeutral,
				Severity: 10,
			},
			tone: tok.Status.Neutral,
		},
	}
	for _, st := range source {
		if st.ID == "" {
			continue
		}
		if _, dup := table.index[st.ID]; dup {
			continue
		}
		if st.Label == "" {
			st.Label = string(st.ID)
		}
		resolved := resolvedBarStatus{
			status: st,
			tone:   ResolveBarTone(tok, st),
		}
		table.index[st.ID] = len(table.list)
		table.list = append(table.list, resolved)
		if st.ID == BarUnknown {
			table.fallback = resolved
		}
	}
	return table
}

func (t barStatusTable) lookup(id BarStatusID) resolvedBarStatus {
	if idx, ok := t.index[id]; ok {
		return t.list[idx]
	}
	return t.fallback
}

type barSegmentKey struct {
	id         string
	occurrence int
}

type barColorMotion struct {
	initialized bool
	keys        []barSegmentKey
	from        []ui.Color
	to          []ui.Color
	started     time.Time
}

func (m *barColorMotion) progress(now time.Time, reduced bool) float32 {
	if reduced || !m.initialized || m.started.IsZero() {
		return 1
	}
	elapsed := now.Sub(m.started)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= theme.DurationNormal {
		return 1
	}
	return ui.EaseOut(float32(elapsed) / float32(theme.DurationNormal))
}

func (m *barColorMotion) adopt(segments []BarSegment, targets []ui.Color, now time.Time, reduced bool) {
	n := len(segments)
	if n == 0 {
		m.keys = m.keys[:0]
		m.from = m.from[:0]
		m.to = m.to[:0]
		m.initialized = false
		m.started = time.Time{}
		return
	}

	// Fast unchanged path: zero allocations when segment count, keys, and
	// target colors match the committed slice.
	if m.initialized && len(m.keys) == n && len(m.to) == n {
		same := true
		for i, seg := range segments {
			if m.keys[i].id != seg.ID || m.to[i] != targets[i] {
				same = false
				break
			}
		}
		if same {
			if reduced {
				copy(m.from, m.to)
				m.started = now.Add(-theme.DurationNormal)
			}
			return
		}
	}

	if !m.initialized || reduced {
		m.keys = fillSegmentKeys(m.keys[:0], segments)
		m.from = append(m.from[:0], targets...)
		m.to = append(m.to[:0], targets...)
		m.initialized = true
		m.started = now.Add(-theme.DurationNormal)
		return
	}

	prevProgress := m.progress(now, false)
	prevByKey := make(map[barSegmentKey]ui.Color, len(m.keys))
	for i, k := range m.keys {
		prevByKey[k] = m.from[i].Mix(m.to[i], prevProgress)
	}

	newKeys := fillSegmentKeys(make([]barSegmentKey, 0, n), segments)
	newFrom := make([]ui.Color, n)
	newTo := make([]ui.Color, n)
	changed := false
	for i, k := range newKeys {
		target := targets[i]
		newTo[i] = target
		if old, ok := prevByKey[k]; ok {
			newFrom[i] = old
			if old != target {
				changed = true
			}
		} else {
			newFrom[i] = target
		}
	}

	m.keys = newKeys
	m.from = newFrom
	m.to = newTo
	if changed {
		m.started = now
	} else {
		m.started = now.Add(-theme.DurationNormal)
	}
}

func fillSegmentKeys(dst []barSegmentKey, segments []BarSegment) []barSegmentKey {
	seen := make(map[string]int, len(segments))
	for _, seg := range segments {
		occ := seen[seg.ID]
		seen[seg.ID] = occ + 1
		dst = append(dst, barSegmentKey{id: seg.ID, occurrence: occ})
	}
	return dst
}

func (m *barColorMotion) colorAt(i int, p float32) ui.Color {
	if i < 0 || i >= len(m.to) {
		return ui.Color{}
	}
	if p >= 1 || i >= len(m.from) {
		return m.to[i]
	}
	return m.from[i].Mix(m.to[i], p)
}

type barFilterMotion struct {
	active       bool
	lastFilterID BarStatusID
	from         float32
	to           float32
	started      time.Time
}

func (f *barFilterMotion) set(filterID BarStatusID, now time.Time, reduced bool) float32 {
	active := filterID != ""
	if active {
		f.lastFilterID = filterID
	}
	target := float32(0)
	if active {
		target = 1
	}
	if reduced {
		f.active = active
		f.from = target
		f.to = target
		f.started = now.Add(-theme.DurationFast)
		if !active {
			f.lastFilterID = ""
		}
		return target
	}
	if f.active != active {
		cur := f.value(now, false)
		f.active = active
		f.from = cur
		f.to = target
		f.started = now
	}
	val := f.value(now, false)
	if !active && val <= 0 {
		f.lastFilterID = ""
	}
	return val
}

func (f *barFilterMotion) value(now time.Time, reduced bool) float32 {
	if reduced || f.started.IsZero() {
		return f.to
	}
	elapsed := now.Sub(f.started)
	if elapsed <= 0 {
		return f.from
	}
	if elapsed >= theme.DurationFast {
		return f.to
	}
	t := ui.EaseOut(float32(elapsed) / float32(theme.DurationFast))
	return f.from + (f.to-f.from)*t
}

type barGeometry struct {
	x, y, w, h   float32
	originX      float32
	barY, barH   float32
	barW, gap    float32
	step, radius float32
	minPaintW    float32
	count        int
	rtl          bool
}

func computeBarGeometry(r ui.Rect, scale float32, count int, visualH float32, rtl bool) barGeometry {
	if count <= 0 || r.W <= 0 || r.H <= 0 {
		return barGeometry{}
	}
	if scale <= 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		scale = 1
	}
	left := float32(math.Ceil(float64(r.X * scale)))
	right := float32(math.Floor(float64((r.X + r.W) * scale)))
	totalPx := right - left
	if totalPx <= 0 {
		return barGeometry{}
	}

	totalW := totalPx / scale
	minPaintW := 1 / scale
	gapPx := computeBarGapPx(totalPx, scale, count)

	var barW, gap, step float32
	if totalPx < float32(count) {
		// Ultra-dense strip (more segments than device pixels): preserve logical
		// pitch across the full plot width so every segment stays hit-testable
		// and painted rects remain strictly clamped inside [x, x+w].
		gap = 0
		step = totalW / float32(count)
		barW = step
	} else {
		totalGaps := float32(max(0, count-1)) * gapPx
		barWPx := (totalPx - totalGaps) / float32(count)
		barW = barWPx / scale
		gap = gapPx / scale
		step = barW + gap
	}

	effH := min(visualH, r.H)
	barY := r.Y + (r.H-effH)/2
	paintW := max(barW, minPaintW)
	var radius float32
	if totalPx >= float32(count) {
		radius = min(theme.RadiusMicro, min(paintW/2, effH/2))
	}
	return barGeometry{
		x:         left / scale,
		y:         r.Y,
		w:         totalW,
		h:         r.H,
		originX:   left/scale - r.X,
		barY:      barY,
		barH:      effH,
		barW:      barW,
		gap:       gap,
		step:      step,
		radius:    radius,
		minPaintW: minPaintW,
		count:     count,
		rtl:       rtl,
	}
}

func computeBarGapPx(totalPx, scale float32, count int) float32 {
	if count <= 1 {
		return 0
	}
	gapPx := float32(math.Round(float64(theme.SpaceHairline * scale)))
	if gapPx < 1 {
		gapPx = 1
	}
	if totalPx < float32(count)*2+float32(count-1)*gapPx {
		gapPx = 1
	}
	if totalPx < float32(count)+float32(count-1)*gapPx {
		gapPx = 0
	}
	return gapPx
}

func (g barGeometry) visualSlot(i int) int {
	if g.rtl {
		return g.count - 1 - i
	}
	return i
}

func (g barGeometry) rect(i int) ui.Rect {
	if g.count <= 0 || i < 0 || i >= g.count {
		return ui.Rect{}
	}
	slot := g.visualSlot(i)
	x := g.x + float32(slot)*g.step
	w := max(g.barW, g.minPaintW)
	rightEdge := g.x + g.w
	if x+w > rightEdge {
		x = max(g.x, rightEdge-w)
		w = min(w, rightEdge-x)
	}
	return ui.Rect{
		X: x,
		Y: g.barY,
		W: w,
		H: g.barH,
	}
}

func (g barGeometry) centerX(i int) float32 {
	if g.count <= 0 || i < 0 || i >= g.count {
		return 0
	}
	slot := g.visualSlot(i)
	cx := g.originX + float32(slot)*g.step + g.barW/2
	return max(g.originX, min(g.originX+g.w, cx))
}

// at maps a plot-local pointer position to the nearest segment index.
// Gaps between bars snap to the closer neighbor so horizontal sweeps stay
// continuous without flickering.
func (g barGeometry) at(localX, localY float32) int {
	if g.count <= 0 || g.step <= 0 || localY < 0 || localY > g.h {
		return -1
	}
	relX := localX - g.originX
	if relX < 0 || relX > g.w {
		return -1
	}
	slot := int((relX + g.gap/2) / g.step)
	slot = max(0, min(g.count-1, slot))
	return g.visualSlot(slot)
}

func sanitizeBarHeight(height float32, compact bool, style BarStyle) float32 {
	if math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) || height <= 0 {
		if style == BarStyleBlock {
			if compact {
				return 10
			}
			return 13
		}
		if compact {
			return 16
		}
		return 20
	}
	return max(float32(8), min(float32(64), height))
}
