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
	HasIcon     bool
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

// IndexScratch holds buffers for one open picker. UnavailableSelected
// borrows storage for bounded selections and clears old IDs before reuse.
type IndexScratch struct {
	seen        map[string]struct{}
	unique      []int
	filtered    []int
	unavailable []string
}

// ReleasePopup clears and drops popup-only buffers so closed pickers do not
// retain catalog indices, selection sets, or large slice backing arrays.
func (s *IndexScratch) ReleasePopup() {
	if s == nil {
		return
	}
	clear(s.seen)
	clear(s.unavailable)
	*s = IndexScratch{}
}

// SelectedLookup indexes the current selection of an open picker.
type SelectedLookup struct {
	ids []string
	set map[string]struct{}
}

// Reset replaces the selection, keeping storage only for bounded sets.
func (s *SelectedLookup) Reset(ids []string) {
	if len(s.set) > maxReusableEntries {
		s.set = nil
	}
	clear(s.set)
	s.ids = nil
	if len(ids) <= linearLookupThreshold {
		s.ids = ids
		return
	}
	if s.set == nil {
		s.set = make(map[string]struct{}, min(len(ids), maxReusableEntries))
	}
	for _, id := range ids {
		s.set[id] = struct{}{}
	}
}

// Contains reports whether id is present in the current selection.
func (s *SelectedLookup) Contains(id string) bool {
	if len(s.set) != 0 {
		_, ok := s.set[id]
		return ok
	}
	return slices.Contains(s.ids, id)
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

// OptionIndex records the first occurrence of every ID in a snapshot.
// An empty ID can supply a closed trigger's label, but cannot be selected.
type OptionIndex struct {
	Catalog     OptionCatalog
	first       map[string]int
	ReserveIcon bool
}

// IndexOptions indexes an immutable catalog once, independently of selection.
func IndexOptions(catalog OptionCatalog) OptionIndex {
	if catalog == nil {
		return OptionIndex{}
	}
	n := catalog.OptionCount()
	if n == 0 {
		return OptionIndex{Catalog: catalog}
	}
	idx := OptionIndex{Catalog: catalog, first: make(map[string]int, n)}
	for i := range n {
		opt := catalog.OptionAt(i)
		if _, exists := idx.first[opt.ID]; !exists {
			idx.first[opt.ID] = i
			if opt.ID != "" && opt.HasIcon {
				idx.ReserveIcon = true
			}
		}
	}
	return idx
}

// Position looks up an ID, optionally restricting it to addressable rows.
func (idx OptionIndex) Position(id string, popup bool) (int, bool) {
	i, ok := idx.first[id]
	return i, ok && (!popup || id != "")
}

// Label resolves the display text and the source index for an optional icon.
func (idx OptionIndex) Label(id string, missing map[string]string, popup bool) (string, int) {
	if i, ok := idx.Position(id, popup); ok {
		return idx.Catalog.OptionAt(i).Label, i
	}
	return ResolveLabel(id, false, "", missing), -1
}

// Summary preserves selection order and repeated IDs. Only nonempty labels
// produce chips. A removed option can still be named by the caller.
func (idx OptionIndex) Summary(ids []string, missing map[string]string, popup, chips bool) (text string, visible []string) {
	if len(ids) == 0 {
		return "", nil
	}
	if len(ids) == 1 && !chips {
		label, _ := idx.Label(ids[0], missing, popup)
		return label, nil
	}
	names := make([]string, len(ids))
	if chips {
		visible = make([]string, 0, len(ids))
	}
	for i, id := range ids {
		names[i], _ = idx.Label(id, missing, popup)
		if chips && names[i] != "" {
			visible = append(visible, id)
		}
	}
	return strings.Join(names, ", "), visible
}

// UnavailableSelected returns each missing or disabled selection once, in
// selection order. The returned IDs borrow scratch storage when supplied.
func (idx OptionIndex) UnavailableSelected(ids []string, scratch *IndexScratch) []string {
	var out []string
	if scratch != nil {
		clear(scratch.unavailable)
		if len(ids) == 0 || len(ids) > maxReusableEntries {
			scratch.unavailable = nil
			scratch = nil
		} else {
			out = scratch.unavailable[:0]
		}
	}
	var seen map[string]struct{}
	for _, id := range ids {
		if i, ok := idx.Position(id, true); ok && !idx.Catalog.OptionAt(i).Disabled {
			continue
		}
		if seen == nil && slices.Contains(out, id) {
			continue
		}
		if len(out) == linearLookupThreshold {
			if scratch != nil {
				seen = scratch.seen
			}
			if seen == nil {
				seen = make(map[string]struct{})
			}
			if scratch != nil {
				scratch.seen = seen
				defer clear(seen)
			}
			for _, prev := range out {
				seen[prev] = struct{}{}
			}
		}
		if seen != nil {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
		}
		out = append(out, id)
	}
	if scratch != nil {
		scratch.unavailable = out
	}
	return out
}

// UniqueIndices lists the first rows of nonempty IDs in catalog order.
// Popup storage is independent of the lifetime of the option snapshot.
func (idx OptionIndex) UniqueIndices(scratch *IndexScratch) []int {
	if len(idx.first) == 0 {
		return nil
	}
	var out []int
	if scratch != nil {
		out = scratch.unique[:0]
	}
	if cap(out) < len(idx.first) {
		out = make([]int, 0, len(idx.first))
	}
	for i := range idx.Catalog.OptionCount() {
		id := idx.Catalog.OptionAt(i).ID
		if id != "" && idx.first[id] == i {
			out = append(out, i)
		}
	}
	if scratch != nil {
		scratch.unique = out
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
