package gallery

import (
	"cmp"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Rows                  []valueBarRow
	source                []valueBarRow
	Layout                *ui.Signal[ui.TableLayout]
	Sort                  *ui.Signal[ui.SortOrder]
	sorted                ui.SortOrder
	Reduced, Empty        *ui.Signal[bool]
	DurationMs, StaggerMs *ui.Signal[float64]
	EntranceGen           *ui.Signal[int]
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
		Layout: ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		Rows:   rows,
		source: cloneValueBarRows(rows),
		Sort:   ui.NewSignal(defaultValueBarSort), Reduced: ui.NewSignal(false), Empty: ui.NewSignal(false), EntranceGen: ui.NewSignal(0),
		sorted:     defaultValueBarSort,
		DurationMs: ui.NewSignal(defaultValueBarDurationMs),
		StaggerMs:  ui.NewSignal(defaultValueBarStaggerMs),
	}
}

func (d *valueBarTableDemo) entranceDuration() time.Duration {
	ms := int(math.Round(d.DurationMs.Get()))
	if ms <= 0 {
		return time.Duration(defaultValueBarDurationMs) * time.Millisecond
	}
	return time.Duration(ms) * time.Millisecond
}

func (d *valueBarTableDemo) entranceStagger() time.Duration {
	ms := int(math.Round(d.StaggerMs.Get()))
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

// validNonnegativeMetric is the shared validity rule across sorting, shared
// column scales, value-bar cells, and the plain currency column so negative,
// nonfinite, or unmarked observations are always treated as unknown.
func validNonnegativeMetric(v float64, known bool) bool {
	return known && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func compareOptionalMetric(aVal float64, aKnown bool, bVal float64, bKnown bool, descending bool) int {
	aValid := validNonnegativeMetric(aVal, aKnown)
	bValid := validNonnegativeMetric(bVal, bKnown)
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

func cloneValueBarRows(rows []valueBarRow) []valueBarRow {
	if rows == nil {
		return nil
	}
	out := make([]valueBarRow, len(rows))
	copy(out, rows)
	return out
}

func (d *valueBarTableDemo) prepare() {
	order := d.Sort.Get()
	if order != d.sorted {
		d.Rows = cloneValueBarRows(d.source)
		if order.Column != "" {
			sort.SliceStable(d.Rows, func(i, j int) bool {
				a, b := d.Rows[i], d.Rows[j]
				switch order.Column {
				case "hours":
					return compareOptionalMetric(a.Hours, a.HoursKnown, b.Hours, b.HoursKnown, order.Descending) < 0
				case "tokens":
					return compareOptionalMetric(a.TokensM, a.TokensKnown, b.TokensM, b.TokensKnown, order.Descending) < 0
				case "cost":
					return compareOptionalMetric(a.CostUSD, a.CostKnown, b.CostUSD, b.CostKnown, order.Descending) < 0
				default:
					n := cmp.Compare(a.Name, b.Name)
					if order.Descending {
						n = -n
					}
					return n < 0
				}
			})
		}
		d.sorted = order
	}
}

func (d *valueBarTableDemo) replay() { d.EntranceGen.Update(func(n int) int { return n + 1 }) }

func renderValueBarCostCell(cost float64, known bool, timing table.ValueBarEntranceOptions) ui.Element {
	c := ui.Current()
	tok := theme.TokensOf()
	cell := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(26), style.Align(style.Center), style.Justify(style.End))
	if !validNonnegativeMetric(cost, known) || cost == 0 {
		cell.Children(func() {
			if cost == 0 && known {
				ui.Text("$0.00").Style(style.FontFeatures("tnum"), paintutil.SecondaryText(tok), style.SingleLine(true))
			} else {
				ui.Text("—").Style(style.FontFeatures("tnum"), paintutil.MutedText(tok), style.SingleLine(true))
			}
		})
		return cell
	}
	progress := table.ValueBarEntranceProgress(cell, timing)
	rtl := mount.WatchRTL(c, cell)
	// Expose the exact amount from the start. Paint the count without measuring
	// the row again for every intermediate amount.
	cell.Label(fmt.Sprintf("$%.2f", cost))

	type costShapeKey struct {
		text    string
		font    string
		size    float32
		locale  string
		textGen uint64
	}
	type costState struct {
		shape costShapeKey
		color style.Color
		rtl   bool
	}
	var (
		shapedKey costShapeKey
		layout    *ui.TextLayout
		color     style.Color
		isRTL     bool
		ready     bool
	)
	ui.OnCleanup(func() {
		layout = nil
	})
	readers.WatchSnapshot(func() costState {
		t := tok.Get()
		font := ""
		if t.Native != nil {
			font = t.Native.Font
		}
		locale := c.Locale()
		var textGen uint64
		if sys := c.TextSystem(); sys != nil {
			textGen = sys.Generation()
		}
		return costState{
			shape: costShapeKey{
				text:    fmt.Sprintf("$%.2f", cost*float64(progress.Get())),
				font:    font,
				size:    t.Typography.Body,
				locale:  locale,
				textGen: textGen,
			},
			color: paintutil.TokenColor(t, t.Text.Secondary),
			rtl:   rtl.Get(),
		}
	}, func(next, _ costState) {
		if layout == nil || shapedKey != next.shape {
			attrs := style.Of(style.FontFeatures("tnum"), style.FontSize(next.shape.size), style.SingleLine(true))
			if next.shape.font != "" {
				attrs = style.Of(style.Font(next.shape.font), attrs)
			}
			layout = c.ShapeText(next.shape.text, attrs, 0)
			shapedKey = next.shape
		}
		color = next.color
		isRTL = next.rtl
		if !ready {
			ready = true
			return
		}
		if cell.Valid() {
			cell.Repaint()
		}
	})
	cell.Draw(func(p *ui.Painter, r ui.Rect) {
		if layout == nil || r.W <= 0 || r.H <= 0 {
			return
		}
		x := r.X + max(float32(0), r.W-layout.Width)
		if isRTL {
			x = r.X
		}
		y := r.Y + (r.H-layout.Height)/2
		if layout.Width > r.W {
			p.Clip(r, 0, func() {
				p.Text(layout, x, y, color)
			})
			return
		}
		p.Text(layout, x, y, color)
	})
	return cell
}

func renderValueBarTable(d *valueBarTableDemo, compact bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	locale := c.Locale()

	columns := []ui.TableColumn{
		{ID: "model", Title: tableCopy(locale, "ValueBarModel"), MinWidth: 168, Sortable: true},
		{ID: "hours", Title: tableCopy(locale, "ValueBarHours"), Width: 196, MinWidth: 148, Align: style.End, Sortable: true},
		{ID: "tokens", Title: tableCopy(locale, "ValueBarTokens"), Width: 176, MinWidth: 136, Align: style.End, Sortable: true},
		{ID: "cost", Title: tableCopy(locale, "ValueBarCost"), Width: 96, MinWidth: 80, Align: style.End, Sortable: true},
	}
	if compact {
		columns = columns[:2]
	}

	height := float32(308)
	if compact {
		height = 176
	}
	type valueBarSnap struct {
		ids  []string
		byID map[string]valueBarRow
		pos  map[string]int
	}
	snap := ui.NewMemoFunc(func() *valueBarSnap {
		d.prepare()
		var list []valueBarRow
		if !d.Empty.Get() {
			list = d.Rows
			if compact {
				list = list[:min(4, len(list))]
			}
		}
		out := &valueBarSnap{
			ids:  make([]string, len(list)),
			byID: make(map[string]valueBarRow, len(list)),
			pos:  make(map[string]int, len(list)),
		}
		for i, r := range list {
			out.ids[i] = r.ID
			out.byID[r.ID] = r
			out.pos[r.ID] = i
		}
		return out
	}, nil)
	hoursScale := table.ValueBarScale(len(d.source), func(i int) (float64, bool) {
		return d.source[i].Hours, validNonnegativeMetric(d.source[i].Hours, d.source[i].HoursKnown)
	})
	tokensScale := table.ValueBarScale(len(d.source), func(i int) (float64, bool) {
		return d.source[i].TokensM, validNonnegativeMetric(d.source[i].TokensM, d.source[i].TokensKnown)
	})
	entranceKey := ui.NewMemo(func() string { return fmt.Sprintf("gen-%d", d.EntranceGen.Get()) })
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		if !compact {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(tableCopy(locale, "ValueBarCaption")).Style(paintutil.BodySize(tok), style.FontWeight(600))
				ui.Box().Style(style.Grow(1))

				button.StyleButton(ui.Button(tableCopy(locale, "ValueBarReplay")), button.Style{Size: button.Small}).
					Disabled(func() bool { return d.Reduced.Get() || d.Empty.Get() }).
					OnClick(d.replay)

				button.StyleButton(ui.Button(tableCopy(locale, "ValueBarDefaultOrder")), button.Style{Size: button.Small}).
					Disabled(func() bool { return d.Sort.Get() == defaultValueBarSort }).
					OnClick(func() { d.Sort.Set(defaultValueBarSort) })
			})
		}

		type timingCfg struct {
			dur, stag time.Duration
		}
		galleryWithReduced(d.Reduced.Get, func() {
			ui.DynamicOn(func() timingCfg {
				return timingCfg{dur: d.entranceDuration(), stag: d.entranceStagger()}
			}, func(cfg timingCfg) {
				table.Table(func() []string { return snap.Get().ids }, stringKey, columns, func(id string, col int) {
					row := snap.Peek().byID[id]
					rowIndex := snap.Peek().pos[id]
					timing := table.ValueBarEntranceOptions{
						RowIndex:    rowIndex,
						EntranceKey: entranceKey.Get,
						Duration:    cfg.dur,
						Stagger:     cfg.stag,
					}
					switch columns[col].ID {
					case "model":
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(26), style.Align(style.Center), style.Gap(8)).Children(func() {
							ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
								if row.Icon != nil {
									ui.Icon(row.Icon).Style(style.Width(14), style.Height(14), paintutil.TertiaryText(tok)).AccessHidden(true)
								}
							})
							ui.Text(row.Name).Style(style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
						})
					case "hours", "tokens":
						value, known, scale, unit, tone := row.Hours, row.HoursKnown, hoursScale, "h", table.ValueBarAccent
						if columns[col].ID == "tokens" {
							value, known, scale, unit, tone = row.TokensM, row.TokensKnown, tokensScale, "M", table.ValueBarNeutral
						}
						text := fmt.Sprintf("%.1f", value)
						table.ValueBarCell(value, table.ValueBarOptions{
							Scale:            func() float64 { return scale },
							Text:             prop.Str(text),
							Unit:             prop.Str(unit),
							Unknown:          func() bool { return !validNonnegativeMetric(value, known) },
							Tone:             tone,
							RowIndex:         rowIndex,
							EntranceKey:      entranceKey.Get,
							EntranceDuration: cfg.dur,
							EntranceStagger:  cfg.stag,
						})
					case "cost":
						renderValueBarCostCell(row.CostUSD, row.CostKnown, timing)
					}
				}, table.Options{
					Label:                 prop.Str(tableCopy(locale, "ValueBarCaption")),
					Sort:                  d.Sort,
					Layout:                d.Layout,
					HideSortColumnSurface: prop.True,
				}).RowLabel(func(id string) string { return snap.Peek().byID[id].Name }).KeepOffset(true).Style(style.Height(height))
			})
		})
	})
}

func (s *State) tableValueBarsSections() documentDetail {
	d := s.Tables.valueBarsDemo(false, s.Browser.ModuleStageOnly)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: tableCopy(s.locale, "ValueBarUsage"),
			Preview: func(_ float32) {
				renderValueBarTable(d, false)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				tok := theme.TokensOf()
				durLabel := tableCopy(locale, "ValueBarDuration")
				stagLabel := tableCopy(locale, "ValueBarStagger")
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(tableCopy(locale, "ReduceMotion"))})
						checkbox.Checkbox(d.Empty, checkbox.Options{Label: prop.Str(tableCopy(locale, "Empty"))})
					})
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(20)).Children(func() {
						ui.Column().Style(style.MinWidth(220), style.Grow(1), style.Gap(6)).Children(func() {
							ui.Text(durLabel).Style(paintutil.SecondaryCaption(tok))
							slider.Input(d.DurationMs, 100, 3000, slider.SliderInputOptions{
								Options: slider.Options{
									Label:    prop.Str(durLabel),
									Step:     1,
									OnChange: d.replay,
								},
								InputLabel: prop.Str(durLabel),
							}).Disabled(d.Reduced.Get)
						})

						ui.Column().Style(style.MinWidth(220), style.Grow(1), style.Gap(6)).Children(func() {
							ui.Text(stagLabel).Style(paintutil.SecondaryCaption(tok))
							slider.Input(d.StaggerMs, 0, 300, slider.SliderInputOptions{
								Options: slider.Options{
									Label:    prop.Str(stagLabel),
									Step:     1,
									OnChange: d.replay,
								},
								InputLabel: prop.Str(stagLabel),
							}).Disabled(d.Reduced.Get)
						})
					})
				})
			},
		}},
		Code: compiledExample("Table-03"),
	}
}

func tableValueBarsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            784,
		ID:               "table-value-bars",
		Name:             galleryText("zh-Hans", "catalog_table_value_bars_name"),
		ShortName:        galleryText("zh-Hans", "catalog_table_value_bars_name"),
		Purpose:          galleryText("zh-Hans", "catalog_table_value_bars_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "表格",
		Category:         "数据展示",
		Topic:            "table", Guide: "table",
		sourceFile:  "table_value_bars.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.tableValueBarsSections() },
	}
}
