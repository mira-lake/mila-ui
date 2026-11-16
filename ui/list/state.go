package list

import "github.com/egoist/mygo/ui"

// State retains one mounted list's native scroll, focus and item identities.
// Give every instance/window its own State. Its zero value is ready to use.
type State struct {
	native      ui.ListState
	cursor      int
	reveal      string
	revealIndex int
	// An empty ID is still a request and must cancel an older native request.
	revealPending bool
}

// Reveal requests scrolling to an original ID on the next build in which that
// item is visible. Set Options.Expanded explicitly to reveal a hidden item.
// The request changes neither selection nor focus and survives a hidden mount.
// A missing ID cancels the request; another Reveal replaces it.
func (s *State) Reveal(id string) {
	s.reveal = id
	s.revealIndex = -1
	s.revealPending = true
}

// Focus requests native list focus, including while its mount is hidden.
func (s *State) Focus(c *ui.Context) { s.native.Handle.Focus(c) }
