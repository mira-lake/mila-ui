package sidebar

import (
	"slices"
	"sort"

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
	if !d.moving.Get() {
		return ranges
	}
	return sidebarcore.AppendActiveVirtualRanges(ranges, m.src.projects, v.o.ShowWorktrees, m.plan.TotalRows, &d.slots, workspaceLayoutMetrics, d.from, d.to, d.y, top, bottom)
}

// Analytical group landings increase with sibling index. The two slots
// bracketing the pointer suffice for distance, plus the endpoints for
// clamping, the origin for ties and the current target for hysteresis.
func (d *workspaceDrag) landing(y float32) (float32, int) {
	m, from, to := &d.slots, d.from, d.to
	if m.Uniform || m.Count <= 6 {
		top := m.ClampDragVisualY(from, y, d.grab)
		return top, m.NearestLanding(from, to, top)
	}
	i := sort.Search(m.Count, func(i int) bool { return m.LandingY(from, i) >= y-d.grab })
	indices := [6]int{0, m.Count - 1, from, to, max(0, i-1), min(m.Count-1, i)}
	slices.Sort(indices[:])
	ids := slices.Compact(indices[:])
	var slots [6]sidebarcore.DragSlot
	for j, index := range ids {
		slots[j] = m.Slots[index]
	}
	local := sidebarcore.SlotModel{Slots: slots[:len(ids)], Count: len(ids)}
	origin, current := slices.Index(ids, from), slices.Index(ids, to)
	top := local.ClampDragVisualY(origin, y, d.grab)
	return top, ids[local.NearestLanding(origin, current, top)]
}
