package table

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// displayedColumns resolves visible column indexes in reading order.
// Fixed columns keep their catalog slots. A partial saved order names
// movable columns first, followed by the others in catalog order.
func displayedColumns(saved []string, columns []ui.TableColumn, byID map[string]int) []int {
	order := make([]int, len(columns))
	seen := make([]bool, len(columns))
	slot := 0
	add := func(i int) {
		if seen[i] || columns[i].Fixed {
			return
		}
		seen[i] = true
		for columns[slot].Fixed {
			slot++
		}
		order[slot] = i
		slot++
	}
	for _, id := range saved {
		if i, ok := byID[id]; ok {
			add(i)
		}
	}
	for i := range columns {
		if columns[i].Fixed {
			order[i] = i
		} else {
			add(i)
		}
	}
	return order
}

// Native header moves cross at most one neighbor per pointer sample. Keep
// the native preview, then apply its midpoint rule to the full displacement.
func (p *tablePresentation) bindHeaderDrop(table ui.Element, headers []ui.Element, peekOrder func() []int, rtl ui.Reader[bool], col int) {
	var start float32
	var version uint64
	var valid, moving bool
	var before ui.TableLayout
	header := headers[col]
	// Press ends before the native pointer handler commits its preview,
	// including on cancellation. Restore the layout the preview started with
	// in this separate handler so a canceled or reversed drag commits nothing.
	header.OnPress(func(down bool) {
		if !down && moving {
			p.layout.Set(before)
			p.layout.Notify()
		}
	})
	header.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			start, _, valid = table.WindowToLocal(ev.Window.X, ev.Window.Y)
			version, moving = p.orderVersion, false
		case ui.PointerMove:
			if !valid || moving {
				return
			}
			// Match the native four-DIP horizontal drag threshold.
			if x, _, ok := table.WindowToLocal(ev.Window.X, ev.Window.Y); ok && uimath.Abs32(x-start) > 4 {
				before, moving = p.layout.Peek(), true
			}
		case ui.PointerRelease, ui.PointerCancel:
			valid = false
			if !moving {
				return
			}
			before, moving = ui.TableLayout{}, false
			var next []string
			if x, _, ok := table.WindowToLocal(ev.Window.X, ev.Window.Y); ok && ev.Kind == ui.PointerRelease && !p.isDisabledNow() {
				delta := x - start
				if rtl.Peek() {
					delta = -delta
				}
				next = p.moveHeader(peekOrder(), headers, col, delta)
			}
			p.dropHeader(version, next)
		}
	})
}

func (p *tablePresentation) moveHeader(order []int, headers []ui.Element, col int, delta float32) []string {
	from := slices.Index(order, col)
	step := 1
	if delta < 0 {
		step, delta = -1, -delta
	}
	to := from
	for j := from + step; j >= 0 && j < len(order) && !p.columns[order[j]].Fixed; j += step {
		w := headers[order[j]].LayoutBounds().W
		if w <= 0 || delta <= w/2 {
			break
		}
		to, delta = j, delta-w
	}
	if to == from {
		return nil
	}
	next := make([]string, len(order))
	for i, j := range order {
		next[i] = tableColumnID(&p.columns[j])
	}
	for i := from; i != to; i += step {
		next[i], next[i+step] = next[i+step], next[i]
	}
	return next
}

// ColumnLayout preserves the complete column order while native Table receives
// only visible columns. Retain one per table/window alongside its TableLayout
// signal. The zero value is ready to use. It owns no visibility, widths, rows,
// or elements. Do not copy a ColumnLayout after first use.
type ColumnLayout struct {
	core tablecore.ColumnOrder
}

// Project returns the catalog entries not named by hidden, in catalog order,
// and reconciles layout.Order with the complete retained order. All catalog IDs
// must be nonempty and unique; titles are presentation only. Use the returned
// slice's columns[col].ID in native cell and HeaderCell callbacks.
//
// Call before every Table build or layout update, including while all columns
// are visible. Native drags report a visible-only order. A partial order
// permutes only the slots of the movable IDs it names. Host changes to
// layout.Order use the same rule. A complete order replaces all retained slots.
// Fixed columns retain native placement on screen. Existing catalog IDs keep
// their order, removed IDs are forgotten, and new IDs append in catalog order.
// Widths and the host's hidden map are never modified, including entries for
// removed IDs. Prune those explicitly if needed.
// Required columns and defaults are host policy: omit required IDs from hidden.
func (s *ColumnLayout) Project(layout *ui.TableLayout, catalog []ui.TableColumn, hidden map[string]bool) []ui.TableColumn {
	if s != nil && layout != nil {
		if next, changed := s.core.Reconcile(layout.Order, len(catalog), func(i int) (string, bool) {
			return catalog[i].ID, catalog[i].Fixed
		}); changed {
			layout.Order = next
		}
	}
	visible := make([]ui.TableColumn, 0, len(catalog))
	for _, col := range catalog {
		if !hidden[col.ID] {
			visible = append(visible, col)
		}
	}
	return visible
}

// The native grip is a child of the header and captures the pointer itself.
// Neither the grip nor an unsortable header has to hold keyboard focus.
func (p *tablePresentation) bindColumnEscape(table ui.Element, headers []ui.Element) {
	pressed := ui.NewSignal(-1)
	end := func() { pressed.Set(-1) }
	table.OnPressOutside(end).OnChange(end)
	mount.ObserveInput(table, func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			end()
			x, y := table.LocalToWindow(ev.X, ev.Y)
			for i, h := range headers {
				if !p.columns[i].Fixed && h.Bounds().Contains(ui.Point{X: x, Y: y}) {
					pressed.Set(i)
					return
				}
			}
		case ui.InputPointerUp:
			end()
		}
	})
	ui.Watch(func() bool {
		return pressed.Get() >= 0 && p.context.KeyDown(ui.KeyEscape)
	}, func(down, _ bool) {
		if !down {
			return
		}
		header := headers[pressed.Peek()]
		end()
		if p.isDisabledNow() || table.FocusWithin() && !header.Focused() {
			return
		}
		p.cancelHeader = header
		p.layout.Notify()
	})
}
