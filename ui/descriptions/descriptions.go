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
// Icon decorates the label; lists containing any icon reserve that slot for
// every label. SingleLine ellipsizes the label and plain value while retaining
// their original text for selection, accessibility and tooltips. It does not
// constrain Content or Detail.
type DescriptionItem struct {
	ID, Label, Value, Detail string
	Icon                     *ui.SVG
	Content                  func()
	FullWidth, SingleLine    bool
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
	withIcons := false
	for _, item := range o.Items {
		withIcons = withIcons || item.Icon != nil
	}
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
			field.Children(func() { descriptionField(c, item, o, withIcons) })
		}
	})
}

func descriptionField(c *ui.Context, item DescriptionItem, o DescriptionsOptions, withIcons bool) {
	padding, font := float32(10), theme.FontBody
	if o.Compact {
		padding, font = 5, 13
	}
	compactLine := o.Compact && item.SingleLine && item.Detail == "" && !o.Vertical
	if compactLine {
		padding = 4
	}
	labelWidth := o.LabelWidth
	if labelWidth <= 0 {
		labelWidth = 112
	}
	label := ui.Column(c).MinWidth(0).Padding(padding, 0)
	if !o.Vertical {
		label.Width(labelWidth).MaxWidthPercent(42).Shrink(0).PaddingEnd(theme.SpaceControl)
		if item.SingleLine && item.Detail == "" {
			label.Justify(ui.Center)
		}
	}
	if o.Bordered {
		label.Padding(padding, theme.SpaceControl).Background(c.Theme().Surface)
	}
	if compactLine {
		label.MinHeight(32)
	}
	label.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
			if withIcons {
				ui.Box(c).Size(theme.IconSmall, font*1.5).Shrink(0).Center().AccessHidden(true).Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).TextColor(c.Theme().TextMuted).AccessHidden(true)
					}
				})
			}
			text := ui.Text(c, item.Label).Grow(1).MinWidth(0).FontSize(font).LineHeight(1.5).TextColor(c.Theme().TextMuted).Selectable()
			if item.SingleLine {
				text.SingleLine().Tooltip(item.Label)
			}
		})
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
	if compactLine {
		value.MinHeight(32).Justify(ui.Center)
	}
	value.Children(func() {
		if item.Content != nil {
			item.Content()
		} else {
			text := ui.Text(c, item.Value).MinWidth(0).FontSize(font).LineHeight(1.5).FontFeatures("tnum").Selectable()
			if item.SingleLine {
				text.SingleLine().Tooltip(item.Value)
			}
			if o.ValueEnd {
				text.TextAlign(ui.End)
			}
		}
		if item.Detail != "" {
			ui.Text(c, item.Detail).MinWidth(0).FontSize(theme.FontCaption).LineHeight(1.5).TextColor(c.Theme().TextMuted).Selectable()
		}
	})
}
