package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type stackedValueStyle struct {
	color  s.Color
	weight s.Weight
}

func resolveStackedValueStyle(tok *theme.Tokens, colorFn func() s.Color) stackedValueStyle {
	if colorFn != nil {
		if resolved := paintutil.TokenColor(tok, colorFn()); resolved.IsSet() && resolved.A != 0 {
			if resolved == tok.Text.Tertiary || resolved == tok.Text.Muted {
				return stackedValueStyle{color: resolved, weight: s.Regular}
			}
			return stackedValueStyle{color: resolved, weight: s.Medium}
		}
	}
	return stackedValueStyle{color: tok.Text.Tertiary, weight: s.Regular}
}

// Keep the bar full-width while placing label, status, quiet numeric readout,
// and optional monospace meta on one aligned header line above it.
func stackedReading(o ReadingRowOptions, tokens ui.Reader[*theme.Tokens], compact bool,
	readReading func() resolvedReading, metaTip prop.Text, bar func()) {
	gap := theme.SpaceMicro
	labelSize := paintutil.BodySize(tokens)
	valueSize := paintutil.CaptionSize(tokens)
	if compact {
		gap = theme.SpaceHairline
		labelSize = paintutil.CaptionSize(tokens)
		valueSize = paintutil.MicroSize(tokens)
	}
	var style stackedValueStyle
	version := readers.VersionMemo(func() bool {
		return updateReading(&style, resolveStackedValueStyle(tokens.Get(), o.ValueColor))
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(gap)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(theme.SpaceInline)).Children(func() {
			label := mount.Text(o.Label, labelSize, s.FontWeight(s.Medium), paintutil.SecondaryText(tokens),
				s.LineHeight(theme.LineHeightCompact), s.MinWidth(0), s.SingleLine(true), s.Shrink(2))
			mount.BindTooltip(label, o.Label)
			if o.Status != nil {
				o.Status()
			}
			ui.Spacer()
			ui.RichText(func() {
				if o.ValueLabel != nil {
					ui.Text(func() string {
						if lbl := o.ValueLabel(); lbl != "" {
							return lbl + " "
						}
						return ""
					}).Style(valueSize, paintutil.MutedText(tokens), s.FontWeight(s.Regular))
				}
				ui.Text(func() string { return readReading().text })
			}).Style(
				valueSize,
				s.MinWidth(0),
				s.MaxWidth(s.Percent(45)),
				s.NoShrink(true),
				s.SingleLine(true),
				s.TextAlign(s.End),
				s.LineHeight(theme.LineHeightCaption),
				s.FontFeatures("tnum"),
				s.TextColor(func() s.Color { version.Get(); return style.color }),
				s.FontWeight(func() s.Weight { version.Get(); return style.weight }),
			).Tooltip(func() string { return readReading().spoken })
			if o.Meta != nil {
				attrs := []s.Attr{
					valueSize,
					s.Font(func() string { return tokens.Get().Typography.MonoFont }),
					paintutil.MutedText(tokens),
					s.LineHeight(theme.LineHeightCaption),
					s.FontFeatures("tnum"),
					s.TextAlign(s.End),
					s.SingleLine(true),
					s.MinWidth(0),
					s.NoShrink(true),
				}
				if metercore.FinitePositive32(o.MetaWidth) {
					attrs = append(attrs, s.Width(o.MetaWidth), s.MaxWidth(s.Percent(40)))
				} else {
					attrs = append(attrs, s.MaxWidth(s.Percent(35)))
				}
				metaEl := ui.Text(o.Meta).Style(attrs...).Tooltip(metaTip)
				if !metercore.FinitePositive32(o.MetaWidth) {
					metaEl.Hidden(func() bool { return o.Meta() == "" })
				}
			}
		})
		bar()
	})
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
			metertrack.UsageMark(tokens, theme.SpaceGroup, theme.CapacityTrackCompactHeight, func() metertrack.UsageInk {
				return metertrack.UsageInk{Raw: readColorOrZero(o.Color), Kind: metercore.ItemUsed}
			})
		})
		entry(o.Reference, func() {
			paintutil.LegendMark(nil, theme.BorderWidthBase*2, capacityGeometry(CapacityBarCompact).Mark,
				func() s.Color { return tokens.Get().Text.Primary })
		})
	})
}
