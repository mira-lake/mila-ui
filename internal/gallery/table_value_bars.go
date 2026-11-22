package gallery

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type valueBarRow struct {
	ID, Name    string
	Icon        *ui.SVG
	Hours       float64
	HoursKnown  bool
	TokensM     float64
	TokensKnown bool
	CostUSD     float64
	CostKnown   bool
}

const (
	defaultValueBarDurationMs = 2100.0
	defaultValueBarStaggerMs  = 200.0
)

type valueBarTableDemo struct {
	Rows         []valueBarRow
	source       []valueBarRow
	List         ui.ListState
	Sort, sorted ui.SortOrder
	Reduced      bool
	Empty        bool
	DurationMs   float64
	StaggerMs    float64
	EntranceGen  int
	code         exampleCodeCache[valueBarCodeKey]
}

type valueBarCodeKey struct {
	Reduced, Empty        bool
	DurationMs, StaggerMs int
}

var defaultValueBarSort = ui.SortOrder{Column: "hours", Descending: true}

func newValueBarTableDemo() *valueBarTableDemo {
	rows := []valueBarRow{
		{ID: "claude-sonnet", Name: "Claude Sonnet 4", Icon: brands.Claude(), Hours: 142.6, HoursKnown: true, TokensM: 18.4, TokensKnown: true, CostUSD: 64.20, CostKnown: true},
		{ID: "gpt-4-1", Name: "GPT-4.1", Icon: brands.OpenAI(), Hours: 98.2, HoursKnown: true, TokensM: 14.1, TokensKnown: true, CostUSD: 42.80, CostKnown: true},
		{ID: "gemini-pro", Name: "Gemini 2.5 Pro", Icon: brands.Gemini(), Hours: 64.5, HoursKnown: true, TokensM: 10.6, TokensKnown: true, CostUSD: 19.40, CostKnown: true},
		{ID: "qwen-coder", Name: "Qwen3 Coder", Icon: brands.Qwen(), Hours: 31.0, HoursKnown: true, TokensM: 5.8, TokensKnown: true, CostUSD: 4.15, CostKnown: true},
		{ID: "kimi-k2", Name: "Kimi K2", Icon: brands.Kimi(), Hours: 4.2, HoursKnown: true, TokensM: 0.9, TokensKnown: true, CostUSD: 0.65, CostKnown: true},
		{ID: "codex-mini", Name: "Codex Mini", Icon: brands.Codex(), Hours: 0.0, HoursKnown: true, TokensM: 0.0, TokensKnown: true, CostUSD: 0.00, CostKnown: true},
		{ID: "local-llama", Name: "Local Llama", Icon: nil, Hours: math.NaN(), HoursKnown: false, TokensM: math.NaN(), TokensKnown: false, CostUSD: math.NaN(), CostKnown: false},
	}
	return &valueBarTableDemo{
		Rows:       rows,
		source:     slices.Clone(rows),
		Sort:       defaultValueBarSort,
		sorted:     defaultValueBarSort,
		DurationMs: defaultValueBarDurationMs,
		StaggerMs:  defaultValueBarStaggerMs,
	}
}

func (d *valueBarTableDemo) entranceDuration() time.Duration {
	ms := int(math.Round(d.DurationMs))
	if ms <= 0 {
		return time.Duration(defaultValueBarDurationMs) * time.Millisecond
	}
	return time.Duration(ms) * time.Millisecond
}

func (d *valueBarTableDemo) entranceStagger() time.Duration {
	ms := int(math.Round(d.StaggerMs))
	if ms <= 0 {
		return -1
	}
	return time.Duration(ms) * time.Millisecond
}

func (f *tableFamily) valueBarsDemo(preview, module bool) *valueBarTableDemo {
	target := &f.ValueBarsForm
	if preview {
		target = &f.ValueBarsPreview
	} else if module {
		target = &f.ValueBarsModule
	}
	if *target == nil {
		*target = newValueBarTableDemo()
	}
	return *target
}

func compareOptionalMetric(aVal float64, aKnown bool, bVal float64, bKnown bool, descending bool) int {
	aValid := aKnown && !math.IsNaN(aVal) && !math.IsInf(aVal, 0)
	bValid := bKnown && !math.IsNaN(bVal) && !math.IsInf(bVal, 0)
	switch {
	case !aValid && !bValid:
		return 0
	case !aValid:
		return 1 // Unknown values stay at the end in both directions.
	case !bValid:
		return -1
	}
	n := cmp.Compare(aVal, bVal)
	if descending {
		n = -n
	}
	return n
}

func (d *valueBarTableDemo) prepare() {
	if d.Sort != d.sorted {
		d.Rows = slices.Clone(d.source)
		if d.Sort.Column != "" {
			slices.SortStableFunc(d.Rows, func(a, b valueBarRow) int {
				switch d.Sort.Column {
				case "hours":
					return compareOptionalMetric(a.Hours, a.HoursKnown, b.Hours, b.HoursKnown, d.Sort.Descending)
				case "tokens":
					return compareOptionalMetric(a.TokensM, a.TokensKnown, b.TokensM, b.TokensKnown, d.Sort.Descending)
				case "cost":
					return compareOptionalMetric(a.CostUSD, a.CostKnown, b.CostUSD, b.CostKnown, d.Sort.Descending)
				default:
					n := cmp.Compare(a.Name, b.Name)
					if d.Sort.Descending {
						n = -n
					}
					return n
				}
			})
		}
		d.sorted = d.Sort
	}
	d.List.Key = func(i int) any { return d.Rows[i].ID }
	d.List.Label = func(i int) string { return d.Rows[i].Name }
	d.List.Sort = &d.Sort
	d.List.KeepOffset = true
}

type costRevealLocal struct {
	entered     bool
	entranceKey string
}

func renderValueBarCostCell(c *ui.Context, tok theme.Tokens, cost float64, known bool, rowIndex int, entranceKey string, duration, stagger time.Duration, reduced bool) {
	cell := ui.Row(c).FillWidth().MinWidth(0).MinHeight(26).AlignItems(ui.Center).Justify(ui.End)
	st := ui.Local(cell, "cost-reveal", func() costRevealLocal { return costRevealLocal{} })
	reduceMotion := reduced || c.Preferences().ReduceMotion || c.WindowHidden()
	var reveal float32
	switch {
	case reduceMotion:
		st.entered = true
		st.entranceKey = entranceKey
		reveal = cell.Jump("cost-reveal", 1)
	case !st.entered || st.entranceKey != entranceKey:
		st.entered = true
		st.entranceKey = entranceKey
		cell.Jump("cost-reveal", 0)
		var delay time.Duration
		if rowIndex > 0 && stagger > 0 {
			delay = time.Duration(min(rowIndex, 8)) * stagger
		}
		reveal = cell.AnimateTo("cost-reveal", 1, ui.Animation{
			Duration: duration,
			Delay:    delay,
			Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
		})
	default:
		reveal = cell.AnimateTo("cost-reveal", 1, ui.Animation{
			Duration: 260 * time.Millisecond,
			Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
		})
	}
	if reveal < 0 {
		reveal = 0
	} else if reveal > 1 {
		reveal = 1
	}
	opacity := float32(1)
	if reveal < 1 {
		opacity = 0.45 + 0.55*min(float32(1), reveal*1.6)
	}
	cell.Children(func() {
		if !known || math.IsNaN(cost) {
			el := ui.Text(c, "—").FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
			if opacity < 1 {
				el.Opacity(opacity)
			}
			return
		}
		shown := cost
		if reveal < 0.999 && cost > 0 {
			shown = cost * float64(reveal)
		}
		el := ui.Text(c, fmt.Sprintf("$%.2f", shown)).FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine()
		if opacity < 1 {
			el.Opacity(opacity)
		}
	})
}

func renderValueBarTable(c *ui.Context, d *valueBarTableDemo, compact bool) {
	d.prepare()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	columns := []ui.TableColumn{
		{ID: "model", Title: tableCopy(locale, "ValueBarModel"), MinWidth: 168, Sortable: true},
		{ID: "hours", Title: tableCopy(locale, "ValueBarHours"), Width: 196, MinWidth: 148, Align: ui.End, Sortable: true},
		{ID: "tokens", Title: tableCopy(locale, "ValueBarTokens"), Width: 176, MinWidth: 136, Align: ui.End, Sortable: true},
		{ID: "cost", Title: tableCopy(locale, "ValueBarCost"), Width: 96, MinWidth: 80, Align: ui.End, Sortable: true},
	}
	if compact {
		columns = columns[:2]
	}

	rows := d.Rows
	height := float32(308)
	if compact {
		height = 176
		if len(rows) > 4 {
			rows = rows[:4]
		}
	}
	count := len(rows)
	if d.Empty {
		count = 0
	}

	hoursScale := table.ValueBarScale(len(d.Rows), func(i int) (float64, bool) {
		return d.Rows[i].Hours, d.Rows[i].HoursKnown
	})
	tokensScale := table.ValueBarScale(len(d.Rows), func(i int) (float64, bool) {
		return d.Rows[i].TokensM, d.Rows[i].TokensKnown
	})
	entranceKey := fmt.Sprintf("gen-%d", d.EntranceGen)
	entranceDuration := d.entranceDuration()
	entranceStagger := d.entranceStagger()

	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if !compact {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tableCopy(locale, "ValueBarCaption")).FontSize(theme.FontBody).FontWeight(600)
				ui.Box(c).Grow(1)
				c.Key("replay-entrance")
				button.StyleButton(c, ui.Button(c, tableCopy(locale, "ValueBarReplay")), button.Style{Size: button.Small}).
					Disabled(d.Reduced || d.Empty).
					OnClick(func() { d.EntranceGen++ })
				c.Key("reset-ranking")
				button.StyleButton(c, ui.Button(c, tableCopy(locale, "ValueBarDefaultOrder")), button.Style{Size: button.Small}).
					Disabled(d.Sort == defaultValueBarSort).
					OnClick(func() { d.Sort = defaultValueBarSort })
			})
		}

		c.Key("value-bar-ranking")
		table.Table(c, &d.List, columns, count, func(i, col int) {
			row := rows[i]
			switch columns[col].ID {
			case "model":
				ui.Row(c).FillWidth().MinWidth(0).MinHeight(26).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Box(c).Size(16, 16).Shrink(0).Center().Children(func() {
						if row.Icon != nil {
							ui.Icon(c, row.Icon).Size(14, 14).TextColor(tok.Text.Tertiary).AccessHidden(true)
						}
					})
					ui.Text(c, row.Name).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0)
				})
			case "hours":
				table.ValueBarCell(c, table.ValueBarOptions{
					Value:            row.Hours,
					Scale:            hoursScale,
					Text:             fmt.Sprintf("%.1f", row.Hours),
					Unit:             "h",
					Unknown:          !row.HoursKnown,
					Tone:             table.ValueBarAccent,
					RowIndex:         i,
					EntranceKey:      entranceKey,
					EntranceDuration: entranceDuration,
					EntranceStagger:  entranceStagger,
					ReduceMotion:     d.Reduced,
				})
			case "tokens":
				table.ValueBarCell(c, table.ValueBarOptions{
					Value:            row.TokensM,
					Scale:            tokensScale,
					Text:             fmt.Sprintf("%.1f", row.TokensM),
					Unit:             "M",
					Unknown:          !row.TokensKnown,
					Tone:             table.ValueBarNeutral,
					RowIndex:         i,
					EntranceKey:      entranceKey,
					EntranceDuration: entranceDuration,
					EntranceStagger:  entranceStagger,
					ReduceMotion:     d.Reduced,
				})
			case "cost":
				renderValueBarCostCell(c, tok, row.CostUSD, row.CostKnown, i, entranceKey, entranceDuration, entranceStagger, d.Reduced)
			}
		}, table.Options{
			Label:                 tableCopy(locale, "ValueBarCaption"),
			ReduceMotion:          d.Reduced,
			HideSortColumnSurface: true,
		}).Height(height)
	})
}

func valueBarTableCode(d *valueBarTableDemo) string {
	durMs := int(math.Round(d.DurationMs))
	stagMs := int(math.Round(d.StaggerMs))
	return d.code.get(valueBarCodeKey{d.Reduced, d.Empty, durMs, stagMs}, func() string {
		empty := ""
		if d.Empty {
			empty = "\nrows = nil // An empty supplied snapshot."
		}
		timing := ""
		if durMs != int(defaultValueBarDurationMs) || stagMs != int(defaultValueBarStaggerMs) {
			staggerExpr := fmt.Sprintf("%d*time.Millisecond", stagMs)
			if stagMs <= 0 {
				staggerExpr = "-1"
			}
			timing = fmt.Sprintf("\n            EntranceDuration: %d*time.Millisecond, EntranceStagger: %s,", durMs, staggerExpr)
		}
		return fmt.Sprintf(`// Retain source rows, sorted rows, list state and sort per window.
// Default descending by hours; sort unknown observations to the end in both directions.%s
list.Key = func(i int) any { return rows[i].ID }
list.Label = func(i int) string { return rows[i].Name }
list.Sort = &sort
list.KeepOffset = true

hoursScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) {
    return rows[i].Hours, rows[i].HoursKnown
})
tokensScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) {
    return rows[i].TokensM, rows[i].TokensKnown
})

columns := []ui.TableColumn{
    {ID: "model", Title: "Model", MinWidth: 168, Sortable: true},
    {ID: "hours", Title: "Active hours", Width: 196, MinWidth: 148, Align: ui.End, Sortable: true},
    {ID: "tokens", Title: "Tokens", Width: 176, MinWidth: 136, Align: ui.End, Sortable: true},
    {ID: "cost", Title: "Est. cost", Width: 96, MinWidth: 80, Align: ui.End, Sortable: true},
}

table.Table(c, &list, columns, len(rows), func(i, col int) {
    row := rows[i]
    switch columns[col].ID {
    case "model":
        renderModelCell(c, row.Icon, row.Name) // Leading optional 14px icon + single-line name.
    case "hours":
        table.ValueBarCell(c, table.ValueBarOptions{
            Value: row.Hours, Scale: hoursScale,
            Text: fmt.Sprintf("%%.1f", row.Hours), Unit: "h",
            Unknown: !row.HoursKnown, Tone: table.ValueBarAccent,
            RowIndex: i, ReduceMotion: %t,%s
        })
    case "tokens":
        table.ValueBarCell(c, table.ValueBarOptions{
            Value: row.TokensM, Scale: tokensScale,
            Text: fmt.Sprintf("%%.1f", row.TokensM), Unit: "M",
            Unknown: !row.TokensKnown, Tone: table.ValueBarNeutral,
            RowIndex: i, ReduceMotion: %t,%s
        })
    case "cost":
        renderOptionalCostCell(c, row.CostUSD, row.CostKnown)
    }
}, table.Options{
    Label: "Model usage ranking", ReduceMotion: %t, HideSortColumnSurface: true,
}).Height(308)`, empty, d.Reduced, timing, d.Reduced, timing, d.Reduced)
	})
}

func (s *State) tableValueBarsSections() []documentSection {
	d := s.Tables.valueBarsDemo(false, s.Browser.ModuleStageOnly)
	return []documentSection{
		{ID: "usage", Title: tableCopy(s.locale, "ValueBarUsage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    "usage",
				Label: tableCopy(c.Locale(), "ValueBarUsage"),
				Code:  valueBarTableCode(d),
				Preview: func() {
					renderValueBarTable(c, d, false)
				},
				Settings: func() {
					locale := c.Locale()
					tok := theme.TokensFor(c.Theme())
					durLabel := tableCopy(locale, "ValueBarDuration")
					stagLabel := tableCopy(locale, "ValueBarStagger")
					ui.Column(c).FillWidth().MinWidth(0).Gap(14).Children(func() {
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: tableCopy(locale, "ReduceMotion")})
							checkbox.Checkbox(c, &d.Empty, checkbox.Options{Label: tableCopy(locale, "Empty")})
						})
						ui.Row(c).FillWidth().Wrap().Gap(20).Children(func() {
							c.Key("entrance-duration")
							ui.Column(c).MinWidth(220).Grow(1).Gap(6).Children(func() {
								ui.Text(c, durLabel).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary)
								slider.SliderInput(c, &d.DurationMs, 100, 3000, slider.SliderInputOptions{
									Options: slider.Options{
										Label:    durLabel,
										Step:     1,
										Disabled: d.Reduced,
										OnChange: func() { d.EntranceGen++ },
									},
									InputLabel: durLabel,
								})
							})
							c.Key("entrance-stagger")
							ui.Column(c).MinWidth(220).Grow(1).Gap(6).Children(func() {
								ui.Text(c, stagLabel).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary)
								slider.SliderInput(c, &d.StaggerMs, 0, 300, slider.SliderInputOptions{
									Options: slider.Options{
										Label:    stagLabel,
										Step:     1,
										Disabled: d.Reduced,
										OnChange: func() { d.EntranceGen++ },
									},
									InputLabel: stagLabel,
								})
							})
						})
					})
				},
			})
		}},
		{ID: "contract", Title: tableCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, tableCopy(c.Locale(), "ValueBarContract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func tableValueBarsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            782,
		ID:               "table-value-bars",
		Name:             galleryText("zh-Hans", "catalog_table_value_bars_name"),
		ShortName:        galleryText("zh-Hans", "catalog_table_value_bars_name"),
		Purpose:          galleryText("zh-Hans", "catalog_table_value_bars_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "表格",
		Category:         "数据展示",
		Doc:              "docs/components/table.md",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.tableValueBarsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.tableValueBarsSections() },
	}
}
