package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type entryList = ui.ListElement[string, string]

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
	items entryCatalog
	keys  []string
	byKey map[string]int
	byID  map[string]int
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
		keys: make([]string, n), byKey: make(map[string]int, n),
	}
	for i := range n {
		e := at(i)
		var key string
		if current != nil {
			if j, ok := current.byID[e.ID]; ok {
				key = current.keys[j]
			}
		}
		if key == "" {
			key = makeRowKey(e.ID).String()
		}
		rows.keys[i], rows.byKey[key] = key, i
		rows.items[i] = e
		rows.byID[e.ID] = i
	}
	return rows
}

func (r *entrySnapshot) lookup(id string) (int, Entry) {
	i, ok := r.byID[id]
	if !ok {
		return -1, Entry{}
	}
	return i, r.items[i]
}

type entrySelection struct {
	core       *messagenavcore.State
	rows       *ui.Signal[*entrySnapshot]
	key        *ui.Signal[string]
	lastSynced string
	pressedBy  uint64
}

func newEntrySelection(core *messagenavcore.State, rows *ui.Signal[*entrySnapshot]) entrySelection {
	return entrySelection{core: core, rows: rows, key: ui.NewSignal("").OwnedWrite()}
}

func (r *entrySelection) list(scroll *ui.ScrollState, label func() string, row func(id, key string)) *entryList {
	list := ui.List[string, string](func() []string { return r.rows.Get().keys },
		func(k string) string { return k },
		func(k string, _ ui.ListRow) {
			// Replacing a pressed entry retires its gesture even if the ID stays.
			mount.Keyed(func() Entry {
				rows := r.rows.Get()
				if i, ok := rows.byKey[k]; ok {
					return rows.items[i]
				}
				return Entry{}
			}, func(e Entry) {
				if _, ok := r.rows.Peek().byKey[k]; ok {
					row(e.ID, k)
				}
			})
		})
	list.Select(r.key).
		SelectionColor(s.Transparent).
		SelectionTextColor(s.Palette.Text).
		RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
		RowLabel(func(k string) string {
			rows := r.rows.Peek()
			i, ok := rows.byKey[k]
			if !ok {
				return ""
			}
			e := rows.items[i]
			return messagenavcore.RowLabel(e.Meta, e.Label)
		}).
		TrackScroll(scroll).
		Label(label).
		Style(s.Width(s.Fill), s.MinHeight(0), s.Background(s.Transparent))
	return list
}

func (r *entrySelection) syncKey() {
	var key string
	keys := r.rows.Peek().keys
	if i := r.core.Cursor; i >= 0 && i < len(keys) {
		key = keys[i]
	}
	r.lastSynced = key
	r.key.Set(key)
}

func (r *entrySelection) previewKey() entryRowKey {
	rows := r.rows.Peek()
	if i, ok := rows.byKey[r.key.Peek()]; ok {
		return makeRowKey(rows.items[i].ID)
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
	rows := r.rows.Peek()
	// For the same ID Inspect needs the previous index to distinguish a
	// newly loaded page from manual scrolling.
	if activeID != "" && activeID != r.core.Revealed {
		if idx, ok := rows.byID[activeID]; ok {
			r.core.RevealedIndex = idx
		}
	}
	idx, cmd := r.core.Inspect(&rows.items, activeID)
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
// same entry key but owns a different press.
func (r *entrySelection) bindPress(b ui.Element) {
	owner := b.ID()
	release := func() {
		if r.pressedBy == owner {
			r.pressedBy = 0
		}
	}
	ui.OnCleanup(release)
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				r.pressedBy = owner
			}
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Kind == ui.PointerCancel || ev.Button == 0 {
				release()
			}
		}
	})
}

// Only keyboard and typeahead selection should navigate here. Clicks and
// programmatic cursor changes already have their own activation semantics.
func (r *entrySelection) watchKeys(list *entryList, choose func()) {
	ui.Watch(r.key.Get, func(next, _ string) {
		if !list.Valid() || next == r.lastSynced {
			return
		}
		r.lastSynced = next
		if r.pressedBy != 0 || next == "" {
			return
		}
		rows := r.rows.Peek()
		if idx, ok := rows.byKey[next]; ok {
			r.core.Cursor = idx
			r.core.Inspected = rows.items[idx].ID
			choose()
		}
	})
}
