package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityReadingOptions supplies a heading, host-formatted reading and track.
// ValueLabel is an optional short qualifier such as "Left". Bar defaults to
// regular size; explicit compact size remains available. Values and reference
// meaning stay host-owned, including consumed versus remaining terminology.
type CapacityReadingOptions struct {
	Label, ValueText, ValueLabel string
	Bar                          CapacityBarOptions
}

// CapacityReading places aligned label/value text above a full-width track.
// Text remains single-line with native full-text tooltips. Unknown or invalid
// observations replace the value with a dash while preserving any qualifier.
func CapacityReading(c *ui.Context, o CapacityReadingOptions) ui.Element {
	bar := o.Bar
	if bar.Size != CapacityBarCompact && bar.Size != CapacityBarRegular {
		bar.Size = CapacityBarRegular
	}
	value := o.ValueText
	if _, known := capacityRatio(bar); !known {
		value = "—"
	}
	reading := value
	if o.ValueLabel != "" {
		reading = o.ValueLabel + " " + value
	}
	bar.Label = o.Label
	if bar.Text == "" {
		bar.Text = reading
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro * 2)
	hovered := root.Hovered()
	return root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceControl).Children(func() {
			ui.Text(c, o.Label).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(o.Label).FontSize(theme.FontBody).LineHeight(theme.LineHeightCaption)
			valueGroup := ui.Row(c).MinWidth(0).MaxWidthPercent(65).Shrink(1).AlignItems(ui.Baseline).Gap(theme.SpaceInline)
			if o.ValueLabel != "" {
				valueGroup.Width(88)
			}
			valueGroup.Children(func() {
				if o.ValueLabel != "" {
					ui.Text(c, o.ValueLabel).MinWidth(0).MaxWidthPercent(50).Shrink(1).SingleLine().Tooltip(reading).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				}
				text := ui.Text(c, value).MinWidth(0).Shrink(1).SingleLine().Tooltip(reading).TextAlign(ui.End).FontSize(theme.FontBody).FontFeatures("tnum")
				if o.ValueLabel != "" {
					text.Grow(1).Basis(0)
				}
			})
		})
		capacityBar(c, bar, hovered)
	})
}
