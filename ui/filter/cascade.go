package filter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
)

type cascadeChoiceKey struct{ Field, Option string }

// cascadingPopup delegates hover, pointer ownership, menu dismissal and keyboard
// levels to the native menu. Its parent stays visible while a value panel opens.
func cascadingPopup(c *ui.Context, m ui.MenuParts, toolbar ui.Element, conditions []Condition, fields []Field, o Options, l Labels, selectValue func(Field, string)) {
	style := func(panel ui.Element) {
		_, h := c.Size()
		surface.StylePopover(c, panel).Width(256).MaxHeight(min(float32(320), h*.55)).Padding(8).Gap(2).Radius(16).AttachEdgeMargin(12).FocusRing(false)
		if !c.Preferences().ReduceMotion {
			panel.Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, ExitDuration: 80 * time.Millisecond, Enter: &ui.Motion{Opacity: 0, Scale: .98}, Exit: &ui.Motion{Opacity: 0, Scale: .98}}).AttachedOrigin()
		}
	}
	m.Popup(func(panel ui.Element) {
		style(panel)
		panel.Label(l.Add)
		// Keep an offset sidebar's parent menu within the toolbar's width.
		if o.Stacked || toolbar.Bounds().W < 520 {
			panel.AttachTo(toolbar, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			panel.AttachTo(m.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		ui.Text(c, l.Add).FontSize(13).TextColor(c.Theme().TextMuted).Padding(6, 8)
		for _, f := range fields {
			c.Key(f.ID)
			hint, disabled := fieldHint(c, f, conditions)
			item := m.SubmenuItem().Disabled(disabled || o.Disabled).Description(f.ID)
			cascadeRow(c, item, f.Label, hint, f.Icon, true, false)
			m.Submenu(item, func(child ui.Element) {
				style(child)
				child.Label(f.Label)
				// Native attachment flips when required. Bridge the parent inset
				// (8 DIP plus its border) so the two menu edges meet.
				child.AttachTo(item, ui.AnchorTopEnd, ui.AnchorTopStart).Margin(-9, 0, 0, 0).MarginStart(9)
				if len(f.Options) == 0 {
					ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Padding(8)
				}
				current, _ := fieldCondition(conditions, f.ID)
				for _, v := range f.Options {
					c.Key(cascadeChoiceKey{f.ID, v.ID})
					checked := len(current.Values) == 1 && current.Values[0] == v.ID
					leaf := m.RadioItem(checked).Disabled(disabled || v.Disabled || o.Disabled || o.OnChange == nil).Description(v.ID)
					cascadeRow(c, leaf, v.Label, v.Hint, v.Icon, false, checked)
					leaf.OnClick(func() { selectValue(f, v.ID) })
				}
			})
		}
	})
}

func cascadeRow(c *ui.Context, row ui.Element, label, hint string, icon *ui.SVG, branch, checked bool) {
	row.Label(label).FillWidth().MinWidth(0).Height(32).Padding(7, 10).Gap(8).Radius(8)
	if row.Highlighted() {
		row.Background(c.Theme().SurfaceHover)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
		}
		ui.Text(c, label).FontSize(13).Grow(1).MinWidth(0).SingleLine()
		if hint != "" {
			ui.Text(c, hint).FontSize(12).TextColor(c.Theme().TextMuted).MaxWidth(104).MinWidth(0).SingleLine()
		}
		switch {
		case branch:
			ui.Icon(c, icons.ChevronRight()).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
		case checked:
			ui.Icon(c, icons.Check()).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
		default:
			ui.Box(c).Size(14, 14)
		}
	})
}
