package list

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// State retains one mounted list's native scroll, focus and item identities.
// Give every instance/window its own State. Its zero value is ready to use.
type State struct {
	native       ui.ListState
	cursor       int
	reveal       string
	revealIndex  int
	revealIssued bool
	revealLayout ui.Handle
	revealKey    revealLayoutKey
	// An empty ID is still a request and must cancel an older native request.
	revealPending bool
}

type revealLayoutKey uint64

// Reveal requests scrolling to an original ID on the next build in which that
// item is visible. Set Options.Expanded explicitly to reveal a hidden item.
// The request changes neither selection nor focus and survives a hidden mount.
// A missing ID cancels the request; another Reveal replaces it.
func (s *State) Reveal(id string) {
	s.reveal = id
	s.revealIndex = -1
	s.revealPending = true
}

func (s *State) updateReveal(c *ui.Context, items []Item, count int) {
	if !s.revealPending {
		return
	}
	first, last := s.native.Visible()
	viewport, layout := s.native.Handle.Bounds(c), s.revealLayout.Bounds(c)
	if s.revealIndex >= first && s.revealIndex <= last && viewport.W > 0 && viewport.H > 0 && layout.W > 0 {
		s.reveal, s.revealPending, s.revealIssued = "", false, false
		return
	}
	index := slices.IndexFunc(items, func(item Item) bool { return item.ID == s.reveal })
	if index < 0 || index >= count {
		if s.revealIssued {
			// A hidden mount may still hold the previous native request.
			// Neutralize it even if the new target is waiting for expansion.
			s.native.ScrollIntoView(first)
			s.revealIndex, s.revealIssued = -1, false
		}
		if index < 0 {
			s.reveal, s.revealPending = "", false
		}
		return
	}
	if s.revealIndex != index {
		s.revealKey++
	}
	s.revealIndex, s.revealIssued = index, true
	s.native.ScrollIntoView(index)
}

// Focus requests native list focus, including while its mount is hidden.
func (s *State) Focus(c *ui.Context) { s.native.Handle.Focus(c) }
