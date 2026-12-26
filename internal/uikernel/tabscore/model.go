package tabscore

import (
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
type Rect = kernelbase.Rect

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
	// focusNone leaves focus unchanged.
	focusNone FocusTarget = iota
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
func IndexByID(items TabList, id string) int {
	if items == nil || id == "" {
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
func enabledIndex(items TabList, from int) int {
	if items == nil {
		return -1
	}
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
// back to the enabled tab at s.Index, then the first enabled tab to its right,
// then the first to its left. With no enabled tab, index is 0 and selected is -1.
func ResolveInitialSelection(s *StripState, items TabList, selectedID string) (index, selected, previousIndex int) {
	if s != nil {
		previousIndex = s.Index
	}
	index = -1
	if items != nil && selectedID != "" {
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

// ResolveRevealTarget locates s.RevealID in items, clearing stale IDs when the
// target tab has been removed.
func ResolveRevealTarget(s *StripState, items TabList) (int, bool) {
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
func ReconcileRevealAndFocus(s *StripState, items TabList, in ReconcileInput) ReconcileResult {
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
	searchFocusSelected := items != nil && in.SearchFocusSelectedID != "" &&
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
	if !kernelbase.IsFiniteRect(viewport) || !kernelbase.IsFiniteRect(tab) || viewport.W <= 0 || tab.W <= 0 {
		return 0, false
	}
	// For a wide tab, any position covering the viewport is already revealed.
	left := tab.X - viewport.X
	right := left + (tab.W - viewport.W)
	if left > right {
		left, right = right, left
	}
	delta := max(left, min(float32(0), right))
	if !kernelbase.IsFinite32(delta) {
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
func CanCloseTab(items TabList, id string, stripDisabled, hasOnClose bool) bool {
	if items == nil || stripDisabled || !hasOnClose || id == "" {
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
// against live items by immutable tab ID and rejects out-of-range targets.
func ResolveKeyboardReorder(items TabList, id string, delta int, stripDisabled, hasOnReorder bool) (toIndex int, ok bool) {
	if items == nil || stripDisabled || !hasOnReorder || id == "" || delta == 0 {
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

// FirstVisibleRune returns the first printable non-space base rune in s, or a
// bullet when none exists. Used by text-only tabs compressed below the label
// threshold so tabs never render blank.
func FirstVisibleRune(s string) string {
	for _, r := range s {
		if r != ' ' && unicode.IsPrint(r) && !unicode.IsMark(r) {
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
	return kernelbase.JoinPairMiddleDot(subtitle, attention)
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
	return kernelbase.MovedSourceIndex(slot, from, to)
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
	m.SpaceHairline = kernelbase.PosFiniteOrDefault32(m.SpaceHairline, 2)
	m.SpaceMicro = kernelbase.PosFiniteOrDefault32(m.SpaceMicro, 4)
	m.SpaceInline = kernelbase.PosFiniteOrDefault32(m.SpaceInline, 6)
	m.SpaceTight = kernelbase.PosFiniteOrDefault32(m.SpaceTight, 8)
	m.SpaceControl = kernelbase.PosFiniteOrDefault32(m.SpaceControl, 12)
	m.BorderWidthBase = kernelbase.PosFiniteOrDefault32(m.BorderWidthBase, 1)
	return m
}
