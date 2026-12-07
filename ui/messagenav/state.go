package messagenav

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	Query          string
	list           ui.ListState
	viewport       ui.ScrollState
	cursor         int
	inspected      string
	input          ui.Handle
	revealed       string
	revealedIndex  int
	centerActive   bool
	mounted        bool
	lastQuery      string
	preview        bool
	pointerFocus   bool
	keyboardFocus  bool
	dismissedHover string
	hoveredID      string
	hoverSince     time.Time
	lastPreviewAt  time.Time
	previewShowing bool
	previewEntry   Entry
	leaveGrace     overlay.LeaveGrace
	directory      directoryProjection
	keyToken       uint64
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

func (s *State) resetPreview() {
	s.preview, s.previewShowing = false, false
	s.dismissedHover, s.hoveredID = "", ""
	s.hoverSince, s.lastPreviewAt = time.Time{}, time.Time{}
	s.previewEntry = Entry{}
	s.leaveGrace.Reset()
}

func (s *State) retireRail() {
	s.resetPreview()
	s.pointerFocus, s.keyboardFocus = false, false
	// The native list frame holds the row builder and its callbacks.
	s.list = ui.ListState{}
	s.revealed, s.revealedIndex = "", -1
}

func (s *State) inspect(entries []Entry, active string) int {
	index := s.revealedIndex
	if active == "" {
		index = -1
	} else if index < 0 || index >= len(entries) || entries[index].ID != active {
		index = slices.IndexFunc(entries, func(e Entry) bool { return e.ID == active })
	}
	if index >= 0 && (s.centerActive || active != s.revealed || s.revealedIndex < 0) {
		if s.centerActive {
			s.list.ScrollTo(index, ui.Center)
		} else {
			s.list.ScrollIntoView(index)
		}
	}
	s.centerActive = false
	s.revealed, s.revealedIndex = active, index
	if s.inspected == "" {
		s.cursor = index
	} else if s.cursor < 0 || s.cursor >= len(entries) || entries[s.cursor].ID != s.inspected {
		s.cursor = slices.IndexFunc(entries, func(e Entry) bool { return e.ID == s.inspected })
	}
	s.list.Selected = &s.cursor
	s.list.Label = func(i int) string { return entries[i].Meta + " · " + entries[i].Label }
	return index
}
