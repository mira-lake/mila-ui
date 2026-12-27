package cardcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// FilterPriority ranks a category filter by urgency when horizontal space is
// tight. Higher-priority categories appear earlier and stay pinned outside the
// overflow menu while lower-priority completed categories fold first.
type FilterPriority uint8

const (
	// FilterCompleted is the default priority for settled categories.
	FilterCompleted FilterPriority = iota
	// FilterRunning marks a category with active in-flight rows.
	FilterRunning
	// FilterFailed marks a category containing one or more failures.
	FilterFailed
	// FilterPending marks a category awaiting a user decision or approval.
	FilterPending
)

// GroupFilter describes one category filter candidate supplied by a host.
type GroupFilter struct {
	ID       string
	Label    string
	Count    int
	Priority FilterPriority
}

// OrderedFilter is one eligible category filter projected in priority order.
type OrderedFilter struct {
	ID      string
	Label   string
	Count   int
	Checked bool
	Pinned  bool
}

func clampFilterPriority(p FilterPriority) FilterPriority {
	if p > FilterPending {
		return FilterPending
	}
	return p
}

// A category's first occurrence owns its count, even when that count is zero.
func (f GroupFilter) eligible(seen *kernelbase.OccurrenceTracker) bool {
	return f.ID != "" && seen.Next(f.ID).Occurrence == 1 && f.Count > 0
}

// OrderFilters keeps only the first occurrence of each ID, drops empty IDs
// and nonpositive counts, then orders the remaining categories stably by
// urgency (Pending > Failed > Running > Completed). Pass the full previous
// result so retired slots can be cleared. The call may overwrite that result or
// replace an oversized buffer with a smaller one.
func OrderFilters(dst []OrderedFilter, filters []GroupFilter, selected string) []OrderedFilter {
	oldLen := len(dst)
	dst = dst[:0]
	var seen kernelbase.OccurrenceTracker
	var local [16]int
	eligible := local[:0]
	var populated [FilterPending + 1]bool
	for i, f := range filters {
		if f.eligible(&seen) {
			eligible = append(eligible, i)
			populated[clampFilterPriority(f.Priority)] = true
		}
	}
	for _, bucket := range [...]FilterPriority{FilterPending, FilterFailed, FilterRunning, FilterCompleted} {
		if !populated[bucket] {
			continue
		}
		for _, i := range eligible {
			f := filters[i]
			if clampFilterPriority(f.Priority) != bucket {
				continue
			}
			active := selected == f.ID
			dst = append(dst, OrderedFilter{
				ID: f.ID, Label: f.Label, Count: f.Count,
				Checked: active, Pinned: active || f.Priority > FilterCompleted,
			})
		}
	}
	if len(dst) < oldLen {
		clear(dst[len(dst):oldLen])
	}
	if cap(dst) > 64 && len(dst) < cap(dst)/4 {
		shrunk := make([]OrderedFilter, len(dst))
		copy(shrunk, dst)
		dst = shrunk
	}
	return dst
}

// GroupSyncInput provides one build pass's inputs for GroupState.Sync.
type GroupSyncInput struct {
	FollowingText bool
	Reading       bool
	Reveal        bool
	MoreOpen      bool
	Unavailable   bool
	RevealIDs     []string
	Filters       []GroupFilter
}

// GroupSyncResult reports side effects the UI shell should apply after Sync.
type GroupSyncResult struct {
	CloseOverflow bool
}

// GroupState tracks one toolcall.Group stage's disclosure lifecycle, arrival reveal
// reconciliation, active category filter, temporary reveal exceptions, and
// live-validated filter dispatch.
type GroupState struct {
	// Open is the current disclosure state, passed by pointer to the native
	// disclosure control so clicks toggle it directly.
	Open bool

	initialized     bool
	following       bool
	reveal          bool
	manualOpen      bool
	lastOpen        bool
	unavailable     bool
	filter          string
	previousReveals []string
	temporary       map[string]bool
	seenPrev        map[string]struct{}
	hasReveals      bool
	liveFilters     []string
}

// Filter returns the currently selected category ID, or empty when showing all
// rows.
func (s *GroupState) Filter() string {
	if s == nil {
		return ""
	}
	return s.filter
}

// Includes reports whether the current filter or a temporary reveal exception
// admits the row identified by (id, category).
func (s *GroupState) Includes(id, category string) bool {
	if s == nil {
		return true
	}
	return s.filter == "" || s.filter == category || s.temporary[id]
}

// Sync reconciles user disclosure toggles, newly arrived RevealIDs, prose
// boundary auto-folding, and live populated filter availability for one frame.
// An explicit Open value takes precedence on the first frame only.
func (s *GroupState) Sync(in GroupSyncInput, openSet bool) GroupSyncResult {
	s.unavailable = in.Unavailable
	closeOverflow := false
	if s.initialized && s.Open != s.lastOpen {
		s.manualOpen = s.Open
		if !s.Open {
			closeOverflow = true
		}
	}
	arrival := s.syncReveals(in.RevealIDs)
	attention := in.Reveal || s.hasReveals
	switch {
	case !s.initialized && openSet:
		s.manualOpen = s.Open
	case !s.initialized:
		s.Open = !in.FollowingText || in.Reading || attention
	case arrival || (in.Reveal && !s.reveal):
		s.Open = true
		closeOverflow = true
	case in.FollowingText && !s.following && !s.manualOpen && !in.Reading && !attention && !in.MoreOpen:
		s.Open = false
	}
	s.initialized, s.following, s.reveal, s.lastOpen = true, in.FollowingText, in.Reveal, s.Open

	// Record live populated filter IDs in a bounded scratch slice for O(1)-alloc
	// steady-state validation when deferred filter clicks fire.
	oldLive := len(s.liveFilters)
	s.liveFilters = s.liveFilters[:0]
	activeFilterPopulated := false
	var seen kernelbase.OccurrenceTracker
	for _, f := range in.Filters {
		if !f.eligible(&seen) {
			continue
		}
		s.liveFilters = append(s.liveFilters, f.ID)
		if f.ID == s.filter {
			activeFilterPopulated = true
		}
	}
	if len(s.liveFilters) < oldLive {
		clear(s.liveFilters[len(s.liveFilters):oldLive])
	}
	if cap(s.liveFilters) > 64 && len(s.liveFilters) < cap(s.liveFilters)/4 {
		s.liveFilters = kernelbase.StringsClone(s.liveFilters)
	}

	// Revalidate actions immediately, but preserve the displayed subset
	// until the fold settles or the group reopens.
	if s.Open && s.filter != "" && !activeFilterPopulated {
		s.filter = ""
		s.temporary = nil
	}
	return GroupSyncResult{CloseOverflow: closeOverflow}
}

// syncReveals reports arrivals and retains a snapshot for the next update.
func (s *GroupState) syncReveals(ids []string) bool {
	if kernelbase.StringsEqual(s.previousReveals, ids) {
		return false
	}
	const linearLimit = 16
	arrival := false
	// Reuse the index while a large group stays live. Small groups
	// compare directly against the snapshot without building a map.
	indexed := len(s.previousReveals) > linearLimit && len(ids) > linearLimit
	if indexed {
		if s.seenPrev == nil {
			s.seenPrev = make(map[string]struct{}, len(s.previousReveals))
		}
		for _, id := range s.previousReveals {
			s.seenPrev[id] = struct{}{}
		}
	}
	s.hasReveals = false
	for _, id := range ids {
		if id == "" {
			continue
		}
		s.hasReveals = true
		if indexed {
			if _, seen := s.seenPrev[id]; seen {
				continue
			}
		} else if kernelbase.StringsContains(s.previousReveals, id) {
			continue
		}
		arrival = true
		if s.filter != "" {
			if s.temporary == nil {
				s.temporary = make(map[string]bool)
			}
			s.temporary[id] = true
		}
	}
	// Release immediately so retired reveal IDs are never retained.
	clear(s.seenPrev)
	oldPrev := len(s.previousReveals)
	s.previousReveals = append(s.previousReveals[:0], ids...)
	if len(s.previousReveals) < oldPrev {
		clear(s.previousReveals[len(s.previousReveals):oldPrev])
	}
	if cap(s.previousReveals) > 64 && len(s.previousReveals) < cap(s.previousReveals)/4 {
		s.previousReveals = kernelbase.StringsClone(s.previousReveals)
		s.seenPrev = nil
	}
	if len(ids) <= linearLimit {
		s.seenPrev = nil
	}
	return arrival
}

// SettleFold clears the active filter and temporary reveal exceptions only once
// the fold animation has finished at progress == 0.
func (s *GroupState) SettleFold(progress float32) {
	// Keep the displayed subset during a fold; clearing it earlier would
	// briefly mount the full timeline while the clipped viewport is moving.
	if !s.Open && progress == 0 {
		s.filter = ""
		s.temporary = nil
	}
}

// ApplyFilterAction handles a deferred category filter toggle after
// re-validating live availability and populated category membership.
func (s *GroupState) ApplyFilterAction(id string) bool {
	if s == nil || s.unavailable || id == "" || !kernelbase.StringsContains(s.liveFilters, id) {
		return false
	}
	clear(s.temporary)
	if s.filter == id {
		s.filter = ""
		s.temporary = nil
	} else {
		s.filter = id
	}
	s.Open, s.manualOpen, s.lastOpen = true, true, true
	return true
}

// FilterStripWidth caps the category toolbar width at 320 DIP so categories
// stay grouped on wide transcripts while preserving disclosure click area.
func FilterStripWidth(slotW float32) float32 {
	return min(float32(320), kernelbase.ClampNonNeg32(slotW))
}

// FilterStripMarginStart returns the start margin before the filter strip.
func FilterStripMarginStart(compact bool) float32 {
	if compact {
		return 2
	}
	return 6
}

// GroupSummaryMetrics describes the header padding and column width percentages
// for a toolcall.Group heading.
type GroupSummaryMetrics struct {
	OverrideFacePad bool
	PadEnd          float32
	PadStart        float32
	MaxNamePct      float32
	CountMaxPct     float32
}

// ResolveGroupSummaryMetrics computes header padding overrides and name/count
// percentage caps for a toolcall.Group header.
func ResolveGroupSummaryMetrics(hasFilters, showFailure, compact bool) GroupSummaryMetrics {
	m := GroupSummaryMetrics{
		MaxNamePct:  34,
		CountMaxPct: 36,
	}
	if hasFilters {
		m.OverrideFacePad = true
		if compact {
			m.PadEnd = 6
			m.PadStart = 8
		} else {
			m.PadEnd = 8
			m.PadStart = 10
		}
		m.MaxNamePct = 23
		m.CountMaxPct = 24
	}
	if showFailure {
		m.CountMaxPct = 42
		if hasFilters {
			m.CountMaxPct = 34
		}
	}
	return m
}

// GroupRowsPadding returns the (top, end, bottom, start, gap) spacing for a
// toolcall.Group child rows container.
func GroupRowsPadding(contained, compact bool) (top, end, bottom, start, gap float32) {
	switch {
	case contained && compact:
		return 6, 5, 6, 14, 4
	case contained:
		return 6, 7, 7, 27, 4
	case compact:
		return 6, 0, 0, 12, 5
	default:
		return 6, 0, 0, 27, 5
	}
}

// GroupRailRect computes the vertical guide rail rectangle aligned beneath the
// group header's leading icon center in LTR or RTL layouts.
func GroupRailRect(x, y, w, h float32, contained, compact, rtl bool) (rx, ry, rw, rh float32, visible bool) {
	if !kernelbase.IsFinite32(x) || !kernelbase.IsFinite32(y) || !kernelbase.IsFinite32(w) || !kernelbase.IsFinite32(h) || h <= 14 {
		return 0, 0, 0, 0, false
	}
	inset := float32(18)
	switch {
	case compact && contained:
		inset = 7
	case compact:
		inset = 6
	case contained:
		inset = 17
	}
	if w < inset+1 {
		return 0, 0, 0, 0, false
	}
	rx = x + inset
	if rtl {
		rx = x + w - inset - 1
	}
	topPad, bottomPad := float32(1), float32(9)
	if contained {
		topPad, bottomPad = 6, 12
	}
	if h <= topPad+bottomPad {
		return 0, 0, 0, 0, false
	}
	rh = h - topPad - bottomPad
	if !kernelbase.IsFinite32(rx) || !kernelbase.IsFinite32(y+topPad) || !kernelbase.PosFinite32(rh) {
		return 0, 0, 0, 0, false
	}
	return rx, y + topPad, 1, rh, true
}

// GroupPanelHeightTarget resolves the animated height target for a toolcall.Group
// panel and whether the native height channel should jump to natural first.
func GroupPanelHeightTarget(open bool, progress, natural float32) (target float32, jumpNaturalFirst bool) {
	nat := kernelbase.ClampNonNeg32(natural)
	if open {
		return nat, false
	}
	if progress == 1 {
		return 0, true
	}
	return 0, false
}

// GroupPanelOpacity computes the subtle row fade opacity during the lower half
// of a toolcall.Group disclosure transition.
func GroupPanelOpacity(progress float32) (opacity float32, apply bool) {
	p := kernelbase.Clamp01(progress)
	if p < .55 {
		return .68 + .32*p/.55, true
	}
	return 1, false
}
