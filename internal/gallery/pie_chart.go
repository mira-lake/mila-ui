package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var pieChartIDs = []string{"pie-basic", "pie-donut", "pie-metric", "pie-linked"}

func pieChartIndex(id string) int         { return slices.Index(pieChartIDs, id) }
func pieCopy(language, key string) string { return galleryText(language, "pie"+key) }

type pieDemoKey struct {
	Language                string
	Update                  int
	Missing, Zero, Reversed bool
}
type pieCodeKey struct {
	Data                           pieDemoKey
	Index, Mode                    int
	HideReadout, Reduced, Disabled bool
}
type pieChartDemo struct {
	Chart, Empty                                            chart.PieChartState
	Missing, Zero, Reversed, HideReadout, Reduced, Disabled bool
	Mode, Update                                            int
	SelectedID                                              string
	initialized                                             bool
	fixtureKey                                              pieDemoKey
	snapshot                                                chart.PieChartSnapshot
	code                                                    exampleCodeCache[pieCodeKey]
}
type pieChartFamily struct{ Forms, Modules, Previews [4]pieChartDemo }

func pieFixture(update int, missing, zero, reversed bool) chart.PieChartSnapshot {
	data := chart.PieChartSnapshot{}
	for i, name := range []string{"Sol", "Astra", "Terra", "Luna"} {
		value := []float64{42, 28, 18, 12}[i]
		if update%2 == 1 {
			value = []float64{48, 22, 20, 10}[i]
		}
		if zero {
			value = 0
		}
		if missing && i == 2 {
			value = math.NaN()
		}
		data.Items = append(data.Items, chart.PieChartItem{ID: fmt.Sprintf("model-%d", i), Label: name, Value: value})
	}
	if reversed {
		slices.Reverse(data.Items)
	}
	return data
}
func (d *pieChartDemo) prepare(language string) {
	key := pieDemoKey{language, d.Update, d.Missing, d.Zero, d.Reversed}
	if !d.initialized || key != d.fixtureKey {
		d.snapshot = pieFixture(d.Update, d.Missing, d.Zero, d.Reversed)
		if err := d.Chart.Replace(d.snapshot); err != nil {
			panic(err)
		}
		d.fixtureKey, d.initialized = key, true
	}
}
func (d *pieChartDemo) options(index int, language string) chart.PieChartOptions {
	o := chart.PieChartOptions{Label: pieCopy(language, "ChartLabel"), Description: pieCopy(language, "Keys"), Unit: "kToken", Height: 260, Donut: index > 0, ShowTotal: index >= 2, CenterLabel: pieCopy(language, "VisibleTotal"), HideReadout: index == 2 && d.HideReadout, Disabled: d.Disabled, ReduceMotion: d.Reduced, FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) }}
	if d.Mode == 1 {
		o.Loading = true
	}
	if d.Mode == 2 {
		o.Error = lineCopy(language, "Failure")
	}
	if index == 3 {
		o.Description = pieCopy(language, "LinkKeys")
		o.SelectedID = d.SelectedID
		o.OnActivate = func(id string) {
			if d.SelectedID == id {
				d.SelectedID = ""
			} else {
				d.SelectedID = id
			}
		}
	}
	return o
}
func renderPieChart(c *ui.Context, index int, d *pieChartDemo, compact bool) {
	d.prepare(c.Locale())
	o := d.options(index, c.Locale())
	if compact {
		o.Label, o.Description = "", ""
		o.Height, o.HideLegend, o.HideReadout = 96, true, true
		o.ShowTotal, o.ReduceMotion = false, true
	}
	state := &d.Chart
	if d.Mode == 3 {
		state = &d.Empty
	}
	c.Key("pie-chart")
	chart.PieChart(c, state, o)
	if index == 3 && !compact && d.Mode != 3 {
		tok := theme.TokensOf(c)
		detailsLabel := pieCopy(c.Locale(), "Details")
		ui.Column(c.Key("pie-details")).FillWidth().Role(ui.RoleGroup).Label(detailsLabel).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, detailsLabel).FontSize(tok.Typography.Body).FontWeight(600).Grow(1)
				c.Key("pie-clear")
				button.Button(c, pieCopy(c.Locale(), "Clear"), button.Options{
					Style: button.Style{
						Size:     button.Small,
						Variant:  button.Neutral,
						Disabled: d.Disabled || d.SelectedID == "",
					},
				}).Description(detailsLabel).OnClick(func() { d.SelectedID = "" })
			})
			for idx, item := range d.snapshot.Items {
				if d.SelectedID != "" && d.SelectedID != item.ID {
					continue
				}
				value := fmt.Sprintf("%.0f kToken", item.Value)
				if math.IsNaN(item.Value) {
					value = pieCopy(c.Locale(), "MissingValue")
				}
				slot := idx
				if n, err := fmt.Sscanf(item.ID, "model-%d", &slot); n != 1 || err != nil {
					slot = idx
				}
				dotColor := tok.Chart.Series[slot%len(tok.Chart.Series)]
				c.Key("detail-" + item.ID)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(6, 0).Role(ui.RoleGroup).Label(item.Label + " · " + value).Children(func() {
					ui.Box(c).Size(8, 8).Radius(theme.RadiusPill).Background(dotColor).Shrink(0).AccessHidden(true)
					ui.Text(c, item.Label).FontSize(tok.Typography.Body).Grow(1)
					ui.Text(c, value).FontSize(tok.Typography.Body).FontFeatures("tnum").TextColor(tok.Text.Secondary)
				})
			}
		})
	}
}
func (d *pieChartDemo) source(index int, language string) string {
	key := pieCodeKey{pieDemoKey{language, d.Update, d.Missing, d.Zero, d.Reversed}, index, d.Mode, index == 2 && d.HideReadout, d.Reduced, d.Disabled}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one PieChartState per actual chart/window.\n// Adopt snapshots on the UI thread, outside View.\nsnapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{\n")
		if d.Mode != 3 {
			for _, item := range pieFixture(d.Update, d.Missing, d.Zero, d.Reversed).Items {
				value := fmt.Sprintf("%g", item.Value)
				if math.IsNaN(item.Value) {
					value = "math.NaN()"
				}
				fmt.Fprintf(&b, "    {ID: %q, Label: %q, Value: %s},\n", item.ID, item.Label, value)
			}
		}
		b.WriteString("}}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\nc.Key(\"pie-chart\")\nchart.PieChart(c, &model.Chart, chart.PieChartOptions{\n")
		description := pieCopy(language, "Keys")
		if index == 3 {
			description = pieCopy(language, "LinkKeys")
		}
		fmt.Fprintf(&b, "    Label: %q, Description: %q, Unit: \"kToken\", Height: 260,\n    Donut: %t, ShowTotal: %t, CenterLabel: %q,\n", pieCopy(language, "ChartLabel"), description, index > 0, index >= 2, pieCopy(language, "VisibleTotal"))
		if index == 2 {
			fmt.Fprintf(&b, "    HideReadout: %t,\n", d.HideReadout)
		}
		fmt.Fprintf(&b, "    Disabled: %t, ReduceMotion: %t, Loading: %t, Error: %q,\n    FormatValue: func(v float64) string { return fmt.Sprintf(\"%%.0f\", v) },\n", d.Disabled, d.Reduced, d.Mode == 1, map[bool]string{true: lineCopy(language, "Failure")}[d.Mode == 2])
		if index == 3 {
			b.WriteString("    SelectedID: model.SelectedID,\n    OnActivate: func(id string) {\n        if model.SelectedID == id { model.SelectedID = \"\" } else { model.SelectedID = id }\n    },\n")
		}
		b.WriteString("})")
		if index == 3 {
			b.WriteString("\n// The host renders category details from the original snapshot.\ntok := theme.TokensOf(c)\nfor idx, item := range snapshot.Items {\n    if model.SelectedID != \"\" && model.SelectedID != item.ID { continue }\n    slot := idx\n    if n, err := fmt.Sscanf(item.ID, \"model-%d\", &slot); n != 1 || err != nil { slot = idx }\n    dotColor := tok.Chart.Series[slot%len(tok.Chart.Series)]\n    ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(6, 0).Children(func() {\n        ui.Box(c).Size(8, 8).Radius(theme.RadiusPill).Background(dotColor).Shrink(0).AccessHidden(true)\n        ui.Text(c, item.Label).Grow(1)\n        value := fmt.Sprintf(\"%.0f kToken\", item.Value)\n        if math.IsNaN(item.Value) { value = \"—\" }\n        ui.Text(c, value).FontFeatures(\"tnum\")\n    })\n}")
		}
		return b.String()
	})
}
func (s *State) pieChartSections(index int) documentDetail {
	d := &s.PieCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.PieCharts.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: pieCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				ui.Column(c).FillWidth().MaxWidth(620).MinWidth(0).Gap(8).Children(func() { renderPieChart(c, index, d, false) })
			},
			Settings: func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).Wrap().Gap(12).Children(func() {
						if index == 2 {
							checkbox.Checkbox(c, &d.HideReadout, checkbox.Options{Label: pieCopy(c.Locale(), "HideReadout")})
						}
						checkbox.Checkbox(c, &d.Missing, checkbox.Options{Label: lineCopy(c.Locale(), "Missing")})
						checkbox.Checkbox(c, &d.Zero, checkbox.Options{Label: areaCopy(c.Locale(), "Zero")})
						checkbox.Checkbox(c, &d.Reversed, checkbox.Options{Label: barCopy(c.Locale(), "Reverse")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: lineCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: lineCopy(c.Locale(), "Disabled")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for mode := range 4 {
							c.Key(fmt.Sprintf("mode-%d", mode))
							variant := button.Quiet
							if mode == d.Mode {
								variant = button.Neutral
							}
							button.Button(c, lineCopy(c.Locale(), fmt.Sprintf("Mode%d", mode)), button.Options{Style: button.Style{Size: button.Small, Variant: variant}}).OnClick(func() { d.Mode = mode })
						}
						button.Button(c, lineCopy(c.Locale(), "Update"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Update++ })
					})
				})
			},
		}},
		Code: d.source(index, s.locale),
	}
}
func pieChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 303 + index, ID: pieChartIDs[index], Name: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: pieCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "饼环图", Category: "数据展示", Topic: "pie-chart", Guide: "pie-chart", sourceFile: "pie_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.pieChartSections(index) }, render: func(s *State, c *ui.Context, size demoSize) {
		s.renderDocumentDetail(c, s.pieChartSections(index), size.ContentWidth)
	}}
}
