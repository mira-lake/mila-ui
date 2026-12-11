package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
)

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
