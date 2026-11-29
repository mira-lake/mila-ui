package notificationcenter

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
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
	ID, Title, Preview, Detail, Time, Action, Group string
	Icon                                            *ui.SVG
	Read                                            bool
	Tone                                            Tone
}

// Intent is one atomic request over IDs captured at activation time.
// Read requests the indicated fact; Remove requests deletion instead.
// The host must adopt a new snapshot through SetItems to change displayed facts.
type Intent struct {
	IDs          []string
	Read, Remove bool
}

type rowState struct {
	expanded bool
	root     ui.Handle
}

// State owns one window's presentation and a copied, validated host snapshot.
// The zero value is ready. Do not share a State between windows or instances.
type State struct {
	Open, UnreadOnly bool
	wasOpen          bool
	detailChanging   bool
	items            []Item
	rows             map[string]*rowState
	rowPool          *handlepool.Pool
	unread, readIDs  []string
	trigger, filter  ui.Handle
	markAll, clear   ui.Handle
	header, footer   ui.Handle
	viewport         ui.Handle
	revealID         string
	revealFinal      bool
	scroll           ui.ScrollState
}

// SetItems atomically adopts a snapshot, preserving expansion by stable ID.
// Invalid IDs or capacity leave the previous snapshot unchanged. Call on the UI
// thread when data changes. The slice is copied; icons are shared read-only resources.
func (s *State) SetItems(items []Item) error {
	if s == nil {
		return fmt.Errorf("notificationcenter: nil state")
	}

	if len(items) > MaxItems {
		return fmt.Errorf("notificationcenter: %d items exceeds capacity %d", len(items), MaxItems)
	}
	rows := make(map[string]*rowState, len(items))
	var unread, read []string
	for _, item := range items {
		if item.ID == "" {
			return fmt.Errorf("notificationcenter: empty ID")
		}
		if rows[item.ID] != nil {
			return fmt.Errorf("notificationcenter: duplicate ID %q", item.ID)
		}
		r := s.rows[item.ID]
		if r == nil {
			r = &rowState{}
		}
		rows[item.ID] = r
		if item.Read {
			read = append(read, item.ID)
		} else {
			unread = append(unread, item.ID)
		}
	}
	if s.rowPool != nil {
		for id, row := range s.rows {
			if rows[id] == nil {
				s.rowPool.Put(row.root)
			}
		}
	}
	s.items = slices.Clone(items)
	s.rows = rows
	s.unread = unread
	s.readIDs = read
	return nil
}

// UnreadCount returns the accepted unread total, independently of panel visibility.
func (s *State) UnreadCount() int {
	if s == nil {
		return 0
	}
	return len(s.unread)
}

// visibleItem resolves a deferred row action against the accepted projection.
func (s *State) visibleItem(id string) *Item {
	for i := range s.items {
		item := &s.items[i]
		if item.ID == id && (!s.UnreadOnly || !item.Read) {
			return item
		}
	}
	return nil
}

func (s *State) resetPresentation() {
	if s.rowPool != nil {
		for _, row := range s.rows {
			s.rowPool.Put(row.root)
			row.root = ui.Handle{}
		}
		s.rowPool = nil
	}
	s.Open = false
	s.wasOpen = false
	s.detailChanging = false
	s.revealID = ""
	s.revealFinal = false
}
