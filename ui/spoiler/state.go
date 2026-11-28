package spoiler

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// State holds one original value's visibility in one window. Its zero value is
// concealed. Keep it with the original record and key the control before Text.
// Changing the supplied text conceals it again; changing records with identical
// text requires Reset or a separate State. State is used only on the UI thread.
type State struct {
	Revealed bool
	value    string
	seen     bool
}

// Reset conceals the value immediately on the next build and releases the last
// observed text. Call it when the host switches accounts or leaves a detail view.
func (s *State) Reset() {
	*s = State{}
}

type activation struct {
	point          ui.Point
	pointer, stale bool
}

// Presentation belongs to the native mount. The caller retains visibility
// across remounts while each mount starts with fresh input and motion.
type presentation struct {
	owner           *State
	epoch           time.Time
	origin, release activation
	shown           bool
	stalePress      bool
	coverDisabled   bool
	stopReveal      bool
}

func (p *presentation) observe(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button == 0 {
			p.stalePress = false
			p.release = activation{}
		}
	case ui.InputPointerUp:
		if ev.Button == 0 && !ev.Canceled {
			p.release = activation{point: ui.Point{X: ev.X, Y: ev.Y}, pointer: true, stale: p.stalePress}
		}
	case ui.InputKeyDown:
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			p.release = activation{}
		}
	}
}
