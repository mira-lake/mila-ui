package descriptions

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func descriptionsFinitePositive(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0
}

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

// Options controls one read-only field list. Compact reduces row
// spacing; Bordered adds a frame, row dividers and a shaded label column.
// Vertical places labels above values. ValueEnd aligns plain values to the
// trailing edge, useful for numeric readings. LabelWidth defaults to 112 DIPs
// and is capped at 42 percent of each field's width.
// MinColumnWidth > 0 enables native flex wrapping: fields prefer this width,
// share the available row and shrink to one column in a narrow container.
type Options struct {
	Label                                 string
	Items                                 []DescriptionItem
	Compact, Bordered, Vertical, ValueEnd bool
	LabelWidth, MinColumnWidth            float32
}

// Descriptions presents related fields through native text and list semantics.
// It owns no data, selection model, clock or actions. Text remains selectable;
// optional Content retains the native behavior of its supplied controls.
func Descriptions(c *ui.Context, o Options) ui.Element {
	tok := theme.TokensOf(c)
	divider := tok.Border.Subtle
	if tok.HighContrast {
		divider = tok.Border.Base
	}
	minColWidth := o.MinColumnWidth
	if !descriptionsFinitePositive(minColWidth) {
		minColWidth = 0
	}
	withIcons := false
	for _, item := range o.Items {
		withIcons = withIcons || item.Icon != nil
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(o.Label)
	if minColWidth > 0 {
		root.Row().Wrap().AlignItems(ui.Stretch).Gap(20)
	}
	if o.Bordered {
		tok.ApplyPanel(root).Clip()
		if minColWidth > 0 {
			root.Gap(1).Background(divider)
		}
	}
	return root.Children(func() {
		for i, item := range o.Items {
			c.Key(item.ID)
			field := ui.Row(c).MinWidth(0).AlignItems(ui.Stretch).Role(ui.RoleListItem).Label(item.Label)
			if minColWidth > 0 {
				field.Basis(minColWidth).Grow(1)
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
				field.Background(tok.Surface.Canvas)
				if minColWidth <= 0 && i < len(o.Items)-1 {
					field.BorderWidth(0, 0, 1, 0).BorderColor(divider)
				}
			}
			field.Children(func() { descriptionField(c, item, o, withIcons, tok, divider) })
		}
	})
}

func descriptionField(c *ui.Context, item DescriptionItem, o Options, withIcons bool, tok theme.Tokens, divider ui.Color) {
	padding, font := float32(10), tok.Typography.Body
	if o.Compact {
		padding, font = 5, tok.Typography.Label
	}
	compactLine := o.Compact && item.SingleLine && item.Detail == "" && !o.Vertical
	if compactLine {
		padding = 4
	}
	labelWidth := o.LabelWidth
	if !descriptionsFinitePositive(labelWidth) {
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
		label.Padding(padding, theme.SpaceControl).Background(tok.Surface.Base)
	}
	if compactLine {
		label.MinHeight(32)
	}
	label.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
			if withIcons {
				ui.Box(c).Size(theme.IconSmall, font*1.5).Shrink(0).Center().AccessHidden(true).Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).AccessHidden(true)
					}
				})
			}
			text := ui.Text(c, item.Label).Grow(1).MinWidth(0).FontSize(font).LineHeight(1.5).TextColor(tok.Text.Muted).Selectable()
			if item.SingleLine {
				text.SingleLine().Tooltip(item.Label)
			}
		})
	})
	if o.Bordered && !o.Vertical && tok.Mode == theme.AppearanceBlack {
		ui.Box(c).Width(theme.BorderWidthBase).AlignSelf(ui.Stretch).Shrink(0).Background(divider).AccessHidden(true)
	}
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
			ui.Text(c, item.Detail).MinWidth(0).FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Muted).Selectable()
		}
	})
}
