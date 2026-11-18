package radio

import "github.com/egoist/mygo/ui"

// Options describes the text and availability of one option in a radio group.
type Options struct {
	Label, Description string
	Disabled           bool
}

// Radio selects value into selected. Place sibling rows inside a labelled
// ui.RadioGroup and key each by its stable option ID. The label and description
// share one target. Selection changes only through native pointer or key input.
func Radio[T comparable](c *ui.Context, selected *T, value T, o Options) ui.Element {
	t := c.Theme()
	binding := selected
	if o.Disabled {
		// Native input may arrive during construction, before Disabled is applied.
		snapshot := *selected
		binding = &snapshot
	}
	row := ui.RadioBase(c, binding, value).Label(o.Label).Description(o.Description).
		Disabled(o.Disabled).FillWidth().MinWidth(0).MinHeight(30).
		Padding(5, 8).Gap(9).Radius(5).AlignItems(ui.Start)
	chosen := *selected == value
	ink, edge := t.Text, t.Border.Mix(t.Text, .31)
	if o.Disabled {
		ink = t.TextMuted
	} else {
		row.Cursor(ui.CursorPointer)
		if chosen {
			edge = t.Focus
			row.Background(t.Focus.Alpha(.075))
		} else if row.Hovered() {
			row.Background(t.Text.Alpha(.04))
		}
	}
	row.Children(func() {
		ui.Box(c).Size(14, 14).Margin(3, 0, 0, 0).Shrink(0).Radius(7).Border(1, edge).Center().AccessHidden(true).Children(func() {
			if chosen {
				ui.Box(c).Size(6, 6).Radius(3).Background(edge)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).AccessHidden(true).Children(func() {
			ui.Text(c, o.Label).MinWidth(0).FontSize(13).FontWeight(500).LineHeight(1.45).TextColor(ink)
			if o.Description != "" {
				ui.Text(c, o.Description).MinWidth(0).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
			}
		})
	})
	return row
}
