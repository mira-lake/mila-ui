// Package goalexamples shows a host-controlled goal popover.
package goalexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
)

// View binds one retained popover to the host's current task status.
func View(state *goal.State, status *ui.Signal[goal.Status]) ui.Element {
	return goal.Popover(state, goal.Options{
		Title:    prop.Str("Review changes"),
		Status:   status.Get,
		OnPause:  func() { status.Set(goal.Paused) },
		OnResume: func() { status.Set(goal.Active) },
		OnCancel: func() { status.Set(goal.Stopped) },
		OnClear:  func() { status.Set(goal.Inactive) },
	}).Key("review-goal")
}
