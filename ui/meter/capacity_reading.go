package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityReadingOptions supplies a heading, host-formatted reading and track.
// ValueLabel is an optional short qualifier such as "Left". Detail and Meta
// optionally supply leading and trailing single-line captions below the track,
// such as elapsed cycle progress and reset timing. Bar defaults to regular
// size; explicit compact size remains available. Values and reference meaning
// stay host-owned, including consumed versus remaining terminology.
type CapacityReadingOptions struct {
	Label, ValueText, ValueLabel string
	Detail, Meta                 string
	Bar                          CapacityBarOptions
}

// CapacityReading places aligned label/value text above a full-width track,
// with optional single-line Detail and Meta captions below. Text remains
// single-line with native full-text tooltips. Unknown or invalid observations
// replace the value with a dash while preserving any qualifier.
func CapacityReading(c *ui.Context, o CapacityReadingOptions) ui.Element {
	tok := theme.TokensOf(c)
	bar := o.Bar
	_, known := capacityRatio(bar)
	value, reading := metercore.FormatReadingValue(o.ValueText, o.ValueLabel, known)
	bar.Label = o.Label
	if bar.Text == "" {
		bar.Text = reading
	}
	compact := bar.Size == CapacityBarCompact
	gap := theme.SpaceMicro * 2
	fontSize := tok.Typography.Body
	if compact {
		gap = theme.SpaceMicro
		fontSize = tok.Typography.Caption
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(gap)
	disabled, observe := watchDisabled(c, root)
	defer observe()
	bar.ReduceMotion = bar.ReduceMotion || disabled
	hovered := root.Hovered()
	return root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceControl).Children(func() {
			ui.Text(c, o.Label).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(o.Label).FontSize(fontSize).FontWeight(500).LineHeight(theme.LineHeightCaption)
			ui.Row(c).MinWidth(0).MaxWidthPercent(65).Shrink(1).AlignItems(ui.Baseline).Gap(theme.SpaceInline).Children(func() {
				if o.ValueLabel != "" {
					ui.Text(c, o.ValueLabel).MinWidth(0).Shrink(1).SingleLine().Tooltip(reading).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
				}
				ui.Text(c, value).MinWidth(0).Shrink(1).SingleLine().Tooltip(reading).TextAlign(ui.End).FontSize(fontSize).FontWeight(600).FontFeatures("tnum")
			})
		})
		capacityBar(c, ui.Box(c), bar, hovered)
		if o.Detail != "" || o.Meta != "" {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceControl).Children(func() {
				if o.Detail != "" {
					ui.Text(c, o.Detail).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(o.Detail).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
				}
				if o.Meta != "" {
					meta := ui.Text(c, o.Meta).MinWidth(0).Shrink(1).SingleLine().Tooltip(o.Meta).TextAlign(ui.End).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
					if o.Detail != "" {
						meta.MaxWidthPercent(65)
					}
				}
			})
		}
	})
}
