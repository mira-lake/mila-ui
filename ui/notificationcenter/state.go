package notificationcenter

import (
	"fmt"
	"hash/maphash"

	"github.com/egoist/mygo/ui"
)

// MaxItems is the explicit capacity of one center; oversized snapshots are rejected.
const MaxItems = 200

// Tone selects the host-reported semantic icon color from the current theme.
type Tone uint8

const (
	// Neutral keeps ordinary update icons subdued.
	Neutral Tone = iota
	// Success identifies a completed operation.
	Success
	// Warning identifies an update needing attention.
	Warning
	// Danger identifies a failed operation.
	Danger
)

// Item is a host-supplied fact. ID must be nonempty and unique. Icon is read-only.
// Group optionally names a section header (such as "Today" or "Earlier"); adjacent
// visible items with the same Group share one header. Time is already formatted by
// the host; no clock or time polling is started.
type Item struct {
	// ID uniquely identifies this notification fact and preserves disclosure expansion across updates.
	ID string
	// Title is the primary notification heading.
	Title string
	// Preview is a concise summary line shown in the collapsed row beneath Title.
	Preview string
	// Detail is expanded body copy revealed when the row disclosure opens.
	Detail string
	// Time is the host-formatted timestamp string rendered on the row.
	Time string
	// Action labels the row's View action button when non-empty; empty disables View for this item.
	Action string
	// Group optionally names a section header shared by adjacent visible items with the same value.
	Group string
	// Icon optionally overrides the default tone glyph inside the row's leading icon well.
	Icon *ui.SVG
	// Read reports whether the host considers this notification already read.
	Read bool
	// Tone selects the semantic icon well tint and ink; zero defaults to Neutral.
	Tone Tone
}

// Intent is one atomic request over IDs captured at activation time.
// Read requests the indicated fact; Remove requests deletion instead.
// The host must adopt a new snapshot through SetItems to change displayed facts.
type Intent struct {
	// IDs lists the Item.ID snapshot captured when the user activated the single or batch control.
	IDs []string
	// Read requests the target read state for IDs when Remove is false.
	Read bool
	// Remove requests deleting IDs from the host snapshot instead of changing Read.
	Remove bool
}

// State owns one window's presentation and a copied, validated host snapshot.
// The zero value initializes on mount, SetItems, or command methods. Do not
// share a State between instances.
type State struct {
	// Open tracks whether the notification inbox popover is open; initialized lazily if nil.
	Open *ui.Signal[bool]
	// UnreadOnly switches the inbox projection between all items (false) and unread items only (true).
	UnreadOnly *ui.Signal[bool]
	snapshot   *ui.Signal[*snapshot]
}

type snapshot struct {
	rows         map[string]entry
	structure    uint64
	order        []*rowState
	unread, read []string
}

type entry struct {
	item         *Item
	readRevision uint64
	row          *rowState
}

type rowState struct {
	id       string
	key      string
	expanded *ui.Signal[bool]
}

// Keep the automation token stable for the row's lifetime, even when
// different centers use the same host ID.
var rowKeySeed = maphash.MakeSeed()

// NewState initializes the signals for use before mount.
func NewState() *State {
	st := &State{}
	st.init()
	return st
}

func (st *State) init() {
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	if st.UnreadOnly == nil {
		st.UnreadOnly = ui.NewSignal(false)
	}
	if st.snapshot == nil {
		st.snapshot = ui.NewSignal(&snapshot{})
	}
}

// SetOpen changes whether the notification center popover is open.
// Calling SetOpen on a nil receiver is a no-op.
func (st *State) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.init()
	st.Open.Set(open)
}

// SetUnreadOnly switches between showing all items and showing only unread items.
// Calling SetUnreadOnly on a nil receiver is a no-op.
func (st *State) SetUnreadOnly(unread bool) {
	if st == nil {
		return
	}
	st.init()
	st.UnreadOnly.Set(unread)
}

// SetItems atomically adopts a snapshot, preserving expansion by stable ID.
// Invalid IDs or capacity leave the previous snapshot unchanged. Call on the UI
// thread when data changes. Items are copied and icons are shared read-only.
func (st *State) SetItems(items []Item) error {
	if st == nil {
		return fmt.Errorf("notificationcenter: nil state")
	}
	if len(items) > MaxItems {
		return fmt.Errorf("notificationcenter: %d items exceeds capacity %d", len(items), MaxItems)
	}
	st.init()
	prev := st.snapshot.Peek()
	if prev.matches(items) {
		return nil
	}
	sameStructure := len(prev.order) == len(items)
	next := &snapshot{structure: prev.structure, rows: make(map[string]entry, len(items)), order: make([]*rowState, 0, len(items))}
	for i, it := range items {
		if it.ID == "" {
			return fmt.Errorf("notificationcenter: empty ID")
		}
		if next.rows[it.ID].row != nil {
			return fmt.Errorf("notificationcenter: duplicate ID %q", it.ID)
		}
		e := prev.rows[it.ID]
		row := e.row
		if sameStructure && row != prev.order[i] {
			sameStructure = false
		}
		if row == nil {
			row = &rowState{id: it.ID, expanded: ui.NewSignal(false)}
			row.key = fmt.Sprintf("notification-%016x", maphash.Comparable(rowKeySeed, row))
			e.row = row
		} else {
			if e.item.Read != it.Read {
				e.readRevision++
			}
			// Action withdrawal may need to move focus before the row updates.
			if e.item.Read != it.Read || e.item.Group != it.Group || (e.item.Action == "") != (it.Action == "") {
				sameStructure = false
			}
		}
		if e.item == nil || *e.item != it {
			value := it
			e.item = &value
		}
		next.rows[it.ID] = e
		next.order = append(next.order, row)
		if it.Read {
			next.read = append(next.read, it.ID)
		} else {
			next.unread = append(next.unread, it.ID)
		}
	}
	if !sameStructure {
		next.structure++
	}
	st.snapshot.Set(next)
	return nil
}

func (s *snapshot) matches(items []Item) bool {
	if len(s.order) != len(items) {
		return false
	}
	for i, it := range items {
		if s.order[i].id != it.ID || *s.rows[it.ID].item != it {
			return false
		}
	}
	return true
}

// UnreadCount reports the accepted unread total independently of panel visibility.
func (st *State) UnreadCount() int {
	if st == nil {
		return 0
	}
	st.init()
	return len(st.snapshot.Get().unread)
}

func (st *State) visible(r *rowState) (Item, bool) {
	e := st.snapshot.Peek().rows[r.id]
	if e.row != r {
		return Item{}, false
	}
	return *e.item, !(st.UnreadOnly.Peek() && e.item.Read)
}
