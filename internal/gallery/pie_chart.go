package gallery

import (
	"fmt"
	"math"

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
type pieChartDemo struct {
	chartSettings
	Chart, Empty                chart.PieChartState
	Zero, Reversed, HideReadout *ui.Signal[bool]
	SelectedID                  *ui.Signal[string]
	slots                       map[string]int
}

func (d *pieChartDemo) init() {
	if d.Mode == nil {
		d.chartSettings = newChartSettings()
		d.Zero, d.Reversed, d.HideReadout = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		d.SelectedID = ui.NewSignal("")
	}
}

type pieChartFamily struct{ Forms, Modules, Previews [4]pieChartDemo }

var pieModelNames = [...]string{"Sol", "Astra", "Terra", "Luna"}

func pieFixture(update int, missing, zero, reversed bool) chart.PieChartSnapshot {
	data := chart.PieChartSnapshot{}
	for i, name := range pieModelNames {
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
		// The ring owns inspection. The breakdown below reports the filter.
		o.HideReadout = true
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

const pieDetailPadding = theme.SpaceInline

func pieDetailMinWidth(typ theme.TypographyTokens) float32 { return 9.5 * typ.Body }

// An empty chart has no legend or description. Keep their line breaks
// responsive to the window font and language even during that state.
func (d *pieChartDemo) previewFlow(index int) func(*ui.Context, float32, theme.TypographyTokens) chartPreviewFlow {
	return func(c *ui.Context, width float32, typ theme.TypographyTokens) chartPreviewFlow {
		o := d.options(index, c.Locale())
		caption := style.Of(style.Font(typ.UIFont), style.FontSize(typ.Caption))
		flow := chartPreviewFlow{height: c.ShapeText(o.Description(), caption, width).Height}

		// The header wraps its title and legend as a pair. Each compact
		// legend item includes inline padding, a swatch and a label gap.
		title := c.ShapeText(o.Label(), style.Of(style.Font(typ.UIFont), style.FontSize(typ.Body), style.FontWeight(600)), 0)
		unit := c.ShapeText(o.Unit(), style.Of(style.Font(typ.UIFont), style.FontSize(typ.Caption-.5), style.FontWeight(500)), 0)
		legend := float32(len(pieModelNames)-1) * theme.SpaceMicro
		for _, name := range pieModelNames {
			legend += c.ShapeText(name, style.Of(caption, style.FontWeight(500)), 0).Width + 3*theme.SpaceTight + theme.SpaceInline
		}
		if title.Width+theme.SpaceInline+unit.Width+theme.SpaceControl+legend > width {
			flow.height += title.Height + theme.SpaceInline
		}
		if index == 3 {
			columns := max(1, int((width+theme.SpaceSection)/(pieDetailMinWidth(typ)+theme.SpaceSection)))
			rows := (len(d.slots) + columns - 1) / columns
			body := style.Of(style.Font(typ.UIFont), style.FontSize(typ.Body))
			flow.wrapped = rows > 1
			flow.height += float32(rows) * (c.ShapeText(o.Unit(), body, 0).Height + 2*pieDetailPadding)
		}
		return flow
	}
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
		renderRow := func(id string) {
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
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.SpaceInline), style.Padding(pieDetailPadding, 0)).Role(ui.RoleGroup).Label(func() string {
				item := row()
				return item.label + " · " + item.value
			}).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Shrink(0), style.Background(func() style.Color {
					return row().color(tokens.Get())
				})).AccessHidden(true)
				ui.Show(func() bool { return d.SelectedID.Get() == id }, func() {
					ui.Text(pieCopy(language, "Filtered")).Role(ui.RoleStatus).Style(paintutil.SecondaryCaption(tokens))
				})
				ui.Text(func() string { return row().label }).Style(body, style.Grow(1))
				ui.Text(func() string { return row().value }).Style(body, style.FontFeatures("tnum"), paintutil.SecondaryText(tokens))
			})
		}
		ui.Column().Style(style.Width(style.Fill), style.GapX(theme.SpaceSection), style.Columns(func() style.TrackList {
			return style.RepeatAutoFit(style.Fr(1).Min(pieDetailMinWidth(tokens.Get().Typography)))
		})).Children(func() {
			ui.For(func() []string { return snapshot().ids }, stringKey, renderRow)
		})
	})
}

func (s *State) pieChartSections(index int) documentDetail {
	d := &s.PieCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.PieCharts.Modules[index]
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:          "usage",
			Title:       pieCopy(s.locale, "Usage"),
			DirectStage: true,
			Preview: d.preview(s, chartPreview{
				maxWidth: 620,
				complete: func() bool {
					return !d.HideReadout.Get() && !d.Missing.Get() && d.SelectedID.Get() == "" && d.Chart.InspectedID() == ""
				},
				flow:  d.previewFlow(index),
				build: func() { renderPieChart(index, d, false) },
			}),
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
		Code: compiledExample(fmt.Sprintf("PieChart-%02d", index+1)),
	}
}

func pieChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 303 + index, ID: pieChartIDs[index], Name: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: pieCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: pieCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "饼环图", Category: "数据展示", Topic: "pie-chart", Guide: "pie-chart", sourceFile: "pie_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.pieChartSections(index) }}
}
