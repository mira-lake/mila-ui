package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type trackSpan struct {
	start, width, rail float32
	instant            bool
}

type trackSprings struct {
	anim      ui.Animation
	direction ui.Reader[ui.Direction]
}

func newTrackSprings(rail ui.Element, duration time.Duration) *trackSprings {
	c := ui.Current()
	dir := mount.WatchDirection(c, rail)
	return &trackSprings{
		anim:      ui.Animation{Spring: ui.SpringOptions{Duration: duration}},
		direction: dir,
	}
}

func (t *trackSprings) bind(cell ui.Element, key string, proj ui.Reader[*usageTrackProj], size ui.Reader[ui.Size], instant ui.Reader[bool]) ui.Reader[s.Transform] {
	target := readers.MemoFunc(func() trackSpan {
		p := proj.Get()
		if p == nil {
			return trackSpan{instant: true}
		}
		e, ok := p.byKey[key]
		if !ok {
			return trackSpan{instant: true}
		}
		w := size.Get().Width
		return trackSpan{
			start:   p.prefixPct[e.index] * w / 100,
			width:   e.layout.WidthPercent * w / 100,
			rail:    w,
			instant: instant.Get(),
		}
	}, func(a, b trackSpan) bool { return a == b })
	initial := target.Peek()
	start := ui.NewAnimated(initial.start, t.anim)
	width := ui.NewAnimated(initial.width, t.anim)
	ui.OnCleanup(func() {
		start.Stop()
		width.Stop()
	})
	var seen bool
	readers.WatchFunc(target.Get, func(in, prev trackSpan) {
		if !seen || in.instant || in.rail != prev.rail || in.width == 0 {
			seen = true
			paintutil.Snap(start, in.start)
			paintutil.Snap(width, in.width)
			return
		}
		if start.Target() != in.start {
			start.Set(in.start)
		}
		if width.Target() != in.width {
			width.Set(in.width)
		}
	}, func(a, b trackSpan) bool { return seen && a == b })

	// Lay out the final spans once. Hit testing and accessibility follow
	// the painted spans as their centers and widths move in DIPs.
	pose := readers.MemoFunc(func() s.Transform {
		to := target.Get()
		x, w := start.Get(), width.Get()
		if to.width <= 0 || (x == to.start && w == to.width) {
			return s.Transform{}
		}
		dx := x - to.start + (w-to.width)/2
		if t.direction.Get() == ui.RightToLeft {
			dx = -dx
		}
		// Zero scale means identity. Keep a growing span invertible, and
		// snap a subnormal target if its scale cannot be represented.
		scale := max(w/to.width, 1e-6)
		if !isFinite64(float64(scale)) {
			return s.Transform{}
		}
		return s.Transform{X: dx, ScaleX: scale}
	}, func(a, b s.Transform) bool { return a == b })
	cell.Style(ui.LivePose(pose.Get))
	return pose
}

// Paint in the moving box's coordinates so the pose does not stretch the
// pixel-snapped gutters, reserve hatching or compaction decoration.
func paintTrackSegment(p *ui.Painter, r ui.Rect, pose s.Transform, draw func(*ui.Painter, ui.Rect)) {
	if pose.ScaleX == 0 {
		draw(p, r)
		return
	}
	center := r.X + r.W/2
	inverse := ui.Matrix{A: 1 / pose.ScaleX, D: 1, X: center - (center+pose.X)/pose.ScaleX}
	r.W *= pose.ScaleX
	r.X = center + pose.X - r.W/2
	p.Transform(inverse, func() { draw(p, r) })
}
