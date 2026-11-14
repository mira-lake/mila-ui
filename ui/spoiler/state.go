package spoiler

import "github.com/egoist/mygo/ui"

// State holds one original value's visibility in one window. Its zero value is
// concealed. Keep it with the original record and key the control before Text.
// Changing the supplied text conceals it again; changing records with identical
// text requires Reset or a separate State. State is used only on the UI thread.
type State struct {
	Revealed bool
	value    string
	seen     bool
	origin   ui.Point
}

// Reset conceals the value immediately on the next build and releases the last
// observed text. Call it when the host switches accounts or leaves a detail view.
func (s *State) Reset() {
	*s = State{}
}
