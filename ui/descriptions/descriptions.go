package descriptions

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DescriptionItem is one read-only field. ID must be stable and unique within
// the list. Value is caller-formatted, including units or missing-value wording;
// an empty string stays empty. Content, when set, replaces Value and builds
// immediately in the current scope. Detail is optional supporting text.
// FullWidth starts a separate full row in a flowing multicolumn list.
type DescriptionItem struct {
	ID, Label, Value, Detail string
	Content                  func()
	FullWidth                bool
}

// DescriptionsOptions controls one read-only field list. Compact reduces row
// spacing; Bordered adds a frame, row dividers and a shaded label column.
// Vertical places labels above values. ValueEnd aligns plain values to the
// trailing edge, useful for numeric readings. LabelWidth defaults to 112 DIPs
// and is capped at 42 percent of each field's width.
// MinColumnWidth > 0 enables native flex wrapping: fields prefer this width,
// share the available row and shrink to one column in a narrow container.
type DescriptionsOptions struct {
	Label                                 string
	Items                                 []DescriptionItem
	Compact, Bordered, Vertical, ValueEnd bool
	LabelWidth, MinColumnWidth            float32
}

// Descriptions presents related fields through native text and list semantics.
// It owns no data, selection model, clock or actions. Text remains selectable;
// optional Content retains the native behavior of its supplied controls.
func Descriptions(c *ui.Context, o DescriptionsOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(o.Label)
	if o.MinColumnWidth > 0 {
		root.Row().Wrap().AlignItems(ui.Stretch).Gap(20)
	}
	if o.Bordered {
		root.Border(1, c.Theme().Border).Radius(8).Clip()
		if o.MinColumnWidth > 0 {
			root.Gap(1).Background(c.Theme().Border)
		}
	}
	return root.Children(func() {
		for i, item := range o.Items {
			c.Key(item.ID)
			field := ui.Row(c).MinWidth(0).AlignItems(ui.Stretch).Role(ui.RoleListItem).Label(item.Label)
			if o.MinColumnWidth > 0 {
				field.Basis(o.MinColumnWidth).Grow(1)
				if item.FullWidth {
					field.BasisPercent(100)
				}
			} else {
				field.FillWidth()
			}
			if o.Vertical {
				field.Column().Gap(theme.SpaceMicro)
			}
			if o.Bordered {
				field.Background(c.Theme().Background)
				if o.MinColumnWidth <= 0 && i < len(o.Items)-1 {
					field.BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border)
				}
			}
			field.Children(func() { descriptionField(c, item, o) })
		}
	})
}

func descriptionField(c *ui.Context, item DescriptionItem, o DescriptionsOptions) {
	padding, font := float32(10), theme.FontBody
	if o.Compact {
		padding, font = 5, 13
	}
	labelWidth := o.LabelWidth
	if labelWidth <= 0 {
		labelWidth = 112
	}
	label := ui.Column(c).MinWidth(0).Padding(padding, 0)
	if !o.Vertical {
		label.Width(labelWidth).MaxWidthPercent(42).Shrink(0).PaddingEnd(theme.SpaceControl)
	}
	if o.Bordered {
		label.Padding(padding, theme.SpaceControl).Background(c.Theme().Surface)
	}
	label.Children(func() {
		ui.Text(c, item.Label).MinWidth(0).FontSize(font).LineHeight(1.5).TextColor(c.Theme().TextMuted).Selectable()
	})
	value := ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro).Padding(padding, 0)
	if !o.Vertical {
		value.Grow(1)
	} else {
		value.Padding(0, 0, padding, 0)
	}
	if o.Bordered {
		value.Padding(padding, theme.SpaceControl)
	}
	value.Children(func() {
		if item.Content != nil {
			item.Content()
		} else {
			text := ui.Text(c, item.Value).MinWidth(0).FontSize(font).LineHeight(1.5).FontFeatures("tnum").Selectable()
			if o.ValueEnd {
				text.TextAlign(ui.End)
			}
		}
		if item.Detail != "" {
			ui.Text(c, item.Detail).MinWidth(0).FontSize(theme.FontCaption).LineHeight(1.5).TextColor(c.Theme().TextMuted).Selectable()
		}
	})
}
