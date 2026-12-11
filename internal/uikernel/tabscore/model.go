package tabscore

import (
	"math"
	"unicode"
)

// Variant selects the visual tab strip style used by geometry and layout rules.
type Variant uint8

const (
	// VariantLine selects the underlined strip.
	VariantLine Variant = iota
	// VariantCard selects individually outlined top-rounded cards.
	VariantCard
	// VariantDeck selects floating cards inside an inset rail.
	VariantDeck
	// VariantPlucked selects the transparent underline strip with elastic strings.
	VariantPlucked
)

// OverflowMode selects horizontal scrolling versus uniform width compression.
type OverflowMode uint8

const (
	// OverflowScroll keeps tabs at natural width with horizontal scrolling.
	OverflowScroll OverflowMode = iota
	// OverflowCompress uniformly compresses tab widths down to a compact minimum.
	OverflowCompress
)

// ControlSize selects the compact size ladder for tab close buttons.
type ControlSize uint8

const (
	// ControlMini maps to the 20 DIP micro button size.
	ControlMini ControlSize = iota
	// ControlCompact maps to the 24 DIP compact button size.
	ControlCompact
	// ControlSmall maps to the 28 DIP small button size.
	ControlSmall
)

// Rect is a UI-independent axis-aligned rectangle in DIP coordinates.
type Rect struct {
	X, Y, W, H float32
}

// StripMetrics supplies the spacing and hairline border scale in DIPs.
// Non-positive or non-finite fields fall back to the standard 4-DIP scale.
type StripMetrics struct {
	SpaceHairline   float32
	SpaceMicro      float32
	SpaceInline     float32
	SpaceTight      float32
	SpaceControl    float32
	BorderWidthBase float32
}

// StripOptions holds the layout-relevant strip options.
type StripOptions struct {
	Variant     Variant
	Overflow    OverflowMode
	Compact     bool
	MaxTabWidth float32
	StripInset  float32
}

// TabMeta is the UI-independent projection of one tab strip entry.
type TabMeta struct {
	ID       string
	Label    string
	Subtitle string
	Disabled bool
	Closable bool
	HasIcon  bool
}

// TabList provides zero-copy indexed access to host tab entries.
type TabList interface {
	Len() int
	TabAt(i int) TabMeta
}

// SearchEntryMeta is the UI-independent projection of one recently closed tab entry.
type SearchEntryMeta struct {
	ID       string
	Label    string
	Subtitle string
	HasIcon  bool
}

// SearchEntryList provides zero-copy indexed access to recently closed entries.
type SearchEntryList interface {
	Len() int
	EntryAt(i int) SearchEntryMeta
}

// FocusTarget classifies which strip control should receive recovered focus
// after a tab close, removal, disabling, or search selection.
type FocusTarget uint8

const (
	// FocusNone leaves focus unchanged.
	FocusNone FocusTarget = iota
	// FocusSelectedTab moves focus to the currently selected tab.
	FocusSelectedTab
	// FocusAddButton moves focus to the trailing add-tab button when no enabled tab remains.
	FocusAddButton
)

// StripState owns the UI-independent selection history, reveal scheduling, and
// close-focus recovery state for one tab strip instance.
type StripState struct {
	ShownID            string
	RevealID           string
	Index              int
	Reveal             bool
	SuppressRevealOnce bool
	CloseFocusID       string
}

// RecordCloseFocus remembers id for post-close focus recovery when the closing
// tab currently owns keyboard focus or matches the active page.
func (s *StripState) RecordCloseFocus(id string, focused bool) {
	if s == nil || id == "" {
		return
	}
	if focused || id == s.ShownID {
		s.CloseFocusID = id
	}
}

// MarkRevealForID schedules reveal of id on the next committed geometry pass.
func (s *StripState) MarkRevealForID(id string, immediate bool) {
	if s == nil || id == "" {
		return
	}
	s.RevealID = id
	if immediate {
		s.Reveal = true
	}
}

// WillMeasureReveal reports whether ReconcileRevealAndFocus needs committed
// viewport and target tab bounds on the current frame.
func (s *StripState) WillMeasureReveal(selected int, selectedID string, previousIndex int, hasRevealTarget bool) bool {
	if s == nil {
		return false
	}
	if hasRevealTarget && !s.Reveal {
		return false
	}
	if selected >= 0 && (s.ShownID != selectedID || previousIndex != selected) {
		return false
	}
	return s.Reveal && (hasRevealTarget || selected >= 0)
}

// ReconcileInput supplies the per-frame observations for ReconcileRevealAndFocus.
type ReconcileInput struct {
	Selected              int
	SelectedID            string
	PreviousIndex         int
	HasRevealTarget       bool
	Viewport              Rect
	TargetBounds          Rect
	SearchFocusSelectedID string
	StripDisabled         bool
	WindowHidden          bool
	HasAdd                bool
	HadListFocus          bool
	RetainedListFocus     bool
	HadPanelFocus         bool
	RTL                   bool
}

// ReconcileResult reports the horizontal scroll adjustment, frame scheduling,
// and focus recovery decision computed by ReconcileRevealAndFocus.
type ReconcileResult struct {
	ScrollDelta   float32
	ScheduleFrame bool
	FocusTarget   FocusTarget
}

// IndexByID returns the first index in items whose ID equals id, or -1 when
// id is empty or absent.
func IndexByID[L TabList](items L, id string) int {
	if id == "" {
		return -1
	}
	n := items.Len()
	for i := range n {
		if items.TabAt(i).ID == id {
			return i
		}
	}
	return -1
}

// enabledIndex finds an enabled tab starting at clamped from, searching right
// first and then left. Returns -1 when no enabled tab exists.
func enabledIndex[L TabList](items L, from int) int {
	n := items.Len()
	if n <= 0 {
		return -1
	}
	from = max(0, min(from, n-1))
	for i := from; i < n; i++ {
		if !items.TabAt(i).Disabled {
			return i
		}
	}
	for i := from - 1; i >= 0; i-- {
		if !items.TabAt(i).Disabled {
			return i
		}
	}
	return -1
}

// ResolveInitialSelection reconciles the caller's selectedID against live items
// before native tab input runs. Empty, missing, or disabled selections fall
// back to the nearest enabled neighbor of s.Index (at position, then right,
// then left). Returned index is clamped to 0 when no enabled tab exists while
// selected is -1.
func ResolveInitialSelection[L TabList](s *StripState, items L, selectedID string) (index, selected, previousIndex int) {
	if s != nil {
		previousIndex = s.Index
	}
	index = -1
	if selectedID != "" {
		n := items.Len()
		for i := range n {
			meta := items.TabAt(i)
			if meta.ID == selectedID && !meta.Disabled {
				index = i
				break
			}
		}
	}
	if index < 0 {
		index = enabledIndex(items, previousIndex)
	}
	selected = index
	if index < 0 {
		index = 0
	}
	return index, selected, previousIndex
}

// FinalizeSelection commits the post-input tab index into s, resolves the final
// active ID, and reports whether OnSelect should fire for an explicit user
// activation (including re-clicking the already-selected tab, excluding
// suppressed drag releases and disabled strips).
func FinalizeSelection[L TabList](
	s *StripState,
	items L,
	index, indexBeforeInput int,
	suppressedID string,
	clicked, stripDisabled bool,
) (selected int, selectedID string, fireOnSelect bool) {
	selected = -1
	n := items.Len()
	if n > 0 && index >= 0 && index < n {
		meta := items.TabAt(index)
		if !meta.Disabled {
			selected = index
			selectedID = meta.ID
			if s != nil {
				s.Index = index
			}
			if !stripDisabled && meta.ID != suppressedID && (index != indexBeforeInput || clicked) {
				fireOnSelect = true
			}
		}
	}
	return selected, selectedID, fireOnSelect
}

// ResolveRevealTarget locates s.RevealID in items, clearing stale IDs when the
// target tab has been removed.
func ResolveRevealTarget[L TabList](s *StripState, items L) (int, bool) {
	if s == nil || s.RevealID == "" {
		return -1, false
	}
	if idx := IndexByID(items, s.RevealID); idx >= 0 {
		return idx, true
	}
	s.RevealID = ""
	return -1, false
}

// ReconcileRevealAndFocus advances strip-internal horizontal reveal and
// determines whether keyboard focus must recover to the selected tab or add
// button after tab close, removal, disabling, or search activation.
func ReconcileRevealAndFocus[L TabList](s *StripState, items L, in ReconcileInput) ReconcileResult {
	var res ReconcileResult
	if s == nil {
		return res
	}
	suppressReveal := s.SuppressRevealOnce
	s.SuppressRevealOnce = false
	if in.HasRevealTarget && !s.Reveal {
		s.Reveal = true
		res.ScheduleFrame = true
	} else if in.Selected >= 0 && (s.ShownID != in.SelectedID || in.PreviousIndex != in.Selected) {
		if !suppressReveal || s.ShownID != in.SelectedID {
			// Wait for committed geometry, then reveal only inside this strip.
			// ScrollIntoView would also move an enclosing page on first mount.
			s.Reveal = true
			res.ScheduleFrame = true
		}
	} else if s.Reveal && (in.HasRevealTarget || in.Selected >= 0) {
		if delta, ok := revealScrollDelta(in.Viewport, in.TargetBounds, in.RTL); ok {
			res.ScrollDelta = delta
			s.Reveal = false
			s.RevealID = ""
			if delta != 0 {
				res.ScheduleFrame = true
			}
		}
	} else if in.Selected < 0 && !in.HasRevealTarget {
		s.Reveal = false
		s.RevealID = ""
	}

	closeRemoved := s.CloseFocusID != "" && IndexByID(items, s.CloseFocusID) < 0
	s.CloseFocusID = ""
	lostPanelFocus := false
	if in.HadPanelFocus && s.ShownID != in.SelectedID {
		prev := IndexByID(items, s.ShownID)
		lostPanelFocus = prev < 0 || items.TabAt(prev).Disabled
	}
	searchFocusSelected := in.SearchFocusSelectedID != "" &&
		in.Selected >= 0 && in.Selected < items.Len() &&
		items.TabAt(in.Selected).ID == in.SearchFocusSelectedID
	if !in.StripDisabled && !in.WindowHidden &&
		(searchFocusSelected || closeRemoved || lostPanelFocus || (in.HadListFocus && !in.RetainedListFocus)) {
		if in.Selected >= 0 {
			res.FocusTarget = FocusSelectedTab
		} else if in.HasAdd {
			res.FocusTarget = FocusAddButton
		}
	}
	s.ShownID = in.SelectedID
	return res
}

func revealScrollDelta(viewport, tab Rect, rtl bool) (float32, bool) {
	if !isFiniteRect(viewport) || !isFiniteRect(tab) || viewport.W <= 0 || tab.W <= 0 {
		return 0, false
	}
	delta := float32(0)
	if tab.X < viewport.X {
		delta = tab.X - viewport.X
	} else if tab.X+tab.W > viewport.X+viewport.W {
		delta = tab.X + tab.W - viewport.X - viewport.W
	}
	if !isFinite32(delta) {
		return 0, false
	}
	if rtl {
		delta = -delta
	}
	return delta, true
}

// CanCloseTab re-validates a deferred close action against live items by
// immutable tab ID, requiring the strip to be enabled, OnClose present, and the
// live tab to exist, be enabled, and remain closable.
func CanCloseTab[L TabList](items L, id string, stripDisabled, hasOnClose bool) bool {
	if stripDisabled || !hasOnClose || id == "" {
		return false
	}
	idx := IndexByID(items, id)
	if idx < 0 {
		return false
	}
	meta := items.TabAt(idx)
	return !meta.Disabled && meta.Closable
}

// KeyboardReorderSteps returns the logical index deltas for physical Left and
// Right keyboard reorder shortcuts (mirrored in RTL).
func KeyboardReorderSteps(rtl bool) (leftDelta, rightDelta int) {
	if rtl {
		return 1, -1
	}
	return -1, 1
}

// ResolveKeyboardReorder re-validates a deferred Alt+Shift+Left/Right reorder
// against live items by immutable tab ID and computes its clamped target index.
func ResolveKeyboardReorder[L TabList](items L, id string, delta int, stripDisabled, hasOnReorder bool) (toIndex int, ok bool) {
	if stripDisabled || !hasOnReorder || id == "" || delta == 0 {
		return 0, false
	}
	from := IndexByID(items, id)
	if from < 0 || items.TabAt(from).Disabled {
		return 0, false
	}
	to := from + delta
	if to < 0 || to >= items.Len() || to == from {
		return 0, false
	}
	return to, true
}

// FirstVisibleRune returns the first non-whitespace rune in s, or a bullet
// fallback when s is blank. Used by text-only tabs compressed below the label
// threshold so tabs never render blank.
func FirstVisibleRune(s string) string {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return string(r)
		}
	}
	return "\u2022"
}

// TooltipText formats the multi-line tab tooltip from label, subtitle, and
// attention notice. Returns "" when no supplemental text exists and forceLabel
// is false.
func TooltipText(label, subtitle, attention string, forceLabel bool) string {
	if !forceLabel && subtitle == "" && attention == "" {
		return ""
	}
	tip := label
	if subtitle != "" {
		tip += "\n" + subtitle
	}
	if attention != "" {
		tip += "\n" + attention
	}
	return tip
}

// RowDescription joins subtitle and attention notice for search popover rows.
func RowDescription(subtitle, attention string) string {
	switch {
	case subtitle != "" && attention != "":
		return subtitle + " · " + attention
	case subtitle != "":
		return subtitle
	default:
		return attention
	}
}

// tabAtSlot returns the original tab index occupying a visual slot. The dragged
// tab leaves a gap at the destination while the other tabs keep their order.
func tabAtSlot(slot, from, to int) int {
	if from < 0 {
		return slot
	}
	if slot == to {
		return -1
	}
	if slot > to {
		slot--
	}
	if slot >= from {
		slot++
	}
	return slot
}

// DeckDividerPair returns the original left and right tab indices flanking
// visual boundary slot between slot and slot+1, or ok=false when the slot is
// out of bounds or adjacent to the active drag gap.
func DeckDividerPair(slot, itemCount, dragFrom, dragTo int) (leftIdx, rightIdx int, ok bool) {
	if slot < 0 || slot+1 >= itemCount {
		return -1, -1, false
	}
	leftIdx = tabAtSlot(slot, dragFrom, dragTo)
	rightIdx = tabAtSlot(slot+1, dragFrom, dragTo)
	if leftIdx < 0 || leftIdx >= itemCount || rightIdx < 0 || rightIdx >= itemCount {
		return -1, -1, false
	}
	return leftIdx, rightIdx, true
}

// ShouldDrawDeckDivider reports whether an inactive deck divider should render
// between leftIdx and rightIdx. Dividers suppress next to selected or hovered
// enabled tabs.
func ShouldDrawDeckDivider(leftIdx, rightIdx, selected, index int, leftDisabled, leftHovered, rightDisabled, rightHovered bool) bool {
	onLeft := selected >= 0 && index == leftIdx
	onRight := selected >= 0 && index == rightIdx
	return !onLeft && !onRight &&
		(leftDisabled || !leftHovered) &&
		(rightDisabled || !rightHovered)
}

func normalizeMetrics(m StripMetrics) StripMetrics {
	if !isFinite32(m.SpaceHairline) || m.SpaceHairline <= 0 {
		m.SpaceHairline = 2
	}
	if !isFinite32(m.SpaceMicro) || m.SpaceMicro <= 0 {
		m.SpaceMicro = 4
	}
	if !isFinite32(m.SpaceInline) || m.SpaceInline <= 0 {
		m.SpaceInline = 6
	}
	if !isFinite32(m.SpaceTight) || m.SpaceTight <= 0 {
		m.SpaceTight = 8
	}
	if !isFinite32(m.SpaceControl) || m.SpaceControl <= 0 {
		m.SpaceControl = 12
	}
	if !isFinite32(m.BorderWidthBase) || m.BorderWidthBase <= 0 {
		m.BorderWidthBase = 1
	}
	return m
}

func isFinite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func isFiniteRect(r Rect) bool {
	return isFinite32(r.X) && isFinite32(r.Y) && isFinite32(r.W) && isFinite32(r.H)
}

func finiteOrZero(v float32) float32 {
	if !isFinite32(v) {
		return 0
	}
	return v
}

func nonNegFinite(v float32) float32 {
	if !isFinite32(v) || v < 0 {
		return 0
	}
	return v
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp01(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func clampRange32(v, lo, hi float32) float32 {
	if !isFinite32(v) || v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
