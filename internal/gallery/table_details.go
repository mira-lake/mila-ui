package gallery

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableDetailsDemo struct {
	order *ui.Signal[ui.SortOrder]
	open  *ui.Set[string]
}

type modelUsage struct {
	id, name                                     string
	uncachedInput, cacheRead, cacheWrite, output float64
	cost, multiplier                             float64
	sessions                                     int
	missingMultiplier                            bool
}

var modelUsageRows = []modelUsage{
	{id: "atlas", name: "Atlas Pro", uncachedInput: 5.20, cacheRead: 8.14, cacheWrite: 1.26, output: 3.80, cost: 64.20, multiplier: 2.8, sessions: 286},
	{id: "orbit", name: "Orbit", uncachedInput: 1.90, cacheRead: 9.10, cacheWrite: 0.70, output: 2.40, cost: 32.40, multiplier: 3.4, sessions: 179},
	{id: "aurora", name: "Aurora", uncachedInput: 4.10, cacheRead: 3.08, cacheWrite: 0.22, output: 3.20, cost: 42.80, multiplier: 1.5, sessions: 102},
	{id: "relay", name: "Relay", uncachedInput: 0.78, cacheRead: 3.60, cacheWrite: 0.12, output: 1.30, cost: 4.15, missingMultiplier: true, sessions: 64},
	{id: "edge", name: "Edge Mini", uncachedInput: 0.51, cacheRead: 0.11, cacheWrite: 0, output: 0.28, cost: 0.65, multiplier: 0.8, sessions: 9},
}

func (r modelUsage) metric(column string) float64 {
	switch column {
	case "cost":
		return r.cost
	case "multiplier":
		if r.missingMultiplier {
			return math.NaN()
		}
		return r.multiplier
	case "hit":
		// Cache writes contribute to usage, but only lookups can hit.
		lookups := r.uncachedInput + r.cacheRead
		if lookups == 0 {
			return math.NaN()
		}
		return 100 * r.cacheRead / lookups
	default:
		return r.uncachedInput + r.cacheRead + r.cacheWrite + r.output
	}
}

// Keep the virtual table keyed by string, just like the other table examples.
// The five immutable records stay in source order when their IDs are sorted.
var modelUsageIDs = func() []string {
	ids := make([]string, len(modelUsageRows))
	for i := range modelUsageRows {
		ids[i] = modelUsageRows[i].id
	}
	return ids
}()

func usageByID(id string) modelUsage {
	return modelUsageRows[slices.Index(modelUsageIDs, id)]
}

func (d *tableDetailsDemo) rowIDs() []string {
	order := d.order.Get()
	if order.Column == "" {
		return modelUsageIDs
	}
	rows := slices.Clone(modelUsageIDs)
	slices.SortStableFunc(rows, func(left, right string) int {
		a, b := usageByID(left), usageByID(right)
		if order.Column == "model" {
			if order.Descending {
				return cmp.Compare(b.name, a.name)
			}
			return cmp.Compare(a.name, b.name)
		}
		return compareOptionalMetric(a.metric(order.Column), true, b.metric(order.Column), true, order.Descending)
	})
	return rows
}

func (f *tableFamily) details(index int) *tableDetailsDemo {
	if f.Details[index] == nil {
		f.Details[index] = &tableDetailsDemo{
			order: ui.NewSignal(ui.SortOrder{Column: "tokens", Descending: true}),
			open:  ui.NewSet(modelUsageRows[0].id),
		}
	}
	return f.Details[index]
}

func renderDetailTable(d *tableDetailsDemo, compact bool) {
	c := ui.Current()
	scale := ui.NewMemo(func() float64 {
		column := d.order.Get().Column
		if column == "hit" {
			return 100
		}
		return table.ValueBarScale(len(modelUsageRows), func(i int) (float64, bool) {
			return modelUsageRows[i].metric(column), true
		})
	})
	ui.DynamicOn(c.Locale, func(locale string) {
		columns := []ui.TableColumn{
			{ID: "model", Title: tableCopy(locale, "ValueBarModel"), MinWidth: 164, Sortable: true},
			{ID: "tokens", Title: tableCopy(locale, "DetailsTokens"), Width: 134, Align: s.End, Sortable: true},
			{ID: "cost", Title: tableCopy(locale, "ValueBarCost"), Width: 116, Align: s.End, Sortable: true},
			{ID: "multiplier", Title: tableCopy(locale, "DetailsMultiplier"), Width: 106, Align: s.End, Sortable: true},
			{ID: "hit", Title: tableCopy(locale, "DetailsHit"), Width: 128, Align: s.End, Sortable: true},
		}
		if compact {
			columns = columns[:2]
		}
		view := table.DetailTable(d.rowIDs, stringKey, columns, func(id string, col int) {
			r := usageByID(id)
			column := columns[col].ID
			if column == "model" {
				expanded := func() bool { return d.open.Has(r.id) }
				button.Button(r.name, button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
					Icon:  icons.ChevronRight,
					IconAngle: func() float32 {
						if expanded() {
							return 90
						}
						return 0
					},
				}).Expanded(expanded).OnClick(func() { d.open.Toggle(r.id) })
				return
			}
			value := r.metric(column)
			format := "%.1f M"
			switch column {
			case "cost":
				format = "$%.2f"
			case "multiplier":
				format = "%.1f×"
			case "hit":
				format = "%.1f%%"
			}
			table.ValueBarCell(value, table.ValueBarOptions{
				Scale: func() float64 {
					active := d.order.Get().Column
					if active == "" || active == "model" {
						active = "tokens"
					}
					if active == column {
						return scale.Get()
					}
					return 0
				},
				Text: prop.Str(fmt.Sprintf(format, value)), Tone: table.ValueBarAccent,
				Unknown: prop.Flag(math.IsNaN(value)),
			})
		}, table.DetailOptions[string]{
			Table: table.Options{
				Label: prop.Str(tableCopy(locale, "DetailsSection")), Sort: d.order,
				HideSortColumnSurface: prop.True, FitContent: !compact,
			},
			Expanded: d.open,
			Detail:   func(id string) { renderUsageBreakdown(locale, usageByID(id)) },
		})
		if compact {
			view.Style(s.Height(184))
		}
	})
}

func renderUsageBreakdown(locale string, r modelUsage) {
	field := func(key string, tokens float64) descriptions.DescriptionItem {
		return descriptions.DescriptionItem{
			Label: prop.Str(tableCopy(locale, "Details"+key)), Value: prop.Str(fmt.Sprintf("%.2f M", tokens)), SingleLine: true,
		}
	}
	ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(theme.SpaceControl),
		s.PaddingStart(theme.SpaceSection+theme.SpaceMicro), s.PaddingEnd(theme.SpaceControl), s.PaddingY(theme.SpaceMicro),
	).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			field("Input", r.uncachedInput), field("Cache", r.cacheRead),
			field("Write", r.cacheWrite), field("Output", r.output),
		}, descriptions.Options{
			Label: prop.Str(r.name), Compact: true, Inline: true,
		}).Style(s.Grow(1), s.Basis(0))
		ui.Text(tableCopy(locale, "DetailsSessions", map[string]any{"count": r.sessions})).Style(
			paintutil.SecondaryLabel(theme.TokensOf()), s.FontFeatures("tnum"), s.LineHeight(1.5), s.NoShrink(true),
		).Selectable()
	})
}

func tableDetailsCatalogEntry() CatalogEntry {
	name := tableCopy("zh-Hans", "DetailsName")
	return CatalogEntry{
		Index: 834, ID: "table-details", Name: name, ShortName: name, Purpose: tableCopy("zh-Hans", "DetailsPurpose"),
		NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "table", Guide: "table",
		sourceFile: "table_details.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(state *State) documentDetail {
			index := 0
			if state.Browser.ModuleStageOnly {
				index = 1
			}
			d := state.Tables.details(index)
			stage := documentStage{
				ID: "usage", Title: tableCopy(state.locale, "DetailsSection"),
				Preview: func(float32) { renderDetailTable(d, false) },
				Settings: func() {
					ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
						button.Button(tableText("DetailsClose"), button.Options{Style: button.Style{Size: button.Small}}).
							Disabled(func() bool { return d.open.Len() == 0 }).OnClick(func() { d.open.Clear() })
					})
				},
			}
			return documentDetail{Stages: []documentStage{stage}, Code: compiledExample("Table-04")}
		},
	}
}
