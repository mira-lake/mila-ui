package messagenav

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type entryList = ui.ListElement[uint64, uint64]

type entrySource struct {
	readView func() entryView
	dynamic  bool
}

func listSource[V ui.ListValue[Entry]](entries V) entrySource {
	read, dynamic, _ := readers.InitialList[Entry](entries)
	return entrySource{
		readView: func() entryView { return entryView{entries: read()} },
		dynamic:  dynamic,
	}
}

// String returns the compact key shown in the automation tree.
func (k entryRowKey) String() string {
	if !k.valid {
		return "message-entry-none"
	}
	return keyutil.HashKey("message-entry-", k.id)
}

// Only published rows and their displayed positions survive a projection.
// Both the host slice and the navigator's filter indices may be reused.
type entrySnapshot struct {
	items   entryCatalog
	index   *EntryIndex
	keys    []uint64
	lastKey uint64
	moved   map[uint64]int
	byID    map[string]int
}

func snapshotEntries(current *entrySnapshot, n int, at func(int) Entry) *entrySnapshot {
	if current != nil && len(current.items) == n {
		equal := true
		for i, e := range current.items {
			if e != at(i) {
				equal = false
				break
			}
		}
		if equal {
			return current
		}
	}
	rows := &entrySnapshot{
		items: make(entryCatalog, n), byID: make(map[string]int, n),
		keys: make([]uint64, n),
	}
	// Keep list identity independent of labels and position. A row that
	// disappears cannot donate its pending gesture to a later arrival.
	if current != nil {
		rows.lastKey = current.lastKey
	}
	for i := range n {
		e := at(i)
		var key uint64
		if current != nil {
			if i < len(current.items) && current.items[i].ID == e.ID {
				key = current.keys[i]
			} else if j, ok := current.byID[e.ID]; ok {
				key = current.keys[j]
			}
		}
		if key == 0 {
			rows.lastKey++
			key = rows.lastKey
		}
		rows.keys[i] = key
		if key != uint64(i+1) {
			if rows.moved == nil {
				rows.moved = make(map[uint64]int)
			}
			rows.moved[key] = i
		}
		rows.items[i] = e
		rows.byID[e.ID] = i
	}
	return rows
}

// Appending to a conversation keeps every key in its original slot, so
// only filtering or reordering requires a separate reverse index.
func (r *entrySnapshot) indexOfKey(key uint64) (int, bool) {
	if key == 0 {
		return -1, false
	}
	if key <= uint64(len(r.keys)) && r.keys[key-1] == key {
		return int(key - 1), true
	}
	if r.index != nil {
		if i, ok := slices.BinarySearch(r.keys, key); ok {
			return i, true
		}
	} else if i, ok := r.moved[key]; ok {
		return i, true
	}
	return -1, false
}

func snapshotView(current *entrySnapshot, v *entryView) *entrySnapshot {
	if v.index != nil {
		return v.index
	}
	return snapshotEntries(current, v.EntryCount(), func(i int) Entry { return v.entryAt(i) })
}

func (r *entrySnapshot) lookup(id string) (int, Entry) {
	if r.index != nil && len(r.keys) > 0 {
		if i, ok := r.indexOfKey(r.index.Lookup.Key(id)); ok {
			if e := r.item(i); e.ID == id {
				return i, e
			}
		}
	} else if i, ok := r.byID[id]; ok {
		return i, r.items[i]
	}
	return -1, Entry{}
}

type entrySelection struct {
	core       *messagenavcore.State
	rows       *ui.Signal[*entrySnapshot]
	key        *ui.Signal[uint64]
	lastSynced uint64
	pressedBy  uint64
}

func newEntrySelection(core *messagenavcore.State, rows *ui.Signal[*entrySnapshot]) entrySelection {
	return entrySelection{core: core, rows: rows, key: ui.NewSignal(uint64(0)).OwnedWrite()}
}

func (r *entrySelection) list(scroll *ui.ScrollState, label func() string, row func(Entry, uint64)) *entryList {
	indexed := r.rows.Peek().index != nil
	list := ui.List[uint64, uint64](func() []uint64 { return r.rows.Get().keys },
		func(k uint64) uint64 { return k },
		func(k uint64, item ui.ListRow) {
			// Replacing a pressed entry retires its gesture even if the ID stays.
			mount.KeyedAny(func() any {
				rows := r.rows.Get()
				if i, ok := rows.indexOfKey(k); ok {
					return rows.item(i)
				}
				return Entry{}
			}, func(v any) {
				e := v.(Entry)
				if _, ok := r.rows.Peek().indexOfKey(k); ok {
					if indexed {
						item.Element().Label(messagenavcore.RowLabel(e.Meta, e.Label))
					}
					row(e, k)
				}
			})
		})
	// RowLabel also enables native prefix search across every item. Give
	// indexed rows their accessible names only when they are mounted.
	if !indexed {
		list.RowLabel(func(k uint64) string {
			rows := r.rows.Peek()
			i, ok := rows.indexOfKey(k)
			if !ok {
				return ""
			}
			e := rows.item(i)
			return messagenavcore.RowLabel(e.Meta, e.Label)
		})
	}
	list.Select(r.key).
		SelectionColor(s.Transparent).
		SelectionTextColor(s.Palette.Text).
		RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
		TrackScroll(scroll).
		Label(label).
		Style(s.Width(s.Fill), s.MinHeight(0), s.Background(s.Transparent))
	return list
}

func (r *entrySelection) syncKey() {
	var key uint64
	keys := r.rows.Peek().keys
	if i := r.core.Cursor; i >= 0 && i < len(keys) {
		key = keys[i]
	}
	r.lastSynced = key
	r.key.Set(key)
}

func (r *entrySelection) previewKey() entryRowKey {
	rows := r.rows.Peek()
	if i, ok := rows.indexOfKey(r.key.Peek()); ok {
		return makeRowKey(rows.item(i).ID)
	}
	return entryRowKey{}
}

// Live validation returns the host's current position. Keep keyboard navigation
// in the displayed order until the host publishes the new order.
func (r *entrySelection) syncDisplayedCursor(id string) {
	r.core.Cursor, _ = r.rows.Peek().lookup(id)
	r.syncKey()
}

func (r *entrySelection) inspect(activeID string) (int, messagenavcore.ScrollCommand) {
	idx, cmd := r.core.Inspect(r.rows.Peek(), activeID)
	r.syncKey()
	return idx, cmd
}

func revealEntry(list *entryList, idx int, cmd messagenavcore.ScrollCommand) {
	switch cmd {
	case messagenavcore.ScrollCenter:
		list.ScrollTo(idx, s.Center)
	case messagenavcore.ScrollIntoView:
		// A retained key can still have its old measured bounds after a
		// reorder. Use the nearest edge for targets outside the last frame.
		first, last := list.Visible()
		switch {
		case first < last && idx >= last:
			list.ScrollTo(idx, s.End)
		case idx < first:
			list.ScrollTo(idx, s.Start)
		default:
			list.ScrollTo(idx, 0)
		}
	}
}

// A row can retire without a release or cancel. Its replacement can have the
// same entry key but owns a different press. The returned predicate reports
// whether a non-primary pointer hijack should block the next click.
func (r *entrySelection) bindPress(b ui.Element) func() bool {
	c := ui.Current()
	owner := b.ID()
	alive := true
	var (
		primaryDown bool
		hijacked    bool
	)
	release := func() {
		if r.pressedBy == owner {
			r.pressedBy = 0
		}
		primaryDown = false
	}
	ui.OnCleanup(func() {
		alive = false
		release()
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				r.pressedBy = owner
				primaryDown = true
				hijacked = false
			} else {
				primaryDown = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			release()
			if !wasPrimary {
				hijacked = true
				c.Post(func() {
					if alive {
						hijacked = false
					}
				})
			} else {
				hijacked = false
			}
		case ui.PointerCancel:
			release()
			hijacked = false
		}
	})
	b.OnKey(func(ui.KeyEvent) bool {
		hijacked = false
		return false
	})
	return func() bool {
		if hijacked {
			hijacked = false
			return true
		}
		return false
	}
}

// Only keyboard and typeahead selection should navigate here. Clicks and
// programmatic cursor changes already have their own activation semantics.
func (r *entrySelection) watchKeys(list *entryList, choose func()) {
	ui.Watch(r.key.Get, func(next, _ uint64) {
		if !list.Valid() || next == r.lastSynced {
			return
		}
		r.lastSynced = next
		if r.pressedBy != 0 || next == 0 {
			return
		}
		rows := r.rows.Peek()
		if idx, ok := rows.indexOfKey(next); ok {
			r.core.Cursor = idx
			r.core.Inspected = rows.item(idx).ID
			choose()
		}
	})
}
