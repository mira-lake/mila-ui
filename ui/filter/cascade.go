package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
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
func cascadingPopup(c *ui.Context, env *filterFrame, tok theme.Tokens, m ui.MenuParts, toolbar ui.Element, narrow, editable, reduceMotion bool, available func() bool) {
	panelRadius := tok.Radius.Panel
	unavailableText := localizedIssue(c, filtercore.IssueUnavailableValue)
	style := func(panel ui.Element, width float32) {
		_, h := c.Size()
		surface.StylePopover(c, panel).Width(width).MaxHeight(min(float32(320), h*.55)).Padding(filterPopoverPad).Gap(2).Radius(panelRadius).Clip().AttachEdgeMargin(12).FocusRing(false).Disabled(env.effectiveDisabled)
		if !motion.Reduced(c, reduceMotion) {
			// Native menu panels own their keyboard and pointer hierarchy at
			// the overlay root. Keep the entrance without an unowned exit copy.
			panel.Transition(ui.ElementTransition{Duration: theme.DurationFast, Enter: &ui.Motion{Opacity: 0, Scale: .98}}).AttachedOrigin()
		}
	}
	m.Popup(func(panel ui.Element) {
		tok := theme.TokensOf(c)
		style(panel, 248)
		panel.Label(env.labels.Add)
		// Keep an offset sidebar's parent menu within the toolbar's width.
		if narrow {
			panel.AttachTo(toolbar, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			panel.AttachTo(m.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		facetMenuHeader(c, tok, env.labels.Add)
		for fi := range env.fields {
			f := &env.fields[fi]
			fieldID := f.ID
			c.Key(fieldID)
			hintInfo := filtercore.ComputeFieldHint(&env.fields, fi, &env.conditions, unavailableText, &env.s.core.Scratch)
			hint := fieldHintText(c, hintInfo)
			itemDisabled := env.effectiveDisabled || hintInfo.Disabled
			item := m.SubmenuItem().Disabled(itemDisabled).Description(fieldID)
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
				current, _ := filtercore.FieldCondition(&env.conditions, fieldID)
				for oi := range f.Options {
					v := &f.Options[oi]
					optionID := v.ID
					c.Key("choice:" + fieldID + ":" + optionID)
					row := filtercore.BuildValueRow(env.fields.OptionAt(fi, oi), oi, current, itemDisabled || !editable)
					leaf := m.RadioItem(row.Selected).Disabled(row.Disabled).Description(row.ID)
					cascadeRow(c, tok, leaf, row.Label, row.Hint, v.Icon, false, row.Selected, row.Disabled)
					leaf.OnClick(func() {
						if available() {
							env.chooseValueByID(c, fieldID, optionID)
						}
					})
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
