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
	tok := theme.TokensOf(c)
	item.MinHeight(button.Medium.Height()).Padding(8, 12).Radius(tok.Radius.Control).MinWidth(0).MaxWidthPercent(100)
	hovered, pressed := !item.IsDisabled() && item.Hovered(), !item.IsDisabled() && item.Pressed()
	tok.ApplyInteractiveIn(c, item, selected, hovered, pressed).Radius(tok.Radius.Control)
	tok.ConfigureFocusRing(item, false)
	if selected {
		item.TextColor(tok.Selection.Text).FontWeight(600)
	} else {
		item.TextColor(tok.Text.Muted)
	}
	return item
}
