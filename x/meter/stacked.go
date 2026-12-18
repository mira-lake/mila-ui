package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the bar edges stable across rows with different headings and times.
func stackedReading(o ReadingRowOptions, tokens ui.Reader[*theme.Tokens], valueWidth float32,
	reading ui.Reader[resolvedReading], metaTip prop.Text, bar func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(theme.SpaceInline)).Children(func() {
			label := mount.Text(o.Label, paintutil.PrimaryBody(tokens), s.LineHeight(theme.LineHeightCompact),
				s.MinWidth(0), s.MaxLines(2), s.Shrink(1))
			mount.BindTooltip(label, o.Label)
			if o.Status != nil {
				o.Status()
			}
			if o.Meta != nil {
				ui.Spacer()
				ui.Text(o.Meta).Style(paintutil.SecondaryLabel(tokens), s.FontFeatures("tnum"),
					s.MinWidth(0), s.MaxWidth(s.Percent(55)), s.NoShrink(true), s.SingleLine(true)).Tooltip(metaTip)
			}
		})
		bar()
	})
	ui.RichText(func() {
		if o.ValueLabel != nil {
			ui.Text(func() string {
				if label := o.ValueLabel(); label != "" {
					return label + " "
				}
				return ""
			}).Style(paintutil.SecondaryBody(tokens), s.FontWeight(s.Regular))
		}
		ui.Text(func() string { return reading.Get().text })
	}).Style(s.Width(valueWidth), s.MaxWidth(s.Percent(48)), s.MinWidth(0), s.SingleLine(true),
		s.FontSize(func() float32 { return tokens.Get().Typography.Heading }), paintutil.TextColorOrPrimary(tokens, o.ValueColor),
		s.TextAlign(s.End), s.FontWeight(s.Semibold), s.FontFeatures("tnum")).
		Tooltip(func() string { return reading.Get().spoken })
}

// CapacityLegendOptions names the marks shared by a set of capacity bars.
type CapacityLegendOptions struct {
	// Fill describes the observed portion of the bar.
	Fill prop.Text
	// Reference names the optional vertical tick.
	Reference prop.Text
	// Color sets the fill sample to match CapacityBarOptions.Color.
	Color func() s.Color
}

// CapacityLegend shows a compact fill sample and reference tick, each with
// its own label. Omit a label to leave that entry out.
func CapacityLegend(o CapacityLegendOptions) ui.Element {
	root := ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceControl), s.Wrap(true), s.MinWidth(0))
	tokens := paintutil.ObserveTheme(root)
	entry := func(label prop.Text, sample func()) {
		if label == nil {
			return
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceInline), s.MinWidth(0)).
			Hidden(func() bool { return label() == "" }).Children(func() {
			sample()
			ui.Text(label).Style(paintutil.SecondaryLabel(tokens), s.MinWidth(0), s.Shrink(1), s.SingleLine(true)).Tooltip(label)
		})
	}
	return root.Children(func() {
		entry(o.Fill, func() {
			paintutil.LegendMark(tokens, theme.SpaceGroup, theme.CapacityTrackCompactHeight,
				func() s.Color { return capacityInk(tokens, o.Color) })
		})
		entry(o.Reference, func() {
			paintutil.LegendMark(nil, theme.BorderWidthBase*2, capacityGeometry(CapacityBarCompact).Mark,
				func() s.Color { return tokens.Get().Text.Primary })
		})
	})
}
