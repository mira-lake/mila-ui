package notificationcenter

import "github.com/egoist/mygo/ui"

// Follow the expanding row for one final layout after motion settles. Only
// the inbox scrolls, even when the trigger lives in a scrolling document.
func (v *inbox) trackReveal() {
	v.follow = ui.OnFrame(func(ui.Frame) bool {
		r := v.reveal
		row := v.rows[r]
		if row == nil || !row.root.Valid() || !r.expanded.Peek() {
			return false
		}
		root := row.root
		viewport, bounds := v.viewport.Bounds(), root.Bounds()
		if viewport.H > 0 && bounds.H > 0 {
			delta := float32(0)
			switch {
			case bounds.H > viewport.H, bounds.Y < viewport.Y:
				delta = bounds.Y - viewport.Y
			case bounds.Y+bounds.H > viewport.Y+viewport.H:
				delta = bounds.Y + bounds.H - viewport.Y - viewport.H
			}
			if delta != 0 {
				v.scroll.ScrollTo(0, max(0, min(v.scroll.MaxY(), v.scroll.Y()+delta)))
			}
		}
		if v.final {
			v.reveal = nil
			return false
		}
		v.final = v.moving.Peek() == 0
		return true
	})
	v.follow.Stop()
	ui.OnCleanup(func() {
		v.follow.Stop()
		v.reveal = nil
	})
}
