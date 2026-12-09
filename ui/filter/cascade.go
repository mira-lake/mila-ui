package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// cascadeSubmenuInset bridges the parent popover's inner padding and border.
	cascadeSubmenuInset = filterPopoverPad + theme.BorderWidthBase
	// cascadeSubmenuLeadGap separates the child popover from the parent card.
	cascadeSubmenuLeadGap = cascadeSubmenuInset + theme.SpaceMicro
)

// cascadingPopup delegates hover, pointer ownership, menu dismissal and keyboard
// levels to the native menu. Its parent stays visible while a value panel opens.
func cascadingPopup(c *ui.Context, tok theme.Tokens, m ui.MenuParts, toolbar ui.Element, narrow bool, conditions []Condition, fields []Field, disabled, editable, reduceMotion bool, l Labels, selectValue func(Field, facetRow)) {
	panelRadius := tok.Radius.Panel
	style := func(panel ui.Element, width float32) {
		_, h := c.Size()
		surface.StylePopover(c, panel).Width(width).MaxHeight(min(float32(320), h*.55)).Padding(filterPopoverPad).Gap(2).Radius(panelRadius).Clip().AttachEdgeMargin(12).FocusRing(false).Disabled(disabled)
		if !motion.Reduced(c, reduceMotion) {
			// Native menu panels own their keyboard and pointer hierarchy at
			// the overlay root. Keep the entrance without an unowned exit copy.
			panel.Transition(ui.ElementTransition{Duration: theme.DurationFast, Enter: &ui.Motion{Opacity: 0, Scale: .98}}).AttachedOrigin()
		}
	}
	m.Popup(func(panel ui.Element) {
		tok := theme.TokensOf(c)
		style(panel, 248)
		panel.Label(l.Add)
		// Keep an offset sidebar's parent menu within the toolbar's width.
		if narrow {
			panel.AttachTo(toolbar, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			panel.AttachTo(m.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		facetMenuHeader(c, tok, l.Add)
		for _, f := range fields {
			c.Key(f.ID)
			hint, fieldDisabled := fieldHint(c, f, conditions)
			itemDisabled := disabled || fieldDisabled
			item := m.SubmenuItem().Disabled(itemDisabled).Description(f.ID)
			cascadeRow(c, tok, item, f.Label, hint, f.Icon, true, false, itemDisabled)
			m.Submenu(item, func(child ui.Element) {
				tok := theme.TokensOf(c)
				style(child, 220)
				child.Label(f.Label)
				// Native attachment flips when required. Bridge the parent inset
				// (popover padding + border) plus a breathing gap so the two
				// floating cards separate cleanly without breaking horizontal entry.
				child.AttachTo(item, ui.AnchorTopEnd, ui.AnchorTopStart).Margin(-cascadeSubmenuInset, 0, 0, 0).MarginStart(cascadeSubmenuLeadGap)
				if len(f.Options) == 0 {
					ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).Padding(8)
				}
				current, _ := fieldCondition(conditions, f.ID)
				for _, v := range f.Options {
					c.Key("choice:" + f.ID + ":" + v.ID)
					row := valueRow(v, current, itemDisabled || !editable)
					leaf := m.RadioItem(row.selected).Disabled(row.disabled).Description(row.id)
					cascadeRow(c, tok, leaf, row.label, row.hint, row.icon, false, row.selected, row.disabled)
					leaf.OnClick(func() { selectValue(f, row) })
				}
			})
		}
	})
}

func cascadeRow(c *ui.Context, tok theme.Tokens, row ui.Element, label, hint string, icon *ui.SVG, branch, checked, disabled bool) {
	row.Label(label).FillWidth().MinWidth(0).Height(filterRowHeight).Padding(0, 8).Gap(8).Radius(tok.Radius.Control).AlignItems(ui.Center)
	styleFilterRow(tok, row, checked, row.Highlighted() && !row.IsDisabled(), row.IsDisabled())
	row.Children(func() {
		facetRowChildren(c, tok, label, hint, icon, branch, checked, disabled)
	})
}
