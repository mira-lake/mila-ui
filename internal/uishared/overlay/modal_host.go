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
	probe := ensureAnchorProbe(c, owner)
	paintDis := ui.NewSignal(probe != nil && probe.disabled)
	if probe != nil {
		unlisten := probe.listen(c, func(d bool) {
			if !alive || d == paintDis.Peek() {
				return
			}
			c.Post(func() {
				if alive {
					paintDis.Set(d)
				}
			})
		})
		ui.OnCleanup(unlisten)
	}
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
		ui.OnCleanup(func() { dialogAlive = false })
		laidOut := panel.Size()
		readers.WatchBool(func() bool {
			dis := paintDis.Get()
			if probe != nil && probe.painted {
				dis = probe.disabled
			}
			return hidden.Get() || dis
		}, func(retire, _ bool) {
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
			if !alive || !owner.Valid() || !panel.Valid() || !open.Peek() {
				return false
			}
			dis := paintDis.Peek() || (probe != nil && probe.disabled)
			offscreen := !shown.Peek() && laidOut.Peek().Width > 0
			if dis || hidden.Peek() || offscreen {
				open.Set(false)
				return false
			}
			return true
		}
		mount.ObserveInput(back, func(ui.InputEvent) { live() })
		if build != nil {
			build(back, panel, live)
		}
	})
	return owner
}
