package progressring

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preset diameters in device-independent pixels.
const (
	// Small is a 20-DIP progress ring without a center numeral.
	Small float32 = 20
	// Medium is a 24-DIP progress ring.
	Medium float32 = 24
	// Large is the default 28-DIP progress ring suited for card headers.
	Large float32 = 28
	// XLarge is a 36-DIP progress ring.
	XLarge float32 = 36
)

const defaultMaxSegments = 8

const (
	segmentDuration    = theme.DurationNormal
	arcDuration        = 200 * time.Millisecond
	breathPeriod       = 1500 * time.Millisecond
	activeLevel        = .42
	customActivePeak   = .76
	customActiveTrough = .52
)

var centerAnimation = ui.Animation{Duration: arcDuration}

// Options configures a discrete-or-continuous progress ring.
// InProgress optionally reports active slots clamped to the remaining capacity
// after completion. MaxSegments defaults to 8, or 6 below 22 DIP. Size defaults
// to Large and positive finite sizes clamp to 16–64 DIP. StrokeWidth defaults
// to a proportional width capped at one quarter of the diameter. Center
// optionally displays short text (such as the completed count) inside rings at
// least 22 DIP wide. Label names the accessible indicator. Color overrides the
// theme's completed arc and tints the active arc toward the same color.
type Options struct {
	// InProgress reports the count of active in-progress slots, clamped to the remaining capacity after completed.
	InProgress prop.Int
	// MaxSegments sets the maximum discrete segment count before falling back to a continuous arc; defaults to 8 (or 6 below 22 DIP).
	MaxSegments int
	// Size sets the outer ring diameter in DIPs; defaults to Large and clamps positive finite values to 16..64 DIP.
	Size float32
	// StrokeWidth sets the ring stroke thickness in DIPs; defaults proportionally and caps at one quarter of the diameter.
	StrokeWidth float32
	// Center displays short centered text inside rings at least 22 DIP wide.
	Center prop.Text
	// Label names the accessible progress indicator; empty falls back to a localized default.
	Label prop.Text
	// Color overrides the completed arc color and tints the active arc toward that color.
	Color func() s.Color
}

type ringCounts struct {
	total      int
	completed  int
	inProgress int
}

type ringTrack struct {
	from, to    float32
	requestedAt time.Time
	startAt     time.Time
	lastAt      time.Time
	dur         time.Duration
	active      bool
	started     bool
}

func (tr *ringTrack) snap(v float32) {
	tr.from = v
	tr.to = v
	tr.requestedAt = time.Time{}
	tr.startAt = time.Time{}
	tr.lastAt = time.Time{}
	tr.dur = 0
	tr.active = false
	tr.started = false
}

func (tr *ringTrack) sampleTime(now time.Time) time.Time {
	if !tr.lastAt.IsZero() && now.Before(tr.lastAt) {
		return tr.lastAt
	}
	tr.lastAt = now
	return now
}

func (tr *ringTrack) sample(now time.Time) (float32, bool) {
	if !tr.active || tr.dur <= 0 {
		return tr.to, false
	}
	if !tr.started {
		tr.started = true
		tr.startAt = motion.RetargetOrigin(tr.requestedAt, now)
		tr.lastAt = now
	}
	at := tr.sampleTime(now)
	elapsed := at.Sub(tr.startAt)
	if elapsed <= 0 {
		return tr.from, true
	}
	if elapsed >= tr.dur {
		tr.snap(tr.to)
		return tr.to, false
	}
	u := float32(float64(elapsed) / float64(tr.dur))
	t := ui.EaseOut(u)
	return tr.from + (tr.to-tr.from)*t, true
}

func (tr *ringTrack) animateTo(now time.Time, target float32, dur time.Duration, instant bool) {
	if instant || dur <= 0 {
		tr.snap(target)
		return
	}
	// Preserve an in-flight interpolation when unrelated reactive inputs
	// (such as color or locale) trigger a Watch pass for the same goal.
	if tr.active && tr.to == target {
		return
	}
	cur := tr.to
	if tr.active {
		if tr.started {
			cur, _ = tr.sample(now)
		} else {
			cur = tr.from
		}
	}
	if cur == target {
		tr.snap(target)
		return
	}
	tr.from = cur
	tr.to = target
	tr.requestedAt = now
	tr.startAt = time.Time{}
	tr.lastAt = time.Time{}
	tr.dur = dur
	tr.active = true
	tr.started = false
}

type ringMotion struct {
	total            int
	completed        int
	inProgress       int
	gap              float64
	color            s.Color
	lastSegmentCount int
	lastDone         float32
	lastEnd          float32
	lastWave         float32
	disabled         bool
	segTracks        []ringTrack
	segLevels        []float32
	doneTrack        ringTrack
	endTrack         ringTrack
}

func (st *ringMotion) resizeSegments(n int) {
	if cap(st.segTracks) < n {
		st.segTracks = make([]ringTrack, n)
	} else {
		st.segTracks = st.segTracks[:n]
	}
	if cap(st.segLevels) < n {
		st.segLevels = make([]float32, n)
	} else {
		st.segLevels = st.segLevels[:n]
	}
}

func (st *ringMotion) snapAll() {
	for i := range st.segTracks {
		st.segTracks[i].snap(st.segTracks[i].to)
	}
	st.doneTrack.snap(st.doneTrack.to)
	st.endTrack.snap(st.endTrack.to)
}

func (st *ringMotion) anyActive() bool {
	if st.gap > 0 {
		for i := range st.segTracks {
			if st.segTracks[i].active {
				return true
			}
		}
		return false
	}
	return st.doneTrack.active || st.endTrack.active
}

func resolveGeometry(size, strokeWidth float32) (diameter, stroke float32) {
	diameter = size
	if diameter <= 0 || math.IsNaN(float64(diameter)) || math.IsInf(float64(diameter), 0) {
		diameter = Large
	}
	diameter = min(max(diameter, 16), 64)

	stroke = strokeWidth
	if stroke <= 0 || math.IsNaN(float64(stroke)) || math.IsInf(float64(stroke), 0) {
		stroke = max(2, min(4, diameter*.105))
	}
	stroke = min(stroke, diameter*.25)
	return diameter, stroke
}

func resolveCounts(rawTotal, rawCompleted, rawInProgress int) (total, completed, inProgress int) {
	total = max(0, rawTotal)
	completed = min(max(0, rawCompleted), total)
	inProgress = min(max(0, rawInProgress), total-completed)
	return total, completed, inProgress
}

func resolveMaxSegments(raw int, diameter float32) int {
	if raw > 0 {
		return raw
	}
	if diameter < 22 {
		return 6
	}
	return defaultMaxSegments
}

func segmentTarget(i, completed, inProgress int) float32 {
	if i < completed {
		return 1
	}
	if i < completed+inProgress {
		return activeLevel
	}
	return 0
}

// Ring renders a compact monochrome progress ring with smooth pure-paint value
// transitions. Total is the caller-supplied step count (<= 0 draws an empty
// track; 1 draws an unbroken ring; larger totals draw up to MaxSegments evenly
// spaced arcs if diameter and stroke allow visible gaps). Completed clamps to
// [0, Total]. In-progress arcs breathe gently only while visible in an active
// window; completed, empty, inactive, offscreen, hidden, disabled, and
// reduced-motion rings schedule no idle frames. Segments light clockwise
// starting from twelve o'clock. MaxSegments defaults to 8, or 6 below 22 DIP.
// The ring switches to a continuous arc when the count or stroke leaves too
// little space for gaps. Painting occurs on an internal child so callers may
// chain Draw or DrawOver on the returned element without clobbering the ring.
func Ring[T, C prop.IntValue](total T, completed C, o Options) ui.Element {
	totalFn, totalLive := normalizeInt(total)
	completedFn, completedLive := normalizeInt(completed)
	return mountRing(totalFn, totalLive, completedFn, completedLive, o)
}

func normalizeInt[V prop.IntValue](v V) (func() int, bool) {
	switch x := any(v).(type) {
	case int:
		return func() int { return x }, false
	case func() int:
		if x == nil {
			return func() int { return 0 }, false
		}
		return x, true
	default:
		return func() int { return 0 }, false
	}
}

func mountRing(readRawTotal func() int, totalLive bool, readRawCompleted func() int, completedLive bool, o Options) ui.Element {
	c := ui.Current()
	diameter, stroke := resolveGeometry(o.Size, o.StrokeWidth)
	maxSegs := resolveMaxSegments(o.MaxSegments, diameter)
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	readRawInProgress := func() int {
		if o.InProgress != nil {
			return o.InProgress()
		}
		return 0
	}
	readColor := func() s.Color {
		if o.Color != nil {
			return o.Color()
		}
		return s.Color{}
	}

	var curCounts ringCounts
	var hasCounts bool
	countsVer := readers.VersionMemo(func() bool {
		total, completed, inProgress := resolveCounts(readRawTotal(), readRawCompleted(), readRawInProgress())
		next := ringCounts{total: total, completed: completed, inProgress: inProgress}
		if !hasCounts || next != curCounts {
			curCounts = next
			hasCounts = true
			return true
		}
		return false
	})
	readCounts := func() ringCounts {
		countsVer.Get()
		return curCounts
	}
	peekCounts := func() ringCounts {
		countsVer.Peek()
		return curCounts
	}

	box := ui.Box().Style(
		s.Width(diameter),
		s.Height(diameter),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	applyLabel := func(el ui.Element) {
		if o.Label != nil {
			labelFn := o.Label
			el.Label(func() string {
				if v := labelFn(); v != "" {
					return v
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "progressRingLabel", nil)
			})
			return
		}
		el.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "progressRingLabel", nil)
		})
	}

	initCounts := peekCounts()
	initGap := segmentGap(initCounts.total, maxSegs, diameter, stroke)
	var initDone, initEnd float32
	if initCounts.total > 0 {
		initDone = float32(float64(initCounts.completed) / float64(initCounts.total))
		initEnd = float32(float64(initCounts.completed+initCounts.inProgress) / float64(initCounts.total))
	}

	var initColor s.Color
	readers.Untrack(func() { initColor = readColor() })
	st := &ringMotion{
		total:      initCounts.total,
		completed:  initCounts.completed,
		inProgress: initCounts.inProgress,
		gap:        initGap,
		color:      initColor,
		lastDone:   initDone,
		lastEnd:    initEnd,
	}
	if initGap > 0 {
		st.resizeSegments(initCounts.total)
		for i := range initCounts.total {
			st.segTracks[i].snap(segmentTarget(i, initCounts.completed, initCounts.inProgress))
		}
		st.lastSegmentCount = initCounts.total
	} else {
		st.doneTrack.snap(initDone)
		st.endTrack.snap(initEnd)
	}

	alive := true
	hasCenter := diameter >= 22 && o.Center != nil
	var center centerTheme
	inView := box.InView(ui.InViewOptions{})
	if hasCenter {
		center.overrideRev = ui.NewSignal[uint64](0)
		center.post = c.Post
	}
	ui.OnCleanup(func() {
		alive = false
		center.post = nil
	})

	var canvas ui.Element
	box.Children(func() {
		// Internal paint surface keeps caller Draw/DrawOver on box untouched.
		canvas = ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)

		// Dedicated semantic child swaps cleanly between RoleMeter (with Range)
		// and RoleGroup (with no Range property ever written) when Total toggles
		// across zero.
		mountMeter := func() {
			meter := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleMeter)
			applyLabel(meter)
			ui.Effect(func() {
				cnt := readCounts()
				locale := i18n.ResolveLocaleIn(c)
				if !alive || !meter.Valid() || cnt.total <= 0 {
					return
				}
				meter.Range(0, float64(cnt.total), float64(cnt.completed)).
					Value(i18n.TextFor(locale, "progressRingCount", map[string]any{"done": cnt.completed, "total": cnt.total}))
			})
		}
		mountGroup := func() {
			grp := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleGroup).Value("0")
			applyLabel(grp)
		}
		if totalLive {
			ui.Show(func() bool { return readCounts().total > 0 }, mountMeter, mountGroup)
		} else if initCounts.total > 0 {
			mountMeter()
		} else {
			mountGroup()
		}

		if hasCenter {
			fontSize := max(10, min(16, diameter*.41))
			numOpts := motion.NumericOptions{
				Animation: &centerAnimation,
			}
			var num ui.Element
			if totalLive || completedLive || o.InProgress != nil {
				num = motion.NumericText(o.Center, func() float64 {
					return float64(readCounts().completed)
				}, numOpts)
			} else {
				num = motion.NumericText(o.Center, float64(initCounts.completed), numOpts)
			}
			num.Style(
				s.FontSize(fontSize),
				s.FontWeight(s.Semibold),
				s.TextColor(func() s.Color {
					if ink := center.get(); ink.IsSet() {
						return ink
					}
					return tokens.Get().Text.Primary
				}),
				s.SingleLine(true),
			).AccessHidden(true)
		}
	})

	paintutil.RepaintOnWindowState(canvas)

	// A clipped or hidden canvas may not receive Draw at all.
	var cancelFrame func()
	var pendingFPS float32
	stopFrame := func() {
		if cancelFrame != nil {
			cancelFrame()
			cancelFrame = nil
		}
	}
	ui.OnCleanup(stopFrame)
	ui.Watch(func() bool {
		return inView.Get() && winActive.Get() && !winHidden.Get()
	}, func(visible, _ bool) {
		if !visible {
			stopFrame()
		}
	})
	repaint := func() {
		cancelFrame = nil
		if alive && canvas.Valid() {
			canvas.Repaint()
		}
	}
	requestFrame := func(p *ui.Painter, pace motion.FramePace) {
		fps := pace.EffectiveFPS(p.Accelerated())
		if cancelFrame != nil && pendingFPS == fps {
			return
		}
		stopFrame()
		if fps <= 0 {
			p.AnimationFrame()
			return
		}
		pendingFPS = fps
		cancelFrame = c.After(motion.BoundedFrameDelay(fps, 0), repaint)
	}

	initialized := false
	ui.Effect(func() {
		cnt := readCounts()
		col := readColor()
		isRed := reduced.Get()
		_ = i18n.ResolveLocaleIn(c)
		_ = paintutil.TokenStamp(tokens.Get())
		_ = c.Theme()
		_ = ambientPace.Get()
		_ = interactivePace.Get()
		if !alive {
			return
		}
		if !initialized {
			initialized = true
			return
		}

		gap := segmentGap(cnt.total, maxSegs, diameter, stroke)
		var doneTarget, endTarget float32
		if cnt.total > 0 {
			doneTarget = float32(float64(cnt.completed) / float64(cnt.total))
			endTarget = float32(float64(cnt.completed+cnt.inProgress) / float64(cnt.total))
		}

		instant := isRed || st.disabled || c.Instant() || winHidden.Peek()
		now := c.Now()

		st.total = cnt.total
		st.completed = cnt.completed
		st.inProgress = cnt.inProgress
		st.gap = gap
		st.color = col

		if gap > 0 {
			animate := !instant && st.lastSegmentCount == cnt.total
			st.resizeSegments(cnt.total)
			for i := range cnt.total {
				target := segmentTarget(i, cnt.completed, cnt.inProgress)
				if animate {
					st.segTracks[i].animateTo(now, target, segmentDuration, false)
				} else {
					st.segTracks[i].snap(target)
				}
			}
			st.lastSegmentCount = cnt.total
		} else {
			if instant || cnt.total == 0 {
				st.doneTrack.snap(doneTarget)
				st.endTrack.snap(endTarget)
			} else {
				if st.lastSegmentCount > 0 {
					// Start from the preceding segmented ring's ratios.
					st.doneTrack.snap(st.lastDone)
					st.endTrack.snap(st.lastEnd)
				}
				st.doneTrack.animateTo(now, doneTarget, arcDuration, false)
				st.endTrack.animateTo(now, endTarget, arcDuration, false)
			}
			st.lastSegmentCount = 0
		}
		st.lastDone, st.lastEnd = doneTarget, endTarget
		if instant || (cnt.inProgress == 0 && !st.anyActive()) {
			st.lastWave = 0
		}
		if canvas.Valid() {
			canvas.Repaint()
		}
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		st.disabled = disabled

		clip := p.Visible()
		if !alive || !paintutil.VisibleOverlap(r, clip) {
			stopFrame()
			return
		}

		side := min(r.W, r.H)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (side - stroke) / 2
		if radius <= 0 {
			stopFrame()
			return
		}

		isReduced := reduced.Peek() || p.ReduceMotion() || disabled || c.Instant()
		if isReduced {
			st.snapAll()
			st.lastWave = 0
		}

		now := p.Now()
		transitioning := false
		var doneFrac, endFrac float32
		if st.gap > 0 {
			n := len(st.segTracks)
			if len(st.segLevels) < n {
				st.segLevels = make([]float32, n)
			}
			for i := range st.segTracks {
				lv, act := st.segTracks[i].sample(now)
				st.segLevels[i] = lv
				if act {
					transitioning = true
				}
			}
		} else {
			var actDone, actEnd bool
			doneFrac, actDone = st.doneTrack.sample(now)
			endFrac, actEnd = st.endTrack.sample(now)
			transitioning = actDone || actEnd
		}
		if st.inProgress == 0 && !transitioning {
			st.lastWave = 0
		}

		baseTok := tokens.Peek()
		nt := p.Theme()
		tok := paintutil.PaintTokens(baseTok, nt)
		if hasCenter {
			if tok != baseTok {
				center.sample(tok.Text.Primary)
			} else {
				center.sample(s.Color{})
			}
		}

		// Reserve the strongest shade for completed steps. The current step
		// pulses between the two intermediate shades above the track.
		track, complete, active, activeDim := tok.Progress.Track, tok.Progress.Active, tok.Progress.ActiveDim, tok.Progress.Complete
		customColor := st.color
		if customColor.IsSet() && nt != nil {
			customColor = nt.Resolve(customColor)
		}
		if customColor.A != 0 {
			complete = customColor
			active = track.Mix(complete, customActivePeak)
			activeDim = track.Mix(complete, customActiveTrough)
		}

		breathing := !isReduced && st.inProgress > 0
		paintActive := paintutil.PaintActive(c, r, clip)
		activePaint := active
		if breathing {
			if paintActive {
				wave := paintutil.CosinePulse(now, breathPeriod)
				st.lastWave = wave
				activePaint = active.Mix(activeDim, wave)
			}
		} else if !isReduced && transitioning && st.lastWave > 0 {
			// Hold the last painted breathing shade while settling out of
			// InProgress so transitions start smoothly from the visible tone.
			activePaint = active.Mix(activeDim, st.lastWave)
		}

		if !isReduced && paintActive && (transitioning || breathing) {
			if transitioning {
				requestFrame(p, interactivePace.Peek())
			} else {
				requestFrame(p, ambientPace.Peek())
			}
		} else {
			stopFrame()
		}

		arcColor := func(level float32) s.Color {
			if level <= activeLevel {
				return track.Mix(activePaint, level/activeLevel)
			}
			return activePaint.Mix(complete, (level-activeLevel)/(1-activeLevel))
		}

		if st.gap > 0 {
			step := 2 * math.Pi / float64(st.total)
			for i := range st.segTracks {
				level := st.segLevels[i]
				start := -math.Pi/2 + float64(i)*step + st.gap/2
				end := -math.Pi/2 + float64(i+1)*step - st.gap/2
				paintutil.StrokeArc(p, cx, cy, radius, stroke, start, end, arcColor(level))
			}
			return
		}

		// Border draws inside its bounds. Match the outside of the
		// centerline-stroked arcs, including at the last frame of a fill.
		circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}

		if st.total == 1 {
			level := doneFrac + max(0, endFrac-doneFrac)*activeLevel
			p.Border(circle, arcColor(level), stroke, side/2)
			return
		}

		p.Border(circle, track, stroke, side/2)
		const start = -math.Pi / 2
		doneAngle := start + 2*math.Pi*float64(doneFrac)
		if endFrac > doneFrac {
			endAngle := start + 2*math.Pi*float64(endFrac)
			paintutil.StrokeArc(p, cx, cy, radius, stroke, doneAngle, endAngle, activePaint)
		}
		if doneFrac == 1 {
			p.Border(circle, complete, stroke, side/2)
		} else if doneFrac > 0 {
			paintutil.StrokeArc(p, cx, cy, radius, stroke, start, doneAngle, complete)
		}
	})

	return box
}

func segmentGap(total, maxSegments int, diameter, stroke float32) float64 {
	if total < 2 || total > maxSegments {
		return 0
	}
	radius := float64(diameter-stroke) / 2
	step := 2 * math.Pi / float64(total)
	gap := min(float64(stroke+max(2.2, diameter*.09))/radius, step*.42)
	// Round caps consume one stroke width of the chord between endpoints.
	const minClearance = .75
	if 2*radius*math.Sin(gap/2) < float64(stroke)+minClearance {
		return 0
	}
	return gap
}
