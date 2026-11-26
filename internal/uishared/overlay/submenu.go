package overlay

import "github.com/egoist/mygo/ui"

// SubmenuSource supplies the groups of an opened row and the source for its
// own submenus. Indices refer to the parent level in the current build.
type SubmenuSource[G any] func(group, row int) ([]G, SubmenuSource[G])

type submenuSourceKey[G any] struct{}

// SubmenuSourceFor returns the trigger's slot for a synchronous popup build.
// The caller installing a source must restore the slot before returning.
func SubmenuSourceFor[G any](trigger ui.Element) *SubmenuSource[G] {
	return ui.Local(trigger, submenuSourceKey[G]{}, func() SubmenuSource[G] { return nil })
}
