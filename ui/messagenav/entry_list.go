package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type entryList = ui.ListElement[Entry, entryRowKey]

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
	rows := &entrySnapshot{items: make(entryCatalog, n), byID: make(map[string]int, n)}
	for i := range n {
		e := at(i)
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
	key        *ui.Signal[entryRowKey]
	lastSynced entryRowKey
	pressedBy  uint64
}

func newEntrySelection(core *messagenavcore.State, rows *ui.Signal[*entrySnapshot]) entrySelection {
	return entrySelection{core: core, rows: rows, key: ui.NewSignal(entryRowKey{}).OwnedWrite()}
}

func (r *entrySelection) list(scroll *ui.ScrollState, label func() string, row func(string)) *entryList {
	list := ui.List(func() []Entry { return r.rows.Get().items },
		func(e Entry) entryRowKey { return makeRowKey(e.ID) },
		func(e Entry, _ ui.ListRow) { row(e.ID) })
	list.Select(r.key).
		SelectionColor(s.Transparent).
		SelectionTextColor(s.Palette.Text).
		RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
		RowLabel(func(e Entry) string { return messagenavcore.RowLabel(e.Meta, e.Label) }).
		TrackScroll(scroll).
		Label(label).
		Style(s.Width(s.Fill), s.MinHeight(0), s.Background(s.Transparent))
	return list
}

func (r *entrySelection) syncKey() {
	var key entryRowKey
	items := r.rows.Peek().items
	if i := r.core.Cursor; i >= 0 && i < len(items) {
		key = makeRowKey(items[i].ID)
	}
	r.lastSynced = key
	r.key.Set(key)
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
	readers.WatchSnapshot(r.key.Get, func(next, _ entryRowKey) {
		if !list.Valid() || next == r.lastSynced {
			return
		}
		r.lastSynced = next
		if r.pressedBy != 0 || !next.valid {
			return
		}
		if idx, ok := r.rows.Peek().byID[next.id]; ok {
			r.core.Cursor = idx
			r.core.Inspected = next.id
			choose()
		}
	})
}
