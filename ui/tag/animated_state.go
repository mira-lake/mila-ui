package tag

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type animatedZone uint8

const (
	zoneNone animatedZone = iota
	zoneSelected
	zoneAvailable
)

type pendingTagFocus struct {
	zone animatedZone
	id   string
}

type animatedTagsStateKey struct{}

type animatedTagsState struct {
	pool         *handlepool.Pool
	selected     map[string]*ui.Handle
	available    map[string]*ui.Handle
	clearHandle  ui.Handle
	pendingFocus pendingTagFocus
}

// Close returns all leased handles to the owning window pool.
func (st *animatedTagsState) Close() error {
	if st.pool != nil {
		for _, h := range st.selected {
			st.pool.Put(*h)
		}
		for _, h := range st.available {
			st.pool.Put(*h)
		}
		st.pool.Put(st.clearHandle)
	}
	clear(st.selected)
	clear(st.available)
	st.clearHandle = ui.Handle{}
	st.pendingFocus = pendingTagFocus{}
	return nil
}

type animatedPartition struct {
	byID                 map[string]AnimatedItem
	selectedSet          map[string]struct{}
	catalog              []AnimatedItem
	selectedItems        []AnimatedItem
	availableItems       []AnimatedItem
	hasRemovableSelected bool
}

func partitionAnimatedItems(items []AnimatedItem, selected []string) animatedPartition {
	byID := make(map[string]AnimatedItem, len(items))
	catalog := make([]AnimatedItem, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			continue
		}
		if _, dup := byID[it.ID]; dup {
			continue
		}
		byID[it.ID] = it
		catalog = append(catalog, it)
	}

	selectedSet := make(map[string]struct{}, len(selected))
	selectedItems := make([]AnimatedItem, 0, len(selected))
	hasRemovable := false
	for _, id := range selected {
		if _, seen := selectedSet[id]; seen {
			continue
		}
		if it, ok := byID[id]; ok {
			selectedSet[id] = struct{}{}
			selectedItems = append(selectedItems, it)
			if !it.Disabled {
				hasRemovable = true
			}
		}
	}

	availableItems := make([]AnimatedItem, 0, len(catalog)-len(selectedItems))
	for _, it := range catalog {
		if _, ok := selectedSet[it.ID]; !ok {
			availableItems = append(availableItems, it)
		}
	}

	return animatedPartition{
		byID:                 byID,
		selectedSet:          selectedSet,
		catalog:              catalog,
		selectedItems:        selectedItems,
		availableItems:       availableItems,
		hasRemovableSelected: hasRemovable,
	}
}

func (st *animatedTagsState) pruneHandles(
	pool *handlepool.Pool,
	byID map[string]AnimatedItem,
	selectedSet map[string]struct{},
) {
	if st.selected == nil {
		st.selected = make(map[string]*ui.Handle)
	}
	if st.available == nil {
		st.available = make(map[string]*ui.Handle)
	}
	for id, h := range st.selected {
		if _, ok := selectedSet[id]; !ok {
			pool.Put(*h)
			delete(st.selected, id)
		}
	}
	for id, h := range st.available {
		_, inCatalog := byID[id]
		_, inSelected := selectedSet[id]
		if !inCatalog || inSelected {
			pool.Put(*h)
			delete(st.available, id)
		}
	}
}

func (st *animatedTagsState) handleFor(pool *handlepool.Pool, zone animatedZone, id string) *ui.Handle {
	target := st.available
	if zone == zoneSelected {
		target = st.selected
	}
	if h, ok := target[id]; ok {
		return h
	}
	h := pool.Take()
	target[id] = &h
	return target[id]
}

func nextNeighborFocus(items []AnimatedItem, idx int, sameZone, fallbackZone animatedZone, id string) pendingTagFocus {
	for i := idx + 1; i < len(items); i++ {
		if !items[i].Disabled {
			return pendingTagFocus{zone: sameZone, id: items[i].ID}
		}
	}
	for i := idx - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return pendingTagFocus{zone: sameZone, id: items[i].ID}
		}
	}
	return pendingTagFocus{zone: fallbackZone, id: id}
}

func firstEnabledCatalogID(catalog []AnimatedItem, stillSelected []string) string {
	for _, it := range catalog {
		if !it.Disabled && !slices.Contains(stillSelected, it.ID) {
			return it.ID
		}
	}
	return ""
}

func resolvePendingFocusHandle(st *animatedTagsState, req pendingTagFocus) *ui.Handle {
	if req.zone == zoneSelected {
		if h, ok := st.selected[req.id]; ok {
			return h
		}
		if h, ok := st.available[req.id]; ok {
			return h
		}
	}
	if req.zone == zoneAvailable {
		if h, ok := st.available[req.id]; ok {
			return h
		}
		if h, ok := st.selected[req.id]; ok {
			return h
		}
	}
	return nil
}

func applyAnimatedPendingFocus(c *ui.Context, st *animatedTagsState, disabled bool) {
	if st.pendingFocus.zone == zoneNone {
		return
	}
	req := st.pendingFocus
	st.pendingFocus = pendingTagFocus{}
	if disabled {
		return
	}
	if target := resolvePendingFocusHandle(st, req); target != nil {
		target.Focus(c)
	}
}
