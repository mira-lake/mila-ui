package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var pieChartIDs = []string{"pie-basic", "pie-donut", "pie-metric", "pie-linked"}

func pieChartIndex(id string) int         { return stringIndex(pieChartIDs, id) }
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
	chartSettings
	Chart, Empty                chart.PieChartState
	Zero, Reversed, HideReadout *ui.Signal[bool]
	SelectedID                  *ui.Signal[string]
	slots                       map[string]int
	code                        exampleCodeCache
}

func (d *pieChartDemo) init() {
	if d.Mode == nil {
		d.chartSettings = newChartSettings()
		d.Zero, d.Reversed, d.HideReadout = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		d.SelectedID = ui.NewSignal("")
	}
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
		for i, j := 0, len(data.Items)-1; i < j; i, j = i+1, j-1 {
			data.Items[i], data.Items[j] = data.Items[j], data.Items[i]
		}
	}
	return data
}
func (d *pieChartDemo) fixtureKey(language string) pieDemoKey {
	return pieDemoKey{language, d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Reversed.Get()}
}

func (k pieDemoKey) snapshot() chart.PieChartSnapshot {
	return pieFixture(k.Update, k.Missing, k.Zero, k.Reversed)
}

func (d *pieChartDemo) options(index int, language string) chart.PieChartOptions {
	o := chart.PieChartOptions{Label: prop.Str(pieCopy(language, "ChartLabel")), Description: prop.Str(pieCopy(language, "Keys")), Unit: prop.Str("kToken"), Height: 260, Donut: index > 0, ShowTotal: index >= 2, CenterLabel: prop.Str(pieCopy(language, "VisibleTotal")), Loading: d.loading, Error: func() string { return d.failure(language) }, FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) }}

	if index == 3 {
		o.Description = prop.Str(pieCopy(language, "LinkKeys"))
		o.SelectedID = d.SelectedID.Get
		o.OnActivate = func(id string) {
			if d.SelectedID.Peek() == id {
				d.SelectedID.Set("")
			} else {
				d.SelectedID.Set(id)
			}
		}
	}
	return o
}

func renderPieChart(index int, d *pieChartDemo, compact bool) {
	d.init()
	language := ui.Current().Locale()
	readers.WatchAny(func() any { return d.fixtureKey(language) }, func(next, _ any) {
		k := next.(pieDemoKey)
		snapshot := k.snapshot()
		if err := d.Chart.Replace(snapshot); err != nil {
			panic(err)
		}
		// The legend assigns colors in first-seen order. The demo keeps
		// the same categories while changing their values and order.
		if index == 3 && d.slots == nil {
			d.slots = make(map[string]int, len(snapshot.Items))
			for slot, item := range snapshot.Items {
				d.slots[item.ID] = slot
			}
		}
	})
	o := d.options(index, language)
	if compact {
		o.Label, o.Description = nil, nil
		o.Height, o.HideLegend, o.HideReadout = 96, true, true
		o.ShowTotal = false
	}
	mountChart := func() {
		ui.DynamicOn(func() uint8 {
			var bits uint8
			if d.empty() {
				bits |= 1
			}
			if o.HideReadout || index == 2 && d.HideReadout.Get() {
				bits |= 2
			}
			return bits
		}, func(bits uint8) {
			opts := o
			opts.HideReadout = bits&2 != 0
			state := &d.Chart
			if bits&1 != 0 {
				state = &d.Empty
			}
			chart.PieChart(state, opts).Disabled(d.Disabled.Get)
		})
	}
	if compact {
		galleryWithReduced(prop.True, mountChart, style.Width(style.Fill), style.MinWidth(0))
	} else {
		galleryWithReduced(d.Reduced, mountChart, style.Width(style.Fill), style.MinWidth(0))
	}
	if index == 3 && !compact {
		ui.Show(func() bool { return !d.empty() }, func() { d.details(language) })
	}
}

type pieDetailRow struct {
	id, label, value string
	slot             int
}

func (r pieDetailRow) color(tok *theme.Tokens) style.Color {
	return tok.Chart.Series[r.slot%len(tok.Chart.Series)]
}

func pieDetailRows(items []chart.PieChartItem, slots map[string]int, selected, language string) []pieDetailRow {
	var rows []pieDetailRow
	for idx, item := range items {
		if selected != "" && selected != item.ID {
			continue
		}
		slot, ok := slots[item.ID]
		if !ok {
			slot = idx
		}
		var value string
		if math.IsNaN(item.Value) {
			value = pieCopy(language, "MissingValue")
		} else {
			value = fmt.Sprintf("%.0f kToken", item.Value)
		}
		rows = append(rows, pieDetailRow{id: item.ID, label: item.Label, value: value, slot: slot})
	}
	return rows
}

func (d *pieChartDemo) details(language string) {
	title := pieCopy(language, "Details")
	tokens := theme.TokensOf()
	body := paintutil.BodySize(tokens)
	ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(title).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(title).Style(body, style.FontWeight(600), style.Grow(1))
			button.Button(pieCopy(language, "Clear"), button.Options{Style: button.Style{
				Size: button.Small, Variant: button.Neutral,
			}}).Disabled(func() bool { return d.Disabled.Get() || d.SelectedID.Get() == "" }).Description(title).OnClick(setText(d.SelectedID, ""))
		})
		var curItems []chart.PieChartItem
		itemsVer := memoVersion(func() bool {
			curItems = d.fixtureKey(language).snapshot().Items
			return true
		})
		type details struct {
			ids  []string
			rows map[string]pieDetailRow
		}
		var curSnap *details
		snapVer := memoVersion(func() bool {
			itemsVer.Get()
			rows := pieDetailRows(curItems, d.slots, d.SelectedID.Get(), language)
			view := &details{ids: make([]string, len(rows)), rows: make(map[string]pieDetailRow, len(rows))}
			for i, row := range rows {
				view.ids[i], view.rows[row.id] = row.id, row
			}
			curSnap = view
			return true
		})
		snapshot := func() *details { snapVer.Get(); return curSnap }
		ui.For(func() []string { return snapshot().ids }, stringKey, func(id string) {
			var curRow pieDetailRow
			var hasRow bool
			rowVer := memoVersion(func() bool {
				next := snapshot().rows[id]
				if !hasRow || next != curRow {
					curRow, hasRow = next, true
					return true
				}
				return false
			})
			row := func() pieDetailRow { rowVer.Get(); return curRow }
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(6, 0)).Role(ui.RoleGroup).Label(func() string {
				item := row()
				return item.label + " · " + item.value
			}).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Shrink(0), style.Background(func() style.Color {
					return row().color(tokens.Get())
				})).AccessHidden(true)
				ui.Text(func() string { return row().label }).Style(body, style.Grow(1))
				ui.Text(func() string { return row().value }).Style(body, style.FontFeatures("tnum"), paintutil.SecondaryText(tokens))
			})
		})
	})
}

func (d *pieChartDemo) source(index int, language string) string {
	d.init()
	key := pieCodeKey{d.fixtureKey(language), index, d.Mode.Get(), index == 2 && d.HideReadout.Get(), d.Reduced.Get(), d.Disabled.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	var b strings.Builder
	b.WriteString("// Retain one PieChartState per actual chart/window.\n// Adopt snapshots on the UI thread, outside View.\nsnapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{\n")
	if d.Mode.Get() != 3 {
		for _, item := range pieFixture(d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Reversed.Get()).Items {
			value := fmt.Sprintf("%g", item.Value)
			if math.IsNaN(item.Value) {
				value = "math.NaN()"
			}
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Value: %s},\n", item.ID, item.Label, value)
		}
	}
	b.WriteString("}}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n")
	if index == 3 {
		b.WriteString("selected := ui.NewSignal(\"\")\n")
	}
	b.WriteString("\n// View\n")
	description := pieCopy(language, "Keys")
	if index == 3 {
		description = pieCopy(language, "LinkKeys")
	}
	loadStr := "prop.False"
	if d.Mode.Get() == 1 {
		loadStr = "prop.True"
	}
	var callBuf strings.Builder
	callBuf.WriteString("chart.PieChart(&model.Chart, chart.PieChartOptions{\n")
	fmt.Fprintf(&callBuf, "    Label: prop.Str(%q), Description: prop.Str(%q), Unit: prop.Str(\"kToken\"), Height: 260,\n    Donut: %t, ShowTotal: %t, CenterLabel: prop.Str(%q),\n", pieCopy(language, "ChartLabel"), description, index > 0, index >= 2, pieCopy(language, "VisibleTotal"))
	if index == 2 {
		fmt.Fprintf(&callBuf, "    HideReadout: %t,\n", d.HideReadout.Get())
	}
	fmt.Fprintf(&callBuf, "    Loading: %s, Error: prop.Str(%q),\n    FormatValue: func(v float64) string { return fmt.Sprintf(\"%%.0f\", v) },\n", loadStr, map[bool]string{true: lineCopy(language, "Failure")}[d.Mode.Get() == 2])
	if index == 3 {
		callBuf.WriteString(`    SelectedID: selected.Get,
    OnActivate: func(id string) {
        if selected.Peek() == id { selected.Set("") } else { selected.Set(id) }
    },
`)
	}
	callBuf.WriteString("})")
	if d.Disabled.Get() {
		callBuf.WriteString(".Disabled(true)")
	}
	call := callBuf.String()
	if d.Reduced.Get() {
		call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
	}
	b.WriteString(call)
	if index == 3 {
		b.WriteString(`
// Match the legend's first-seen order in this initial snapshot.
for slot, item := range snapshot.Items {
    ui.Show(func() bool { return selected.Get() == "" || selected.Get() == item.ID }, func() {
        dotColor := theme.Color(func(tok *theme.Tokens) style.Color {
            return tok.Chart.Series[slot%len(tok.Chart.Series)]
        })
        ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(6, 0)).Children(func() {
            ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(dotColor), style.Shrink(0)).AccessHidden(true)
            ui.Text(item.Label).Style(style.Grow(1))
            value := fmt.Sprintf("%.0f kToken", item.Value)
            if math.IsNaN(item.Value) { value = "—" }
            ui.Text(value).Style(style.FontFeatures("tnum"))
        })
    })
}`)
	}
	return d.code.store(key, b.String())

}
func (s *State) pieChartSections(index int) documentDetail {
	d := &s.PieCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.PieCharts.Modules[index]
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: pieCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(620), style.MinWidth(0), style.Gap(8)).Children(func() { renderPieChart(index, d, false) })
			},
			Settings: func() {
				lang := ui.Current().Locale()
				d.controls(func() {
					if index == 2 {
						checkbox.Checkbox(d.HideReadout, checkbox.Options{Label: prop.Str(pieCopy(lang, "HideReadout"))})
					}
					checkbox.Checkbox(d.Missing, checkbox.Options{Label: prop.Str(lineCopy(lang, "Missing"))})
					checkbox.Checkbox(d.Zero, checkbox.Options{Label: prop.Str(areaCopy(lang, "Zero"))})
					checkbox.Checkbox(d.Reversed, checkbox.Options{Label: prop.Str(barCopy(lang, "Reverse"))})
				}, nil)
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func pieChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 303 + index, ID: pieChartIDs[index], Name: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: pieCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "饼环图", Category: "数据展示", Topic: "pie-chart", Guide: "pie-chart", sourceFile: "pie_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.pieChartSections(index) }}
}
