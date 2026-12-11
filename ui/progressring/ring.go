package progressring

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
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

// Options configures a discrete-or-continuous progress ring. Total (or
// TotalFunc) is the caller-supplied step count (<= 0 draws an empty track; 1
// draws an unbroken ring; larger totals draw up to MaxSegments evenly spaced
// arcs if diameter and stroke allow visible gaps). Completed clamps to
// [0, Total] and InProgress to the remaining slots after completion. Size
// defaults to Large and positive finite sizes clamp to 16–64 DIP. StrokeWidth
// defaults to a proportional width and is capped at one quarter of the
// diameter. Center (or CenterFunc) optionally displays short text (such as the
// completed count) inside rings at least 22 DIP wide. Label (or LabelFunc)
// names the accessible indicator. Color (or ColorFunc) overrides the theme's
// completed arc and tints the active arc toward the same color.
type Options struct {
	Total, Completed, InProgress             int
	TotalFunc, CompletedFunc, InProgressFunc func() int
	MaxSegments                              int
	MaxSegmentsFunc                          func() int
	Size, StrokeWidth                        float32
	Center                                   string
	CenterFunc                               func() string
	Label                                    string
	LabelFunc                                func() string
	Color                                    s.Color
	ColorFunc                                func() s.Color
	ReduceMotion                             bool
	ReduceMotionFunc                         func() bool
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
		if !tr.requestedAt.IsZero() && now.Sub(tr.requestedAt) > 32*time.Millisecond {
			tr.startAt = tr.requestedAt
		} else {
			tr.startAt = now
		}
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

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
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
// transitions. In-progress arcs breathe gently only while visible in an active
// window; completed, empty, inactive, offscreen, hidden, disabled, and
// reduced-motion rings schedule no idle frames. Segments light clockwise
// starting from twelve o'clock. MaxSegments defaults to 8, or 6 below 22 DIP.
// The ring switches to a continuous arc when the count or stroke leaves too
// little space for gaps. Painting occurs on an internal child so callers may
// chain Draw or DrawOver on the returned element without clobbering the ring.
func Ring(o Options) ui.Element {
	c := ui.Current()
	diameter, stroke := resolveGeometry(o.Size, o.StrokeWidth)
	tokens := theme.TokensOf()
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	readRawTotal := func() int {
		if o.TotalFunc != nil {
			return o.TotalFunc()
		}
		return o.Total
	}
	readRawCompleted := func() int {
		if o.CompletedFunc != nil {
			return o.CompletedFunc()
		}
		return o.Completed
	}
	readRawInProgress := func() int {
		if o.InProgressFunc != nil {
			return o.InProgressFunc()
		}
		return o.InProgress
	}
	readRawMaxSegs := func() int {
		if o.MaxSegmentsFunc != nil {
			return o.MaxSegmentsFunc()
		}
		return o.MaxSegments
	}
	readColor := func() s.Color {
		if o.ColorFunc != nil {
			return o.ColorFunc()
		}
		return o.Color
	}

	box := ui.Box().Style(
		s.Width(diameter),
		s.Height(diameter),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	applyLabel := func(el ui.Element) {
		switch {
		case o.LabelFunc != nil:
			labelFn := o.LabelFunc
			el.Label(func() string {
				if v := labelFn(); v != "" {
					return v
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "progressRingLabel", nil)
			})
		case o.Label != "":
			el.Label(o.Label)
		default:
			el.Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "progressRingLabel", nil)
			})
		}
	}

	initTotal, initCompleted, initInProgress := resolveCounts(
		ui.Untrack(readRawTotal),
		ui.Untrack(readRawCompleted),
		ui.Untrack(readRawInProgress),
	)
	initMaxSegs := resolveMaxSegments(ui.Untrack(readRawMaxSegs), diameter)
	initGap := segmentGap(initTotal, initMaxSegs, diameter, stroke)
	var initDone, initEnd float32
	if initTotal > 0 {
		initDone = float32(float64(initCompleted) / float64(initTotal))
		initEnd = float32(float64(initCompleted+initInProgress) / float64(initTotal))
	}

	st := &ringMotion{
		total:      initTotal,
		completed:  initCompleted,
		inProgress: initInProgress,
		gap:        initGap,
		color:      ui.Untrack(readColor),
		lastDone:   initDone,
		lastEnd:    initEnd,
	}
	if initGap > 0 {
		st.resizeSegments(initTotal)
		for i := range initTotal {
			st.segTracks[i].snap(segmentTarget(i, initCompleted, initInProgress))
		}
		st.lastSegmentCount = initTotal
	} else {
		st.doneTrack.snap(initDone)
		st.endTrack.snap(initEnd)
	}

	alive := true
	hasCenter := diameter >= 22 && (o.Center != "" || o.CenterFunc != nil)
	var center centerTheme
	inView := box.InView(ui.InViewOptions{})
	if hasCenter {
		center.override = ui.NewSignal(s.Color{})
		center.post = c.Post
	}
	ui.OnCleanup(func() {
		alive = false
		center.post = nil
	})

	var canvas ui.Element
	box.Children(func() {
		// Internal paint surface keeps caller Draw/DrawOver on box untouched.
		canvas = ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)

		// Dedicated semantic child swaps cleanly between RoleMeter (with Range)
		// and RoleGroup (with no Range property ever written) when Total toggles
		// across zero.
		mountMeter := func() {
			meter := ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			).PassThrough(true).IgnoreInput(true).Role(ui.RoleMeter)
			applyLabel(meter)
			ui.Effect(func() {
				total, completed, _ := resolveCounts(readRawTotal(), readRawCompleted(), readRawInProgress())
				locale := i18n.ResolveLocaleIn(c)
				if !alive || !meter.Valid() || total <= 0 {
					return
				}
				meter.Range(0, float64(total), float64(completed)).
					Value(i18n.TextFor(locale, "progressRingCount", map[string]any{"done": completed, "total": total}))
			})
		}
		mountGroup := func() {
			grp := ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			).PassThrough(true).IgnoreInput(true).Role(ui.RoleGroup).Value("0")
			applyLabel(grp)
		}
		if o.TotalFunc != nil {
			hasTotal := ui.NewMemo(func() bool { return readRawTotal() > 0 })
			ui.Show(hasTotal, mountMeter, mountGroup)
		} else if initTotal > 0 {
			mountMeter()
		} else {
			mountGroup()
		}

		if hasCenter {
			fontSize := max(10, min(16, diameter*.41))
			numOpts := motion.NumericOptions{
				Animation: &centerAnimation,
				ReduceMotionFunc: func() bool {
					return !inView.Get() || !winActive.Get() || winHidden.Get() || reduced.Get()
				},
			}
			var num ui.Element
			if o.CenterFunc != nil {
				num = motion.NumericText(o.CenterFunc, func() float64 {
					_, done, _ := resolveCounts(readRawTotal(), readRawCompleted(), readRawInProgress())
					return float64(done)
				}, numOpts)
			} else if o.CompletedFunc != nil || o.TotalFunc != nil {
				num = motion.NumericText(o.Center, func() float64 {
					_, done, _ := resolveCounts(readRawTotal(), readRawCompleted(), readRawInProgress())
					return float64(done)
				}, numOpts)
			} else {
				num = motion.NumericText(o.Center, float64(initCompleted), numOpts)
			}
			num.Style(
				s.FontSize(fontSize),
				s.FontWeight(s.Semibold),
				s.TextColor(func() s.Color {
					if ink := center.override.Get(); ink.IsSet() {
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
		// Keep extreme rates in range before converting to nanoseconds.
		delay := time.Duration(min(float64(1<<62), float64(time.Second)/float64(fps)))
		cancelFrame = c.After(max(time.Millisecond, delay), repaint)
	}

	type ringSnapshot struct {
		total       int
		completed   int
		inProgress  int
		maxSegs     int
		color       s.Color
		reduced     bool
		locale      string
		tok         *theme.Tokens
		native      *ui.Theme
		ambient     motion.FramePace
		interactive motion.FramePace
	}

	initialized := false
	ui.Watch(func() ringSnapshot {
		total, completed, inProgress := resolveCounts(readRawTotal(), readRawCompleted(), readRawInProgress())
		return ringSnapshot{
			total:       total,
			completed:   completed,
			inProgress:  inProgress,
			maxSegs:     resolveMaxSegments(readRawMaxSegs(), diameter),
			color:       readColor(),
			reduced:     reduced.Get(),
			locale:      i18n.ResolveLocaleIn(c),
			tok:         tokens.Get(),
			native:      c.Theme(),
			ambient:     ambientPace.Get(),
			interactive: interactivePace.Get(),
		}
	}, func(in, _ ringSnapshot) {
		if !alive {
			return
		}
		if !initialized {
			initialized = true
			return
		}

		gap := segmentGap(in.total, in.maxSegs, diameter, stroke)
		var doneTarget, endTarget float32
		if in.total > 0 {
			doneTarget = float32(float64(in.completed) / float64(in.total))
			endTarget = float32(float64(in.completed+in.inProgress) / float64(in.total))
		}

		instant := in.reduced || st.disabled || c.Instant() || winHidden.Peek()
		now := c.Now()

		st.total = in.total
		st.completed = in.completed
		st.inProgress = in.inProgress
		st.gap = gap
		st.color = in.color

		if gap > 0 {
			animate := !instant && st.lastSegmentCount == in.total
			st.resizeSegments(in.total)
			for i := range in.total {
				target := segmentTarget(i, in.completed, in.inProgress)
				if animate {
					st.segTracks[i].animateTo(now, target, segmentDuration, false)
				} else {
					st.segTracks[i].snap(target)
				}
			}
			st.lastSegmentCount = in.total
		} else {
			if instant || in.total == 0 {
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
		if instant || (in.inProgress == 0 && !st.anyActive()) {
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
		tok := resolvePaintTokens(baseTok, nt)
		if hasCenter {
			if tok != baseTok {
				center.sample(tok.Text.Primary)
			} else {
				center.sample(s.Color{})
			}
		}

		track, active, activeDim, complete := tok.Progress.Track, tok.Progress.Active, tok.Progress.ActiveDim, tok.Progress.Complete
		customColor := st.color
		if customColor.IsSet() && nt != nil {
			customColor = nt.Resolve(customColor)
		}
		if customColor.A != 0 {
			complete = customColor
			active = track.Mix(complete, customActivePeak)
			activeDim = track.Mix(complete, customActiveTrough)
		} else if !tok.HighContrast {
			// Refine dark/OLED completed monochrome luminance so track vs completed
			// arc stays crisp while preserving Active > ActiveDim > Complete > Track.
			switch {
			case tok.Traits.FlatRestingSurfaces:
				complete = complete.Mix(activeDim, .42)
			case tok.Mode == theme.AppearanceDark:
				complete = complete.Mix(activeDim, .35)
			}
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
			// InProgress so completion at the trough never flashes bright first.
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
