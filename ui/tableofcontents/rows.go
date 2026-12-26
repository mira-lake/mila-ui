package tableofcontents

import (
	"slices"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

func tocRowKey(id string, occurrence int) string {
	return keyutil.SafeKey("toc-r-"+strconv.Itoa(occurrence)+"-", id)
}

func rowIndent(level int) float32 {
	return float32(min(2, max(0, level-1))) * 12
}

type tocItems struct {
	items      []Item
	keys       []string
	indexByKey map[string]int
	rev        uint64
}

func buildItems(items []Item, rev uint64) tocItems {
	if len(items) == 0 {
		return tocItems{rev: rev}
	}
	copied := slices.Clone(items)
	keys := make([]string, len(copied))
	indexByKey := make(map[string]int, len(copied))
	counts := make(map[string]int, len(copied))
	for i, item := range copied {
		occ := counts[item.ID]
		counts[item.ID] = occ + 1
		key := tocRowKey(item.ID, occ)
		keys[i] = key
		indexByKey[key] = i
	}
	return tocItems{
		items:      copied,
		keys:       keys,
		indexByKey: indexByKey,
		rev:        rev,
	}
}

type tocReading struct {
	active    int
	activeKey string
	target    float32
}

func buildReading(its *tocItems, r Reading) tocReading {
	if its == nil || len(its.items) == 0 {
		return tocReading{active: -1, target: -1}
	}
	active, fraction := Progress(its.items, r)
	target := float32(active) + fraction
	if r.ActiveID != "" {
		for i, h := range its.items {
			if h.ID == r.ActiveID {
				active = i
				break
			}
		}
	}
	if active < 0 {
		return tocReading{active: -1, target: -1}
	}
	var activeKey string
	if active < len(its.keys) {
		activeKey = its.keys[active]
	}
	return tocReading{
		active:    active,
		activeKey: activeKey,
		target:    target,
	}
}

type rowView struct {
	id       string
	label    string
	indent   float32
	isActive bool
	isRead   bool
}
