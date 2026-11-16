package notificationcenter

import (
	"fmt"
	"slices"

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
// Time is already formatted by the host; no clock or time polling is started.
type Item struct {
	ID, Title, Preview, Detail, Time, Action string
	Icon                                     *ui.SVG
	Read                                     bool
	Tone                                     Tone
}

// Intent is one atomic request over IDs captured at activation time.
// Read requests the indicated fact; Remove requests deletion instead.
// The host must adopt a new snapshot through SetItems to change displayed facts.
type Intent struct {
	IDs          []string
	Read, Remove bool
}

type rowState struct {
	expanded      bool
	root, trigger ui.Handle
}

// State owns one window's presentation and a copied, validated host snapshot.
// The zero value is ready. Do not share a State between windows or instances.
type State struct {
	Open, UnreadOnly bool
	wasOpen          bool
	detailChanging   bool
	items            []Item
	rows             map[string]*rowState
	unread, readIDs  []string
	retired          []*rowState
	trigger, filter  ui.Handle
	markAll, clear   ui.Handle
	viewport         ui.Handle
	revealID         string
	revealFinal      bool
	scroll           ui.ScrollState
}

// SetItems atomically adopts a snapshot, preserving expansion by stable ID.
// Invalid IDs or capacity leave the previous snapshot unchanged. Call on the UI
// thread when data changes, not each View. Strings and read-only icons are copied.
func (s *State) SetItems(items []Item) error {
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
	for _, item := range s.items {
		if rows[item.ID] == nil || s.UnreadOnly && slices.Contains(read, item.ID) {
			s.retired = append(s.retired, s.rows[item.ID])
		}
	}
	if rows[s.revealID] == nil || s.UnreadOnly && slices.Contains(read, s.revealID) {
		s.revealID = ""
	}
	s.items = slices.Clone(items)
	s.rows = rows
	s.unread = unread
	s.readIDs = read
	return nil
}

// UnreadCount returns the accepted unread total, independently of panel visibility.
func (s *State) UnreadCount() int { return len(s.unread) }
