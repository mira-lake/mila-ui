package messagenav

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	ID, Label, Detail, Meta string
	Kind                    Kind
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
	preview        bool
	dismissedHover string
	hoveredID      string
	hoverSince     time.Time
	lastPreviewAt  time.Time
	previewShowing bool
	previewEntry   Entry
	leaveGrace     overlay.LeaveGrace
	directory      directoryProjection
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

func (s *State) inspect(entries []Entry, active string) {
	id := s.inspected
	if id == "" {
		id = active
	}
	if s.cursor < 0 || s.cursor >= len(entries) || entries[s.cursor].ID != id {
		s.cursor = -1
		for i := range entries {
			if entries[i].ID == id {
				s.cursor = i
				break
			}
		}
	}
	if active != s.revealed {
		for i, e := range entries {
			if e.ID == active {
				s.list.ScrollIntoView(i)
				break
			}
		}
		s.revealed = active
	}
	s.list.Selected = &s.cursor
	s.list.Label = func(i int) string { return entries[i].Meta + " · " + entries[i].Label }
}

func resizeEntries(entries []Entry, n int) []Entry {
	if cap(entries) < n || cap(entries)/2 > n {
		return make([]Entry, n)
	}
	if n < len(entries) {
		clear(entries[n:])
	}
	return entries[:n]
}
