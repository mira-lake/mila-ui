package list

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	focusWindow  ui.Services
	focusProbe   ui.Handle
	// An empty ID is still a request and must cancel an older native request.
	revealPending bool
}

type revealLayoutKey uint64
type focusProbeKey uint64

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
	if i := s.revealIndex; i >= 0 && i < count && items[i].ID == s.reveal &&
		i >= first && i <= last && viewport.W > 0 && viewport.H > 0 && layout.W > 0 {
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
func (s *State) Focus(c *ui.Context) {
	if window := c.Services(); s.focusWindow != window {
		s.focusWindow = window
		s.watchFocus(c)
		c.Invalidate()
	}
}

func (s *State) watchFocus(c *ui.Context) {
	if s.focusWindow != c.Services() {
		return
	}
	target := c.Resolve(s.native.Handle)
	if !target.Valid() || c.Resolve(s.focusProbe).Valid() {
		return
	}
	// Focus can be requested on either side of List. Observe this layout
	// once it commits, even when an ancestor hides or clips the list.
	services := c.Services()
	probe := overlay.Owner(c, focusProbeKey(target.ID())).AccessHidden(true).Bind(&s.focusProbe)
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		// Native focus can scroll any distance. Leave room for both margins.
		const scrollMargin = math.MaxFloat32 / 4
		target := c.Resolve(s.native.Handle)
		if target.Valid() && !target.IsDisabled() && !c.WindowHidden() && target.InViewMargin(scrollMargin) {
			s.focusWindow = ui.Services{}
			if !target.Focused() {
				target.Focus()
				services.Invalidate()
			}
		}
	})
}
