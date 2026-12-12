package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func sidebarRect(r ui.Rect) sidebarcore.Rect {
	return sidebarcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func (v *workspaceView) scrollSpeed() float32 {
	d := &v.drag
	x, y, ok := v.scroller.WindowToLocal(d.pointer.X, d.pointer.Y)
	size := v.viewport.Peek()
	if !ok || x < -48 || x > size.Width+48 || y < -64 || y > size.Height+64 {
		return 0
	}
	zone := min(workspaceDragEdgeScrollZone, size.Height*.25)
	if zone <= 0 {
		return 0
	}
	speed := func(distance float32) float32 {
		return workspaceDragAutoScrollMin + (workspaceDragAutoScrollMax-workspaceDragAutoScrollMin)*min(1, distance/zone)
	}
	if y < zone && v.scroll.Y() > 0 {
		return -speed(zone - y)
	}
	if y > size.Height-zone && v.scroll.Y() < v.scroll.MaxY() {
		return speed(y - size.Height + zone)
	}
	return 0
}

func (v *workspaceView) dragRanges(ranges []sidebarcore.RowRange, m *workspaceModel, top, bottom float32) []sidebarcore.RowRange {
	d := &v.drag
	d.revision.Get()
	if !d.active() || d.src != m.src {
		return ranges
	}
	ranges = sidebarcore.AddRowRange(ranges, d.index, d.index+1, m.plan.TotalRows)
	if !d.lifted {
		return ranges
	}
	return sidebarcore.AppendActiveVirtualRanges(ranges, m.src.projects, m.src.o.ShowWorktrees, m.plan.TotalRows, &d.slots, workspaceLayoutMetrics, d.from, d.to, d.y, top, bottom)
}
