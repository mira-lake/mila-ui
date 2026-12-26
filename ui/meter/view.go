package meter

import (
	"fmt"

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
	dataReader ui.Reader[*metertrack.Data],
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
) {
	var curHeadline usageHeadlineSnap
	var hasHeadline bool
	headlineVer := readers.VersionMemo(func() bool {
		used := readUsed()
		limit := readLimit()
		unit := prop.ReadText(unitProp)
		loc := i18n.ResolveLocaleIn(c)
		val := used
		capStr := i18n.TextFor(loc, "usageTotalCaption", map[string]any{
			"limit":   metercore.FormatUsageQuantity(limit, unit),
			"percent": fmt.Sprintf("%.1f%%", used/limit*100),
		})
		act := activeIdx.Get()
		d := dataReader.Get()
		if d != nil && act >= 0 && act < len(d.Items) {
			it := d.Items[act]
			val = it.Value
			capStr = i18n.TextFor(loc, "usageCategoryCaption", map[string]any{
				"label":   it.Label,
				"percent": fmt.Sprintf("%.1f%%", val/limit*100),
			})
		}
		next := usageHeadlineSnap{val: val, numText: metercore.FormatUsageNumber(val), caption: capStr}
		if !hasHeadline || next != curHeadline {
			curHeadline = next
			hasHeadline = true
			return true
		}
		return false
	})
	readHeadline := func() usageHeadlineSnap { headlineVer.Get(); return curHeadline }

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Baseline),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		metertrack.MetricText(
			func() string { return readHeadline().numText },
			func() float64 { return readHeadline().val },
		).Style(
			s.FontWeight(s.Semibold),
			s.NoShrink(true),
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)

		if unitProp != nil {
			ui.Text(unitProp).Style(
				s.NoShrink(true),
				paintutil.Caption(tokens),
			).Hidden(func() bool { return unitProp() == "" })
		}

		ui.Text(func() string { return readHeadline().caption }).Style(
			s.MinWidth(0),
			s.Grow(1),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		)
	})
}
