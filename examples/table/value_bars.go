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
			cell := ui.Row().Style(style.Width(style.Fill), style.MinHeight(26), style.Align(style.Center), style.Justify(style.End))
			valid := validMetric(row.CostUSD, row.CostKnown)
			p := table.ValueBarEntranceProgress(cell, table.ValueBarEntranceOptions{
				RowIndex:    positions.Peek()[row.ID],
				EntranceKey: model.EntranceKey.Get,
				Static:      !valid || row.CostUSD <= 0,
			})
			if !valid {
				cell.Children(func() { ui.Text("—").Style(style.TextColor(style.Palette.TextMuted)) })
				return
			}
			cell.Label(fmt.Sprintf("$%.2f", row.CostUSD))
			rtl := ui.NewMemo(func() bool { return ui.Current().Direction() == ui.RightToLeft })
			ui.Watch(p.Get, func(_, _ float32) { cell.Repaint() })
			cell.Draw(func(painter *ui.Painter, r ui.Rect) {
				text := fmt.Sprintf("$%.2f", row.CostUSD*float64(p.Peek()))
				palette := theme.TokensPtrFor(painter.Theme())
				attrs := style.Of(style.FontFeatures("tnum"), style.FontSize(palette.Typography.Body), style.SingleLine(true))
				shape := painter.ShapeText(text, attrs, r.W)
				x := r.X + r.W - shape.Width
				if rtl.Peek() {
					x = r.X
					shape = ui.ShapeRichTextWith([]ui.Span{{Text: text}}, attrs, ui.TextShape{Width: r.W, RTL: true})
				}
				painter.Text(shape, x, r.Y+(r.H-shape.Height)/2, palette.Text.Secondary)
			})
		}
	}, table.Options{
		Label:                 prop.Str("Model usage ranking"),
		Sort:                  model.Sort,
		HideSortColumnSurface: prop.True,
	}).RowLabel(func(row ModelRow) string { return row.Name }).KeepOffset(true).Style(style.Height(308))
}
