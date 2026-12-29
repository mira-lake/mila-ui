package mount

import "github.com/egoist/mygo/ui"

// FocusReveal follows one keyboard target in a retained list.
type FocusReveal struct {
	row   ui.Element
	shown ui.Reader[bool]
}

// Track starts sampling visibility when the row takes focus.
func (r *FocusReveal) Track(row ui.Element) {
	row.OnFocus(func(in bool) {
		if in {
			r.row = row
			r.shown = row.InView(ui.InViewOptions{})
		}
	})
}

// ScrolledAway reports whether the last focused row was already offscreen
// before removal or disablement cleared focus.
func (r *FocusReveal) ScrolledAway(row ui.Element) bool {
	return r.shown != nil && r.row == row && !r.shown.Peek()
}

// Refresh runs in the data watcher. InView samples the preceding frame,
// while ScrollIntoView resolves against the new layout. Reading visibility
// without subscribing lets a user scroll away without pulling the row back.
func (r *FocusReveal) Refresh() {
	if r.row.Valid() && ui.Untrack(r.row.FocusVisible) && r.shown.Peek() {
		r.row.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}
