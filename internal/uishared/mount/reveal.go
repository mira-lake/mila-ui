package mount

import "github.com/egoist/mygo/ui"

// FocusReveal follows one keyboard target in a retained list.
type FocusReveal struct {
	row  ui.Element
	away bool
}

// Track remembers the most recent target while its list is mounted.
func (r *FocusReveal) Track(row ui.Element) {
	row.OnFocus(func(in bool) {
		if in {
			r.row = row
			r.Sample()
		}
	})
}

// Sample retains one visibility bit for lists that recover focus after
// the focused element has been retired and its geometry is gone.
func (r *FocusReveal) Sample() {
	if r.row.Valid() {
		r.away = r.row.Shown().Empty()
	}
}

// ScrolledAway reports whether the last focused row was outside its viewport.
func (r *FocusReveal) ScrolledAway(row ui.Element) bool {
	if row.Valid() {
		return row.Shown().Empty()
	}
	return r.row == row && r.away
}

// Refresh samples the previous layout synchronously, including when focus
// arrived in this turn. ScrollIntoView resolves against the new layout.
func (r *FocusReveal) Refresh() {
	if r.row.Valid() && ui.Untrack(r.row.FocusVisible) && !r.row.Shown().Empty() {
		r.row.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}

// RevealBeforeSubmenu consumes the first open key if scrolling left the
// focused trigger offscreen. Native placement needs its new layout.
func RevealBeforeSubmenu(parent, trigger ui.Element) {
	c := ui.Current()
	trigger.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || !trigger.Shown().Empty() {
			return false
		}
		into := ui.KeyRight
		if PeekDirection(c, parent) == ui.RightToLeft {
			into = ui.KeyLeft
		}
		if k.Key != into && k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		trigger.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		return true
	})
}
