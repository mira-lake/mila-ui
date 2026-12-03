// Package tablecolumns prepares column sizing for MyGo collections.
package tablecolumns

import (
	"maps"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

// Sanitize replaces non-finite column sizes with native defaults and removes
// invalid saved widths for active resizable columns. It copies the slice and
// saved-width map only when they need changes.
func Sanitize(state *ui.ListState, columns []ui.TableColumn) []ui.TableColumn {
	var clean []ui.TableColumn
	var widths map[string]float32
	for i, column := range columns {
		if !finiteWidth(column.Width) || !finiteWidth(column.MinWidth) || !finiteWidth(column.MaxWidth) {
			if clean == nil {
				clean = slices.Clone(columns)
			}
			clean[i].Width = finiteWidthOrDefault(column.Width)
			clean[i].MinWidth = finiteWidthOrDefault(column.MinWidth)
			clean[i].MaxWidth = finiteWidthOrDefault(column.MaxWidth)
		}
		if state == nil || column.Fixed {
			continue
		}
		id := columnID(&column)
		if !finiteWidth(state.Columns.Widths[id]) {
			if widths == nil {
				widths = maps.Clone(state.Columns.Widths)
			}
			delete(widths, id)
		}
	}
	if widths != nil {
		state.Columns.Widths = widths
	}
	if clean != nil {
		return clean
	}
	return columns
}

// LastDisplayedColumn returns the original column index rendered last under
// MyGo's native TableLayout ordering, or -1 when columns is empty. Fixed
// columns remain in their declared slots, while non-fixed columns take
// deduplicated IDs from state.Columns.Order followed by remaining non-fixed
// columns in declaration order.
func LastDisplayedColumn(state *ui.ListState, columns []ui.TableColumn) int {
	if len(columns) == 0 {
		return -1
	}
	lastSlot := len(columns) - 1
	if columns[lastSlot].Fixed {
		return lastSlot
	}
	if state == nil || len(state.Columns.Order) == 0 {
		return lastSlot
	}
	var named []int
	for _, id := range state.Columns.Order {
		j := slices.IndexFunc(columns, func(col ui.TableColumn) bool { return columnID(&col) == id })
		if j >= 0 && !columns[j].Fixed && !slices.Contains(named, j) {
			named = append(named, j)
		}
	}
	movable := append([]int(nil), named...)
	for j := range columns {
		if !columns[j].Fixed && !slices.Contains(named, j) {
			movable = append(movable, j)
		}
	}
	if len(movable) == 0 {
		return lastSlot
	}
	return movable[len(movable)-1]
}

func columnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func finiteWidth(width float32) bool {
	return width >= -math.MaxFloat32 && width <= math.MaxFloat32
}

func finiteWidthOrDefault(width float32) float32 {
	if finiteWidth(width) {
		return width
	}
	return 0
}
