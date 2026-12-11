package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// State retains one mounted list's native scroll, focus and item identities.
// Give every instance/window its own State. Its zero value is ready to use.
type State struct {
	reveal          string
	revealIndex     int
	revealBase      int
	revealGen       uint64
	revealIssued    bool
	revealPending   bool
	revealIssuedSig *ui.Signal[bool]
	focusPending    bool
	focusPendingSig *ui.Signal[bool]
	revSig          *ui.Signal[uint64]
	focusSig        *ui.Signal[uint64]
	listSlot        handlepool.Slot
}

func (s *State) ensureSignals() {
	if s.revSig != nil {
		return
	}
	s.revSig = ui.NewSignal(uint64(0)).OwnedWrite()
	s.focusSig = ui.NewSignal(uint64(0)).OwnedWrite()
	s.focusPendingSig = ui.NewSignal(s.focusPending).OwnedWrite()
	s.revealIssuedSig = ui.NewSignal(s.revealIssued).OwnedWrite()
}

// Reveal requests scrolling to an original ID once that item is visible.
// Set Options.Expanded explicitly to reveal a hidden item.
// The request changes neither selection nor focus and survives a hidden mount.
// A missing ID cancels the request; another Reveal replaces it.
func (s *State) Reveal(id string) {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.revealGen++
	s.reveal = id
	s.revealIndex = -1
	s.revealPending = true
	s.revSig.Set(s.revSig.Peek() + 1)
}

// Focus requests native list focus, including while its mount is hidden or empty.
func (s *State) Focus() {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.focusPending = true
	if !s.focusPendingSig.Peek() {
		s.focusPendingSig.Set(true)
	}
	s.focusSig.Set(s.focusSig.Peek() + 1)
}

func (s *State) clearFocusPending() {
	s.focusPending = false
	if s.focusPendingSig != nil && s.focusPendingSig.Peek() {
		s.focusPendingSig.Set(false)
	}
}

func (s *State) setRevealIssued(on bool) {
	s.revealIssued = on
	if s.revealIssuedSig != nil && s.revealIssuedSig.Peek() != on {
		s.revealIssuedSig.Set(on)
	}
}

func (s *State) clearReveal() {
	s.reveal = ""
	s.revealIndex = -1
	s.revealBase = 0
	s.revealPending = false
	s.setRevealIssued(false)
}
