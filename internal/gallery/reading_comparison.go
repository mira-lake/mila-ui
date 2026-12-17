package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func renderReadingComparison(index int, d *usageDemo, locale string) {
	tok := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup)).Children(func() {
		for i, label := range []string{"Primary", "Weekly"} {
			name := usageCopy(locale, label)
			used := func() float64 {
				v := []float64{54, 33}[i]
				if d.Added.Get() {
					v += 27
				}
				return v
			}
			if index == 14 {
				elapsed := []float64{60, 43}[i]
				meter.ReadingRow(used, 100, meter.ReadingRowOptions{
					Label: prop.Str(name), LabelWidth: 72, ValueWidth: 82, MetaWidth: 112,
					ValueLabel: prop.Str(usageCopy(locale, "ValueLabel")),
					ValueText:  func() string { return fmt.Sprintf("%.0f%%", 100-used()) },
					Meta:       prop.Str(usageCopy(locale, []string{"ResetShort", "ResetLong"}[i])),
					Bar: meter.CapacityBarOptions{Unknown: d.Unknown.Get, Size: meter.CapacityBarCompact,
						Reference: func() *float64 { return &elapsed }, Text: prop.Str(fmt.Sprintf("%s %.0f%%", usageCopy(locale, "Elapsed"), elapsed))},
				})
				continue
			}
			projected := []float64{78, 62}[i]
			actual := func() string {
				if d.Unknown.Get() {
					return "—"
				}
				return fmt.Sprintf("%.0f GB", used())
			}
			forecast := fmt.Sprintf("%s %.0f GB", usageCopy(locale, "Projected"), projected)
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(theme.SpaceControl)).Children(func() {
					ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Medium))
					ui.Text(actual).Style(s.FontFeatures("tnum"), s.FontWeight(s.Semibold))
					ui.Text(forecast).Style(paintutil.Caption(tok), s.FontFeatures("tnum"))
				})
				meter.CapacityBar(used, 100, meter.CapacityBarOptions{Comparison: true, Label: prop.Str(name), Unknown: d.Unknown.Get,
					Projection: func() *float64 { return &projected },
					Text:       func() string { return usageCopy(locale, "Actual") + " " + actual() + " · " + forecast }})
			})
		}
	})
}
