package tableofcontents

import (
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

func tocRowKey(id string, occurrence int) string {
	clean := len(id) > 0 && len(id) <= 48 && !strings.ContainsAny(id, "\x00\r\n{}")
	if clean {
		for i := range len(id) {
			if id[i] < 0x20 || id[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return fmt.Sprintf("toc-r-%d-k-%s", occurrence, id)
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return fmt.Sprintf("toc-r-%d-h-%016x", occurrence, h.Sum64())
}

type rowSlot struct {
	id         string
	occurrence int
}

type directoryRow struct {
	id     string
	key    any
	handle ui.Handle
}

type directoryRows struct {
	order  []*directoryRow
	slots  map[rowSlot]*directoryRow
	counts map[string]int
}

func (r *directoryRows) sync(items []Item, pool *handlepool.Pool) {
	if slices.EqualFunc(r.order, items, func(row *directoryRow, item Item) bool { return row.id == item.ID }) {
		return
	}
	if r.slots == nil {
		r.slots = make(map[rowSlot]*directoryRow, len(items))
		r.counts = make(map[string]int, len(items))
	}
	clear(r.counts)
	clear(r.order)
	r.order = slices.Grow(r.order[:0], len(items))
	for _, item := range items {
		slot := rowSlot{id: item.ID, occurrence: r.counts[item.ID]}
		r.counts[item.ID]++
		row := r.slots[slot]
		if row == nil {
			row = &directoryRow{id: item.ID, key: tocRowKey(item.ID, slot.occurrence)}
			r.slots[slot] = row
		}
		r.order = append(r.order, row)
	}
	for slot, row := range r.slots {
		if slot.occurrence >= r.counts[slot.id] {
			pool.Put(row.handle)
			row.handle = ui.Handle{}
			delete(r.slots, slot)
		}
	}
	switch {
	case len(items) == 0:
		*r = directoryRows{}
	case cap(r.order) > 128 && len(items) < cap(r.order)/4:
		// Drop the spare capacity of a much larger document, keeping live bindings.
		slots := make(map[rowSlot]*directoryRow, len(r.slots))
		maps.Copy(slots, r.slots)
		*r = directoryRows{order: slices.Clone(r.order), slots: slots, counts: make(map[string]int, len(items))}
	}
}
