package descriptions

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StatisticOptions places a single formatted value between a label and a note.
type StatisticOptions struct {
	// Label is an optional single-line heading.
	Label prop.Text
	// Detail is supporting text below the value. A non-nil reader preserves
	// one line even when empty, keeping adjacent values aligned.
	Detail prop.Text
	// Color supplies the value ink. Unset or transparent ink uses primary text.
	Color func() s.Color
	// Compact uses section typography for the value.
	Compact bool
	// ValueEnd aligns the label, value, and detail lines to the trailing edge.
	ValueEnd bool
	// InlineLabel places Label quietly before Value on the same baseline,
	// compressing the reading from three lines to two when Detail is present.
	InlineLabel bool
}

// Statistic displays a host-formatted reading with tabular figures. Keep
// units, precision and missing-value text in the input. The value stays on
// one line with its full text in a tooltip. Detail can wrap.
func Statistic[V ui.StringValue](value V, o StatisticOptions) ui.Element {
	read, _, _ := readers.MemoString(value)
	return mountStatistic(read, o)
}

func mountStatistic(value func() string, o StatisticOptions) ui.Element {
	align := s.Start
	if o.ValueEnd {
		align = s.End
	}
	root := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Stretch))
	tokens := paintutil.ObserveTheme(root)
	mountValue := func(extra ...s.Attr) {
		attrs := make([]s.Attr, 0, 7+len(extra))
		attrs = append(attrs,
			paintutil.TextColorOrPrimary(tokens, o.Color),
			s.TextAlign(align),
			s.SingleLine(true),
			s.FontFeatures("tnum"),
			s.FontWeight(s.Semibold),
			s.LineHeight(theme.LineHeightHeading),
			s.FontSize(func() float32 {
				typography := tokens.Get().Typography
				if o.Compact {
					return typography.Section
				}
				return (typography.Heading + typography.Title) / 2
			}),
		)
		attrs = append(attrs, extra...)
		ui.Text(value).Style(attrs...).Tooltip(value)
	}
	return root.Children(func() {
		if o.InlineLabel && o.Label != nil {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Baseline),
				s.Justify(align),
				s.Gap(theme.SpaceInline),
			).Children(func() {
				ui.Text(o.Label).Style(
					paintutil.LabelSize(tokens),
					paintutil.TertiaryText(tokens),
					s.SingleLine(true),
					s.MinWidth(0),
					s.Shrink(2),
				).Tooltip(o.Label).Hidden(func() bool { return o.Label() == "" })
				mountValue(s.MinWidth(0), s.Shrink(1))
			})
		} else {
			if o.Label != nil {
				ui.Text(o.Label).Style(paintutil.LabelSize(tokens), s.TextAlign(align), s.SingleLine(true),
					paintutil.TertiaryText(tokens)).Tooltip(o.Label)
			}
			mountValue()
		}
		if o.Detail != nil {
			ui.Text(o.Detail).Style(paintutil.SecondaryLabel(tokens), s.TextAlign(align), s.FontFeatures("tnum"),
				s.MinHeight(func() float32 { return tokens.Get().Typography.Label * theme.LineHeightCaption }),
				s.LineHeight(theme.LineHeightCaption)).Tooltip(o.Detail)
		}
	})
}
