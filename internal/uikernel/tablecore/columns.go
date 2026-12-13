package tablecore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	columnShrinkThreshold    = 64
	maxRetainedColumnScratch = 256
)

type columnSlot struct {
	fixed bool
	named bool
}

// ColumnOrder preserves the complete retained column order while views project
// only visible columns. The zero value is ready to use. Do not copy a
// ColumnOrder after first use.
type ColumnOrder struct {
	order          []string
	catalogIDs     []string
	slotsScratch   map[string]columnSlot
	slotsCap       int
	movableScratch []string
	workOrder      []string
}

// Reconcile synchronizes the retained complete column order against the current
// layout order and catalog description.
//
// When neither catalog IDs nor current order have changed since the previous
// call, Reconcile performs zero allocations and returns (nil, false). Otherwise
// it computes the updated complete order following native visibility rules:
//   - A complete order naming every unique catalog ID replaces all retained slots.
//   - A partial order (such as a visible-only native header drag) permutes only
//     the slots of the movable IDs it names, keeping fixed and hidden columns in
//     their retained slots.
//   - Removed catalog IDs are dropped and newly added IDs append in catalog order.
//
// When changed is true, order is a detached clone safe for host or UI mutation.
// Reusable scratch buffers are cleared before return and released on empty,
// oversized, or sharply shrunk catalogs so stale column IDs are never retained.
func (s *ColumnOrder) Reconcile(current []string, count int, colAt func(i int) (id string, fixed bool)) (order []string, changed bool) {
	if s == nil {
		return nil, false
	}
	if count <= 0 || colAt == nil {
		if len(s.catalogIDs) == 0 && len(s.order) == 0 && len(current) == 0 {
			return nil, false
		}
		s.releaseAll()
		return nil, true
	}

	// Native pointer/animation frames usually change neither catalog nor order.
	// Compare contents: callers may edit either slice in place.
	if s.sameCatalog(count, colAt) && kernelbase.StringsEqual(current, s.order) {
		return nil, false
	}

	if s.slotsScratch == nil {
		s.slotsScratch = make(map[string]columnSlot, count)
		s.slotsCap = count
	} else if count > s.slotsCap {
		s.slotsCap = count
	}
	slots := s.slotsScratch
	for i := range count {
		id, fixed := colAt(i)
		slots[id] = columnSlot{fixed: fixed}
	}
	uniqueCount := len(slots)

	work := s.workOrder[:0]
	if cap(work) < uniqueCount {
		clear(s.workOrder)
		work = make([]string, 0, uniqueCount)
	}
	for _, id := range current {
		if col, known := slots[id]; known && !col.named {
			work = append(work, id)
			col.named = true
			slots[id] = col
		}
	}

	if len(work) < uniqueCount {
		// Native orders include fixed columns at their projected screen positions.
		// Only named movable columns exchange slots in a partial order.
		movable := s.movableScratch[:0]
		if cap(movable) < len(work) {
			clear(s.movableScratch)
			movable = make([]string, 0, len(work))
		}
		for _, id := range work {
			if !slots[id].fixed {
				movable = append(movable, id)
			}
		}
		movableHead := 0
		clear(work)
		work = work[:0]
		appendSlot := func(id string) {
			col, known := slots[id]
			if !known {
				return
			}
			delete(slots, id)
			if col.named && !col.fixed {
				id = movable[movableHead]
				movableHead++
			}
			work = append(work, id)
		}
		for _, id := range s.order {
			appendSlot(id)
		}
		// The remaining slots belong to newly added columns.
		for i := range count {
			id, _ := colAt(i)
			appendSlot(id)
		}
		clear(movable)
		s.movableScratch = trimStringScratch(movable[:0], count)
	} else {
		s.movableScratch = trimStringScratch(s.movableScratch, count)
	}

	// Copy reconciled order into s.order, clearing removed tail strings and
	// shrinking capacity after sharp drops.
	clear(s.order)
	if cap(s.order) < len(work) || shouldShrinkStrings(cap(s.order), len(work)) {
		s.order = make([]string, len(work))
	} else {
		s.order = s.order[:len(work)]
	}
	copy(s.order, work)

	// Clear and bound workOrder scratch so no stale IDs linger.
	clear(work)
	s.workOrder = trimStringScratch(work[:0], count)

	// Refresh catalog ID snapshot with bounded capacity and zero tail retention.
	clear(s.catalogIDs)
	if cap(s.catalogIDs) < count || shouldShrinkStrings(cap(s.catalogIDs), count) {
		s.catalogIDs = make([]string, 0, count)
	} else {
		s.catalogIDs = s.catalogIDs[:0]
	}
	for i := range count {
		id, _ := colAt(i)
		s.catalogIDs = append(s.catalogIDs, id)
	}

	// Always clear slot map before returning so no string keys stay pinned.
	clear(slots)
	if s.slotsCap > maxRetainedColumnScratch || shouldShrinkStrings(s.slotsCap, count) {
		s.slotsScratch = nil
		s.slotsCap = 0
	}

	// Keep separate storage: native input and host code may replace or edit Order.
	return kernelbase.StringsClone(s.order), true
}

func (s *ColumnOrder) sameCatalog(count int, colAt func(i int) (id string, fixed bool)) bool {
	if len(s.catalogIDs) != count {
		return false
	}
	for i := range count {
		id, _ := colAt(i)
		if s.catalogIDs[i] != id {
			return false
		}
	}
	return true
}

func (s *ColumnOrder) releaseAll() {
	clear(s.order)
	s.order = nil
	clear(s.catalogIDs)
	s.catalogIDs = nil
	clear(s.movableScratch)
	s.movableScratch = nil
	clear(s.workOrder)
	s.workOrder = nil
	if s.slotsScratch != nil {
		clear(s.slotsScratch)
		s.slotsScratch = nil
		s.slotsCap = 0
	}
}

func shouldShrinkStrings(capacity, active int) bool {
	return capacity > columnShrinkThreshold && capacity > active*4
}

func trimStringScratch(buf []string, active int) []string {
	if cap(buf) > maxRetainedColumnScratch || shouldShrinkStrings(cap(buf), active) {
		return nil
	}
	return buf[:0]
}
