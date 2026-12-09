package card

import (
	"math"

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

type toolGroupNameWidthKey struct {
	label     string
	font      string
	labelSize float32
	locale    string
}

type toolGroupNameWidthCache struct {
	valid bool
	key   toolGroupNameWidthKey
	width float32
}

func toolGroupNameWidth(c *ui.Context, owner ui.Element, tok theme.Tokens, label string) float32 {
	key := toolGroupNameWidthKey{
		label:     label,
		font:      tok.Typography.UIFont,
		labelSize: tok.Typography.Label,
		locale:    c.Locale(),
	}
	cache := ui.Local(owner, "tool-group-name-width", func() toolGroupNameWidthCache { return toolGroupNameWidthCache{} })
	if cache != nil && cache.valid && cache.key == key {
		return cache.width
	}
	w, _ := c.MeasureText(0, ui.Span{Text: label, Font: key.font, Size: key.labelSize, Weight: 600})
	width := float32(math.Ceil(float64(w))) + 2
	if cache != nil {
		cache.valid = true
		cache.key = key
		cache.width = width
	}
	return width
}

var toolGroupPriorityBuckets = [...]ToolGroupFilterPriority{
	ToolGroupFilterPending,
	ToolGroupFilterFailed,
	ToolGroupFilterRunning,
	ToolGroupFilterCompleted,
}

func buildGroupFilterItems(filters []ToolGroupFilter, selected string) []toolbar.Item {
	items := make([]toolbar.Item, 0, len(filters))
	appendFilter := func(f ToolGroupFilter) {
		active := selected == f.ID
		items = append(items, toolbar.Item{
			ID:      f.ID,
			Label:   f.Label,
			Checked: &active,
			Pinned:  active || f.Priority > ToolGroupFilterCompleted,
			Variant: toolbar.VariantFilter,
			Badge:   &badge.Options{Count: f.Count, Max: badge.BadgeNoMax, Tone: badge.BadgeNeutral},
		})
	}
	hasPriority := false
	for _, f := range filters {
		if f.Count >= 1 && f.ID != "" && f.Priority > ToolGroupFilterCompleted {
			hasPriority = true
			break
		}
	}
	if !hasPriority {
		for _, f := range filters {
			if f.Count < 1 || f.ID == "" {
				continue
			}
			appendFilter(f)
		}
		return items
	}
	for _, prio := range toolGroupPriorityBuckets {
		for _, f := range filters {
			if f.Count < 1 || f.ID == "" {
				continue
			}
			effective := f.Priority
			if effective > ToolGroupFilterPending {
				effective = ToolGroupFilterPending
			}
			if effective == prio {
				appendFilter(f)
			}
		}
	}
	return items
}

func (s *ToolGroupState) renderFilters(c *ui.Context, filters []ToolGroupFilter, label, more string, compact bool) {
	tok := theme.TokensOf(c)
	marginStart := float32(6)
	if compact {
		marginStart = 2
	}
	slot := ui.Column(c.Key("filters")).AlignItems(ui.End).MarginStart(marginStart).Background(ui.Transparent).Basis(0).Grow(1).MinWidth(0).ZIndex(1).HitTest(filterStripHitTest)
	slot.Children(func() {
		items := buildGroupFilterItems(filters, s.filter)
		// Bound the strip even in a wide transcript so the categories stay
		// together and the disclosure retains a generous click target.
		toolbar.Toolbar(c, &s.bar, []toolbar.Group{{ID: "categories", Items: items}}, toolbar.Options{
			FontSize: tok.Typography.Caption,
			Width:    min(320, slot.LayoutBounds().W), Label: label, MoreLabel: more, MoreIcon: icons.Ellipsis(),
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
