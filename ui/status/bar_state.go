package status

import (
	"runtime"
	"slices"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
// is left unset or transparent (Color.A == 0). Its zero value is [BarToneNeutral].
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
	// Tone selects the semantic theme color family when Color is unset or
	// transparent (Color.A == 0). Defaults to [BarToneNeutral].
	Tone BarTone
	// Color optionally supplies an explicit non-transparent seed color resolved
	// through [theme.ToneFromSeed]. When Color.IsSet() and resolved A > 0, Color
	// takes precedence over Tone.
	Color s.Color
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
//
// ActiveStatus and Pinned track state reactively when read inside MyGo reactive
// scopes (memos, watches, styles) and may also be called directly in handlers
// and tests.
type BarInspection struct {
	inspection statuscore.Inspection
	rev        *ui.Signal[uint64]
}

func (insp *BarInspection) ensureRev() *ui.Signal[uint64] {
	if insp.rev == nil {
		insp.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return insp.rev
}

func (insp *BarInspection) track() {
	if insp == nil {
		return
	}
	_ = insp.ensureRev().Get()
}

func (insp *BarInspection) bump() {
	if insp == nil {
		return
	}
	r := insp.ensureRev()
	r.Set(r.Peek() + 1)
}

// ActiveStatus returns the status currently spotlighted in priority order:
// active legend hover, then active legend keyboard focus (unless suppressed by
// Escape), then pinned status. Returns an empty ID when no legend spotlight is
// active or when s is nil.
func (insp *BarInspection) ActiveStatus() BarStatusID {
	if insp == nil {
		return ""
	}
	insp.track()
	return BarStatusID(insp.inspection.Active())
}

func (insp *BarInspection) activePeek() BarStatusID {
	if insp == nil {
		return ""
	}
	return BarStatusID(insp.inspection.Active())
}

// Pinned returns the pinned status ID, or an empty ID when nothing is pinned or
// s is nil.
func (insp *BarInspection) Pinned() BarStatusID {
	if insp == nil {
		return ""
	}
	insp.track()
	return BarStatusID(insp.inspection.Pinned())
}

func (insp *BarInspection) pinnedPeek() BarStatusID {
	if insp == nil {
		return ""
	}
	return BarStatusID(insp.inspection.Pinned())
}

// SetPinned pins id for legend spotlight filtering (re-enabling focus
// spotlighting if previously dismissed by Escape), or clears the pin when id is
// empty. Calling SetPinned on a nil receiver is a no-op.
func (insp *BarInspection) SetPinned(id BarStatusID) {
	if insp == nil {
		return
	}
	prevActive := insp.inspection.Active()
	prevPinned := insp.inspection.Pinned()
	prevDism := insp.inspection.Dismissible()
	insp.inspection.SetPinned(string(id))
	if insp.inspection.Active() != prevActive || insp.inspection.Pinned() != prevPinned || insp.inspection.Dismissible() != prevDism {
		insp.bump()
	}
}

// Clear removes any pinned status spotlight without disturbing live legend
// hover or focus. Calling Clear on a nil receiver is a no-op.
func (insp *BarInspection) Clear() {
	insp.SetPinned("")
}

func (insp *BarInspection) togglePin(id BarStatusID) {
	if insp == nil {
		return
	}
	prevActive := insp.inspection.Active()
	prevPinned := insp.inspection.Pinned()
	prevDism := insp.inspection.Dismissible()
	insp.inspection.TogglePin(string(id))
	if insp.inspection.Active() != prevActive || insp.inspection.Pinned() != prevPinned || insp.inspection.Dismissible() != prevDism {
		insp.bump()
	}
}

func (insp *BarInspection) dismiss() bool {
	if insp == nil {
		return false
	}
	if insp.inspection.Dismiss() {
		insp.bump()
		return true
	}
	return false
}

func (insp *BarInspection) dismissible() bool {
	if insp == nil {
		return false
	}
	insp.track()
	return insp.inspection.Dismissible()
}

func (insp *BarInspection) dismissiblePeek() bool {
	if insp == nil {
		return false
	}
	return insp.inspection.Dismissible()
}

func (insp *BarInspection) highlight() (BarStatusID, bool) {
	if insp == nil {
		return "", false
	}
	insp.track()
	id, active := insp.inspection.Highlight()
	return BarStatusID(id), active
}

func (insp *BarInspection) reconcile(valid map[BarStatusID]int) {
	if insp == nil {
		return
	}
	prev := insp.inspection.Pinned()
	insp.inspection.Reconcile(func(id string) bool {
		_, ok := valid[BarStatusID(id)]
		return ok
	})
	if insp.inspection.Pinned() != prev {
		insp.bump()
	}
}

func (insp *BarInspection) setBarHover(owner uint64, id BarStatusID) {
	if insp != nil && insp.inspection.SetBarHover(owner, string(id)) {
		insp.bump()
	}
}

func (insp *BarInspection) setBarFocus(owner uint64, id BarStatusID) {
	if insp != nil && insp.inspection.SetBarFocus(owner, string(id)) {
		insp.bump()
	}
}

func (insp *BarInspection) setLegendHover(owner uint64, id BarStatusID) {
	if insp != nil && insp.inspection.SetLegendHover(owner, string(id)) {
		insp.bump()
	}
}

func (insp *BarInspection) setLegendFocus(owner uint64, id BarStatusID) {
	if insp != nil && insp.inspection.SetLegendFocus(owner, string(id)) {
		insp.bump()
	}
}

func (insp *BarInspection) releaseOwner(owner uint64) {
	if insp != nil && insp.inspection.ReleaseOwner(owner) {
		insp.bump()
	}
}

type barWindowEntry struct {
	rect      ui.Rect
	available bool
}

type barWindowTooltipState struct {
	preferOwner *ui.Signal[uint64]
	bars        map[uint64]barWindowEntry
}

var (
	barWinTipMu sync.Mutex
	barWinTips  = map[weak.Pointer[ui.Context]]weak.Pointer[barWindowTooltipState]{}
)

func barWindowTooltipFor(c *ui.Context) *barWindowTooltipState {
	if c == nil {
		return &barWindowTooltipState{preferOwner: ui.NewSignal[uint64](0).OwnedWrite()}
	}
	key := weak.Make(c)
	barWinTipMu.Lock()
	defer barWinTipMu.Unlock()
	if wp, ok := barWinTips[key]; ok {
		if st := wp.Value(); st != nil {
			return st
		}
		delete(barWinTips, key)
	}
	st := &barWindowTooltipState{
		preferOwner: ui.NewSignal[uint64](0).OwnedWrite(),
		bars:        make(map[uint64]barWindowEntry, 4),
	}
	wp := weak.Make(st)
	barWinTips[key] = wp
	runtime.AddCleanup(st, func(k weak.Pointer[ui.Context]) {
		barWinTipMu.Lock()
		if cur, ok := barWinTips[k]; ok && cur == wp {
			delete(barWinTips, k)
		}
		barWinTipMu.Unlock()
	}, key)
	return st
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

func (w *barWindowTooltipState) prefer() uint64 {
	if w == nil || w.preferOwner == nil {
		return 0
	}
	return w.preferOwner.Get()
}

func (w *barWindowTooltipState) preferPeek() uint64 {
	if w == nil || w.preferOwner == nil {
		return 0
	}
	return w.preferOwner.Peek()
}

func (w *barWindowTooltipState) setPrefer(owner uint64) {
	if w == nil || w.preferOwner == nil {
		return
	}
	if w.preferOwner.Peek() != owner {
		w.preferOwner.Set(owner)
	}
}

func (w *barWindowTooltipState) clearPreferIf(owner uint64) {
	if w == nil || w.preferOwner == nil || owner == 0 {
		return
	}
	if w.preferOwner.Peek() == owner {
		w.preferOwner.Set(0)
	}
}

func (w *barWindowTooltipState) removeBar(owner uint64) {
	if w == nil || owner == 0 {
		return
	}
	delete(w.bars, owner)
	w.clearPreferIf(owner)
}

// DefaultBarStatuses returns the built-in five-state vocabulary localized for
// the active window locale (or the library default outside a window):
// Operational, Degraded, Outage, Maintenance, and Unknown, with severity
// ordered Outage > Degraded > Maintenance > Unknown > Operational.
func DefaultBarStatuses() []BarStatus {
	return defaultBarStatusesIn(mount.CurrentOrNil())
}

func defaultBarStatusesIn(c *ui.Context) []BarStatus {
	loc := i18n.ResolveLocaleIn(c)
	return []BarStatus{
		{ID: BarOperational, Label: i18n.StatusBarLabelFor(loc, string(BarOperational)), Tone: BarToneSuccess, Severity: 0},
		{ID: BarDegraded, Label: i18n.StatusBarLabelFor(loc, string(BarDegraded)), Tone: BarToneWarning, Severity: 30},
		{ID: BarOutage, Label: i18n.StatusBarLabelFor(loc, string(BarOutage)), Tone: BarToneDanger, Severity: 40},
		{ID: BarMaintenance, Label: i18n.StatusBarLabelFor(loc, string(BarMaintenance)), Tone: BarToneInfo, Severity: 20},
		{ID: BarUnknown, Label: i18n.StatusBarLabelFor(loc, string(BarUnknown)), Tone: BarToneNeutral, Severity: 10},
	}
}

// ResolveBarTone resolves the contrast-verified theme [theme.Tone] for st under
// tok (falling back to the active window's scoped tokens or default Light
// tokens outside a window when tok is nil). Non-transparent explicit seed
// colors pass through [theme.ToneFromSeed] (resolving symbolic palette tokens
// against tok.Native first); unset or transparent colors map via st.Tone to
// tok.Status.*.
func ResolveBarTone(tok *theme.Tokens, st BarStatus) theme.Tone {
	tok = resolveTokens(tok)
	col := st.Color
	if col.IsSet() {
		col = paintutil.Color(tok.Native, col)
		if col.A > 0 {
			return tok.ToneFromSeed(col)
		}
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
	hasNative   bool
	native      ui.Theme
	statusMarks [5]s.Color
	custom      []BarStatus
	table       barStatusTable
}

func statusMarksKey(tok theme.Tokens) [5]s.Color {
	return [5]s.Color{
		tok.Status.Neutral.Mark,
		tok.Status.Info.Mark,
		tok.Status.Success.Mark,
		tok.Status.Warning.Mark,
		tok.Status.Danger.Mark,
	}
}

func (cache *barStatusCache) get(c *ui.Context, tok theme.Tokens, custom []BarStatus) barStatusTable {
	locale := i18n.ResolveLocaleIn(c)
	marks := statusMarksKey(tok)
	hasNative := tok.Native != nil
	var native ui.Theme
	if hasNative {
		native = *tok.Native
	}
	if cache.ready && cache.locale == locale && cache.mode == tok.Mode && cache.hc == tok.HighContrast &&
		cache.hasNative == hasNative && (!hasNative || cache.native == native) &&
		cache.statusMarks == marks && slices.Equal(cache.custom, custom) {
		return cache.table
	}
	cache.ready = true
	cache.locale = locale
	cache.mode = tok.Mode
	cache.hc = tok.HighContrast
	cache.hasNative = hasNative
	cache.native = native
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
		source = defaultBarStatusesIn(c)
	}
	loc := i18n.ResolveLocaleIn(c)
	table := barStatusTable{
		list:  make([]resolvedBarStatus, 0, len(source)),
		index: make(map[BarStatusID]int, len(source)),
		fallback: resolvedBarStatus{
			status: BarStatus{
				ID:       BarUnknown,
				Label:    i18n.TextFor(loc, "statusBarUnknown", nil),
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
			tone:   ResolveBarTone(&tok, st),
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
