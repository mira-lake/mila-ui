package tag

import (
	"slices"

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

type animatedTagsFocus struct {
	selected  handlepool.Slots[string]
	available handlepool.Slots[string]
	clear     handlepool.Slot
}

func (f *animatedTagsFocus) request(req pendingTagFocus) {
	if req.zone == zoneNone || req.id == "" {
		return
	}
	f.selected.CancelFocus()
	f.available.CancelFocus()
	if req.zone == zoneSelected {
		f.selected.RequestFocus(req.id)
		return
	}
	f.available.RequestFocus(req.id)
}

func (f *animatedTagsFocus) release() {
	f.selected.Clear()
	f.available.Clear()
	f.clear.Release()
}

type animatedPartition struct {
	byID                 map[string]AnimatedItem
	selectedSet          map[string]struct{}
	selectedIndex        map[string]int
	availableIndex       map[string]int
	catalog              []AnimatedItem
	selectedItems        []AnimatedItem
	availableItems       []AnimatedItem
	selectedIDs          []string
	availableIDs         []string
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
	selectedIndex := make(map[string]int, len(selected))
	selectedItems := make([]AnimatedItem, 0, len(selected))
	selectedIDs := make([]string, 0, len(selected))
	hasRemovable := false
	for _, id := range selected {
		if _, seen := selectedSet[id]; seen {
			continue
		}
		if it, ok := byID[id]; ok {
			selectedSet[id] = struct{}{}
			selectedIndex[id] = len(selectedItems)
			selectedItems = append(selectedItems, it)
			selectedIDs = append(selectedIDs, id)
			if !it.Disabled {
				hasRemovable = true
			}
		}
	}

	availableCount := len(catalog) - len(selectedItems)
	availableIndex := make(map[string]int, availableCount)
	availableItems := make([]AnimatedItem, 0, availableCount)
	availableIDs := make([]string, 0, availableCount)
	for _, it := range catalog {
		if _, ok := selectedSet[it.ID]; !ok {
			availableIndex[it.ID] = len(availableItems)
			availableItems = append(availableItems, it)
			availableIDs = append(availableIDs, it.ID)
		}
	}

	return animatedPartition{
		byID:                 byID,
		selectedSet:          selectedSet,
		selectedIndex:        selectedIndex,
		availableIndex:       availableIndex,
		catalog:              catalog,
		selectedItems:        selectedItems,
		availableItems:       availableItems,
		selectedIDs:          selectedIDs,
		availableIDs:         availableIDs,
		hasRemovableSelected: hasRemovable,
	}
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
