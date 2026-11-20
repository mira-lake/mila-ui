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

// ToolGroupFilter describes one populated category with a stable ID, localized
// name and number of matching rows. Counts are local to this execution group.
type ToolGroupFilter struct {
	ID, Label string
	Count     int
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
	w, _ := c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: 13, Weight: 600})
	return float32(math.Ceil(float64(w))) + 2
}

func (s *ToolGroupState) renderFilters(c *ui.Context, o ToolGroupOptions) {
	t := c.Theme()
	quiet := *t
	quiet.FontSize = 12
	if theme.ModeOf(t) != theme.AppearanceBlack {
		quiet.SurfaceHover = t.Background.Mix(t.Text, .05)
		quiet.SurfacePressed = t.Background.Mix(t.Text, .09)
	}
	slot := ui.Themed(c.Key("filters"), &quiet).Column().AlignItems(ui.End).MarginStart(6).Background(ui.Transparent).Basis(0).Grow(1).MinWidth(0).ZIndex(1).HitTest(filterStripHitTest)
	slot.Children(func() {
		items := make([]toolbar.Item, 0, len(o.Filters))
		for _, f := range o.Filters {
			if f.Count < 1 || f.ID == "" {
				continue
			}
			active := s.filter == f.ID
			items = append(items, toolbar.Item{
				ID: f.ID, Label: f.Label, Checked: &active, Pinned: active, Variant: toolbar.VariantFilter,
				Badge: &badge.BadgeOptions{Count: f.Count, Max: badge.BadgeNoMax, Tone: badge.BadgeNeutral},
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
