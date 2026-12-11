package pickercore

import (
	"slices"
	"strings"
)

const (
	linearLookupThreshold = 8
	maxReusableEntries    = 256
)

// Option is a UI-independent flat option entry.
type Option struct {
	ID          string
	Label       string
	Group       string
	Description string
	Meta        string
	Disabled    bool
}

// OptionCatalog provides zero-copy indexed access to a flat option list.
type OptionCatalog interface {
	OptionCount() int
	OptionAt(i int) Option
}

// OptionSlice adapts a slice of Option values to OptionCatalog.
type OptionSlice []Option

// OptionCount returns the number of options in s.
func (s OptionSlice) OptionCount() int { return len(s) }

// OptionAt returns the option at index i.
func (s OptionSlice) OptionAt(i int) Option { return s[i] }

// IndexedCatalog projects a subset of indices from an underlying OptionCatalog
// without copying options.
type IndexedCatalog struct {
	Catalog OptionCatalog
	Indices []int
}

// OptionCount returns the number of projected options.
func (c *IndexedCatalog) OptionCount() int {
	if c == nil || c.Catalog == nil {
		return 0
	}
	return len(c.Indices)
}

// OptionAt returns the option at projected position i.
func (c *IndexedCatalog) OptionAt(i int) Option {
	return c.Catalog.OptionAt(c.Indices[i])
}

// GroupTracker streams non-empty contiguous group headings during a linear
// option pass without allocating an intermediate row slice.
type GroupTracker struct {
	current string
}

// Heading updates the active group and returns (group, true) whenever consecutive
// options enter a new non-empty group.
func (g *GroupTracker) Heading(group string) (string, bool) {
	if group == g.current {
		return "", false
	}
	g.current = group
	return group, group != ""
}

// SummaryItem holds the resolved display label and source catalog index
// (or -1 when absent from the catalog) for one selected ID.
type SummaryItem struct {
	ID    string
	Index int
	Label string
}

// UnavailableItem identifies a selected ID that cannot be toggled via normal
// catalog rows because it is either absent from the catalog or disabled.
type UnavailableItem struct {
	ID    string
	Label string
}

// IndexScratch holds reusable per-frame working storage owned by one picker
// instance across frames. Maps stay bounded at maxReusableEntries (256) and are
// cleared before returning so host IDs are never retained between frames and
// peak capacity from oversized selections is never pinned. Call ReleasePopup
// when a popup closes to drop popup-only buffers, and Reset on unmount.
type IndexScratch struct {
	// Trigger-summary scratch (used whether popup is open or closed).
	labelIndex map[string]int
	names      []string
	items      []SummaryItem

	// Popup-only scratch (released by ReleasePopup when the popup closes).
	selectedSet map[string]struct{}
	seen        map[string]struct{}
	unique      []int
	filtered    []int
	unavailable []UnavailableItem
}

// ReleasePopup clears and drops popup-only buffers so closed pickers do not
// retain catalog indices, selection sets, or large slice backing arrays.
func (s *IndexScratch) ReleasePopup() {
	if s == nil {
		return
	}
	clear(s.selectedSet)
	clear(s.seen)
	clear(s.unavailable)
	s.selectedSet = nil
	s.seen = nil
	s.unique = nil
	s.filtered = nil
	s.unavailable = nil
}

// Reset clears and releases all retained scratch storage on unmount.
func (s *IndexScratch) Reset() {
	if s == nil {
		return
	}
	s.ReleasePopup()
	clear(s.labelIndex)
	clear(s.names)
	clear(s.items)
	s.labelIndex = nil
	s.names = nil
	s.items = nil
}

// SelectedLookup answers membership queries against a selected ID slice,
// switching from linear scan to a bounded reusable scratch map above the
// small-set threshold. Call Release when finished so borrowed scratch map
// entries are cleared immediately at frame end.
type SelectedLookup struct {
	ids      []string
	set      map[string]struct{}
	reusable bool
}

// NewSelectedLookup prepares a membership lookup over ids using scratch when
// available and sized within the reuse cap.
func NewSelectedLookup(ids []string, scratch *IndexScratch) SelectedLookup {
	if len(ids) <= linearLookupThreshold {
		return SelectedLookup{ids: ids}
	}
	var set map[string]struct{}
	reusable := false
	if scratch != nil && len(ids) <= maxReusableEntries {
		// Reuse bounded empty map storage without retaining host IDs between
		// builds or pinning a large selection's peak capacity.
		if scratch.selectedSet == nil {
			scratch.selectedSet = make(map[string]struct{}, len(ids))
		} else {
			clear(scratch.selectedSet)
		}
		set = scratch.selectedSet
		reusable = true
	} else {
		set = make(map[string]struct{}, len(ids))
	}
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return SelectedLookup{ids: ids, set: set, reusable: reusable}
}

// Contains reports whether id is present in the selected ID set.
func (s SelectedLookup) Contains(id string) bool {
	if s.set != nil {
		_, ok := s.set[id]
		return ok
	}
	return slices.Contains(s.ids, id)
}

// Release clears borrowed scratch storage so host IDs are never retained
// between frames.
func (s SelectedLookup) Release() {
	if s.reusable && s.set != nil {
		clear(s.set)
	}
}

// ResolveLabel returns the display text for id, preferring catalogLabel whenever
// found is true (even if empty), then missing[id] when non-empty, and finally id.
func ResolveLabel(id string, found bool, catalogLabel string, missing map[string]string) string {
	if found {
		return catalogLabel
	}
	if label := missing[id]; label != "" {
		return label
	}
	return id
}

// FormatDescription joins optional option description and trailing metadata
// into one accessible description string.
func FormatDescription(description, meta string) string {
	if meta == "" {
		return description
	}
	if description == "" {
		return meta
	}
	return description + " · " + meta
}

// FirstOptionIndex returns the index of the first option in catalog matching id,
// or -1 if absent.
func FirstOptionIndex(catalog OptionCatalog, id string) int {
	if catalog == nil {
		return -1
	}
	n := catalog.OptionCount()
	for i := range n {
		if catalog.OptionAt(i).ID == id {
			return i
		}
	}
	return -1
}

// UniqueIndices returns source indices in catalog for the first occurrence of
// each non-empty ID, reusing scratch popup storage while the popup is open.
func UniqueIndices(catalog OptionCatalog, scratch *IndexScratch) []int {
	if catalog == nil {
		return nil
	}
	n := catalog.OptionCount()
	if n == 0 {
		return nil
	}
	var out []int
	if scratch != nil {
		out = scratch.unique[:0]
		if cap(out) < n {
			out = make([]int, 0, n)
		}
	} else {
		out = make([]int, 0, n)
	}
	if n <= linearLookupThreshold {
		for i := range n {
			id := catalog.OptionAt(i).ID
			if id == "" {
				continue
			}
			dup := false
			for _, prev := range out {
				if catalog.OptionAt(prev).ID == id {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, i)
			}
		}
	} else {
		var seen map[string]struct{}
		reusable := false
		if scratch != nil && n <= maxReusableEntries {
			if scratch.seen == nil {
				scratch.seen = make(map[string]struct{}, n)
			} else {
				clear(scratch.seen)
			}
			seen = scratch.seen
			reusable = true
		} else {
			seen = make(map[string]struct{}, n)
		}
		for i := range n {
			id := catalog.OptionAt(i).ID
			if id == "" {
				continue
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, i)
		}
		if reusable {
			clear(seen)
		}
	}
	if scratch != nil {
		scratch.unique = out
	}
	return out
}

// indexRequestedOptions indexes only the requested IDs, keeping the first
// catalog match and stopping once every requested ID is resolved.
func indexRequestedOptions(matches map[string]int, ids []string, catalog OptionCatalog) {
	for _, id := range ids {
		matches[id] = -1
	}
	remaining := len(matches)
	if remaining == 0 || catalog == nil {
		return
	}
	n := catalog.OptionCount()
	for i := range n {
		id := catalog.OptionAt(i).ID
		if first, wanted := matches[id]; wanted && first < 0 {
			matches[id] = i
			remaining--
			if remaining == 0 {
				break
			}
		}
	}
}

// ResolveSummary builds the comma-separated display summary for ids against
// catalog and missing fallbacks. When ids has a single entry and collectItems
// is false, it avoids intermediate slice allocations and returns singleIndex
// (or -1 when absent). When collectItems is true, it returns per-ID resolved
// items in ids order (reusing bounded scratch storage when provided; borrowed
// scratch maps and name buffers are cleared before returning).
func ResolveSummary(catalog OptionCatalog, ids []string, missing map[string]string, collectItems bool, scratch *IndexScratch) (text string, singleIndex int, items []SummaryItem) {
	if len(ids) == 0 {
		return "", -1, nil
	}
	if len(ids) == 1 && !collectItems {
		idx := FirstOptionIndex(catalog, ids[0])
		label := ""
		if idx >= 0 {
			label = catalog.OptionAt(idx).Label
		}
		return ResolveLabel(ids[0], idx >= 0, label, missing), idx, nil
	}

	var matches map[string]int
	reusableMap := false
	// A few direct comparisons cost less than setting up a map.
	if catalog != nil && len(ids) > linearLookupThreshold && catalog.OptionCount() > linearLookupThreshold {
		if scratch != nil && len(ids) <= maxReusableEntries {
			// Reuse empty map storage without retaining host IDs between
			// builds or pinning a large selection's peak capacity.
			if scratch.labelIndex == nil {
				scratch.labelIndex = make(map[string]int, len(ids))
			} else {
				clear(scratch.labelIndex)
			}
			matches = scratch.labelIndex
			reusableMap = true
		} else {
			matches = make(map[string]int, len(ids))
		}
		indexRequestedOptions(matches, ids, catalog)
		if reusableMap {
			defer clear(matches)
		}
	}

	var names []string
	if scratch != nil && len(ids) <= maxReusableEntries {
		clear(scratch.names)
		names = scratch.names[:0]
		if cap(names) < len(ids) {
			names = make([]string, 0, len(ids))
		}
	} else {
		names = make([]string, 0, len(ids))
	}

	if collectItems {
		if scratch != nil && len(ids) <= maxReusableEntries {
			clear(scratch.items)
			items = scratch.items[:0]
			if cap(items) < len(ids) {
				items = make([]SummaryItem, 0, len(ids))
			}
		} else {
			items = make([]SummaryItem, 0, len(ids))
		}
	}

	for _, id := range ids {
		idx := -1
		if matches == nil {
			idx = FirstOptionIndex(catalog, id)
		} else {
			idx = matches[id]
		}
		catalogLabel := ""
		if idx >= 0 {
			catalogLabel = catalog.OptionAt(idx).Label
		}
		label := ResolveLabel(id, idx >= 0, catalogLabel, missing)
		names = append(names, label)
		if collectItems {
			items = append(items, SummaryItem{ID: id, Index: idx, Label: label})
		}
	}

	text = strings.Join(names, ", ")
	if scratch != nil && len(ids) <= maxReusableEntries {
		clear(names)
		scratch.names = names[:0]
		if collectItems {
			scratch.items = items
		}
	}
	singleIdx := -1
	if len(ids) == 1 && len(items) == 1 {
		singleIdx = items[0].Index
	}
	return text, singleIdx, items
}

// UnavailableSelected returns deduplicated selected IDs (preserving first-seen
// order in ids) that are either absent from catalog or whose first matching
// catalog option is disabled. Borrowed lookup maps are cleared before return.
func UnavailableSelected(catalog OptionCatalog, ids []string, missing map[string]string, scratch *IndexScratch) []UnavailableItem {
	if len(ids) == 0 {
		return nil
	}
	var byID map[string]int
	var seen map[string]struct{}
	reusableByID := false
	reusableSeen := false
	if len(ids) > linearLookupThreshold {
		if catalog != nil && catalog.OptionCount() > linearLookupThreshold {
			if scratch != nil && len(ids) <= maxReusableEntries {
				if scratch.labelIndex == nil {
					scratch.labelIndex = make(map[string]int, len(ids))
				} else {
					clear(scratch.labelIndex)
				}
				byID = scratch.labelIndex
				reusableByID = true
			} else {
				byID = make(map[string]int, len(ids))
			}
			indexRequestedOptions(byID, ids, catalog)
			if reusableByID {
				defer clear(byID)
			}
		} else {
			if scratch != nil && len(ids) <= maxReusableEntries {
				if scratch.seen == nil {
					scratch.seen = make(map[string]struct{}, len(ids))
				} else {
					clear(scratch.seen)
				}
				seen = scratch.seen
				reusableSeen = true
			} else {
				seen = make(map[string]struct{}, len(ids))
			}
			if reusableSeen {
				defer clear(seen)
			}
		}
	}

	var out []UnavailableItem
	if scratch != nil && len(ids) <= maxReusableEntries {
		clear(scratch.unavailable)
		out = scratch.unavailable[:0]
	}

	for _, id := range ids {
		idx := -1
		if byID != nil {
			var ok bool
			idx, ok = byID[id]
			if !ok {
				continue
			}
			delete(byID, id)
		} else {
			if seen != nil {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
			} else if slices.ContainsFunc(out, func(item UnavailableItem) bool { return item.ID == id }) {
				continue
			}
			idx = FirstOptionIndex(catalog, id)
		}
		if idx >= 0 && !catalog.OptionAt(idx).Disabled {
			continue
		}
		catalogLabel := ""
		if idx >= 0 {
			catalogLabel = catalog.OptionAt(idx).Label
		}
		out = append(out, UnavailableItem{
			ID:    id,
			Label: ResolveLabel(id, idx >= 0, catalogLabel, missing),
		})
	}
	if scratch != nil && len(ids) <= maxReusableEntries {
		scratch.unavailable = out
	}
	return out
}

// ToggleID removes the first occurrence of id from ids when present, or appends
// id otherwise, preserving order.
func ToggleID(ids []string, id string) []string {
	if i := slices.Index(ids, id); i >= 0 {
		return slices.Delete(ids, i, i+1)
	}
	return append(ids, id)
}

// RemoveID removes the first occurrence of id from ids and reports whether the
// slice changed.
func RemoveID(ids []string, id string) ([]string, bool) {
	if i := slices.Index(ids, id); i >= 0 {
		return slices.Delete(ids, i, i+1), true
	}
	return ids, false
}

// ClearIDs clears a selection slice to nil and reports whether it was non-empty.
func ClearIDs(ids []string) ([]string, bool) {
	if len(ids) == 0 {
		return nil, false
	}
	return nil, true
}

// ValidateSingleChoice checks whether candidate is a non-empty, enabled catalog
// option distinct from current.
func ValidateSingleChoice(catalog OptionCatalog, current, candidate string) (next string, changed bool) {
	if candidate == "" || candidate == current {
		return current, false
	}
	if _, ok := ValidateEnabledChoice(catalog, candidate); !ok {
		return current, false
	}
	return candidate, true
}

// ValidateEnabledChoice checks whether id matches a non-empty option in catalog
// whose first occurrence is enabled, returning its catalog index.
func ValidateEnabledChoice(catalog OptionCatalog, id string) (index int, ok bool) {
	if id == "" || catalog == nil {
		return -1, false
	}
	idx := FirstOptionIndex(catalog, id)
	if idx < 0 || catalog.OptionAt(idx).Disabled {
		return -1, false
	}
	return idx, true
}
