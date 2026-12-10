package threadcore

import (
	"maps"
	"slices"
)

// FilesTreePosition selects which side hosts a docked directory tree or file
// index. The empty zero value normalizes to FilesTreeRight.
type FilesTreePosition string

// Canonical docked directory tree and file index positions.
const (
	FilesTreeRight FilesTreePosition = "right"
	FilesTreeLeft  FilesTreePosition = "left"
)

// NormalizeFilesTreePosition maps empty or unrecognized positions to
// FilesTreeRight while preserving FilesTreeLeft.
func NormalizeFilesTreePosition(pos FilesTreePosition) FilesTreePosition {
	if pos == FilesTreeLeft {
		return FilesTreeLeft
	}
	return FilesTreeRight
}

// DiffSplitPreference selects the preferred diff layout mode.
// The empty zero value normalizes to DiffSplitUnified.
type DiffSplitPreference string

// Canonical diff split preference modes.
const (
	DiffSplitUnified    DiffSplitPreference = "unified"
	DiffSplitSideBySide DiffSplitPreference = "split"
)

// NormalizeDiffSplitPreference maps empty or unrecognized modes to
// DiffSplitUnified while preserving DiffSplitSideBySide.
func NormalizeDiffSplitPreference(mode DiffSplitPreference) DiffSplitPreference {
	if mode == DiffSplitSideBySide {
		return DiffSplitSideBySide
	}
	return DiffSplitUnified
}

// CollabFilter selects whether settled collaboration entries are hidden or
// shown in the collapsible completed section.
type CollabFilter string

// Canonical collaboration filter modes.
const (
	CollabFilterActive CollabFilter = "active"
	CollabFilterAll    CollabFilter = "all"
)

// NormalizeCollabFilter maps empty or unrecognized filter modes to
// CollabFilterActive while preserving CollabFilterAll.
func NormalizeCollabFilter(filter CollabFilter) CollabFilter {
	if filter == CollabFilterAll {
		return CollabFilterAll
	}
	return CollabFilterActive
}

// FilesEditorPrefs stores UI-free code and markdown editor presentation
// preferences. Field layout matches threadpanel.FilesEditorPrefs for zero-cost
// conversion.
type FilesEditorPrefs struct {
	DisableSoftWrap  bool `json:"disable_soft_wrap,omitempty"`
	HideLineNumbers  bool `json:"hide_line_numbers,omitempty"`
	HideIndentGuides bool `json:"hide_indent_guides,omitempty"`
	ShowWhitespace   bool `json:"show_whitespace,omitempty"`
	TabSize          int  `json:"tab_size,omitempty"`
}

// SoftWrap reports whether soft line wrapping is enabled.
func (p FilesEditorPrefs) SoftWrap() bool {
	return !p.DisableSoftWrap
}

// LineNumbers reports whether gutter line numbers are visible.
func (p FilesEditorPrefs) LineNumbers() bool {
	return !p.HideLineNumbers
}

// IndentGuides reports whether vertical indentation guide hairlines are visible.
func (p FilesEditorPrefs) IndentGuides() bool {
	return !p.HideIndentGuides
}

// SetSoftWrap enables or disables soft line wrapping.
func (p *FilesEditorPrefs) SetSoftWrap(on bool) {
	if p == nil {
		return
	}
	p.DisableSoftWrap = !on
}

// SetLineNumbers enables or disables gutter line numbers.
func (p *FilesEditorPrefs) SetLineNumbers(on bool) {
	if p == nil {
		return
	}
	p.HideLineNumbers = !on
}

// SetIndentGuides enables or disables vertical indentation guide hairlines.
func (p *FilesEditorPrefs) SetIndentGuides(on bool) {
	if p == nil {
		return
	}
	p.HideIndentGuides = !on
}

// FilesPrefs stores UI-free layout and editor preferences for the files view.
type FilesPrefs struct {
	TreeClosed        bool
	TreeWidth         float32
	TreePosition      FilesTreePosition
	AutoSave          bool
	FilterChangedOnly bool
	DisablePreview    bool
	Editor            FilesEditorPrefs
}

// EffectiveTreePosition returns the normalized docked directory tree side.
func (p FilesPrefs) EffectiveTreePosition() FilesTreePosition {
	return NormalizeFilesTreePosition(p.TreePosition)
}

// TreeOpen reports whether the wide docked directory tree is enabled.
func (p FilesPrefs) TreeOpen() bool {
	return !p.TreeClosed
}

// PreviewMode reports whether rendered preview is enabled for previewable files.
func (p FilesPrefs) PreviewMode() bool {
	return !p.DisablePreview
}

// ChangesPrefs stores UI-free diff and file-index view preferences.
type ChangesPrefs struct {
	ListMode             bool
	HideTests            bool
	DisableNoiseGrouping bool
	IgnoreWhitespace     bool
	WrapLines            bool
	SplitMode            DiffSplitPreference
	IndexClosed          bool
	IndexWidth           float32
	IndexPosition        FilesTreePosition
}

// SeparateNoiseFiles reports whether generated and lock files are grouped separately.
func (p ChangesPrefs) SeparateNoiseFiles() bool {
	return !p.DisableNoiseGrouping
}

// EffectiveSplitMode returns the normalized diff layout preference.
func (p ChangesPrefs) EffectiveSplitMode() DiffSplitPreference {
	return NormalizeDiffSplitPreference(p.SplitMode)
}

// EffectiveIndexPosition returns the normalized docked file index side.
func (p ChangesPrefs) EffectiveIndexPosition() FilesTreePosition {
	return NormalizeFilesTreePosition(p.IndexPosition)
}

// CollaborationPrefs stores UI-free collaboration filter and runtime-tag
// visibility preferences.
type CollaborationPrefs struct {
	Filter          CollabFilter
	ShowRuntimeTags bool
}

// EffectiveFilter returns the normalized collaboration filter mode.
func (p CollaborationPrefs) EffectiveFilter() CollabFilter {
	return NormalizeCollabFilter(p.Filter)
}

// CompanionPrefs stores UI-free companion-pane ordering and visibility
// preferences. Field layout matches threadpanel.CompanionPrefs for zero-cost
// conversion.
type CompanionPrefs struct {
	UserClosed     bool            `json:"user_closed,omitempty"`
	GlobalDisabled bool            `json:"global_disabled,omitempty"`
	Order          []string        `json:"order,omitempty"`
	Hidden         map[string]bool `json:"hidden,omitempty"`
}

// Clone returns a deep copy of p so mutations on the copy never alias Order or
// Hidden. A nil receiver returns the zero CompanionPrefs.
func (p *CompanionPrefs) Clone() CompanionPrefs {
	if p == nil {
		return CompanionPrefs{}
	}
	return CompanionPrefs{
		UserClosed:     p.UserClosed,
		GlobalDisabled: p.GlobalDisabled,
		Order:          slices.Clone(p.Order),
		Hidden:         maps.Clone(p.Hidden),
	}
}

// IsUserOpen reports whether the docked companion pane is open by user
// preference. A nil or zero-value receiver defaults to true.
func (p *CompanionPrefs) IsUserOpen() bool {
	if p == nil {
		return true
	}
	return !p.UserClosed
}

// SetUserOpen updates the persistent docked companion open preference.
func (p *CompanionPrefs) SetUserOpen(open bool) {
	if p == nil {
		return
	}
	p.UserClosed = !open
}

// IsVisible reports whether card id is enabled for display. A nil receiver
// defaults to visible (true).
func (p *CompanionPrefs) IsVisible(id string) bool {
	if p == nil {
		return true
	}
	return !p.Hidden[id]
}

// SetVisible updates the visibility flag for card id. Empty IDs and nil
// receivers are ignored.
func (p *CompanionPrefs) SetVisible(id string, visible bool) {
	if p == nil || id == "" {
		return
	}
	if p.Hidden == nil {
		p.Hidden = make(map[string]bool)
	}
	p.Hidden[id] = !visible
}

func fnv1aString(s string) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}

func itemsAllUniqueNonEmpty[T any](items []T, idOf func(T) string) bool {
	if len(items) > 32 {
		seen := make(map[string]struct{}, len(items))
		for _, item := range items {
			id := idOf(item)
			if id == "" {
				return false
			}
			if _, dup := seen[id]; dup {
				return false
			}
			seen[id] = struct{}{}
		}
		return true
	}
	var seen [8]uint64
	for i, item := range items {
		id := idOf(item)
		if id == "" {
			return false
		}
		h := fnv1aString(id)
		b1 := h & 511
		b2 := (h >> 9) & 511
		m1 := uint64(1) << (b1 & 63)
		m2 := uint64(1) << (b2 & 63)
		if seen[b1>>6]&m1 != 0 && seen[b2>>6]&m2 != 0 {
			for j := range i {
				if idOf(items[j]) == id {
					return false
				}
			}
		}
		seen[b1>>6] |= m1
		seen[b2>>6] |= m2
	}
	return true
}

func itemsMatchExactOrder[T any](order []string, items []T, idOf func(T) string) bool {
	if len(order) != len(items) {
		return false
	}
	for i, item := range items {
		if order[i] != idOf(item) {
			return false
		}
	}
	return itemsAllUniqueNonEmpty(items, idOf)
}

func isAlreadyNormalizedSmall[T any](order []string, items []T, idOf func(T) string) bool {
	if len(order) > 16 || len(items) > 16 {
		return false
	}
	for i, id := range order {
		if id == "" {
			return false
		}
		for j := range i {
			if order[j] == id {
				return false
			}
		}
	}
	for _, item := range items {
		id := idOf(item)
		if id == "" {
			continue
		}
		if !slices.Contains(order, id) {
			return false
		}
	}
	return true
}

// NormalizeCompanionPrefs reconciles p.Order and default-hidden flags against
// items. Duplicate or empty entries in p.Order are compacted, unseen non-empty
// IDs are appended in declaration order, and newly discovered items with
// defaultHidden(item) == true are recorded in p.Hidden without overwriting
// explicit Hidden entries. Steady-state declaration-order inputs allocate zero
// heap memory.
func NormalizeCompanionPrefs[T any](p *CompanionPrefs, items []T, idOf func(T) string, defaultHidden func(T) bool) {
	if p == nil {
		return
	}
	if itemsMatchExactOrder(p.Order, items, idOf) || isAlreadyNormalizedSmall(p.Order, items, idOf) {
		return
	}
	inOrder := make(map[string]bool, len(p.Order)+len(items))
	needCompact := false
	for _, id := range p.Order {
		if id == "" || inOrder[id] {
			needCompact = true
			continue
		}
		inOrder[id] = true
	}
	if needCompact {
		dedup := make([]string, 0, len(inOrder))
		clear(inOrder)
		for _, id := range p.Order {
			if id == "" || inOrder[id] {
				continue
			}
			inOrder[id] = true
			dedup = append(dedup, id)
		}
		p.Order = dedup
	}
	for _, item := range items {
		id := idOf(item)
		if id == "" {
			continue
		}
		_, hasHidden := p.Hidden[id]
		newlyDiscovered := !inOrder[id] && !hasHidden
		if !inOrder[id] {
			inOrder[id] = true
			p.Order = append(p.Order, id)
		}
		if newlyDiscovered && defaultHidden != nil && defaultHidden(item) {
			if p.Hidden == nil {
				p.Hidden = make(map[string]bool)
			}
			p.Hidden[id] = true
		}
	}
}

// OrderCompanionItems returns items arranged according to p.Order, deduplicated
// by ID with unseen non-empty items appended in declaration order. When items
// already have unique non-empty IDs matching p.Order (or p.Order is empty),
// items is returned directly without allocation.
func OrderCompanionItems[T any](p *CompanionPrefs, items []T, idOf func(T) string) []T {
	if len(items) == 0 {
		return nil
	}
	if (p == nil || len(p.Order) == 0) && itemsAllUniqueNonEmpty(items, idOf) {
		return items
	}
	if p != nil && itemsMatchExactOrder(p.Order, items, idOf) {
		return items
	}
	byID := make(map[string]T, len(items))
	unique := make([]T, 0, len(items))
	for _, item := range items {
		id := idOf(item)
		if id == "" {
			continue
		}
		if _, dup := byID[id]; dup {
			continue
		}
		byID[id] = item
		unique = append(unique, item)
	}
	if p == nil || len(p.Order) == 0 {
		return unique
	}
	out := make([]T, 0, len(unique))
	added := make(map[string]bool, len(unique))
	for _, id := range p.Order {
		if item, ok := byID[id]; ok && !added[id] {
			added[id] = true
			out = append(out, item)
		}
	}
	for _, item := range unique {
		id := idOf(item)
		if !added[id] {
			added[id] = true
			out = append(out, item)
		}
	}
	return out
}

// AnyCompanionVisible reports whether at least one item with a non-empty ID is
// visible under p.
func AnyCompanionVisible[T any](p *CompanionPrefs, items []T, idOf func(T) string) bool {
	for _, item := range items {
		if id := idOf(item); id != "" && p.IsVisible(id) {
			return true
		}
	}
	return false
}

// ApplyCompanionSubsetMove reorders the visible subset represented by ordered
// by moving index from to index to while preserving the relative slots of any
// cards present in p.Order that are absent from ordered.
func ApplyCompanionSubsetMove[T any](p *CompanionPrefs, ordered []T, idOf func(T) string, from, to int) {
	if p == nil || from < 0 || from >= len(ordered) || to < 0 || to >= len(ordered) || from == to {
		return
	}
	movedIDs := make([]string, len(ordered))
	for i, item := range ordered {
		movedIDs[i] = idOf(item)
	}
	moved := movedIDs[from]
	if from < to {
		copy(movedIDs[from:to], movedIDs[from+1:to+1])
	} else {
		copy(movedIDs[to+1:from+1], movedIDs[to:from])
	}
	movedIDs[to] = moved

	present := make(map[string]bool, len(movedIDs))
	for _, id := range movedIDs {
		present[id] = true
	}
	nextOrder := make([]string, 0, max(len(p.Order), len(movedIDs)))
	slot := 0
	for _, id := range p.Order {
		if present[id] {
			if slot < len(movedIDs) {
				nextOrder = append(nextOrder, movedIDs[slot])
				slot++
			}
			continue
		}
		if id != "" {
			nextOrder = append(nextOrder, id)
		}
	}
	for ; slot < len(movedIDs); slot++ {
		nextOrder = append(nextOrder, movedIDs[slot])
	}
	p.Order = nextOrder
}
