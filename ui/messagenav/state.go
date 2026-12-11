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
	querySig   *ui.Signal[string]
	viewport   *ui.ScrollState
	keyToken   uint64
	sourceView *entryView
	core       messagenavcore.State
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

func (s *State) previewKeyToken() uint64 {
	if s.keyToken == 0 {
		s.keyToken = nextMessageNavKeyToken.Add(1)
	}
	return s.keyToken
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
// load succeeded. Height defaults to 320 DIPs. ReduceMotion disables waves.
// Paired *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label            string
	LabelFunc        func() string
	ActiveID         string
	ActiveIDFunc     func() string
	PendingID        string
	PendingIDFunc    func() string
	Height           float32
	HeightFunc       func() float32
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// StateFunc optionally swaps the bound *State reactively while mounted.
	StateFunc      func() *State
	OnNavigate     func(string)
	OnNavigateFunc func() func(string)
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
	if v == nil {
		return 0
	}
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
	if d == nil {
		return 0
	}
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
