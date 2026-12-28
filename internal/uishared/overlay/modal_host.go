package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// MountModalHost mounts a passive, accessibility-hidden modal owner box wired
// to ui.DialogBase(open, ...). It retires open automatically when the owner
// unmounts, becomes disabled (directly or through an ancestor), hides, or
// scrolls out of view while the modal panel is laid out. build receives the
// dialog backdrop, panel, and a live predicate for guarding input or deferred
// actions.
func MountModalHost(
	c *ui.Context,
	open *ui.Signal[bool],
	build func(back, panel ui.Element, live func() bool),
) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	if c == nil {
		c = ui.Current()
	}
	owner := ui.Box().
		Style(paintutil.ProbeStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)

	alive := true
	// The passive marker itself ignores input. The dialog receives it.
	gate := TrackAvailability(owner, nil, nil)
	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
	})

	ui.DialogBase(open, func(back, panel ui.Element) {
		dialogAlive := true
		ui.OnCleanup(func() { dialogAlive = false })
		// Element.Remove invalidates the handle without publishing InView.
		afterLayout(c, false, func() {
			if !owner.Valid() {
				open.Set(false)
			}
		})
		laidOut := panel.Size()
		readers.WatchBool(func() bool {
			a := gate.Get()
			return !owner.Valid() || a.Disabled || a.Hidden || !a.BeforeLayout && !a.InView && laidOut.Get().Width > 0
		}, func(retire, _ bool) {
			if retire && alive && dialogAlive && open.Peek() {
				open.Set(false)
			}
		})
		live := func() bool {
			if !alive || !dialogAlive || !panel.Valid() || !open.Peek() {
				return false
			}
			state := gate.Peek()
			if !owner.Valid() || state.Disabled || state.Hidden || !state.BeforeLayout && !state.InView && laidOut.Peek().Width > 0 {
				open.Set(false)
				return false
			}
			return state.CanAct()
		}
		mount.ObserveInput(back, func(ui.InputEvent) { live() })
		if build != nil {
			build(back, panel, live)
		}
	})
	return owner
}
