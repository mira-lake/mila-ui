// Package tablecolumns prepares column sizing, display order, and header
// resize-grip styling for MyGo collections.
package tablecolumns

import (
	"maps"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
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

// LastDisplayedColumn returns the original column index rendered last under
// MyGo's native TableLayout ordering, or -1 when columns is empty. Fixed
// columns remain in their declared slots, while non-fixed columns take
// deduplicated IDs from layout.Order followed by remaining non-fixed columns
// in declaration order.
func LastDisplayedColumn(layout *ui.TableLayout, columns []ui.TableColumn) int {
	if len(columns) == 0 {
		return -1
	}
	lastSlot := len(columns) - 1
	if columns[lastSlot].Fixed {
		return lastSlot
	}
	if layout == nil || len(layout.Order) == 0 {
		return lastSlot
	}
	order := layout.Order
	bestCol := lastSlot
	bestPos := -1
	// Walk declared columns in reverse: any non-fixed column omitted from Order
	// (including duplicate IDs after the first declaration match) appends after
	// ordered columns in declaration order, so the highest such index wins at
	// once. Otherwise the column whose first occurrence in Order is latest wins.
	for j := lastSlot; j >= 0; j-- {
		if columns[j].Fixed {
			continue
		}
		id := columnID(&columns[j])
		if firstColumnByID(columns, id) != j {
			return j
		}
		pos := slices.Index(order, id)
		if pos < 0 {
			return j
		}
		if pos > bestPos {
			bestPos = pos
			bestCol = j
		}
	}
	return bestCol
}

// HasResizeGrip reports whether column col displays a native MyGo resize grip.
// Pass lastCol from LastDisplayedColumn(layout, columns) so callers avoid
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

// HeaderResizeGripStyle configures column-header resize-grip masking and active
// grip repainting using explicit colors and width without importing ui/theme.
type HeaderResizeGripStyle struct {
	GripWidth      float32
	Accent         s.Color
	RestFill       s.Color
	HoverFill      s.Color
	MaskTrailing   bool
	PreserveAccent bool
	Hoverable      bool
}

type gripWatchState struct {
	style  HeaderResizeGripStyle
	hidden bool
	inView bool
}

// StyleHeaderResizeGrip suppresses the trailing resting separator on the last
// displayed column header while preserving interactive column resizing, and
// repaints the active resize grip with Accent when PreserveAccent is true.
// style runs inside reactive tracking so theme, column-order, and saved-width
// updates take effect without remounting the header cell.
func StyleHeaderResizeGrip(el ui.Element, style func() HeaderResizeGripStyle) {
	if !el.Valid() || style == nil {
		return
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	inView := el.InView(ui.InViewOptions{})
	var (
		rtl         bool
		curStyle    HeaderResizeGripStyle
		seenInView  bool
		gripPressed bool
		ptrOver     bool
		ptrX        float32
		overGrip    bool
		dirInit     bool
		styleInit   bool
	)

	// Subscribe to window and subtree direction changes while querying el's
	// effective subtree direction so explicit Direction overrides stay honored.
	ui.Watch(func() ui.Direction {
		dir := c.Direction()
		if el.Valid() {
			el.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	}, func(next, _ ui.Direction) {
		rtl = next == ui.RightToLeft
		if dirInit {
			el.Repaint()
		}
		dirInit = true
	})

	ui.Watch(func() gripWatchState {
		return gripWatchState{
			style:  style(),
			hidden: hidden.Get(),
			inView: inView.Get(),
		}
	}, func(next, _ gripWatchState) {
		if next.inView {
			seenInView = true
		}
		curStyle = next.style
		if next.hidden || (seenInView && !next.inView) {
			gripPressed = false
			ptrOver = false
			overGrip = false
		}
		if styleInit {
			el.Repaint()
		}
		styleInit = true
	})

	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			ptrX = ev.X
			ptrOver = true
			overGrip = pointInGrip(ev.X, el.LayoutBounds().W, curStyle.GripWidth, rtl)
			if ev.Button == 0 && overGrip {
				gripPressed = true
				el.Repaint()
			}
		case ui.InputPointerUp:
			ptrX = ev.X
			if ev.Canceled {
				ptrOver = false
				overGrip = false
			} else {
				overGrip = pointInGrip(ev.X, el.LayoutBounds().W, curStyle.GripWidth, rtl)
			}
			gripPressed = false
			el.Repaint()
		}
	})

	el.OnPointerMove(func(x, _ float32) {
		ptrX = x
		ptrOver = true
		nextOver := pointInGrip(x, el.LayoutBounds().W, curStyle.GripWidth, rtl)
		if nextOver != overGrip {
			overGrip = nextOver
			el.Repaint()
		}
	})

	el.OnHover(func(in bool) {
		ptrOver = in
		if !in && overGrip {
			overGrip = false
			el.Repaint()
		}
	})

	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		if disabled || !p.Pressed() {
			gripPressed = false
		}
		st := curStyle
		if !st.MaskTrailing && !st.PreserveAccent {
			return
		}
		gripActive := !disabled && (gripPressed || (ptrOver && pointInGrip(ptrX, r.W, st.GripWidth, rtl)))
		if gripActive {
			if st.PreserveAccent && st.Accent.A > 0 {
				x := r.X + r.W - 1
				if rtl {
					x = r.X
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + r.H/4, W: 1, H: r.H / 2}, st.Accent, 0)
			}
			return
		}
		if st.MaskTrailing {
			fill := st.RestFill
			if st.Hoverable && p.Hovered() && !disabled {
				fill = st.HoverFill
			}
			if fill.A == 0 || r.W <= 0 || r.H <= 2 {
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
		}
	})
}

func pointInGrip(x, width, grip float32, rtl bool) bool {
	if !(width > 0) || !(grip > 0) {
		return false
	}
	if rtl {
		return x >= 0 && x <= grip
	}
	return x >= width-grip && x <= width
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

// CloneLayout isolates both mutable collections in a saved table layout.
func CloneLayout(l ui.TableLayout) ui.TableLayout {
	return ui.TableLayout{
		Widths: maps.Clone(l.Widths),
		Order:  slices.Clone(l.Order),
	}
}
