package table

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// ColumnLayout preserves the complete column order while native Table receives
// only visible columns. Retain one per table/window alongside its ListState.
// The zero value is ready to use. It owns no visibility, widths, rows or elements.
// Do not copy a ColumnLayout after first use.
type ColumnLayout struct {
	order      []string
	catalogIDs []string
}

// Project returns the catalog entries not named by hidden, in catalog order,
// and reconciles layout.Order with the complete retained order. All catalog IDs
// must be nonempty and unique; titles are presentation only. Use the returned
// slice's columns[col].ID in native cell and HeaderCell callbacks.
//
// Call before every Table build, including while all columns are visible. Native
// drags report a visible-only order. A partial order permutes only the slots
// of the movable IDs it names. Host changes to layout.Order use the same rule.
// A complete order replaces all retained slots. Fixed columns retain native
// placement on screen. Existing catalog IDs keep their order, removed IDs are
// forgotten, and new IDs append in catalog order. Widths and the host's hidden
// map are never modified, including entries for removed IDs. Prune those
// explicitly if needed.
// Required columns and defaults are host policy: omit required IDs from hidden.
func (s *ColumnLayout) Project(layout *ui.TableLayout, catalog []ui.TableColumn, hidden map[string]bool) []ui.TableColumn {
	// Native pointer/animation frames usually change neither catalog nor order.
	// Compare contents: callers may edit either slice in place.
	if !s.sameCatalog(catalog) || !slices.Equal(layout.Order, s.order) {
		s.reconcile(layout, catalog)
	}
	visible := make([]ui.TableColumn, 0, len(catalog))
	for _, col := range catalog {
		if !hidden[col.ID] {
			visible = append(visible, col)
		}
	}
	return visible
}

func (s *ColumnLayout) sameCatalog(catalog []ui.TableColumn) bool {
	if len(s.catalogIDs) != len(catalog) {
		return false
	}
	for i, col := range catalog {
		if s.catalogIDs[i] != col.ID {
			return false
		}
	}
	return true
}

func (s *ColumnLayout) reconcile(layout *ui.TableLayout, catalog []ui.TableColumn) {
	type slot struct{ fixed, named bool }
	slots := make(map[string]slot, len(catalog))
	for _, col := range catalog {
		slots[col.ID] = slot{fixed: col.Fixed}
	}
	order := make([]string, 0, min(len(catalog), len(layout.Order)))
	for _, id := range layout.Order {
		if col, known := slots[id]; known && !col.named {
			order = append(order, id)
			col.named = true
			slots[id] = col
		}
	}
	if len(order) < len(catalog) {
		// Native orders include fixed columns at their projected screen positions.
		// Only named movable columns exchange slots in a partial order.
		movable := slices.DeleteFunc(order, func(id string) bool { return slots[id].fixed })
		order = make([]string, 0, len(catalog))
		appendSlot := func(id string) {
			col, known := slots[id]
			if !known {
				return
			}
			delete(slots, id)
			if col.named && !col.fixed {
				id = movable[0]
				movable = movable[1:]
			}
			order = append(order, id)
		}
		for _, id := range s.order {
			appendSlot(id)
		}
		// The remaining slots belong to newly added columns.
		for _, col := range catalog {
			appendSlot(col.ID)
		}
	}
	s.order = order
	clear(s.catalogIDs)
	s.catalogIDs = s.catalogIDs[:0]
	for _, col := range catalog {
		s.catalogIDs = append(s.catalogIDs, col.ID)
	}
	// Keep separate storage: native input and host code may replace or edit Order.
	layout.Order = slices.Clone(order)
}
