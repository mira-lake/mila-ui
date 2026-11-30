package status

import (
	"slices"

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
// is left transparent (Color.A == 0). Its zero value is [BarToneNeutral].
type BarTone uint8

const (
	// BarToneNeutral is the zero-value tone and maps to tok.Status.Neutral.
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
	// ID uniquely identifies this status category. Entries with an empty or
	// duplicate ID are ignored (first entry wins).
	ID BarStatusID
	// Label is the display name shown in tooltips and legends. When empty, ID is
	// used as a fallback.
	Label string
	// Tone selects the semantic theme color family when Color is transparent
	// (Color.A == 0). Defaults to [BarToneNeutral].
	Tone BarTone
	// Color optionally supplies an explicit non-transparent seed color resolved
	// through [theme.ToneFromSeed]. When Color.A > 0, Color takes precedence
	// over Tone.
	Color ui.Color
	// Severity orders statuses for multi-service rollups (higher values indicate
	// more severe states).
	Severity int
}

// BarSegment is one ordered discrete status interval in a [Bar].
// Supply a stable non-empty ID so live updates smoothly transition the bar's
// color in place without replaying an entrance animation.
type BarSegment struct {
	// ID is a stable caller-supplied key for matching this segment across live
	// updates and tooltip tracking. Color transitions match by (ID, occurrence
	// index); tooltip leave-grace requires the same slot index and key, and for
	// empty or duplicate IDs additionally requires the full BarSegment value at
	// that slot to remain identical.
	ID string
	// Label names the time period shown in the tooltip header and accessible
	// name. When empty, a localized 1-based fallback period label is used.
	Label string
	// Status selects the category in [BarOptions.Statuses] (or
	// [DefaultBarStatuses] when omitted). Unrecognized IDs fall back to
	// [BarUnknown].
	Status BarStatusID
	// Description optionally provides supplemental period detail. The full
	// string is appended to the accessible label, while the visual floating
	// tooltip clamps display to three lines.
	Description string
}

// BarInspection coordinates bidirectional status highlighting across one or
// more [Bar] strips and [BarLegend] views. Retain one value per window or
// grouped view; passing nil to [Bar] or [BarLegend] falls back to
// component-local inspection state. All methods are nil-safe.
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

// ActiveStatus returns the status currently spotlighted in priority order:
// active legend hover, then active legend keyboard focus (unless suppressed by
// Escape), then pinned status. Returns an empty ID when no legend spotlight is
// active or when s is nil.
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

// Pinned returns the pinned status ID, or an empty ID when nothing is pinned or
// s is nil.
func (s *BarInspection) Pinned() BarStatusID {
	if s == nil || !s.hasPinned {
		return ""
	}
	return s.pinned
}

// SetPinned pins id for legend spotlight filtering (re-enabling focus
// spotlighting if previously dismissed by Escape), or clears the pin when id is
// empty. Calling SetPinned on a nil receiver is a no-op.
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

// Clear removes any pinned status spotlight without disturbing live legend
// hover or focus. Calling Clear on a nil receiver is a no-op.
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
	ownerID uint64
}

type barWindowTooltipMountKey struct {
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

func (cache *barStatusCache) get(c *ui.Context, tok theme.Tokens, custom []BarStatus) barStatusTable {
	locale := c.Locale()
	marks := statusMarksKey(tok)
	if cache.ready && cache.locale == locale && cache.mode == tok.Mode && cache.hc == tok.HighContrast &&
		cache.statusMarks == marks && slices.Equal(cache.custom, custom) {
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
