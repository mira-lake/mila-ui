package mila

import "github.com/egoist/mygo/ui"

// TableOptions configures native table presentation. The host owns rows,
// ordering, selection, stable keys and the lifetime of its ListState.
type TableOptions struct {
	Label        string
	ReduceMotion bool
	EmptyMessage string
	// SubtleSelection uses a quiet row fill in the enhanced SDK.
	SubtleSelection bool
}

// Table styles a native virtualized MyGo table and enables shared row motion
// where the explicit enhanced SDK is available. Sort/SortBy report the desired
// order; the host supplies rows in that order. All native column resizing,
// horizontal scrolling, selection and keyboard behavior remain available.
// Set a bounded Height or Grow on the returned table in its host layout.
func Table(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, cell func(row, col int), o TableOptions) ui.Element {
	SetRowMotion(state, o.ReduceMotion || c.Preferences().ReduceMotion)
	setTableSurfaces(state, c.Theme().Background, c.Theme().Surface)
	fill, ink := ui.Transparent, ui.Transparent
	if o.SubtleSelection {
		fill, ink = c.Theme().Background.Mix(c.Theme().Accent, .14), c.Theme().Text
	}
	setTableSelectionColors(state, fill, ink)
	table := styleTable(c, ui.Table(c, state, columns, count, cell), o.Label)
	if count == 0 {
		tableEmpty(c, table, o.EmptyMessage)
	}
	return table
}

func tableEmpty(c *ui.Context, table ui.Element, message string) {
	if message == "" {
		message = componentText(c, "tableEmpty", nil)
	}
	table.Children(func() {
		c.Key("mila-table-empty")
		ui.Column(c).Absolute().Top(c.Theme().Space(8)).Left(0).Right(0).Bottom(0).
			Padding(SpaceControl).Center().Children(func() {
			ui.Text(c, message).FontSize(FontBody).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		})
	})
}

func styleTable(c *ui.Context, table ui.Element, label string) ui.Element {
	return table.
		FillWidth().MinWidth(0).FontSize(FontBody).
		Background(c.Theme().Background).Border(1, c.Theme().Border).
		Radius(c.Theme().Radius).Label(label)
}
