package messagenav

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
)

var nextMessageNavKeyToken atomic.Uint64

// Kind distinguishes ordinary turns from independently anchored chapters.
type Kind uint8

const (
	// Turn marks a user turn's original source position.
	Turn Kind = iota
	// Chapter marks a named stage, including multiple stages within one turn.
	Chapter
)

// Entry is a host-provided source anchor in conversation order. ID must be
// unique and stable through paging and compaction; repeated labels are allowed.
// Meta is localized context such as a turn number or speaker. Detail supplies
// preview/search text; it need not contain the entire original message.
type Entry struct {
	ID, Label, Detail, Meta string
	Kind                    Kind
	// Round is the original user-turn number; zero means unavailable.
	Round int
	// Reverted identifies saved history excluded from the current conversation.
	Reverted bool
}

// State retains native viewport, keyboard inspection and local search text.
// Keep one state per mounted navigation surface/window; do not copy after use.
type State struct {
	Query      string
	list       ui.ListState
	viewport   ui.ScrollState
	input      ui.Handle
	keyToken   uint64
	sourceView *entryView
	core       messagenavcore.State
}

func (s *State) previewKeyToken() uint64 {
	if s.keyToken == 0 {
		s.keyToken = nextMessageNavKeyToken.Add(1)
	}
	return s.keyToken
}

// Options configures a bounded navigator. ActiveID and PendingID describe
// host-reported reading and locating states, independently of keyboard focus.
// OnNavigate reports the exact original anchor; it never assumes a scroll or
// load succeeded. Height defaults to 320 DIPs. ReduceMotion disables waves.
type Options struct {
	Label, ActiveID, PendingID string
	Height                     float32
	ReduceMotion               bool
	OnNavigate                 func(string)
}

func toCoreEntry(e Entry) messagenavcore.Entry {
	return messagenavcore.Entry{
		ID:       e.ID,
		Label:    e.Label,
		Detail:   e.Detail,
		Meta:     e.Meta,
		Kind:     messagenavcore.Kind(e.Kind),
		Round:    e.Round,
		Reverted: e.Reverted,
	}
}

func fromCoreEntry(e messagenavcore.Entry) Entry {
	return Entry{
		ID:       e.ID,
		Label:    e.Label,
		Detail:   e.Detail,
		Meta:     e.Meta,
		Kind:     Kind(e.Kind),
		Round:    e.Round,
		Reverted: e.Reverted,
	}
}

type entryCatalog []Entry

// EntryCount returns the number of entries in the slice.
func (c *entryCatalog) EntryCount() int { return len(*c) }

// EntryAt returns the pure navigation anchor at index i.
func (c *entryCatalog) EntryAt(i int) messagenavcore.Entry {
	return toCoreEntry((*c)[i])
}

type entryView struct {
	entries         []Entry
	indices         []int
	filtered        bool
	excludeReverted bool
}

// EntryCount returns the number of visible entries in the view.
func (v *entryView) EntryCount() int {
	if v.filtered {
		return len(v.indices)
	}
	return len(v.entries)
}

func (v *entryView) entryAt(i int) Entry {
	if v.filtered {
		return v.entries[v.indices[i]]
	}
	return v.entries[i]
}

// EntryAt returns the pure navigation anchor at view position i.
func (v *entryView) EntryAt(i int) messagenavcore.Entry {
	return toCoreEntry(v.entryAt(i))
}

type directoryDisplay struct {
	projection *messagenavcore.DirectoryProjection
	source     *entryView
	filtered   bool
}

// EntryCount returns the number of displayed directory entries.
func (d *directoryDisplay) EntryCount() int {
	if d.filtered {
		return d.projection.EntryCount()
	}
	if d.source == nil {
		return 0
	}
	return d.source.EntryCount()
}

// EntryAt returns the pure displayed entry at position i.
func (d *directoryDisplay) EntryAt(i int) messagenavcore.Entry {
	if d.filtered {
		return d.projection.EntryAt(i)
	}
	return d.source.EntryAt(i)
}

func (d *directoryDisplay) entryAt(i int) Entry {
	if d.filtered {
		return fromCoreEntry(d.projection.EntryAt(i))
	}
	return d.source.entryAt(i)
}

func (s *State) retireRail() {
	s.core.RetireRail()
	// The native list frame holds the row builder and its callbacks.
	s.list = ui.ListState{}
}

func (s *State) inspect(entries messagenavcore.EntryCatalog, active string) int {
	index, scroll := s.core.Inspect(entries, active)
	switch scroll {
	case messagenavcore.ScrollCenter:
		s.list.ScrollTo(index, ui.Center)
	case messagenavcore.ScrollIntoView:
		s.list.ScrollIntoView(index)
	}
	s.list.Selected = &s.core.Cursor
	s.list.Label = func(i int) string {
		e := entries.EntryAt(i)
		return messagenavcore.RowLabel(e.Meta, e.Label)
	}
	return index
}
