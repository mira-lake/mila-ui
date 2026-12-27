package todo

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const railBreathPeriod = 1500 * time.Millisecond

// Rail builds the decorative two-DIP segmented status rail for a finite
// plan list. Each segment follows the caller's item order and status; empty
// static lists build nothing, and dynamic lists collapse to zero height when
// empty.
func Rail[V ui.ListValue[Item]](items V) ui.Element {
	return mountRail(readers.SplitList[Item](items))
}

// The rail only tracks order and status. Copy IDs and statuses so that
// republishing a mutated slice is distinguishable from a text-only edit.
type railSnapshot struct {
	ids, keys []string
	byKey     map[string]Status
}

func railData(src readers.List[Item]) *ui.Memo[*railSnapshot] {
	read := src.Getter()
	var last *railSnapshot
	return ui.NewMemo(func() *railSnapshot {
		items := read()
		if last != nil && last.matches(items) {
			return last
		}
		next := &railSnapshot{
			ids:   make([]string, len(items)),
			keys:  make([]string, len(items)),
			byKey: make(map[string]Status, len(items)),
		}
		counts := make(map[string]int, len(items))
		for i, it := range items {
			key := keyutil.OccurrenceKey(counts, it.ID)
			next.ids[i], next.keys[i], next.byKey[key] = it.ID, key, it.Status
		}
		last = next
		return next
	})
}

func (sn *railSnapshot) matches(items []Item) bool {
	if len(sn.ids) != len(items) {
		return false
	}
	for i, it := range items {
		if sn.ids[i] != it.ID || sn.byKey[sn.keys[i]] != it.Status {
			return false
		}
	}
	return true
}

// Each cadence wakes only the visible segments that requested its next tick.
type railTicks struct {
	pace    ui.Reader[motion.FramePace]
	pacer   *mount.FramePacer
	waiting map[*overlay.AvailabilityGate]ui.Element
}

func newRailTicks(c *ui.Context, cadence motion.Cadence) *railTicks {
	t := &railTicks{pace: motion.PaceOf(cadence), waiting: make(map[*overlay.AvailabilityGate]ui.Element)}
	t.pacer = mount.NewFrameWake(c, func() {
		for gate, seg := range t.waiting {
			a := gate.Peek()
			if a.InView && !a.Disabled && !a.Inactive && !a.Hidden && seg.Valid() {
				seg.Repaint()
			}
		}
		clear(t.waiting)
	})
	return t
}

func (t *railTicks) cancel(gate *overlay.AvailabilityGate) {
	if len(t.waiting) == 0 {
		return
	}
	delete(t.waiting, gate)
	if len(t.waiting) == 0 {
		t.pacer.Cancel()
	}
}

func (t *railTicks) request(p *ui.Painter, gate *overlay.AvailabilityGate, seg ui.Element) {
	if !t.pacer.Pending() {
		t.pacer.Request(p, t.pace.Peek())
	}
	if t.pacer.Pending() {
		t.waiting[gate] = seg
	}
}

func mountRail(src readers.List[Item]) ui.Element {
	if src.Live == nil && len(src.Static) == 0 {
		return ui.Element{}
	}
	c := ui.Current()
	reduced := motion.Reduced()
	ambient := newRailTicks(c, motion.CadenceAmbient)
	interactive := newRailTicks(c, motion.CadenceInteractive)
	snapMemo := railData(src)

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).AccessHidden(true)
	tokens := paintutil.ObserveTheme(row)
	effDis := paintutil.EffectiveDisabled(row)
	rowSize := row.Size()
	row.Style(s.Dynamic(func() s.Attr {
		n := len(snapMemo.Get().keys)
		if n == 0 {
			return s.Of(s.Height(0), s.Gap(0))
		}
		if n == 1 {
			return s.Of(s.Height(2), s.Gap(0))
		}
		w := rowSize.Get().Width
		if w <= 0 {
			w = 340
		}
		return s.Of(s.Height(2), s.Gap(min(float32(4), max(float32(0), w)/float32(n)*.18)))
	}))

	row.Children(func() {
		mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
			mountRailSegment(c, rowKey, snapMemo, tokens, effDis, reduced, ambient, interactive)
		})
	})

	return row
}

func railTargetColor(colors theme.ProgressTokens, st Status) s.Color {
	switch st {
	case Completed:
		return colors.Complete
	case InProgress:
		return colors.Active
	default:
		return colors.Track
	}
}

func mountRailSegment(
	c *ui.Context,
	rowKey string,
	snapMemo *ui.Memo[*railSnapshot],
	tokens ui.Reader[*theme.Tokens],
	effDis, reduced ui.Reader[bool],
	ambient, interactive *railTicks,
) {
	seg := ui.Box().Style(
		s.Width(0),
		s.Grow(1),
		s.MinWidth(0),
		s.Height(2),
		s.Radius(theme.RadiusPill),
	)
	gate := overlay.TrackAvailability(seg, effDis, nil)
	cancel := func() {
		ambient.cancel(gate)
		interactive.cancel(gate)
	}
	ui.OnCleanup(cancel)

	var (
		initialized bool
		fromColor   s.Color
		toColor     s.Color
		lastPaint   s.Color
		transStart  time.Time
	)

	type railEnv struct {
		st                   Status
		colors               theme.ProgressTokens
		inView, skip         bool
		ambient, interactive motion.FramePace
	}
	var next, prev railEnv
	readers.Watch(func() bool {
		a := gate.Get()
		next = railEnv{
			st:          snapMemo.Get().byKey[rowKey],
			colors:      tokens.Get().Progress,
			inView:      a.InView,
			skip:        !a.InView || a.Hidden || a.Inactive || a.Disabled || reduced.Get(),
			ambient:     ambient.pace.Get(),
			interactive: interactive.pace.Get(),
		}
		return initialized && next == prev
	}, func() {
		nextTarget := railTargetColor(next.colors, next.st)
		skip := next.skip
		if skip || next.st != prev.st || next.ambient != prev.ambient || next.interactive != prev.interactive {
			cancel()
		}
		if !initialized {
			initialized = true
			fromColor = nextTarget
			toColor = nextTarget
			lastPaint = nextTarget
			transStart = time.Time{}
		} else if nextTarget != toColor {
			if skip {
				fromColor = nextTarget
				toColor = nextTarget
				lastPaint = nextTarget
				transStart = time.Time{}
			} else {
				fromColor = lastPaint
				toColor = nextTarget
				transStart = c.Now()
			}
		} else if skip && !transStart.IsZero() {
			fromColor = toColor
			lastPaint = toColor
			transStart = time.Time{}
		}
		// InView changes after paint. A newly visible segment may
		// already have scheduled its next tick during that paint.
		_, waiting := ambient.waiting[gate]
		if next.inView && (prev.inView || !waiting) && seg.Valid() {
			seg.Repaint()
		}
		prev = next
	})

	seg.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		st := snapMemo.Peek().byKey[rowKey]
		liveTarget := railTargetColor(tok.Progress, st)
		if !initialized {
			initialized = true
			fromColor = liveTarget
			toColor = liveTarget
			lastPaint = liveTarget
		}
		a := gate.Peek()
		canAnimate := !p.Disabled() && !a.Disabled && !a.Hidden && !a.Inactive &&
			!reduced.Peek() && !p.ReduceMotion() && paintutil.VisibleOverlap(r, p.Visible())

		progress := float32(1)
		if !transStart.IsZero() {
			if !canAnimate {
				transStart = time.Time{}
				fromColor = liveTarget
				toColor = liveTarget
				progress = 1
			} else {
				elapsed := p.Now().Sub(transStart)
				if elapsed <= 0 {
					progress = 0
				} else if elapsed >= theme.DurationNormal {
					progress = 1
					transStart = time.Time{}
					fromColor = liveTarget
				} else {
					progress = ui.EaseOut(float32(elapsed) / float32(theme.DurationNormal))
				}
			}
		}

		endColor := liveTarget
		if st == InProgress && canAnimate {
			wave := paintutil.CosinePulse(p.Now(), railBreathPeriod)
			endColor = tok.Progress.Active.Mix(tok.Progress.ActiveDim, wave)
		}
		paint := fromColor.Mix(endColor, progress)
		lastPaint = paint
		p.Fill(r, paint, 1)

		switch {
		case canAnimate && !transStart.IsZero():
			ambient.cancel(gate)
			interactive.request(p, gate, seg)
		case canAnimate && st == InProgress:
			interactive.cancel(gate)
			ambient.request(p, gate, seg)
		default:
			cancel()
		}
	})
}
