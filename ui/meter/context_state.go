package meter

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// ContextRef identifies the original program, session, window incarnation and
// confirmed snapshot (or request). Source changes require a new snapshot ID.
type ContextRef struct{ Program, Session, Window, Snapshot, Request, Source string }

// ContextAmount preserves caller formatting and precision. Amount is used for
// capacity geometry and occupancy tone, in the same unit as Window.
// Unknown is not zero.
type ContextAmount struct {
	Known         bool
	Amount        float64
	Text, Quality string
}

// ContextCategory is a non-overlapping estimate from the snapshot's scope.
// ID must be nonempty, unique within the snapshot, and stable across updates.
// Unaddressable categories are displayed without category actions.
// Percent is caller formatted against the maximum window, never category sum.
// Color may be transparent to use the shared theme sequence.
// Readable alone is insufficient: the host must also provide a Read callback.
type ContextCategory struct {
	ID, Name, Percent string
	Value             ContextAmount
	Color             ui.Color
	Readable          bool
}

// ContextSnapshot contains host-owned observations, not collected live data.
// Scope names the program/session; Basis describes the observation basis
// (for example, the latest confirmed snapshot or most recent request).
// At includes time/zone; Detail explains partial/stale coverage. Body describes
// availability independently of totals/categories. CategoriesComparable asserts
// common source, snapshot, unit and non-overlap for charting categories together.
// Readable controls full reading independently of each category.
// Percent optionally supplies host formatting for the same Used/Window reading.
// Remaining is supplied by the host, never inferred from category estimates.
// CategoriesEstimated makes ContextUsage and ContextWindow chart the independent
// readable-content estimate against Window, without reconciling it to Used or
// labelling unfilled space as available. CategoriesComparable is still required.
type ContextSnapshot struct {
	Readable                                             bool
	Ref                                                  ContextRef
	Scope, Basis, At, Detail, Body, Percent, SourceLabel string
	Used, Window, Remaining                              ContextAmount
	Categories                                           []ContextCategory
	CategoriesComparable                                 bool
	CategoriesEstimated                                  bool
}

// ContextRead is an immutable reading intent for the original snapshot. Empty
// Category requests full context; it does not execute a model or compression.
type ContextRead struct {
	Ref      ContextRef
	Category string
}

// ContextCapacityState belongs to one original object/window. Retain it while
// hidden. Updates preserve category disclosure; disposal belongs to the host.
// No Context or Element is retained.
type ContextCapacityState struct {
	snapshot       ContextSnapshot
	open, expanded bool
	anchor         ui.Handle
	focusedRead    ui.Handle
	refGen         uint64 // Advances whenever the displayed reference changes.
}

// NewContextCapacityState initializes once outside rendering.
func NewContextCapacityState(snapshot ContextSnapshot) *ContextCapacityState {
	snapshot.Categories = slices.Clone(snapshot.Categories)
	return &ContextCapacityState{snapshot: snapshot}
}

// Snapshot returns a detached value, including detached categories.
func (s *ContextCapacityState) Snapshot() ContextSnapshot {
	v := s.snapshot
	v.Categories = slices.Clone(v.Categories)
	return v
}

// Update replaces observations on the owning UI thread, normally through the
// original Window.Update. expected must still be current, and the original
// program/session/window cannot change. The host additionally rejects obsolete
// source revisions and requests before publishing. No selection is consulted.
func (s *ContextCapacityState) Update(expected ContextRef, next ContextSnapshot) bool {
	old := s.snapshot.Ref
	if expected != old || next.Ref.Program != old.Program || next.Ref.Session != old.Session || next.Ref.Window != old.Window {
		return false
	}
	if next.Ref != old {
		s.refGen++
	}
	next.Categories = slices.Clone(next.Categories)
	s.snapshot = next
	return true
}

// Close dismisses only local presentation, preserving disclosure preference.
func (s *ContextCapacityState) Close() { s.open = false }

// ContextRatio returns used capacity divided by the window capacity.
// The boolean is false for unknown, non-finite or invalid amounts. Valid ratios
// may exceed one; this function does not clamp over-capacity observations.
func ContextRatio(v ContextSnapshot) (float64, bool) {
	if !v.Used.Known || !v.Window.Known || !contextFinite(v.Used.Amount) || !contextFinite(v.Window.Amount) || v.Used.Amount < 0 || v.Window.Amount <= 0 {
		return 0, false
	}
	ratio := v.Used.Amount / v.Window.Amount
	return ratio, contextFinite(ratio)
}
func contextFinite(v float64) bool { return uimath.IsFinite(v) }

// Open reports whether the capacity popover is currently open.
func (s *ContextCapacityState) Open() bool { return s.open }

// Expanded reports whether category details are currently expanded inside the popover.
func (s *ContextCapacityState) Expanded() bool { return s.expanded }

// AnchorFocused reports whether focus currently resides on the capacity trigger button.
func (s *ContextCapacityState) AnchorFocused(c *ui.Context) bool { return s.anchor.Focused(c) }

// An unformatted quantity must not acquire the integer precision of token counts.
func contextCapacityAmount(v ContextAmount) string {
	if !contextWindowAmountValid(v) {
		return "—"
	}
	if v.Text != "" {
		return v.Text
	}
	return strconv.FormatFloat(v.Amount, 'g', -1, 64)
}
