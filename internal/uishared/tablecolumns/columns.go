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
		id := column.ID
		if id == "" {
			id = column.Title
		}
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

func finiteWidth(width float32) bool {
	return width >= -math.MaxFloat32 && width <= math.MaxFloat32
}

func finiteWidthOrDefault(width float32) float32 {
	if finiteWidth(width) {
		return width
	}
	return 0
}
