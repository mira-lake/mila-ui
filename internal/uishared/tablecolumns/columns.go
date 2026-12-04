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
	order := state.Columns.Order
	// Any non-fixed column omitted from Order (including duplicate IDs after
	// the first declaration match) appends after ordered columns in declaration
	// order, so the highest such index is the last displayed column.
	for j := lastSlot; j >= 0; j-- {
		if columns[j].Fixed {
			continue
		}
		id := columnID(&columns[j])
		if firstColumnByID(columns, id) == j && slices.Contains(order, id) {
			continue
		}
		return j
	}
	// Otherwise every non-fixed column appears in Order; walk Order in reverse
	// to find the last unique valid non-fixed match (first occurrence wins).
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		if slices.Contains(order[:i], id) {
			continue
		}
		if j := firstColumnByID(columns, id); j >= 0 && !columns[j].Fixed {
			return j
		}
	}
	return lastSlot
}

// HasResizeGrip reports whether column col displays a native MyGo resize grip.
// Pass lastCol from LastDisplayedColumn(state, columns) so callers avoid
// recomputing it per header cell.
func HasResizeGrip(state *ui.ListState, columns []ui.TableColumn, col, lastCol int) bool {
	if col < 0 || col >= len(columns) || columns[col].Fixed {
		return false
	}
	c := &columns[col]
	if c.Width > 0 {
		return true
	}
	if state != nil && state.Columns.Widths != nil {
		if w, ok := state.Columns.Widths[columnID(c)]; ok && w > 0 {
			return true
		}
	}
	// Match MyGo's native tableHeader: the last displayed flex column has no resize grip.
	return col != lastCol
}

type headerResizeGripState struct {
	pressed bool
}

// HeaderResizeGripStyle configures column-header resize-grip masking and active
// grip repainting using explicit colors and width without importing ui/theme.
type HeaderResizeGripStyle struct {
	GripWidth      float32
	Accent         ui.Color
	RestFill       ui.Color
	HoverFill      ui.Color
	MaskTrailing   bool
	PreserveAccent bool
	Hoverable      bool
}

// StyleHeaderResizeGrip suppresses the trailing resting separator on the last
// displayed column header while preserving interactive column resizing, and
// repaints the active resize grip with Accent when PreserveAccent is true.
func StyleHeaderResizeGrip(c *ui.Context, el ui.Element, s HeaderResizeGripStyle) {
	if !s.MaskTrailing && !s.PreserveAccent {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	gripState := ui.Local(el, "mila-table-grip-state", func() headerResizeGripState { return headerResizeGripState{} })
	if !el.InView() || c.WindowHidden() || el.IsDisabled() {
		gripState.pressed = false
	}
	w := el.LayoutBounds().W
	grip := s.GripWidth
	inGrip := func(x float32) bool {
		if !(w > 0) {
			return false
		}
		if rtl {
			return x >= 0 && x <= grip
		}
		return x >= w-grip && x <= w
	}
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && inGrip(ev.X) {
				gripState.pressed = true
			}
		case ui.InputPointerUp:
			gripState.pressed = false
		}
	})
	px, _, over := el.PointerPosition()
	gripActive := (over && inGrip(px)) || gripState.pressed
	if gripActive {
		if s.PreserveAccent {
			accent := s.Accent
			el.DrawOver(func(p *ui.Painter, r ui.Rect) {
				x := r.X + r.W - 1
				if rtl {
					x = r.X
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + r.H/4, W: 1, H: r.H / 2}, accent, 0)
			})
		}
		return
	}
	if s.MaskTrailing {
		fill := s.RestFill
		if s.Hoverable && el.Hovered() {
			fill = s.HoverFill
		}
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 2 {
				return
			}
			const maskW float32 = 1.5
			x := r.X + r.W - maskW
			if rtl {
				x = r.X
			}
			top := max(r.Y+1, r.Y+r.H/4-1)
			bottom := min(r.Y+r.H-1, r.Y+r.H*3/4+1)
			if bottom > top {
				p.Fill(ui.Rect{X: x, Y: top, W: maskW, H: bottom - top}, fill, 0)
			}
		})
	}
}

func firstColumnByID(columns []ui.TableColumn, id string) int {
	for i := range columns {
		if columnID(&columns[i]) == id {
			return i
		}
	}
	return -1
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
