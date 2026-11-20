package segmented

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleChoice styles one native SegmentedBase segment or TabsBase tab.
// It preserves the primitive's distinct radio/tab semantics and keyboard model.
// Wrap the native track/list for narrow containers; labels can wrap within items.
func StyleChoice(c *ui.Context, item ui.Element, selected bool) ui.Element {
	t := c.Theme()
	item.MinHeight(button.Medium.Height()).Padding(8, 12).Radius(t.Radius).MinWidth(0).MaxWidthPercent(100)
	if selected {
		face, edge := t.Accent.Alpha(.14), t.Accent
		if theme.ModeOf(t) == theme.AppearanceBlack {
			face, edge = t.Background, t.TextMuted
		}
		item.Background(face).TextColor(t.Text).FontWeight(600).Border(1, edge)
	} else {
		item.Background(ui.Transparent).TextColor(t.TextMuted).Border(1, ui.Transparent)
	}
	return item
}
