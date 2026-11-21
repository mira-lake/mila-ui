package messagenav

import (
	"time"

	"github.com/egoist/mygo/ui"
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
}

// Options configures a bounded navigator. ActiveID and PendingID describe
// host-reported reading and locating states, independently of keyboard focus.
// OnNavigate reports the exact original anchor; it never assumes a scroll or
// load succeeded. Height defaults to 320 DIPs. ReducedMotion disables waves.
type Options struct {
	Label, ActiveID, PendingID string
	Height                     float32
	ReducedMotion              bool
	OnNavigate                 func(string)
}

func (s *State) inspect(entries []Entry, active string) {
	s.cursor = -1
	id := s.inspected
	if id == "" {
		id = active
	}
	for i, entry := range entries {
		if entry.ID == id {
			s.cursor = i
			break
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
