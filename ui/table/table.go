package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	motion.SetRowMotion(state, o.ReduceMotion || c.Preferences().ReduceMotion)
	motion.SetTableSurfaces(state, c.Theme().Background, c.Theme().Surface)
	fill, ink := ui.Transparent, ui.Transparent
	if o.SubtleSelection {
		fill, ink = c.Theme().Background.Mix(c.Theme().Accent, .14), c.Theme().Text
	}
	motion.SetTableSelectionColors(state, fill, ink)
	table := ApplyStyle(c, ui.Table(c, state, columns, count, cell), o.Label)
	if count == 0 {
		EmptyState(c, table, o.EmptyMessage)
	}
	return table
}

// EmptyState adds a centered status overlay inside this build's table.
// An empty message uses the localized default. The caller checks for empty rows.
func EmptyState(c *ui.Context, table ui.Element, message string) {
	if message == "" {
		message = i18n.Text(c, "tableEmpty", nil)
	}
	table.Children(func() {
		c.Key("mila-table-empty")
		ui.Column(c).Absolute().Top(c.Theme().Space(8)).Left(0).Right(0).Bottom(0).
			Padding(theme.SpaceControl).Center().Children(func() {
			ui.Text(c, message).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		})
	})
}

// ApplyStyle applies shared table width, typography, surface, border and label
// to this build's table without changing its rows, selection or ordering.
func ApplyStyle(c *ui.Context, table ui.Element, label string) ui.Element {
	return table.
		FillWidth().MinWidth(0).FontSize(theme.FontBody).
		Background(c.Theme().Background).Border(1, c.Theme().Border).
		Radius(c.Theme().Radius).Label(label)
}
