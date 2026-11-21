package filter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type cascadeChoiceKey struct{ Field, Option string }

// cascadingPopup delegates hover, pointer ownership, menu dismissal and keyboard
// levels to the native menu. Its parent stays visible while a value panel opens.
func cascadingPopup(c *ui.Context, pal filterPalette, m ui.MenuParts, toolbar ui.Element, narrow bool, conditions []Condition, fields []Field, o Options, l Labels, selectValue func(Field, string)) {
	style := func(panel ui.Element, width float32) {
		_, h := c.Size()
		surface.StylePopover(c, panel).Width(width).MaxHeight(min(float32(320), h*.55)).Padding(filterPopoverPad).Gap(2).Radius(theme.RadiusPanel).Clip().AttachEdgeMargin(12).FocusRing(false)
		if !c.Preferences().ReduceMotion {
			// Native menu panels own their keyboard and pointer hierarchy at
			// the overlay root. Keep the entrance without an unowned exit copy.
			panel.Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Enter: &ui.Motion{Opacity: 0, Scale: .98}}).AttachedOrigin()
		}
	}
	header := func(text string) {
		ui.Row(c).FillWidth().Padding(4, 8, 6, 8).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(pal.menuDivider).Children(func() {
			ui.Text(c, text).FontSize(11.5).FontWeight(500).TextColor(pal.menuHeaderInk).SingleLine()
		})
	}
	m.Popup(func(panel ui.Element) {
		style(panel, 248)
		panel.Label(l.Add)
		// Keep an offset sidebar's parent menu within the toolbar's width.
		if narrow {
			panel.AttachTo(toolbar, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			panel.AttachTo(m.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		header(l.Add)
		for _, f := range fields {
			c.Key(f.ID)
			hint, disabled := fieldHint(c, f, conditions)
			itemDisabled := disabled || o.Disabled
			item := m.SubmenuItem().Disabled(itemDisabled).Description(f.ID)
			cascadeRow(c, pal, item, f.Label, hint, f.Icon, true, false, itemDisabled)
			m.Submenu(item, func(child ui.Element) {
				style(child, 220)
				child.Label(f.Label)
				// Native attachment flips when required. Bridge the parent inset
				// (6 DIP padding + 1 DIP border) plus a 4 DIP breathing gap so the
				// two floating cards separate cleanly without breaking horizontal entry.
				child.AttachTo(item, ui.AnchorTopEnd, ui.AnchorTopStart).Margin(-7, 0, 0, 0).MarginStart(11)
				if len(f.Options) == 0 {
					ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Padding(8)
				}
				current, _ := fieldCondition(conditions, f.ID)
				for _, v := range f.Options {
					c.Key(cascadeChoiceKey{f.ID, v.ID})
					checked := len(current.Values) == 1 && current.Values[0] == v.ID
					leafDisabled := disabled || v.Disabled || o.Disabled || o.OnChange == nil
					leaf := m.RadioItem(checked).Disabled(leafDisabled).Description(v.ID)
					cascadeRow(c, pal, leaf, v.Label, v.Hint, v.Icon, false, checked, leafDisabled)
					leaf.OnClick(func() { selectValue(f, v.ID) })
				}
			})
		}
	})
}

func cascadeRow(c *ui.Context, pal filterPalette, row ui.Element, label, hint string, icon *ui.SVG, branch, checked, disabled bool) {
	row.Label(label).FillWidth().MinWidth(0).Height(filterRowHeight).Padding(0, 8).Gap(8).Radius(filterRowRadius).AlignItems(ui.Center)
	styleFilterRowHighlight(c.Theme(), pal, row, row.Highlighted() && !row.IsDisabled())
	row.Children(func() {
		facetRowChildren(c, pal, label, hint, icon, branch, checked, disabled)
	})
}
