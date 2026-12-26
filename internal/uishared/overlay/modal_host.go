package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
		Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Size(1)).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)

	alive := true
	// The passive marker itself ignores input. The dialog receives it.
	sample := TrackAvailability(owner, nil, nil)
	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
	})

	shown := owner.InView(ui.InViewOptions{})
	hidden := c.WindowHidden()

	ui.DialogBase(open, func(back, panel ui.Element) {
		dialogAlive := true
		ui.AfterFrame(func() {
			if alive && dialogAlive && open.Peek() && (!owner.Valid() || sample().Disabled) {
				open.Set(false)
			}
		})
		ui.OnCleanup(func() { dialogAlive = false })
		laidOut := panel.Size()
		readers.WatchBool(hidden.Get, func(retire, _ bool) {
			if alive && dialogAlive && retire && open.Peek() {
				open.Set(false)
			}
		})
		offscreenCheckQueued := false
		readers.WatchBool(func() bool {
			return !shown.Get() && laidOut.Get().Width > 0
		}, func(offscreen, _ bool) {
			if !alive || !dialogAlive || !offscreen || !open.Peek() || offscreenCheckQueued {
				return
			}
			offscreenCheckQueued = true
			c.Post(func() {
				offscreenCheckQueued = false
				if alive && dialogAlive && open.Peek() && !shown.Peek() && laidOut.Peek().Width > 0 {
					open.Set(false)
				}
			})
		})
		live := func() bool {
			if !alive || !dialogAlive || !panel.Valid() || !open.Peek() {
				return false
			}
			state := sample()
			if !owner.Valid() || state.Disabled || state.Hidden || !state.InView && laidOut.Peek().Width > 0 {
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
