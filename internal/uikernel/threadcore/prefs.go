package threadcore

import (
	"maps"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
		Order:          kernelbase.StringsClone(p.Order),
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

func itemsAllUniqueNonEmpty(count int, idAt func(int) string) bool {
	if count > 32 {
		seen := make(map[string]struct{}, count)
		for i := range count {
			id := idAt(i)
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
	for i := range count {
		id := idAt(i)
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
				if idAt(j) == id {
					return false
				}
			}
		}
		seen[b1>>6] |= m1
		seen[b2>>6] |= m2
	}
	return true
}

func itemsMatchExactOrder(order []string, count int, idAt func(int) string) bool {
	if len(order) != count {
		return false
	}
	for i := range count {
		if order[i] != idAt(i) {
			return false
		}
	}
	return itemsAllUniqueNonEmpty(count, idAt)
}

func isAlreadyNormalizedSmall(order []string, count int, idAt func(int) string) bool {
	if len(order) > 16 || count > 16 {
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
	for i := range count {
		id := idAt(i)
		if id == "" {
			continue
		}
		if !kernelbase.StringsContains(order, id) {
			return false
		}
	}
	return true
}

// NormalizeCompanionPrefs reconciles p.Order and default-hidden flags against
// count items read via idAt/defaultHiddenAt. Duplicate or empty entries in
// p.Order are compacted, unseen non-empty IDs are appended in declaration order,
// and newly discovered items with defaultHiddenAt(i) == true are recorded in
// p.Hidden without overwriting explicit Hidden entries. Steady-state
// declaration-order inputs allocate zero heap memory.
func NormalizeCompanionPrefs(p *CompanionPrefs, count int, idAt func(int) string, defaultHiddenAt func(int) bool) {
	if p == nil || (count > 0 && idAt == nil) {
		return
	}
	if itemsMatchExactOrder(p.Order, count, idAt) || isAlreadyNormalizedSmall(p.Order, count, idAt) {
		return
	}
	inOrder := make(map[string]bool, len(p.Order)+count)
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
	for i := range count {
		id := idAt(i)
		if id == "" {
			continue
		}
		_, hasHidden := p.Hidden[id]
		newlyDiscovered := !inOrder[id] && !hasHidden
		if !inOrder[id] {
			inOrder[id] = true
			p.Order = append(p.Order, id)
		}
		if newlyDiscovered && defaultHiddenAt != nil && defaultHiddenAt(i) {
			if p.Hidden == nil {
				p.Hidden = make(map[string]bool)
			}
			p.Hidden[id] = true
		}
	}
}

// OrderCompanionItemIndices returns source indices arranged according to
// p.Order, deduplicated by ID with unseen non-empty items appended in
// declaration order. When items already have unique non-empty IDs matching
// p.Order (or p.Order is empty), it returns (nil, true) without allocating so
// callers can reuse their input slice directly.
func OrderCompanionItemIndices(p *CompanionPrefs, count int, idAt func(int) string) (indices []int, inOrder bool) {
	if count <= 0 || idAt == nil {
		return nil, false
	}
	if (p == nil || len(p.Order) == 0) && itemsAllUniqueNonEmpty(count, idAt) {
		return nil, true
	}
	if p != nil && itemsMatchExactOrder(p.Order, count, idAt) {
		return nil, true
	}
	byID := make(map[string]int, count)
	unique := make([]int, 0, count)
	for i := range count {
		id := idAt(i)
		if id == "" {
			continue
		}
		if _, dup := byID[id]; dup {
			continue
		}
		byID[id] = i
		unique = append(unique, i)
	}
	if p == nil || len(p.Order) == 0 {
		return unique, false
	}
	out := make([]int, 0, len(unique))
	added := make(map[string]bool, len(unique))
	for _, id := range p.Order {
		if idx, ok := byID[id]; ok && !added[id] {
			added[id] = true
			out = append(out, idx)
		}
	}
	for _, idx := range unique {
		id := idAt(idx)
		if !added[id] {
			added[id] = true
			out = append(out, idx)
		}
	}
	return out, false
}

// AnyCompanionVisible reports whether at least one item in [0, count) with a
// non-empty ID is visible under p.
func AnyCompanionVisible(p *CompanionPrefs, count int, idAt func(int) string) bool {
	if count <= 0 || idAt == nil {
		return false
	}
	for i := range count {
		if id := idAt(i); id != "" && p.IsVisible(id) {
			return true
		}
	}
	return false
}

// ApplyCompanionSubsetMove reorders the visible subset represented by count
// items by moving index from to index to while preserving the relative slots of
// any cards present in p.Order that are absent from the subset.
func ApplyCompanionSubsetMove(p *CompanionPrefs, count int, idAt func(int) string, from, to int) {
	if p == nil || idAt == nil || from < 0 || from >= count || to < 0 || to >= count || from == to {
		return
	}
	movedIDs := make([]string, count)
	for i := range count {
		movedIDs[i] = idAt(i)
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
