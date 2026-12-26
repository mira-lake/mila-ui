package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderReadingComparison(index int, d *usageDemo, locale string) {
	tok := theme.TokensOf()
	if index == 16 {
		renderBarStripDemo(d, locale, tok)
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup)).Children(func() {
		if index == 15 {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Wrap(true), s.Gap(theme.SpaceControl)).Children(func() {
				meter.CapacityLegend(meter.CapacityLegendOptions{
					Fill:  prop.Str(usageCopy(locale, "Actual")),
					Color: func() s.Color { return tok.Get().Text.Secondary },
				})
				meter.CapacityLegend(meter.CapacityLegendOptions{
					Fill:      prop.Str(usageCopy(locale, "NearLimitLegend")),
					Reference: prop.Str(usageCopy(locale, "Elapsed")),
					Color:     func() s.Color { return tok.Get().Status.Warning.Mark },
				})
			})
		}
		for i, label := range []string{"Primary", "Weekly"} {
			name := usageCopy(locale, label)
			used := func() float64 {
				base := []float64{54, 33}[i]
				if index == 14 && i == 1 {
					base = 65
				} else if index == 15 && i == 1 {
					base = 93
				}
				if d.Added.Get() {
					base = min(100, base+27)
				}
				return base
			}
			if index == 14 || index == 15 {
				elapsed := []float64{60, 43}[i]
				if index == 14 && i == 1 {
					elapsed = 40
				}
				timeText := fmt.Sprintf("%s %.0f%%", usageCopy(locale, "Elapsed"), elapsed)
				options := meter.ReadingRowOptions{
					Stacked:    index == 15,
					Label:      prop.Str(name),
					ValueLabel: prop.Str(usageCopy(locale, "ValueLabel")),
					ValueText:  func() string { return fmt.Sprintf("%.0f%%", 100-used()) },
					Meta:       prop.Str(usageCopy(locale, []string{"ResetShort", "ResetLong"}[i])),
					Bar: meter.CapacityBarOptions{Unknown: d.Unknown.Get, Size: meter.CapacityBarCompact,
						Reference: func() *float64 { return &elapsed }},
				}
				if options.Stacked {
					options.MetaWidth = 84
					options.ValueColor = func() s.Color {
						if d.Unknown.Get() {
							return s.Color{}
						}
						if 100-used() <= 10 {
							return tok.Get().Status.Warning.Text
						}
						return s.Color{}
					}
					options.Bar.Color = func() s.Color {
						if 100-used() <= 10 {
							return tok.Get().Status.Warning.Mark
						}
						return tok.Get().Text.Secondary
					}
					options.Bar.TextIncludesValue = true
					options.Bar.Text = func() string {
						amount := "—"
						if !d.Unknown.Get() {
							amount = fmt.Sprintf("%.0f%%", used())
						}
						return usageCopy(locale, "Actual") + " " + amount + " · " + timeText
					}
				} else {
					options.Bar.Text = prop.Str(timeText)
					options.LabelWidth, options.ValueWidth, options.MetaWidth = 72, 82, 112
				}
				meter.ReadingRow(used, 100, options)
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

func renderBarStripDemo(d *usageDemo, locale string, tok ui.Reader[*theme.Tokens]) {
	currentLabel := usageCopy(locale, "BarStripCurrent")
	items := func() []meter.BarStripItem {
		curVal := 21.6
		curProj := 36.0
		if d.Added.Get() {
			curVal = 31.4
			curProj = 40.0
		}
		unk := d.Unknown.Get()
		return []meter.BarStripItem{
			{ID: "w1", Label: "11/24", ValueText: "18.4×", Value: 18.4},
			{ID: "w2", Label: "12/01", ValueText: "29.1×", Value: 29.1},
			{ID: "w3", Label: "12/08", ValueText: "9.0×", Value: 9.0, Unknown: unk},
			{ID: "current", Label: currentLabel, ValueText: fmt.Sprintf("%.1f×", curVal), Value: curVal, Projection: curProj},
		}
	}
	selectedSummary := func() string {
		sel := d.Selected.Get()
		for _, it := range items() {
			if it.ID == sel {
				val := it.ValueText
				if it.Unknown {
					val = "—"
				}
				return fmt.Sprintf("%s · %s", it.Label, val)
			}
		}
		return currentLabel
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
		meter.BarStrip(items, meter.BarStripOptions{
			Label:      prop.Str(usageCopy(locale, "BarStripName")),
			SelectedID: d.Selected.Get,
			OnSelect:   d.Selected.Set,
		})
		ui.Text(selectedSummary).Style(paintutil.Caption(tok), s.FontFeatures("tnum"))
	})
}
