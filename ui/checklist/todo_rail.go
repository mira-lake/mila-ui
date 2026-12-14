package checklist

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const todoRailBreathPeriod = 1500 * time.Millisecond

// TodoRail builds the decorative two-DIP segmented status rail for a finite
// Todo list. Each segment follows the caller's item order and status; empty
// static lists build nothing, and dynamic lists collapse to zero height when
// empty.
func TodoRail[V ui.ListValue[TodoItem]](items V) ui.Element {
	return mountTodoRail(readers.SplitList[TodoItem](items))
}

func mountTodoRail(src readers.List[TodoItem]) ui.Element {
	if src.Live == nil && len(src.Static) == 0 {
		return ui.Element{}
	}
	c := ui.Current()
	reduced := motion.Reduced(false)
	ambient := motion.PaceOf(motion.CadenceAmbient)
	interactive := motion.PaceOf(motion.CadenceInteractive)
	hidden := c.WindowHidden()
	active := c.WindowActive()

	snapMemo := todoData(src)

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).AccessHidden(true)
	tokens := paintutil.ObserveTheme(row)
	effDis := paintutil.EffectiveDisabled(row)
	rowSize := row.Size()
	row.Style(s.Dynamic(func() s.Attr {
		n := snapMemo.Get().total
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
			mountTodoRailSegment(c, rowKey, snapMemo, tokens, effDis, reduced, ambient, interactive, hidden, active)
		})
	})

	return row
}

func railTargetColor(tok *theme.Tokens, st TodoStatus) s.Color {
	switch st {
	case TodoCompleted:
		return tok.Progress.Complete
	case TodoInProgress:
		return tok.Progress.Active
	default:
		return tok.Progress.Track
	}
}

func mountTodoRailSegment(
	c *ui.Context,
	rowKey string,
	snapMemo *ui.Memo[*todoSnapshot],
	tokens ui.Reader[*theme.Tokens],
	effDis, reduced ui.Reader[bool],
	ambient, interactive ui.Reader[motion.FramePace],
	hidden, active ui.Reader[bool],
) {
	seg := ui.Box().Style(
		s.Width(0),
		s.Grow(1),
		s.MinWidth(0),
		s.Height(2),
		s.Radius(theme.RadiusPill),
	)
	inView := seg.InView(ui.InViewOptions{})
	paintutil.RepaintOnWindowState(seg)
	pacer := mount.NewFramePacer(c, seg)

	var (
		initialized bool
		fromColor   s.Color
		toColor     s.Color
		lastPaint   s.Color
		transStart  time.Time

		envReady    bool
		lastSt      TodoStatus
		lastStamp   uint64
		lastReduced bool
		lastDis     bool
		lastHidden  bool
		lastActive  bool
		lastInView  bool
		lastFPSBits uint32
		prevInView  bool
		prevFPSBits uint32
		rev         uint64
	)

	readers.WatchUint64(func() uint64 {
		st := snapMemo.Get().byKey[rowKey].Status
		stamp := paintutil.TokenStamp(tokens.Get())
		red := reduced.Get()
		dis := effDis.Get()
		hid := hidden.Get()
		act := active.Get()
		vis := inView.Get()
		fpsBits := math.Float32bits(interactive.Get().FPS)
		if !envReady || st != lastSt || stamp != lastStamp || red != lastReduced ||
			dis != lastDis || hid != lastHidden || act != lastActive ||
			vis != lastInView || fpsBits != lastFPSBits {
			prevInView = lastInView
			prevFPSBits = lastFPSBits
			lastSt, lastStamp = st, stamp
			lastReduced, lastDis = red, dis
			lastHidden, lastActive, lastInView = hid, act, vis
			lastFPSBits = fpsBits
			envReady = true
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		tok := tokens.Peek()
		if tok == nil {
			return
		}
		nextTarget := railTargetColor(tok, lastSt)
		skip := lastReduced || lastDis || lastHidden || !lastActive || !lastInView
		if skip || lastSt != TodoInProgress || lastFPSBits != prevFPSBits {
			pacer.Cancel()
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
		if lastInView && (prevInView || !pacer.Pending()) && seg.Valid() {
			seg.Repaint()
		}
	})

	seg.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		st := snapMemo.Peek().byKey[rowKey].Status
		liveTarget := railTargetColor(tok, st)
		if !initialized {
			initialized = true
			fromColor = liveTarget
			toColor = liveTarget
			lastPaint = liveTarget
		}
		clip := p.Visible()
		canAnimate := !p.Disabled() && !effDis.Peek() && !reduced.Peek() && !p.ReduceMotion() &&
			paintutil.PaintActive(c, r, clip)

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
		if st == TodoInProgress && canAnimate {
			wave := paintutil.CosinePulse(p.Now(), todoRailBreathPeriod)
			endColor = tok.Progress.Active.Mix(tok.Progress.ActiveDim, wave)
		}
		paint := fromColor.Mix(endColor, progress)
		lastPaint = paint
		p.Fill(r, paint, 1)

		if canAnimate && (!transStart.IsZero() || st == TodoInProgress) {
			pace := ambient
			if !transStart.IsZero() {
				pace = interactive
			}
			pacer.Request(p, pace.Peek())
		} else {
			pacer.Cancel()
		}
	})
}
