package mila

import "github.com/egoist/mygo/ui"

// TableOptions configures native table presentation. The host owns rows,
// ordering, selection, stable keys and the lifetime of its ListState.
type TableOptions struct {
	Label        string
	ReduceMotion bool
}

// Table styles a native virtualized MyGo table and enables shared row motion
// where the explicit enhanced SDK is available. Sort/SortBy report the desired
// order; the host supplies rows in that order. All native column resizing,
// horizontal scrolling, selection and keyboard behavior remain available.
// Set a bounded Height or Grow on the returned table in its host layout.
func Table(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, cell func(row, col int), o TableOptions) ui.Element {
	SetRowMotion(state, o.ReduceMotion || c.Preferences().ReduceMotion)
	setTableSurfaces(state, c.Theme().Background, c.Theme().Surface)
	return styleTable(c, ui.Table(c, state, columns, count, cell), o.Label)
}

func styleTable(c *ui.Context, table ui.Element, label string) ui.Element {
	return table.
		FillWidth().MinWidth(0).FontSize(FontBody).
		Background(c.Theme().Background).Border(1, c.Theme().Border).
		Radius(c.Theme().Radius).Label(label)
}
