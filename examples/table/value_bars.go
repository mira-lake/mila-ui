package tableexamples

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ModelRow holds one ranked usage row with optional observations for Table-03.
type ModelRow struct {
	ID, Name    string
	Icon        *ui.SVG
	Hours       float64
	HoursKnown  bool
	TokensM     float64
	TokensKnown bool
	CostUSD     float64
	CostKnown   bool
}

// ValueBarModel holds host-owned sort and entrance replay state for value-bar ranking tables.
type ValueBarModel struct {
	Sort        *ui.Signal[ui.SortOrder]
	EntranceKey *ui.Signal[string]
}

// Table03 demonstrates a sortable value-bar ranking table with shared column scales and synchronized row entrance.
//
//mila:example Table-03
func Table03(model *ValueBarModel, sourceRows []ModelRow) {
	// Initialize model.Sort with ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true})
	// and model.EntranceKey with ui.NewSignal("initial") (set a new key to replay entrance).
	// Unknown observations sort last in both directions.
	validMetric := func(v float64, known bool) bool {
		return known && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
	}
	compareMetric := func(a float64, aKnown bool, b float64, bKnown bool, desc bool) int {
		av, bv := validMetric(a, aKnown), validMetric(b, bKnown)
		switch {
		case !av && !bv:
			return 0
		case !av:
			return 1
		case !bv:
			return -1
		}
		n := cmp.Compare(a, b)
		if desc {
			n = -n
		}
		return n
	}
	items := ui.NewMemoFunc(func() []ModelRow {
		order := model.Sort.Get()
		rows := slices.Clone(sourceRows)
		if order.Column != "" {
			slices.SortStableFunc(rows, func(a, b ModelRow) int {
				switch order.Column {
				case "hours":
					return compareMetric(a.Hours, a.HoursKnown, b.Hours, b.HoursKnown, order.Descending)
				case "tokens":
					return compareMetric(a.TokensM, a.TokensKnown, b.TokensM, b.TokensKnown, order.Descending)
				case "cost":
					return compareMetric(a.CostUSD, a.CostKnown, b.CostUSD, b.CostKnown, order.Descending)
				default:
					n := cmp.Compare(a.Name, b.Name)
					if order.Descending {
						n = -n
					}
					return n
				}
			})
		}
		return rows
	}, nil)

	positions := ui.NewMemoFunc(func() map[string]int {
		ordered := items.Get()
		index := make(map[string]int, len(ordered))
		for i, row := range ordered {
			index[row.ID] = i
		}
		return index
	}, nil)

	tok := theme.TokensOf()
	hoursScale := table.ValueBarScale(len(sourceRows), func(i int) (float64, bool) {
		return sourceRows[i].Hours, validMetric(sourceRows[i].Hours, sourceRows[i].HoursKnown)
	})
	tokensScale := table.ValueBarScale(len(sourceRows), func(i int) (float64, bool) {
		return sourceRows[i].TokensM, validMetric(sourceRows[i].TokensM, sourceRows[i].TokensKnown)
	})

	columns := []ui.TableColumn{
		{ID: "model", Title: "Model", MinWidth: 168, Sortable: true},
		{ID: "hours", Title: "Active hours", Width: 196, MinWidth: 148, Align: style.End, Sortable: true},
		{ID: "tokens", Title: "Tokens", Width: 176, MinWidth: 136, Align: style.End, Sortable: true},
		{ID: "cost", Title: "Est. cost", Width: 96, MinWidth: 80, Align: style.End, Sortable: true},
	}

	table.Table(items.Get, func(row ModelRow) string { return row.ID }, columns, func(row ModelRow, col int) {
		switch columns[col].ID {
		case "model":
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(26), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					if row.Icon != nil {
						ui.Icon(row.Icon).Style(style.Width(14), style.Height(14), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary })).AccessHidden(true)
					}
				})
				ui.Text(row.Name).Style(style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
			})
		case "hours":
			table.ValueBarCell(row.Hours, table.ValueBarOptions{
				Scale:       func() float64 { return hoursScale },
				Text:        prop.Str(fmt.Sprintf("%.1f", row.Hours)),
				Unit:        prop.Str("h"),
				Unknown:     func() bool { return !validMetric(row.Hours, row.HoursKnown) },
				Tone:        table.ValueBarAccent,
				RowIndex:    positions.Peek()[row.ID],
				EntranceKey: model.EntranceKey.Get,
			})
		case "tokens":
			table.ValueBarCell(row.TokensM, table.ValueBarOptions{
				Scale:       func() float64 { return tokensScale },
				Text:        prop.Str(fmt.Sprintf("%.1f", row.TokensM)),
				Unit:        prop.Str("M"),
				Unknown:     func() bool { return !validMetric(row.TokensM, row.TokensKnown) },
				Tone:        table.ValueBarNeutral,
				RowIndex:    positions.Peek()[row.ID],
				EntranceKey: model.EntranceKey.Get,
			})
		case "cost":
			c := ui.Current()
			cell := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(26), style.Align(style.Center), style.Justify(style.End))
			valid := validMetric(row.CostUSD, row.CostKnown)
			p := table.ValueBarEntranceProgress(cell, table.ValueBarEntranceOptions{
				RowIndex:    positions.Peek()[row.ID],
				EntranceKey: model.EntranceKey.Get,
				Static:      !valid || row.CostUSD <= 0,
			})
			if !valid || row.CostUSD == 0 {
				cell.Children(func() {
					if valid {
						ui.Text("$0.00").Style(style.FontFeatures("tnum"), style.TextColor(func() style.Color { return tok.Get().Text.Secondary }), style.SingleLine(true))
					} else {
						ui.Text("—").Style(style.FontFeatures("tnum"), style.TextColor(func() style.Color { return tok.Get().Text.Muted }), style.SingleLine(true))
					}
				})
				return
			}
			cell.Label(fmt.Sprintf("$%.2f", row.CostUSD))
			dir := ui.NewMemo(func() ui.Direction {
				d := c.Direction()
				if cell.Valid() {
					cell.Children(func() { d = ui.Untrack(c.Direction) })
				}
				return d
			})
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
			ui.Watch(func() costState {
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
				col := t.Text.Secondary
				if t.Native != nil && col.Themed() {
					col = t.Native.Resolve(col)
				}
				return costState{
					shape: costShapeKey{
						text:    fmt.Sprintf("$%.2f", row.CostUSD*float64(p.Get())),
						font:    font,
						size:    t.Typography.Body,
						locale:  locale,
						textGen: textGen,
					},
					color: col,
					rtl:   dir.Get() == ui.RightToLeft,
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
			cell.Draw(func(painter *ui.Painter, r ui.Rect) {
				if layout == nil || r.W <= 0 || r.H <= 0 {
					return
				}
				x := r.X + max(float32(0), r.W-layout.Width)
				if isRTL {
					x = r.X
				}
				y := r.Y + (r.H-layout.Height)/2
				if layout.Width > r.W {
					painter.Clip(r, 0, func() {
						painter.Text(layout, x, y, color)
					})
					return
				}
				painter.Text(layout, x, y, color)
			})
		}
	}, table.Options{
		Label:                 prop.Str("Model usage ranking"),
		Sort:                  model.Sort,
		HideSortColumnSurface: prop.True,
	}).RowLabel(func(row ModelRow) string { return row.Name }).KeepOffset(true).Style(style.Height(308))
}
