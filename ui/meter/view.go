package meter

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type usageHeadlineSnap struct {
	val     float64
	numText string
	caption string
}

func mountUsageInspectionHeadline(
	c *ui.Context,
	readUsed func() float64,
	readLimit func() float64,
	unitProp prop.Text,
	readItems func() []metercore.TrackItem,
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
) {
	var headline usageHeadlineSnap
	version := readers.VersionMemo(func() bool {
		limit := readLimit()
		loc := i18n.ResolveLocaleIn(c)
		val := readUsed()
		var capStr string
		if act := activeIdx.Get(); act >= 0 && act < len(readItems()) {
			it := readItems()[act]
			val = it.Value
			capStr = i18n.TextFor(loc, "usageCategoryCaption", map[string]any{
				"label":   it.Label,
				"percent": fmt.Sprintf("%.1f%%", val/limit*100),
			})
		} else {
			capStr = i18n.TextFor(loc, "usageTotalCaption", map[string]any{
				"limit":   metercore.FormatUsageQuantity(limit, prop.ReadText(unitProp)),
				"percent": fmt.Sprintf("%.1f%%", val/limit*100),
			})
		}
		return updateReading(&headline, usageHeadlineSnap{val: val, numText: metercore.FormatUsageNumber(val), caption: capStr})
	})
	readHeadline := func() usageHeadlineSnap { version.Get(); return headline }

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Baseline),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		metertrack.MetricText(
			func() string { return readHeadline().numText },
			func() float64 {
				// Clear the rolling baseline across changes of category and
				// the return to the total. Only total updates should roll.
				if activeIdx.Get() >= 0 {
					return math.NaN()
				}
				return readHeadline().val
			},
		).Style(
			s.FontWeight(s.Semibold),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(60)),
			s.Shrink(1),
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		).Tooltip(func() string { return readHeadline().numText })

		if unitProp != nil {
			ui.Text(unitProp).Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(25)),
				s.Shrink(1),
				s.SingleLine(true),
				paintutil.Caption(tokens),
			).Tooltip(unitProp).Hidden(func() bool { return unitProp() == "" })
		}

		ui.Text(func() string { return readHeadline().caption }).Style(
			s.MinWidth(0),
			s.Grow(1),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		).Tooltip(func() string { return readHeadline().caption })
	})
}
