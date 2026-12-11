package card

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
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

// Filter returns the selected category ID. An empty ID shows all rows.
func (s *ToolGroupState) Filter() string { return s.core.Filter() }

// Includes reports whether the current filter or a temporary reveal admits
// this row. Hosts render admitted rows in their original order and count
// each only in its own category.
func (s *ToolGroupState) Includes(id, category string) bool {
	return s.core.Includes(id, category)
}

func (s *ToolGroupState) copyCoreFilters(filters []ToolGroupFilter) []cardcore.GroupFilter {
	oldLen := len(s.filterBuf)
	s.filterBuf = s.filterBuf[:0]
	for _, f := range filters {
		s.filterBuf = append(s.filterBuf, cardcore.GroupFilter{
			ID:       f.ID,
			Label:    f.Label,
			Count:    f.Count,
			Priority: cardcore.FilterPriority(f.Priority),
		})
	}
	if len(s.filterBuf) < oldLen {
		clear(s.filterBuf[len(s.filterBuf):oldLen])
	}
	if cap(s.filterBuf) > 64 && len(s.filterBuf) < cap(s.filterBuf)/4 {
		s.filterBuf = slices.Clone(s.filterBuf)
	}
	return s.filterBuf
}

func (s *ToolGroupState) buildGroupFilterItems(filters []cardcore.GroupFilter) []toolbar.Item {
	s.ordered = cardcore.OrderFilters(s.ordered, filters, s.core.Filter())
	n := len(s.ordered)
	oldItems := len(s.items)
	if cap(s.items) < n {
		s.items = make([]toolbar.Item, n)
	} else {
		s.items = s.items[:n]
	}
	if cap(s.checked) < n {
		s.checked = make([]bool, n)
	} else {
		s.checked = s.checked[:n]
	}
	if cap(s.badges) < n {
		s.badges = make([]badge.Options, n)
	} else {
		s.badges = s.badges[:n]
	}
	for i, f := range s.ordered {
		s.checked[i] = f.Checked
		s.badges[i] = badge.Options{Count: f.Count, Max: badge.BadgeNoMax, Tone: badge.BadgeNeutral}
		s.items[i] = toolbar.Item{
			ID:      f.ID,
			Label:   f.Label,
			Checked: &s.checked[i],
			Pinned:  f.Pinned,
			Variant: toolbar.VariantFilter,
			Badge:   &s.badges[i],
		}
	}
	if n < oldItems {
		clear(s.items[n:oldItems])
	}
	if cap(s.items) > 64 && n < cap(s.items)/4 {
		s.items = slices.Clone(s.items)
		s.checked = slices.Clone(s.checked)
		s.badges = slices.Clone(s.badges)
		for i := range s.items {
			s.items[i].Checked = &s.checked[i]
			s.items[i].Badge = &s.badges[i]
		}
	}
	return s.items
}

func toolGroupNameWidth(c *ui.Context, owner ui.Element, tok theme.Tokens, label string) float32 {
	cache := ui.Local(owner, "tool-group-name-width", func() textmeasure.Single { return textmeasure.Single{} })
	w := cache.Measure(c, textmeasure.Key{
		Text:   label,
		Font:   tok.Typography.UIFont,
		Size:   tok.Typography.Label,
		Weight: 600,
	})
	return cardcore.CeilNonNegWidth(w) + 2
}

type toolGroupFilterHost struct {
	state      *ToolGroupState
	slotHandle *ui.Handle
	actionFn   func(string)
}

func (s *ToolGroupState) renderFilters(c *ui.Context, root ui.Element, filters []cardcore.GroupFilter, label, more string, compact bool) {
	tok := theme.TokensOf(c)
	marginStart := cardcore.FilterStripMarginStart(compact)
	slot := ui.Column(c.Key("filters")).AlignItems(ui.End).MarginStart(marginStart).Background(ui.Transparent).Basis(0).Grow(1).MinWidth(0).ZIndex(1).HitTest(filterStripHitTest)
	host := ui.Local(root, "tool-group-filter-host", func() toolGroupFilterHost { return toolGroupFilterHost{} })
	host.state = s
	if host.slotHandle == nil {
		host.slotHandle = handlepool.Local(c, root, "filter-slot-handle")
	}
	slot.Bind(host.slotHandle)
	if host.actionFn == nil {
		host.actionFn = func(id string) {
			if host.state == nil {
				return
			}
			if h := host.slotHandle; h != nil {
				if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
					return
				}
			}
			host.state.core.ApplyFilterAction(id)
		}
	}
	slot.Children(func() {
		items := s.buildGroupFilterItems(filters)
		s.groups[0] = toolbar.Group{ID: "categories", Items: items}
		// Bound the strip even in a wide transcript so the categories stay
		// together and the disclosure retains a generous click target.
		toolbar.Toolbar(c, &s.bar, s.groups[:], toolbar.Options{
			FontSize: tok.Typography.Caption,
			Width:    cardcore.FilterStripWidth(slot.LayoutBounds().W), Label: label, MoreLabel: more, MoreIcon: icons.Ellipsis(),
			Size: button.Small, Align: toolbar.AlignEnd, OverflowSummary: toolbar.OverflowSummaryNone,
			OnAction: host.actionFn,
		}).HitTest(filterStripHitTest)
	})
}

// Only category buttons and their menu consume pointer input in this strip.
func filterStripHitTest(x, y float32, r ui.Rect) bool {
	return cardcore.FilterStripHitTest(x, y, r.X, r.Y, r.W, r.H)
}
