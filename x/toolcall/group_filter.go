package toolcall

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// GroupFilterPriority ranks a category filter by urgency when horizontal
// space is tight. Higher-priority categories appear earlier and remain visible
// outside the overflow menu while lower-priority completed categories fold first.
type GroupFilterPriority uint8

const (
	// GroupFilterCompleted is the default priority for settled categories.
	GroupFilterCompleted GroupFilterPriority = iota
	// GroupFilterRunning marks a category with active in-flight rows.
	GroupFilterRunning
	// GroupFilterFailed marks a category containing one or more failures.
	GroupFilterFailed
	// GroupFilterPending marks a category awaiting a user decision or approval.
	GroupFilterPending
)

// GroupFilter describes one populated category with a stable ID, localized
// name, number of matching rows and optional urgency priority. Counts are local
// to this execution group.
type GroupFilter struct {
	// ID is the stable category identifier matched by GroupState.Includes.
	// Only the first occurrence of each ID participates, even when its
	// count is zero. Later entries cannot override its label or priority.
	ID string
	// Label is the localized display name rendered on the category filter chip.
	Label string
	// Count is the number of matching rows in this execution group.
	Count int
	// Priority ranks urgency when horizontal space folds lower-priority chips into overflow.
	Priority GroupFilterPriority
}

func (f GroupFilter) populated(seen map[string]bool) bool {
	if _, duplicate := seen[f.ID]; duplicate || f.ID == "" {
		return false
	}
	seen[f.ID] = f.Count > 0
	return seen[f.ID]
}

func hasPopulatedFilters(filters []GroupFilter) bool {
	seen := make(map[string]bool)
	for _, f := range filters {
		if f.populated(seen) {
			return true
		}
	}
	return false
}

// Filter returns the selected category ID and registers a reactive dependency
// on the first tracked read. An empty ID shows all rows. Safe on nil or outside
// a window.
func (st *GroupState) Filter() string {
	if st == nil {
		return ""
	}
	return st.ensureFilterSig().Get()
}

// Includes reports whether the current filter or a temporary reveal admits
// this row, registering a reactive dependency on filter and temporary reveal
// changes on the first tracked read. Hosts render admitted rows in their
// original order and count each only in its own category. Safe on nil or
// outside a window.
func (st *GroupState) Includes(id, category string) bool {
	if st == nil {
		return true
	}
	_ = st.ensureRevSig().Get()
	return st.core.Includes(id, category)
}

// With a fixed filter Sync can only add exceptions. Compare the same IDs
// on both sides of Sync so reordering or retiring requests never wakes rows.
func (st *GroupState) admittedRequests(ids []string) int {
	if st.core.Filter() == "" {
		return 0
	}
	n := 0
	for _, id := range ids {
		if st.core.Includes(id, "") {
			n++
		}
	}
	return n
}

func (st *GroupState) copyCoreFilters(filters []GroupFilter) []cardcore.GroupFilter {
	oldLen := len(st.filterBuf)
	st.filterBuf = st.filterBuf[:0]
	for _, f := range filters {
		st.filterBuf = append(st.filterBuf, cardcore.GroupFilter{
			ID:       f.ID,
			Label:    f.Label,
			Count:    f.Count,
			Priority: cardcore.FilterPriority(f.Priority),
		})
	}
	if len(st.filterBuf) < oldLen {
		clear(st.filterBuf[len(st.filterBuf):oldLen])
	}
	if cap(st.filterBuf) > 64 && len(st.filterBuf) < cap(st.filterBuf)/4 {
		st.filterBuf = slices.Clone(st.filterBuf)
	}
	return st.filterBuf
}

func (st *GroupState) syncCheckedSigs(filters []GroupFilter) {
	if st == nil {
		return
	}
	selected := st.core.Filter()
	if st.checkedSigs == nil && len(filters) > 0 {
		st.checkedSigs = make(map[string]*ui.Signal[bool], len(filters))
	}
	live := make(map[string]bool, len(filters))
	for _, f := range filters {
		if !f.populated(live) {
			continue
		}
		want := f.ID == selected
		sig := st.checkedSigs[f.ID]
		if sig == nil {
			st.checkedSigs[f.ID] = ui.NewSignal(want)
		} else if sig.Peek() != want {
			sig.Set(want)
		}
	}
	for id := range st.checkedSigs {
		if !live[id] {
			delete(st.checkedSigs, id)
		}
	}
}

func (st *GroupState) reconcileCheckedSigs() {
	if st == nil {
		return
	}
	selected := st.core.Filter()
	for id, sig := range st.checkedSigs {
		want := id == selected
		if sig.Peek() != want {
			sig.Set(want)
		}
	}
}

func mountToolGroupFilters(
	disclosure *mount.HandoffOnRemoval,
	state *GroupState,
	filters func() []GroupFilter,
	hasActiveFilters ui.Reader[bool],
	filterLabel prop.Text,
	moreLabel prop.Text,
	compactGroup ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
) {
	// The slot doubles as the header spacer when the toolbar is empty.
	empty := func() bool { return !hasActiveFilters.Get() }
	slot := ui.Column().Style(
		s.Align(s.End),
		s.Background(s.Transparent),
		s.Basis(0),
		s.Grow(1),
		s.MinWidth(0),
		s.ZIndex(1),
		s.MarginStart(func() float32 {
			if empty() {
				return 0
			}
			return cardcore.FilterStripMarginStart(compactGroup.Get())
		}),
	).HitTest(paintutil.NoHit)

	opts := toolbar.Options{
		Label:           filterLabel,
		MoreLabel:       moreLabel,
		MoreIcon:        icons.Ellipsis(),
		Size:            button.Small,
		Align:           toolbar.AlignEnd,
		OverflowSummary: toolbar.OverflowSummaryNone,
		OnAction: func(id string) {
			if syncUnavailable() {
				state.reconcileCheckedSigs()
				return
			}
			changed := state.core.ApplyFilterAction(id)
			nextOpen := state.core.Open
			nextFilter := state.core.Filter()
			openSig := state.ensureOpenSig()
			filterSig := state.ensureFilterSig()
			revSig := state.ensureRevSig()

			if changed {
				if openSig.Peek() != nextOpen {
					openSig.Set(nextOpen)
				}
				if filterSig.Peek() != nextFilter {
					filterSig.Set(nextFilter)
				}
				revSig.Set(revSig.Peek() + 1)
			}
			state.reconcileCheckedSigs()
		},
	}

	slot.Children(func() {
		ui.Show(hasActiveFilters.Get, func() {
			// Checked signals are reconciled by Group and OnAction.
			var ordered []cardcore.OrderedFilter
			groups := func() []toolbar.Group {
				_ = state.ensureFilterSig().Get()
				coreFilters := state.copyCoreFilters(filters())
				ordered = cardcore.OrderFilters(ordered, coreFilters, state.core.Filter())
				items := make([]toolbar.Item, len(ordered))
				for i, f := range ordered {
					sig := state.checkedSigs[f.ID]
					b := badge.Item{Count: f.Count, Max: badge.NoMax, Tone: badge.Neutral}
					items[i] = toolbar.Item{
						ID:      f.ID,
						Label:   f.Label,
						Checked: sig,
						Pinned:  f.Pinned,
						Variant: toolbar.VariantFilter,
						Badge:   &b,
					}
				}
				if len(items) == 0 {
					return nil
				}
				return []toolbar.Group{{ID: "categories", Items: items}}
			}

			strip := ui.Box().Style(
				s.Width(s.Fill),
				s.MaxWidth(cardcore.FilterStripWidth(1e6)),
				s.MinWidth(0),
			).HitTest(paintutil.NoHit)
			if disclosure != nil {
				disclosure.WatchWithin(strip)
			}
			strip.Children(func() {
				ui.DynamicOn(func() float32 { return tokens.Get().Typography.Caption }, func(fontSize float32) {
					tbOpts := opts
					tbOpts.FontSize = fontSize
					toolbar.Toolbar(&state.bar, groups, tbOpts).HitTest(paintutil.NoHit)
				})
			})
		})
	})
}
