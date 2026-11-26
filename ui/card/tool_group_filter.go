package card

import (
	"cmp"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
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
func (s *ToolGroupState) Filter() string { return s.filter }

// Includes reports whether the current filter or a temporary reveal admits
// this row. Hosts render admitted rows in their original order and count
// each only in its own category.
func (s *ToolGroupState) Includes(id, category string) bool {
	return s.filter == "" || s.filter == category || s.temporary[id]
}

func toolGroupNameWidth(c *ui.Context, label string) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: theme.FontLabel, Weight: 600})
	return float32(math.Ceil(float64(w))) + 2
}

func orderedGroupFilters(filters []ToolGroupFilter) []ToolGroupFilter {
	ordered := make([]ToolGroupFilter, 0, len(filters))
	hasPriority := false
	for _, f := range filters {
		if f.Count < 1 || f.ID == "" {
			continue
		}
		if f.Priority > ToolGroupFilterCompleted {
			hasPriority = true
		}
		ordered = append(ordered, f)
	}
	if hasPriority {
		slices.SortStableFunc(ordered, func(a, b ToolGroupFilter) int {
			return cmp.Compare(b.Priority, a.Priority)
		})
	}
	return ordered
}

func (s *ToolGroupState) renderFilters(c *ui.Context, o ToolGroupOptions, compact bool) {
	t := c.Theme()
	quiet := *t
	quiet.FontSize = theme.FontCaption
	marginStart := float32(6)
	if compact {
		marginStart = 2
	}
	slot := ui.Themed(c.Key("filters"), &quiet).Column().AlignItems(ui.End).MarginStart(marginStart).Background(ui.Transparent).Basis(0).Grow(1).MinWidth(0).ZIndex(1).HitTest(filterStripHitTest)
	slot.Children(func() {
		ordered := orderedGroupFilters(o.Filters)
		items := make([]toolbar.Item, 0, len(ordered))
		for _, f := range ordered {
			active := s.filter == f.ID
			items = append(items, toolbar.Item{
				ID: f.ID, Label: f.Label, Checked: &active, Pinned: active || f.Priority > ToolGroupFilterCompleted, Variant: toolbar.VariantFilter,
				Badge: &badge.Options{Count: f.Count, Max: badge.BadgeNoMax, Tone: badge.BadgeNeutral},
			})
		}
		// Bound the strip even in a wide transcript so the categories stay
		// together and the disclosure retains a generous click target.
		toolbar.Toolbar(c, &s.bar, []toolbar.Group{{ID: "categories", Items: items}}, toolbar.Options{
			Width: min(320, slot.LayoutBounds().W), Label: o.FilterLabel, MoreLabel: o.MoreLabel, MoreIcon: icons.Ellipsis(),
			Size: button.Small, Align: toolbar.AlignEnd, OverflowSummary: toolbar.OverflowSummaryNone,
			OnAction: func(id string) {
				clear(s.temporary)
				if s.filter == id {
					s.filter = ""
				} else {
					s.filter = id
				}
				s.open, s.manualOpen = true, true
			},
		}).HitTest(filterStripHitTest)
	})
}

// Only category buttons and their menu consume pointer input in this strip.
func filterStripHitTest(float32, float32, ui.Rect) bool { return false }
