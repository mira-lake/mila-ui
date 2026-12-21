// Package tablecolumns prepares column sizing and saved layouts for MyGo collections.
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
func Sanitize(layout *ui.TableLayout, columns []ui.TableColumn) []ui.TableColumn {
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
		if layout == nil || column.Fixed {
			continue
		}
		id := columnID(&column)
		if !finiteWidth(layout.Widths[id]) {
			if widths == nil {
				widths = maps.Clone(layout.Widths)
			}
			delete(widths, id)
		}
	}
	if widths != nil {
		layout.Widths = widths
	}
	if clean != nil {
		return clean
	}
	return columns
}

// HasResizeGrip reports whether column col displays a native MyGo resize grip.
// Pass lastCol as the last displayed column index so callers avoid
// recomputing it per header cell.
func HasResizeGrip(layout *ui.TableLayout, columns []ui.TableColumn, col, lastCol int) bool {
	if col < 0 || col >= len(columns) || columns[col].Fixed {
		return false
	}
	c := &columns[col]
	w := c.Width
	if layout != nil && layout.Widths != nil {
		if saved, ok := layout.Widths[columnID(c)]; ok {
			w = saved
		}
	}
	if w > 0 {
		return true
	}
	// Match MyGo's native table header: the last displayed flex column has no resize grip.
	return col != lastCol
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

// CloneLayout isolates both mutable collections in a saved table layout.
func CloneLayout(l ui.TableLayout) ui.TableLayout {
	return ui.TableLayout{
		Widths: maps.Clone(l.Widths),
		Order:  slices.Clone(l.Order),
	}
}
