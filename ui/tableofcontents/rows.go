package tableofcontents

import (
	"reflect"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

func tocRowKey(id string, occurrence int) string {
	return keyutil.SafeKey("toc-r-"+strconv.Itoa(occurrence)+"-", id)
}

func rowIndent(level int) float32 {
	return float32(min(2, max(0, level-1))) * 12
}

type tocSnapshot struct {
	items      []Item
	keys       []string
	indexByKey map[string]int
	active     int
	activeKey  string
	target     float32
}

func buildSnapshot(items []Item, r Reading) tocSnapshot {
	active, fraction := Progress(items, r)
	target := float32(active) + fraction
	if r.ActiveID != "" {
		for i, h := range items {
			if h.ID == r.ActiveID {
				active = i
				break
			}
		}
	}
	if active < 0 {
		target = -1
	}
	if len(items) == 0 {
		return tocSnapshot{active: -1, target: -1}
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
	var activeKey string
	if active >= 0 && active < len(keys) {
		activeKey = keys[active]
	}
	return tocSnapshot{
		items:      copied,
		keys:       keys,
		indexByKey: indexByKey,
		active:     active,
		activeKey:  activeKey,
		target:     target,
	}
}

func equalSnapshots(a, b tocSnapshot) bool {
	return a.active == b.active &&
		a.activeKey == b.activeKey &&
		a.target == b.target &&
		slices.Equal(a.items, b.items)
}

type rowView struct {
	id       string
	label    string
	indent   float32
	isActive bool
	isRead   bool
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
