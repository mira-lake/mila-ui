package metertrack

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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

func (t *trackSprings) bind(cell ui.Element, key string, proj ui.Reader[*usageTrackProj], size ui.Reader[ui.Size], instant ui.Reader[bool]) func() s.Transform {
	var curTarget trackSpan
	var hasTarget bool
	targetVer := readers.VersionMemo(func() bool {
		next := trackSpan{instant: true}
		if p := proj.Get(); p != nil {
			if e, ok := p.byKey[key]; ok {
				w := uimath.FiniteNonNegative(size.Get().Width)
				next = trackSpan{
					start:   uimath.FiniteNonNegative(p.prefixPct[e.index] * w / 100),
					width:   uimath.FiniteNonNegative(e.layout.WidthPercent * w / 100),
					rail:    w,
					instant: instant.Get(),
				}
			}
		}
		if !hasTarget || next != curTarget {
			curTarget = next
			hasTarget = true
			return true
		}
		return false
	})
	targetVer.Peek()
	initial := curTarget
	start := ui.NewAnimated(initial.start, t.anim)
	width := ui.NewAnimated(initial.width, t.anim)
	ui.OnCleanup(func() {
		start.Stop()
		width.Stop()
	})
	var seen bool
	var nextSpan, prevSpan trackSpan
	readers.Watch(func() bool {
		targetVer.Get()
		nextSpan = curTarget
		return seen && nextSpan == prevSpan
	}, func() {
		if !seen || nextSpan.instant || nextSpan.rail != prevSpan.rail || nextSpan.width == 0 {
			seen = true
			paintutil.Snap(start, nextSpan.start)
			paintutil.Snap(width, nextSpan.width)
			prevSpan = nextSpan
			return
		}
		if start.Target() != nextSpan.start {
			start.Set(nextSpan.start)
		}
		if width.Target() != nextSpan.width {
			width.Set(nextSpan.width)
		}
		prevSpan = nextSpan
	})

	// Lay out the final spans once. Hit testing and accessibility follow
	// the painted spans as their centers and widths move in DIPs.
	var curPose s.Transform
	var hasPose bool
	poseVer := readers.VersionMemo(func() bool {
		targetVer.Get()
		to := curTarget
		x, w := start.Get(), width.Get()
		var next s.Transform
		if to.width > 0 && (x != to.start || w != to.width) {
			dx := x - to.start + (w-to.width)/2
			if t.direction.Get() == ui.RightToLeft {
				dx = -dx
			}
			// Zero scale means identity. Keep a growing span invertible, and
			// snap a subnormal target if its scale cannot be represented.
			scale := max(w/to.width, 1e-6)
			if isFinite64(float64(scale)) {
				next = s.Transform{X: dx, ScaleX: scale}
			}
		}
		if !hasPose || next != curPose {
			curPose = next
			hasPose = true
			return true
		}
		return false
	})
	cell.Style(ui.LivePose(func() s.Transform {
		poseVer.Get()
		return curPose
	}))
	return func() s.Transform {
		poseVer.Peek()
		return curPose
	}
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
