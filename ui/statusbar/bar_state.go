package statusbar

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

// StatusID identifies one discrete status category in a [Bar] or [Legend].
// Built-in constants cover common service states; callers may also define custom
// identifiers alongside matching [Status] entries.
type StatusID string

const (
	// Operational represents healthy, normal service operation.
	Operational StatusID = "operational"
	// Degraded represents elevated latency, partial capacity, or non-fatal degradation.
	Degraded StatusID = "degraded"
	// Outage represents a service interruption or critical failure.
	Outage StatusID = "outage"
	// Maintenance represents planned maintenance or intentional downtime.
	Maintenance StatusID = "maintenance"
	// Unknown represents missing telemetry, uncollected periods, or unrecognized states.
	Unknown StatusID = "unknown"
)

// Tone selects the semantic theme color family for a [Status] when Color
// is left unset or transparent (Color.A == 0). Its zero value is [ToneNeutral].
type Tone uint8

const (
	// ToneNeutral is the zero-value tone and maps to tok.Status.Neutral.
	ToneNeutral Tone = iota
	// ToneSuccess maps to tok.Status.Success.
	ToneSuccess
	// ToneWarning maps to tok.Status.Warning.
	ToneWarning
	// ToneDanger maps to tok.Status.Danger.
	ToneDanger
	// ToneInfo maps to tok.Status.Info.
	ToneInfo
)

// Style selects the visual silhouette of segments in a [Bar] and swatches
// in a [Legend].
type Style uint8

const (
	// StyleStrip renders tall, slender capsule-rounded vertical strips.
	StyleStrip Style = iota
	// StyleBlock renders shorter rounded rectangular blocks suited for
	// compact horizontal bands.
	StyleBlock
)

// Status defines one status category's localized display label, visual tone
// or explicit seed color, and severity rank for multi-service rollups.
type Status struct {
	// ID uniquely identifies this status category. Entries with an empty or
	// duplicate ID are ignored (first entry wins).
	ID StatusID
	// Label is the display name shown in tooltips and legends. When empty, ID is
	// used as a fallback.
	Label string
	// Tone selects the semantic theme color family when Color is unset or
	// transparent (Color.A == 0). Defaults to [ToneNeutral].
	Tone Tone
	// Color optionally supplies an explicit non-transparent seed color resolved
	// through [theme.ToneFromSeed]. When Color.IsSet() and resolved A > 0, Color
	// takes precedence over Tone.
	Color s.Color
	// Severity orders statuses for multi-service rollups (higher values indicate
	// more severe states).
	Severity int
}

// Segment is one ordered discrete status interval in a [Bar].
// Supply a stable non-empty ID so live updates smoothly transition the bar's
// color in place without replaying an entrance animation.
type Segment struct {
	// ID is a stable caller-supplied key for matching this segment across live
	// updates and tooltip tracking. Color transitions match by (ID, occurrence
	// index); tooltip leave-grace requires the same slot index and key, and for
	// empty or duplicate IDs additionally requires the full Segment value at
	// that slot to remain identical.
	ID string
	// Label names the time period shown in the tooltip header and accessible
	// name. When empty, a localized 1-based fallback period label is used.
	Label string
	// Status selects the category in [Options.Statuses] (or
	// [DefaultStatuses] when omitted). Unrecognized IDs fall back to
	// [Unknown].
	Status StatusID
	// Description optionally provides supplemental period detail. The full
	// string is appended to the accessible label, while the visual floating
	// tooltip clamps display to three lines.
	Description string
}

// Inspection coordinates bidirectional status highlighting across one or
// more [Bar] strips and [Legend] views. Retain one value per window or
// grouped view; passing nil to [Bar] or [Legend] falls back to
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
type Inspection struct {
	inspection   statuscore.Inspection
	rev          *ui.Signal[uint64]
	highlightRev *ui.Signal[uint64]
	pinOwner     uint64
}

func (insp *Inspection) ensureRev() *ui.Signal[uint64] {
	if insp.rev == nil {
		insp.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return insp.rev
}

func (insp *Inspection) track() {
	if insp == nil {
		return
	}
	_ = insp.ensureRev().Get()
}

func (insp *Inspection) bump() {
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
func (insp *Inspection) ActiveStatus() StatusID {
	if insp == nil {
		return ""
	}
	insp.track()
	return StatusID(insp.inspection.Active())
}

func (insp *Inspection) activePeek() StatusID {
	if insp == nil {
		return ""
	}
	return StatusID(insp.inspection.Active())
}

// Pinned returns the pinned status ID, or an empty ID when nothing is pinned or
// s is nil.
func (insp *Inspection) Pinned() StatusID {
	if insp == nil {
		return ""
	}
	insp.track()
	return StatusID(insp.inspection.Pinned())
}

func (insp *Inspection) pinnedPeek() StatusID {
	if insp == nil {
		return ""
	}
	return StatusID(insp.inspection.Pinned())
}

// SetPinned pins id for legend spotlight filtering (re-enabling focus
// spotlighting if previously dismissed by Escape), or clears the pin when id is
// empty. Calling SetPinned on a nil receiver is a no-op.
func (insp *Inspection) SetPinned(id StatusID) {
	if insp == nil {
		return
	}
	prevActive := insp.inspection.Active()
	prevPinned := insp.inspection.Pinned()
	prevDism := insp.inspection.Dismissible()
	insp.pinOwner = 0
	insp.inspection.SetPinned(string(id))
	if insp.inspection.Active() != prevActive || insp.inspection.Pinned() != prevPinned || insp.inspection.Dismissible() != prevDism {
		insp.bump()
	}
}

// Clear removes any pinned status spotlight without disturbing live legend
// hover or focus. Calling Clear on a nil receiver is a no-op.
func (insp *Inspection) Clear() {
	insp.SetPinned("")
}

func (insp *Inspection) togglePin(owner uint64, id StatusID) {
	if insp == nil {
		return
	}
	prevActive := insp.inspection.Active()
	prevPinned := insp.inspection.Pinned()
	prevDism := insp.inspection.Dismissible()
	insp.pinOwner = owner
	insp.inspection.TogglePin(string(id))
	if insp.inspection.Active() != prevActive || insp.inspection.Pinned() != prevPinned || insp.inspection.Dismissible() != prevDism {
		insp.bump()
	}
}

func (insp *Inspection) dismiss() bool {
	if insp == nil {
		return false
	}
	if insp.inspection.Dismiss() {
		insp.bump()
		return true
	}
	return false
}

func (insp *Inspection) dismissiblePeek() bool {
	if insp == nil {
		return false
	}
	return insp.inspection.Dismissible()
}

func (insp *Inspection) highlight() (StatusID, bool) {
	if insp == nil {
		return "", false
	}
	insp.track()
	if insp.highlightRev == nil {
		insp.highlightRev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	_ = insp.highlightRev.Get()
	id, active := insp.inspection.Highlight()
	return StatusID(id), active
}

func (insp *Inspection) reconcile(owner uint64, valid map[StatusID]int, group barLegendGroup) {
	if insp == nil || (insp.pinOwner != 0 && insp.pinOwner != owner) {
		return
	}
	prev := insp.inspection.Pinned()
	insp.inspection.Reconcile(func(id string) bool {
		if _, ok := valid[StatusID(id)]; ok {
			return true
		}
		// A programmatic pin can belong to any legend in the group.
		if insp.pinOwner == 0 {
			for _, reader := range group {
				table := reader.Peek()
				if table == nil {
					// A suspended legend has not supplied its dictionary yet.
					return true
				}
				if _, ok := table.index[StatusID(id)]; ok {
					return true
				}
			}
		}
		return false
	})
	if insp.inspection.Pinned() != prev {
		insp.bump()
	}
}

func (insp *Inspection) bumpHighlight() {
	if insp.highlightRev != nil {
		insp.highlightRev.Set(insp.highlightRev.Peek() + 1)
	}
}

func (insp *Inspection) setBarHover(owner uint64, id StatusID) {
	if insp != nil && insp.inspection.SetBarHover(owner, string(id)) {
		insp.bumpHighlight()
	}
}

func (insp *Inspection) setBarFocus(owner uint64, id StatusID) {
	if insp != nil && insp.inspection.SetBarFocus(owner, string(id)) {
		insp.bumpHighlight()
	}
}

func (insp *Inspection) setLegendHover(owner uint64, id StatusID) {
	if insp != nil && insp.inspection.SetLegendHover(owner, string(id)) {
		insp.bump()
	}
}

func (insp *Inspection) setLegendFocus(owner uint64, id StatusID) {
	if insp != nil && insp.inspection.SetLegendFocus(owner, string(id)) {
		insp.bump()
	}
}

func (insp *Inspection) releaseOwner(owner uint64) {
	if insp == nil {
		return
	}
	if insp.pinOwner == owner {
		// Keep the pin until the next legend validates its dictionary.
		insp.pinOwner = 0
	}
	if insp.inspection.ReleaseOwner(owner) {
		insp.bump()
	}
}

type barLegendGroup map[ui.Element]ui.Reader[*barStatusTable]

// Wait for siblings to finish mounting or leaving. An empty group
// retains its pin until a new legend supplies a dictionary.
func (group barLegendGroup) reconcileLater(c *ui.Context, insp *Inspection) {
	if insp.pinOwner != 0 || insp.pinnedPeek() == "" {
		return
	}
	c.Post(func() {
		if len(group) > 0 {
			insp.reconcile(0, nil, group)
		}
	})
}

type barWindowTooltipState struct {
	preferOwner *ui.Signal[uint64]
	legends     map[*Inspection]barLegendGroup
	legendRev   *ui.Signal[uint64]
}

// Keep mounted elements with the window, so a retained inspection never owns a view.
func (w *barWindowTooltipState) registerLegend(insp *Inspection, root ui.Element, table ui.Reader[*barStatusTable]) barLegendGroup {
	if w.legends == nil {
		w.legends = make(map[*Inspection]barLegendGroup)
	}
	group := w.legends[insp]
	if group == nil {
		group = make(barLegendGroup)
		w.legends[insp] = group
	}
	group[root] = table
	ownerID := root.ID()
	c := ui.Current()
	w.legendRev.Set(w.legendRev.Peek() + 1)
	ui.OnCleanup(func() {
		insp.releaseOwner(ownerID)
		delete(group, root)
		if len(group) == 0 {
			delete(w.legends, insp)
		} else {
			group.reconcileLater(c, insp)
		}
		w.legendRev.Set(w.legendRev.Peek() + 1)
	})
	return group
}

func (w *barWindowTooltipState) legendRects(insp *Inspection) []statuscore.Rect {
	_ = w.legendRev.Get()
	group := w.legends[insp]
	rects := make([]statuscore.Rect, 0, len(group))
	for root := range group {
		if root.InView(ui.InViewOptions{}).Get() {
			_ = root.Size().Get()
			rects = append(rects, statuscore.Rect(root.Bounds()))
		}
	}
	return rects
}

var (
	barWinTipMu sync.Mutex
	barWinTips  = map[weak.Pointer[ui.Context]]weak.Pointer[barWindowTooltipState]{}
)

func newBarWindowTooltipState() *barWindowTooltipState {
	return &barWindowTooltipState{
		preferOwner: ui.NewSignal[uint64](0).OwnedWrite(),
		legendRev:   ui.NewSignal[uint64](0).OwnedWrite(),
	}
}

func barWindowTooltipFor(c *ui.Context) *barWindowTooltipState {
	if c == nil {
		return newBarWindowTooltipState()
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
	st := newBarWindowTooltipState()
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

func (w *barWindowTooltipState) prefer() uint64 {
	if w == nil || w.preferOwner == nil {
		return 0
	}
	return w.preferOwner.Get()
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

func resolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}

// DefaultStatuses returns the built-in five-state vocabulary localized for
// the active window locale (or the library default outside a window):
// Operational, Degraded, Outage, Maintenance, and Unknown, with severity
// ordered Outage > Degraded > Maintenance > Unknown > Operational.
func DefaultStatuses() []Status {
	return defaultStatusesIn(mount.CurrentOrNil())
}

func defaultStatusesIn(c *ui.Context) []Status {
	loc := i18n.ResolveLocaleIn(c)
	return []Status{
		{ID: Operational, Label: i18n.StatusBarLabelFor(loc, string(Operational)), Tone: ToneSuccess, Severity: 0},
		{ID: Degraded, Label: i18n.StatusBarLabelFor(loc, string(Degraded)), Tone: ToneWarning, Severity: 30},
		{ID: Outage, Label: i18n.StatusBarLabelFor(loc, string(Outage)), Tone: ToneDanger, Severity: 40},
		{ID: Maintenance, Label: i18n.StatusBarLabelFor(loc, string(Maintenance)), Tone: ToneInfo, Severity: 20},
		{ID: Unknown, Label: i18n.StatusBarLabelFor(loc, string(Unknown)), Tone: ToneNeutral, Severity: 10},
	}
}

// ResolveTone resolves the contrast-verified theme [theme.Tone] for st under
// tok (falling back to the active window's scoped tokens or default Light
// tokens outside a window when tok is nil). Non-transparent explicit seed
// colors pass through [theme.ToneFromSeed] (resolving symbolic palette tokens
// against tok.Native first); unset or transparent colors map via st.Tone to
// tok.Status.*.
func ResolveTone(tok *theme.Tokens, st Status) theme.Tone {
	tok = resolveTokens(tok)
	col := st.Color
	if col.IsSet() {
		col = paintutil.Color(tok.Native, col)
		if col.A > 0 {
			return tok.ToneFromSeed(col)
		}
	}
	switch st.Tone {
	case ToneSuccess:
		return tok.Status.Success
	case ToneWarning:
		return tok.Status.Warning
	case ToneDanger:
		return tok.Status.Danger
	case ToneInfo:
		return tok.Status.Info
	default:
		return tok.Status.Neutral
	}
}

// CountSegments counts segments per status ID using statuses (or built-in
// defaults when statuses is empty). Segments whose status is absent from the
// dictionary are counted under [Unknown].
func CountSegments(segments []Segment, statuses []Status) map[StatusID]int {
	counts := make(map[StatusID]int, max(len(statuses), 5))
	valid := make(map[StatusID]struct{}, max(len(statuses), 5))
	if len(statuses) == 0 {
		valid[Operational] = struct{}{}
		valid[Degraded] = struct{}{}
		valid[Outage] = struct{}{}
		valid[Maintenance] = struct{}{}
		valid[Unknown] = struct{}{}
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
			counts[Unknown]++
		}
	}
	return counts
}

type resolvedBarStatus struct {
	status Status
	tone   theme.Tone
}

type barStatusTable struct {
	list     []resolvedBarStatus
	index    map[StatusID]int
	fallback resolvedBarStatus
}

type barStatusCache struct {
	ready       bool
	locale      string
	stamp       uint64
	hasNative   bool
	native      ui.Theme
	statusMarks [5]s.Color
	custom      []Status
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

func (cache *barStatusCache) get(c *ui.Context, tok theme.Tokens, custom []Status) barStatusTable {
	locale := i18n.ResolveLocaleIn(c)
	stamp := paintutil.TokenStamp(&tok)
	marks := statusMarksKey(tok)
	hasNative := tok.Native != nil
	var native ui.Theme
	if hasNative {
		native = *tok.Native
	}
	if cache.ready && cache.locale == locale && cache.stamp == stamp &&
		cache.hasNative == hasNative && (!hasNative || cache.native == native) &&
		cache.statusMarks == marks && slices.Equal(cache.custom, custom) {
		return cache.table
	}
	cache.ready = true
	cache.locale = locale
	cache.stamp = stamp
	cache.hasNative = hasNative
	cache.native = native
	cache.statusMarks = marks
	if len(custom) < len(cache.custom) {
		clear(cache.custom[len(custom):])
	}
	cache.custom = append(cache.custom[:0], custom...)
	cache.table = resolveBarStatusTable(c, tok, custom)
	return cache.table
}

func resolveBarStatusTable(c *ui.Context, tok theme.Tokens, custom []Status) barStatusTable {
	source := custom
	if len(source) == 0 {
		source = defaultStatusesIn(c)
	}
	loc := i18n.ResolveLocaleIn(c)
	table := barStatusTable{
		list:  make([]resolvedBarStatus, 0, len(source)),
		index: make(map[StatusID]int, len(source)),
		fallback: resolvedBarStatus{
			status: Status{
				ID:       Unknown,
				Label:    i18n.TextFor(loc, "statusBarUnknown", nil),
				Tone:     ToneNeutral,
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
			tone:   ResolveTone(&tok, st),
		}
		table.index[st.ID] = len(table.list)
		table.list = append(table.list, resolved)
		if st.ID == Unknown {
			table.fallback = resolved
		}
	}
	return table
}

func (t barStatusTable) lookup(id StatusID) resolvedBarStatus {
	if idx, ok := t.index[id]; ok {
		return t.list[idx]
	}
	return t.fallback
}
