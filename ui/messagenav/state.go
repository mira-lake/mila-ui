package messagenav

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/ui/prop"
)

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
	// ID is a unique, stable host anchor identifier preserved across paging and compaction.
	ID string
	// Label is the primary caller-localized title shown for this anchor.
	Label string
	// Detail supplies preview and local-search body text for the entry.
	Detail string
	// Meta supplies localized contextual metadata such as a turn number or speaker.
	Meta string
	// Kind distinguishes ordinary Turn anchors from independently anchored Chapters.
	Kind Kind
	// Round is the original user-turn number; zero means unavailable.
	Round int
	// Reverted identifies saved history excluded from the current conversation.
	Reverted bool
}

// entryRowKey uniquely identifies a list row while distinguishing an entry
// whose ID is "" from the zero "no selection" value.
type entryRowKey struct {
	valid bool
	id    string
}

func makeRowKey(id string) entryRowKey {
	return entryRowKey{valid: true, id: id}
}

// State retains native viewport, keyboard inspection and local search text.
// Keep one state per mounted navigation surface/window; do not copy after use.
// Zero values and nil receivers are safe to call before mount and outside a UI window.
type State struct {
	querySig *ui.Signal[string]
	viewport *ui.ScrollState
	core     messagenavcore.State
}

func (s *State) ensureQuery() *ui.Signal[string] {
	if s.querySig == nil {
		s.querySig = ui.NewSignal("")
	}
	return s.querySig
}

func (s *State) ensureViewport() *ui.ScrollState {
	if s.viewport == nil {
		s.viewport = ui.NewScrollState()
	}
	return s.viewport
}

// Query returns the current local search text and subscribes reactive readers.
// Nil receivers return "".
func (s *State) Query() string {
	if s == nil {
		return ""
	}
	return s.ensureQuery().Get()
}

// SetQuery updates the local search text reactively. Nil receivers are a no-op.
func (s *State) SetQuery(q string) {
	if s == nil {
		return
	}
	s.ensureQuery().Set(q)
}

// QuerySignal returns the underlying reactive search signal for two-way binding.
// Nil receivers return nil.
func (s *State) QuerySignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	return s.ensureQuery()
}

func (s *State) retireRail() {
	if s == nil {
		return
	}
	s.core.RetireRail()
}

// Options configures a bounded navigator. ActiveID and PendingID describe
// host-reported reading and locating states, independently of keyboard focus.
// OnNavigate reports the exact original anchor; it never assumes a scroll or
// load succeeded. Height defaults to 320 DIPs.
type Options struct {
	// Label supplies the accessible name for the navigator landmark.
	Label prop.Text
	// ActiveID reactively reports the anchor ID currently in view.
	ActiveID prop.Text
	// PendingID reactively reports an anchor ID currently being located or loaded.
	PendingID prop.Text
	// Height sets the bounded navigator height in DIPs; non-positive values default to 320.
	Height float32
	// AvailableHeight optionally limits the tick area to the whole rows that
	// fit in this many DIPs, up to Height. It excludes the directory button.
	AvailableHeight prop.Float32
	// OnNavigate reports the selected anchor's original ID when the user navigates.
	OnNavigate func(string)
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
	index           *entrySnapshot
	search          func(query string) *entrySnapshot
}

func (v *entryView) catalog() messagenavcore.EntryCatalog {
	if v.index != nil {
		return v.index
	}
	full := entryCatalog(v.entries)
	return &full
}

// EntryCount returns the number of visible entries in the view.
func (v *entryView) EntryCount() int {
	if v == nil {
		return 0
	}
	if v.index != nil {
		return v.index.EntryCount()
	}
	if v.filtered {
		return len(v.indices)
	}
	return len(v.entries)
}

func (v *entryView) entryAt(i int) Entry {
	if v.index != nil {
		return v.index.item(i)
	}
	if v.filtered {
		return v.entries[v.indices[i]]
	}
	return v.entries[i]
}

// EntryAt returns the pure navigation anchor at view position i.
func (v *entryView) EntryAt(i int) messagenavcore.Entry {
	return toCoreEntry(v.entryAt(i))
}
