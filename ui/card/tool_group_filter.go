package card

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// ToolGroupFilterPriority ranks a category filter by urgency when horizontal
// space is tight. Higher-priority categories appear earlier and remain visible
// outside the overflow menu while lower-priority completed categories fold first.
type ToolGroupFilterPriority uint8

const (
	// ToolGroupFilterCompleted is the default priority for settled categories.
	ToolGroupFilterCompleted ToolGroupFilterPriority = iota
	// ToolGroupFilterRunning marks a category with active in-flight rows.
	ToolGroupFilterRunning
	// ToolGroupFilterFailed marks a category containing one or more failures.
	ToolGroupFilterFailed
	// ToolGroupFilterPending marks a category awaiting a user decision or approval.
	ToolGroupFilterPending
)

// ToolGroupFilter describes one populated category with a stable ID, localized
// name, number of matching rows and optional urgency priority. Counts are local
// to this execution group.
type ToolGroupFilter struct {
	ID, Label string
	Count     int
	Priority  ToolGroupFilterPriority
}

// Filter returns the selected category ID and registers a reactive dependency
// on the first tracked read. An empty ID shows all rows. Safe on nil or outside
// a window.
func (st *ToolGroupState) Filter() string {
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
func (st *ToolGroupState) Includes(id, category string) bool {
	if st == nil {
		return true
	}
	_ = st.ensureRevSig().Get()
	st.mu.Lock()
	ok := st.core.Includes(id, category)
	st.mu.Unlock()
	return ok
}

func (st *ToolGroupState) copyCoreFiltersLocked(filters []ToolGroupFilter) []cardcore.GroupFilter {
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

func (st *ToolGroupState) syncCheckedSigs(filters []ToolGroupFilter) {
	if st == nil {
		return
	}
	st.mu.Lock()
	selected := st.core.Filter()
	if st.checkedSigs == nil && len(filters) > 0 {
		st.checkedSigs = make(map[string]*ui.Signal[bool], len(filters))
	}
	live := make(map[string]struct{}, len(filters))
	updates := make([]struct {
		sig *ui.Signal[bool]
		val bool
	}, 0, len(filters))
	for _, f := range filters {
		if f.ID == "" || f.Count <= 0 {
			continue
		}
		live[f.ID] = struct{}{}
		want := f.ID == selected
		sig := st.checkedSigs[f.ID]
		if sig == nil {
			st.checkedSigs[f.ID] = ui.NewSignal(want)
		} else if sig.Peek() != want {
			updates = append(updates, struct {
				sig *ui.Signal[bool]
				val bool
			}{sig: sig, val: want})
		}
	}
	for id := range st.checkedSigs {
		if _, ok := live[id]; !ok {
			delete(st.checkedSigs, id)
		}
	}
	st.mu.Unlock()
	for _, u := range updates {
		u.sig.Set(u.val)
	}
}

func (st *ToolGroupState) reconcileCheckedSigs() {
	if st == nil {
		return
	}
	st.mu.Lock()
	selected := st.core.Filter()
	updates := make([]struct {
		sig *ui.Signal[bool]
		val bool
	}, 0, len(st.checkedSigs))
	for id, sig := range st.checkedSigs {
		want := id == selected
		if sig.Peek() != want {
			updates = append(updates, struct {
				sig *ui.Signal[bool]
				val bool
			}{sig: sig, val: want})
		}
	}
	st.mu.Unlock()
	for _, u := range updates {
		u.sig.Set(u.val)
	}
}

func mountToolGroupFilters(
	stateReader ui.Reader[*ToolGroupState],
	readFilters func() []ToolGroupFilter,
	readFilterLabel func() string,
	readMoreLabel func() string,
	compactGroup ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
	readReduce func() bool,
	readOwnDisabled func() bool,
	disOptDyn bool,
	staticDisabled bool,
) {
	slot := ui.Column().Style(
		s.Align(s.End),
		s.Background(s.Transparent),
		s.Basis(0),
		s.Grow(1),
		s.MinWidth(0),
		s.ZIndex(1),
		s.MarginStart(func() float32 {
			return cardcore.FilterStripMarginStart(compactGroup.Get())
		}),
	).HitTest(filterStripHitTest).Hidden(func() bool {
		return stateReader.Get() == nil || len(readFilters()) == 0
	})

	slotSize := slot.Size()

	// Memo builds toolbar groups from reactive filter state. Checked signal
	// reconciliation happens in ToolGroup's sync watch and OnAction so memos
	// never write external signals in owned scope.
	groupsMemo := ui.NewMemoFunc(func() []toolbar.Group {
		st := stateReader.Get()
		if st == nil {
			return nil
		}
		_ = st.ensureFilterSig().Get()
		_ = st.ensureRevSig().Get()
		filters := readFilters()
		if len(filters) == 0 {
			return nil
		}
		st.mu.Lock()
		coreFilters := st.copyCoreFiltersLocked(filters)
		ordered := cardcore.OrderFilters(nil, coreFilters, st.core.Filter())
		items := make([]toolbar.Item, len(ordered))
		for i, f := range ordered {
			sig := st.checkedSigs[f.ID]
			b := badge.Options{Count: f.Count, Max: badge.BadgeNoMax, Tone: badge.BadgeNeutral}
			items[i] = toolbar.Item{
				ID:      f.ID,
				Label:   f.Label,
				Checked: sig,
				Pinned:  f.Pinned,
				Variant: toolbar.VariantFilter,
				Badge:   &b,
			}
		}
		st.mu.Unlock()
		if len(items) == 0 {
			return nil
		}
		return []toolbar.Group{{ID: "categories", Items: items}}
	}, nil)

	barStateFunc := func() *toolbar.State {
		st := stateReader.Get()
		if st == nil {
			return nil
		}
		return &st.bar
	}

	opts := toolbar.Options{
		StateFunc:        barStateFunc,
		FontSizeFunc:     func() float32 { return tokens.Get().Typography.Caption },
		WidthFunc:        func() float32 { return cardcore.FilterStripWidth(slotSize.Get().Width) },
		LabelFunc:        readFilterLabel,
		MoreLabelFunc:    readMoreLabel,
		MoreIcon:         icons.Ellipsis(),
		Size:             button.Small,
		Align:            toolbar.AlignEnd,
		OverflowSummary:  toolbar.OverflowSummaryNone,
		ReduceMotionFunc: readReduce,
		OnAction: func(id string) {
			st := ui.Untrack(stateReader.Get)
			if st == nil {
				return
			}
			if syncUnavailable() {
				st.reconcileCheckedSigs()
				return
			}
			st.mu.Lock()
			changed := st.core.ApplyFilterAction(id)
			nextOpen := st.core.Open
			nextFilter := st.core.Filter()
			openSig := st.ensureOpenSigLocked()
			filterSig := st.ensureFilterSigLocked()
			revSig := st.ensureRevSigLocked()
			st.mu.Unlock()

			if changed {
				if openSig.Peek() != nextOpen {
					openSig.Set(nextOpen)
				}
				if filterSig.Peek() != nextFilter {
					filterSig.Set(nextFilter)
				}
				revSig.Set(revSig.Peek() + 1)
			}
			st.reconcileCheckedSigs()
		},
	}
	if disOptDyn {
		opts.DisabledFunc = readOwnDisabled
	} else {
		opts.Disabled = staticDisabled
	}

	slot.Children(func() {
		toolbar.Toolbar(nil, groupsMemo, opts).HitTest(filterStripHitTest)
	})
}

// Only category buttons and their menu consume pointer input in this strip.
func filterStripHitTest(x, y float32, r ui.Rect) bool {
	return cardcore.FilterStripHitTest(x, y, r.X, r.Y, r.W, r.H)
}
