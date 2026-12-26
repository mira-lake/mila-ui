package messagenavcore

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Kind distinguishes ordinary turns from independently anchored chapters.
type Kind uint8

const (
	// KindTurn marks a user turn's original source position.
	KindTurn Kind = iota
	// KindChapter marks a named stage, including multiple stages within one turn.
	KindChapter
)

// Entry is a UI-independent conversation navigation anchor in source order.
type Entry struct {
	ID       string
	Label    string
	Detail   string
	Meta     string
	Kind     Kind
	Round    int
	Reverted bool
}

// EntryCatalog provides zero-copy indexed access to caller-owned entries
// without allocating mirror slices per frame. IDs must be unique and stable
// across edits and paging. A single empty ID is valid.
type EntryCatalog interface {
	EntryCount() int
	EntryAt(i int) Entry
}

// A projected catalog already contains exactly the eligible entries in
// display order. Resolve an anchor without decoding all earlier labels.
// DisplayEntry returns -1 for a miss.
type projectedCatalog interface {
	EntryCatalog
	DisplayEntry(id string) (int, Entry)
}

// Prefs stores persistent user preferences for Navigator: pinned panel mode
// and reverted-turn inclusion. Its zero value marshals to "{}".
type Prefs struct {
	Pinned          bool `json:"pinned,omitempty"`
	IncludeReverted bool `json:"include_reverted,omitempty"`
}

// TogglePinned returns updated Prefs and whether Pinned changed.
func TogglePinned(current Prefs, next bool) (Prefs, bool) {
	if current.Pinned == next {
		return current, false
	}
	current.Pinned = next
	return current, true
}

// ToggleIncludeReverted returns updated Prefs and whether IncludeReverted changed.
func ToggleIncludeReverted(current Prefs, next bool) (Prefs, bool) {
	if current.IncludeReverted == next {
		return current, false
	}
	current.IncludeReverted = next
	return current, true
}

func findIndexByID(entries EntryCatalog, id string) int {
	i, _ := lookupEntry(entries, id)
	return i
}

func lookupEntry(entries EntryCatalog, id string) (int, Entry) {
	if entries == nil {
		return -1, Entry{}
	}
	if p, ok := entries.(projectedCatalog); ok {
		i, e := p.DisplayEntry(id)
		if i < 0 || i >= p.EntryCount() || e.ID != id {
			return -1, Entry{}
		}
		return i, e
	}
	for i := range entries.EntryCount() {
		if e := entries.EntryAt(i); e.ID == id {
			return i, e
		}
	}
	return -1, Entry{}
}

// DefaultHeight resolves a positive height or falls back to the 320 DIP default.
func DefaultHeight(height float32) float32 {
	h := kernelbase.FiniteOrZero32(height)
	if h <= 0 {
		return 320
	}
	return h
}

// RowLabel formats the list item accessible label for a navigation entry.
func RowLabel(meta, label string) string {
	if meta == "" {
		return label
	}
	if label == "" {
		return meta
	}
	return meta + " · " + label
}

// RowDescription formats the accessible description for a directory row,
// appending the localized reverted tag when reverted is true.
func RowDescription(meta, detail, revertedLabel string, reverted bool) string {
	description := RowLabel(meta, detail)
	if reverted {
		description = RowLabel(description, revertedLabel)
	}
	return description
}

// TurnNumberText formats a turn number for numbered directory rows, returning
// an em dash when round is unavailable (<= 0).
func TurnNumberText(round int) string {
	if round > 0 {
		return strconv.Itoa(round)
	}
	return "—"
}

// TurnNumberDigits returns the digit count needed to measure wide turn numbers
// (>= 100), or 0 when the fixed 16 DIP column width suffices.
func TurnNumberDigits(maxRound int) int {
	if maxRound < 100 {
		return 0
	}
	return len(strconv.Itoa(maxRound))
}
