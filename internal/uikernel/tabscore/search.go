package tabscore

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	searchLinearDupThreshold = 8
	maxReusableSearchScratch = 256
)

// SearchSubmitKind classifies the resolved target of pressing Enter inside the
// tab search input.
type SearchSubmitKind uint8

const (
	// SearchSubmitNone indicates no enabled open tab or restorable recent entry matched.
	SearchSubmitNone SearchSubmitKind = iota
	// SearchSubmitOpen activates the matched open tab ID.
	SearchSubmitOpen
	// SearchSubmitRecent restores the matched recently closed entry ID.
	SearchSubmitRecent
)

// SearchState owns the UI-independent open/close lifecycle, search query,
// compiled Unicode substring matcher, bounded scratch match indices, and
// post-close focus recovery state for the tab search popover.
type SearchState struct {
	Open  bool
	Query string

	justOpened      bool
	recentExpanded  bool
	closedID        string
	refocusOnClose  bool
	focusSelectedID string

	queryCacheRaw string
	queryRunes    []rune
	queryLPS      []int
	queryValid    bool

	openIndices   []int
	recentIndices []int
	recentSeen    map[string]struct{}
	recentSeenCap int
}

// NewSearchState returns a SearchState with the recently closed section
// expanded by default.
func NewSearchState() SearchState {
	return SearchState{recentExpanded: true}
}

// OpenPopover opens the search popover (resetting any prior query when
// transitioning from closed) and marks the input for focus on the next frame.
func (s *SearchState) OpenPopover() {
	if s == nil {
		return
	}
	if !s.Open {
		s.Open = true
		s.justOpened = true
		s.Query = ""
		s.clearQueryCache()
	} else {
		s.justOpened = true
	}
}

// ClosePopover closes the search popover, clears transient query/close state,
// and releases retained search scratch buffers.
func (s *SearchState) ClosePopover() {
	if s == nil {
		return
	}
	s.Open = false
	s.justOpened = false
	s.Query = ""
	s.closedID = ""
	s.refocusOnClose = false
	s.releaseScratch()
}

// TogglePopover flips popover open state and returns true when it transitioned
// from open to closed.
func (s *SearchState) TogglePopover() (closed bool) {
	if s == nil {
		return false
	}
	if s.Open {
		s.ClosePopover()
		return true
	}
	s.OpenPopover()
	return false
}

// Reset closes the search popover, clears pending selection focus recovery, and
// releases all cached query and scratch storage.
func (s *SearchState) Reset() {
	if s == nil {
		return
	}
	s.ClosePopover()
	s.focusSelectedID = ""
	s.queryRunes = nil
	s.queryLPS = nil
	s.openIndices = nil
	s.recentIndices = nil
}

// HandleEscape implements layered Escape handling: a non-empty query is cleared
// first (returning clearedQuery=true so input keeps focus), while an empty
// query closes the popover (returning clearedQuery=false so trigger recovers
// focus).
func (s *SearchState) HandleEscape() (clearedQuery bool) {
	if s == nil {
		return false
	}
	if s.Query != "" {
		s.Query = ""
		s.clearQueryCache()
		return true
	}
	s.ClosePopover()
	return false
}

// ClearQueryIfClosed drops any stale query text and scratch when the popover is
// closed.
func (s *SearchState) ClearQueryIfClosed() {
	if s == nil || s.Open {
		return
	}
	if s.Query != "" {
		s.Query = ""
	}
	s.releaseScratch()
}

// ConsumeJustOpened returns true once after OpenPopover so the search input can
// focus without stealing focus on subsequent frames.
func (s *SearchState) ConsumeJustOpened() bool {
	if s == nil || !s.justOpened {
		return false
	}
	s.justOpened = false
	return true
}

// RecentExpanded reports whether the recently closed section is expanded.
func (s *SearchState) RecentExpanded() bool {
	return s != nil && s.recentExpanded
}

// ToggleRecentExpanded toggles visibility of the recently closed section,
// releasing any large deduplication map when collapsed.
func (s *SearchState) ToggleRecentExpanded() {
	if s == nil {
		return
	}
	s.recentExpanded = !s.recentExpanded
	if !s.recentExpanded {
		s.releaseRecentSeen()
	}
}

// RecordCloseAttempt tracks a close action initiated inside the open popover so
// focus returns to the search input if the host removes the tab.
func (s *SearchState) RecordCloseAttempt(id string, refocus bool) {
	if s == nil {
		return
	}
	s.closedID = id
	s.refocusOnClose = refocus
}

// RecordFocusSelected marks id for tab-strip focus recovery after activating an
// open tab from the search popover.
func (s *SearchState) RecordFocusSelected(id string) {
	if s != nil {
		s.focusSelectedID = id
	}
}

// TakeFocusSelectedID returns and clears the pending tab-strip focus ID set by
// RecordFocusSelected.
func (s *SearchState) TakeFocusSelectedID() string {
	if s == nil {
		return ""
	}
	id := s.focusSelectedID
	s.focusSelectedID = ""
	return id
}

// FilterOpenTabs filters items against the current search query into a reusable
// index slice, preserving original tab order and reporting whether any matched
// tab has an icon. Oversized scratch slices shrink when inputs drop sharply.
func FilterOpenTabs[L TabList](s *SearchState, items L) (indices []int, hasIcon bool) {
	if s == nil {
		return nil, false
	}
	n := items.Len()
	if n <= 0 {
		s.openIndices = shrinkIntScratch(s.openIndices, 0)
		return nil, false
	}
	s.ensureCompiledQuery()
	if len(s.queryRunes) == 0 {
		s.openIndices = prepareIntScratch(s.openIndices, n)
	} else {
		s.openIndices = s.openIndices[:0]
	}
	for i := range n {
		meta := items.TabAt(i)
		if s.matchesCompiled(meta.Label, meta.Subtitle) {
			s.openIndices = append(s.openIndices, i)
			if meta.HasIcon {
				hasIcon = true
			}
		}
	}
	s.openIndices = trimIntScratch(s.openIndices)
	return s.openIndices, hasIcon
}

// FilterRecentEntries filters recently closed entries against the current
// search query into a reusable index slice, preserving entry order and
// reporting whether any matched entry has an icon. Oversized scratch slices and
// deduplication maps shrink when inputs drop sharply.
func FilterRecentEntries[L SearchEntryList](s *SearchState, entries L) (indices []int, hasIcon bool) {
	if s == nil {
		return nil, false
	}
	n := entries.Len()
	if n <= 0 {
		s.recentIndices = shrinkIntScratch(s.recentIndices, 0)
		s.releaseRecentSeen()
		return nil, false
	}
	s.ensureCompiledQuery()
	if len(s.queryRunes) == 0 {
		s.recentIndices = prepareIntScratch(s.recentIndices, n)
	} else {
		s.recentIndices = s.recentIndices[:0]
	}
	for i := range n {
		meta := entries.EntryAt(i)
		if s.matchesCompiled(meta.Label, meta.Subtitle) {
			s.recentIndices = append(s.recentIndices, i)
			if meta.HasIcon {
				hasIcon = true
			}
		}
	}
	s.recentIndices = trimIntScratch(s.recentIndices)
	if !s.recentExpanded || (len(s.recentIndices) <= searchLinearDupThreshold && s.recentSeenCap > maxReusableSearchScratch) {
		s.releaseRecentSeen()
	}
	return s.recentIndices, hasIcon
}

// PrepareRecentKeys readies O(1) duplicate-ID tracking for matchCount rendered
// recently closed rows. Small lists avoid map allocation entirely; large lists
// reuse the map across steady-state frames and release it on sharp shrinks.
func (s *SearchState) PrepareRecentKeys(matchCount int) {
	if s == nil {
		return
	}
	if matchCount <= searchLinearDupThreshold {
		if s.recentSeenCap > maxReusableSearchScratch {
			s.releaseRecentSeen()
		}
		return
	}
	if s.recentSeen != nil && s.recentSeenCap > maxReusableSearchScratch && matchCount <= s.recentSeenCap/4 {
		s.releaseRecentSeen()
	}
	if s.recentSeen == nil {
		s.recentSeen = make(map[string]struct{}, matchCount)
		s.recentSeenCap = matchCount
	} else {
		clear(s.recentSeen)
	}
}

// RecentRowKey returns a collision-free element key for the matched recent
// entry at position pos. First occurrences always use the "raw:" prefix so
// their key stays stable across query filtering, while duplicate occurrences
// use the disjoint "dup:<pos>:" prefix so raw IDs can never collide with
// generated duplicate keys.
func RecentRowKey[L SearchEntryList](s *SearchState, entries L, matchedIndices []int, pos int) string {
	if pos < 0 || pos >= len(matchedIndices) {
		return ""
	}
	id := entries.EntryAt(matchedIndices[pos]).ID
	if len(matchedIndices) <= searchLinearDupThreshold {
		for prev := range pos {
			if entries.EntryAt(matchedIndices[prev]).ID == id {
				return "dup:" + strconv.Itoa(pos) + ":" + id
			}
		}
		return "raw:" + id
	}
	if s != nil && s.recentSeen != nil {
		if _, dup := s.recentSeen[id]; dup {
			return "dup:" + strconv.Itoa(pos) + ":" + id
		}
		s.recentSeen[id] = struct{}{}
		if len(s.recentSeen) > s.recentSeenCap {
			s.recentSeenCap = len(s.recentSeen)
		}
	}
	return "raw:" + id
}

// FinishRecentKeys clears retained recent-row key strings immediately after
// rendering the recent list while preserving map capacity for steady-state
// frames while the popover remains open and expanded.
func (s *SearchState) FinishRecentKeys() {
	if s == nil || s.recentSeen == nil {
		return
	}
	clear(s.recentSeen)
}

// CanSelectSearchOpen re-validates a deferred open-tab search click against
// live items, verifying popover open state, enabled status, identity, and
// active query match.
func CanSelectSearchOpen[L TabList](s *SearchState, items L, id string, stripDisabled bool) bool {
	if s == nil || !s.Open || stripDisabled || id == "" {
		return false
	}
	idx := IndexByID(items, id)
	if idx < 0 {
		return false
	}
	meta := items.TabAt(idx)
	if meta.Disabled {
		return false
	}
	s.ensureCompiledQuery()
	return s.matchesCompiled(meta.Label, meta.Subtitle)
}

// CanCloseSearchOpen re-validates a deferred close click inside the search
// popover against live items, requiring popover open state, enabled/closable
// status, identity, and active query match.
func CanCloseSearchOpen[L TabList](s *SearchState, items L, id string, stripDisabled, hasOnClose bool) bool {
	if s == nil || !s.Open || stripDisabled || !hasOnClose || id == "" {
		return false
	}
	idx := IndexByID(items, id)
	if idx < 0 {
		return false
	}
	meta := items.TabAt(idx)
	if meta.Disabled || !meta.Closable {
		return false
	}
	s.ensureCompiledQuery()
	return s.matchesCompiled(meta.Label, meta.Subtitle)
}

// CanRestoreSearchRecent re-validates a deferred recently closed restore click
// against live entries, expansion state, callback availability, and the active
// search query. Empty IDs are accepted because recently closed entries do not
// require non-empty IDs.
func CanRestoreSearchRecent[L SearchEntryList](s *SearchState, entries L, id string, stripDisabled, hasOnRestore bool) bool {
	if s == nil || !s.Open || !s.recentExpanded || stripDisabled || !hasOnRestore {
		return false
	}
	s.ensureCompiledQuery()
	n := entries.Len()
	for i := range n {
		meta := entries.EntryAt(i)
		if meta.ID == id && s.matchesCompiled(meta.Label, meta.Subtitle) {
			return true
		}
	}
	return false
}

// ResolveSearchSubmit resolves Enter submission against live open tabs and live
// recently closed entries under the current search query: the first enabled
// matching open tab wins, falling back to the first matching recently closed
// entry (including entries with empty IDs) when that section is expanded and
// restorable.
func ResolveSearchSubmit[L TabList, R SearchEntryList](
	s *SearchState,
	items L,
	recent R,
	stripDisabled, hasOnRestore bool,
) (SearchSubmitKind, string) {
	if s == nil || !s.Open || stripDisabled {
		return SearchSubmitNone, ""
	}
	s.ensureCompiledQuery()
	n := items.Len()
	for i := range n {
		meta := items.TabAt(i)
		if !meta.Disabled && meta.ID != "" && s.matchesCompiled(meta.Label, meta.Subtitle) {
			return SearchSubmitOpen, meta.ID
		}
	}
	if s.recentExpanded && hasOnRestore {
		rn := recent.Len()
		for i := range rn {
			meta := recent.EntryAt(i)
			if s.matchesCompiled(meta.Label, meta.Subtitle) {
				return SearchSubmitRecent, meta.ID
			}
		}
	}
	return SearchSubmitNone, ""
}

// ReconcileSearchCloseFocus checks whether a tab closed from inside the search
// popover was removed by the host and requests returning focus to the search
// input when the closed row or button held focus.
func ReconcileSearchCloseFocus[L TabList](s *SearchState, items L) (refocusInput bool) {
	if s == nil || s.closedID == "" {
		return false
	}
	removed := IndexByID(items, s.closedID) < 0
	refocus := s.refocusOnClose
	s.closedID = ""
	s.refocusOnClose = false
	return removed && refocus
}

func (s *SearchState) releaseRecentSeen() {
	if s.recentSeen != nil {
		clear(s.recentSeen)
		s.recentSeen = nil
	}
	s.recentSeenCap = 0
}

func (s *SearchState) clearQueryCache() {
	s.queryCacheRaw = ""
	s.queryRunes = shrinkRuneScratch(s.queryRunes, 0)
	s.queryLPS = shrinkIntScratch(s.queryLPS, 0)
	s.queryValid = false
}

func (s *SearchState) releaseScratch() {
	s.clearQueryCache()
	s.openIndices = shrinkIntScratch(s.openIndices, 0)
	s.recentIndices = shrinkIntScratch(s.recentIndices, 0)
	s.releaseRecentSeen()
}

func (s *SearchState) ensureCompiledQuery() {
	if s.Query == "" {
		if s.queryValid {
			s.clearQueryCache()
		}
		return
	}
	if s.queryValid && s.queryCacheRaw == s.Query {
		return
	}
	trimmed := strings.TrimSpace(s.Query)
	if trimmed == "" {
		s.queryCacheRaw = s.Query
		s.queryRunes = shrinkRuneScratch(s.queryRunes, 0)
		s.queryLPS = shrinkIntScratch(s.queryLPS, 0)
		s.queryValid = true
		return
	}
	m := utf8.RuneCountInString(trimmed)
	s.queryRunes = prepareRuneScratch(s.queryRunes, m)
	for _, r := range trimmed {
		s.queryRunes = append(s.queryRunes, lowerRune(r))
	}
	if m > 1 {
		s.queryLPS = prepareIntScratch(s.queryLPS, m)[:m]
		s.queryLPS[0] = 0
		for i, length := 1, 0; i < m; {
			if s.queryRunes[i] == s.queryRunes[length] {
				length++
				s.queryLPS[i] = length
				i++
			} else if length > 0 {
				length = s.queryLPS[length-1]
			} else {
				s.queryLPS[i] = 0
				i++
			}
		}
	} else {
		s.queryLPS = shrinkIntScratch(s.queryLPS, 0)
	}
	s.queryCacheRaw = s.Query
	s.queryValid = true
}

func (s *SearchState) matchesCompiled(label, subtitle string) bool {
	if len(s.queryRunes) == 0 {
		return true
	}
	return matchRunesKMP(s.queryRunes, s.queryLPS, label) ||
		matchRunesKMP(s.queryRunes, s.queryLPS, subtitle)
}

func matchRunesKMP(pattern []rune, lps []int, text string) bool {
	m := len(pattern)
	if m == 0 {
		return true
	}
	if text == "" {
		return false
	}
	if m == 1 {
		target := pattern[0]
		for _, r := range text {
			if lowerRune(r) == target {
				return true
			}
		}
		return false
	}
	j := 0
	for _, r := range text {
		lr := lowerRune(r)
		for j > 0 && lr != pattern[j] {
			j = lps[j-1]
		}
		if lr == pattern[j] {
			j++
			if j == m {
				return true
			}
		}
	}
	return false
}

// lowerRune matches Go's strings.ToLower rune mapping (ASCII fast-path plus
// unicode.ToLower) so KMP matching agrees with strings.ToLower + strings.Contains
// on every valid UTF-8 string without allocating per-item lowercased copies.
func lowerRune(r rune) rune {
	if r < utf8.RuneSelf {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}
	return unicode.ToLower(r)
}

func prepareIntScratch(buf []int, need int) []int {
	if need <= 0 {
		return shrinkIntScratch(buf, 0)
	}
	if cap(buf) < need || (cap(buf) > maxReusableSearchScratch && need <= cap(buf)/4) {
		return make([]int, 0, need)
	}
	return buf[:0]
}

func shrinkIntScratch(buf []int, need int) []int {
	if cap(buf) > maxReusableSearchScratch && need <= cap(buf)/4 {
		if need <= 0 {
			return nil
		}
		return make([]int, 0, need)
	}
	return buf[:0]
}

func trimIntScratch(buf []int) []int {
	if cap(buf) > maxReusableSearchScratch && len(buf) <= cap(buf)/4 {
		if len(buf) == 0 {
			return nil
		}
		compact := make([]int, len(buf))
		copy(compact, buf)
		return compact
	}
	return buf
}

func prepareRuneScratch(buf []rune, need int) []rune {
	if need <= 0 {
		return shrinkRuneScratch(buf, 0)
	}
	if cap(buf) < need || (cap(buf) > maxReusableSearchScratch && need <= cap(buf)/4) {
		return make([]rune, 0, need)
	}
	return buf[:0]
}

func shrinkRuneScratch(buf []rune, need int) []rune {
	if cap(buf) > maxReusableSearchScratch && need <= cap(buf)/4 {
		if need <= 0 {
			return nil
		}
		return make([]rune, 0, need)
	}
	return buf[:0]
}
