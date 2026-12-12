package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// NumericText animates a private value from zero to one, so its host's
// Transitioning reader cannot see the roll. Use the same unit spring's
// settling time, computed only on the first roll of this mounted metric.
func watchMetricRoll(probe *hostProbe, alive *bool, text func() string, value func() float64, instant func() bool) {
	c := ui.Current()
	anim := motion.SpringNumericMetric
	if anim.Duration < 0 {
		return
	}
	duration := anim.Duration
	var until time.Time
	watcher := newSyncDisableWatcher(probe, alive, func() bool {
		if c.Instant() {
			until = time.Time{}
			return false
		}
		return c.Now().Before(until)
	}, nil)

	type sample struct {
		text            string
		value           float64
		finite, instant bool
	}
	readers.WatchSnapshot(func() sample {
		v := value()
		in := sample{text: text(), finite: isFinite64(v), instant: instant()}
		if in.finite {
			in.value = v
		}
		return in
	}, func(in, prev sample) {
		formatOnly := in.text != prev.text && in.value == prev.value
		if !*alive || in.instant || c.Instant() || !in.finite || !prev.finite || formatOnly {
			until = time.Time{}
			watcher.Stop()
			return
		}
		// A new value that rounds to the same digits leaves any roll in progress.
		if in.text != prev.text {
			if duration == 0 {
				duration = anim.Spring.SettleTime()
			}
			until = c.Now().Add(anim.Delay + duration)
		}
		if c.Now().Before(until) {
			watcher.Start()
		}
	})
}

// Keep a single inherited-disable check running for the whole rail, from
// the first moving spring until the last one settles or its cell leaves.
type trackSprings struct {
	anim      ui.Animation
	moving    *ui.Signal[int]
	direction ui.Reader[ui.Direction]
}

func newTrackSprings(rail ui.Element, probe *hostProbe, alive *bool, duration time.Duration) *trackSprings {
	c := ui.Current()
	dir := ui.NewMemo(func() ui.Direction {
		d := c.Direction()
		rail.Children(func() { d = ui.Untrack(c.Direction) })
		return d
	})
	moving := ui.NewSignal(0).OwnedWrite()
	watcher := newSyncDisableWatcher(probe, alive, nil, nil)
	ui.Watch(func() bool { return moving.Get() > 0 }, func(active, _ bool) {
		if active {
			watcher.Start()
		} else {
			watcher.Stop()
		}
	})
	return &trackSprings{
		anim:      ui.Animation{Spring: ui.SpringOptions{Duration: duration}},
		moving:    moving,
		direction: dir,
	}
}

func (t *trackSprings) bind(cell ui.Element, key string, proj ui.Reader[usageTrackProj], size ui.Reader[ui.Size], instant ui.Reader[bool]) ui.Reader[s.Transform] {
	type span struct {
		start, width, rail float32
		instant            bool
	}
	target := ui.NewMemo(func() span {
		p := proj.Get()
		e, ok := p.byKey[key]
		if !ok {
			return span{instant: true}
		}
		w := size.Get().Width
		return span{
			start:   p.prefixPct[e.index] * w / 100,
			width:   e.layout.WidthPercent * w / 100,
			rail:    w,
			instant: instant.Get(),
		}
	})
	initial := target.Peek()
	start := ui.NewAnimated(initial.start, t.anim)
	width := ui.NewAnimated(initial.width, t.anim)
	readers.WatchSnapshot(target.Get, func(in, prev span) {
		if in.instant || in.rail != prev.rail || in.width == 0 {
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
	})
	ui.Watch(func() bool { return start.Settled() && width.Settled() }, func(settled, _ bool) {
		if settled {
			return
		}
		t.moving.Set(t.moving.Peek() + 1)
		// Watch cleans up this count on settlement and on removal.
		ui.OnCleanup(func() { t.moving.Set(t.moving.Peek() - 1) })
	})

	// Lay out the final spans once. Hit testing and accessibility follow
	// the painted spans as their centers and widths move in DIPs.
	pose := ui.NewMemo(func() s.Transform {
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
	})
	cell.Style(ui.LivePose(pose))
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
