package progressring

import (
	"math"
	"time"
	"unicode/utf8"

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
	from, to    float64
	requestedAt time.Time
	startAt     time.Time
	lastAt      time.Time
	dur         time.Duration
	active      bool
	started     bool
}

func (tr *ringTrack) snap(v float64) {
	tr.from, tr.to = v, v
	tr.requestedAt, tr.startAt, tr.lastAt = time.Time{}, time.Time{}, time.Time{}
	tr.dur, tr.active, tr.started = 0, false, false
}

func (tr *ringTrack) sample(now time.Time) (float64, bool) {
	if !tr.active || tr.dur <= 0 {
		return tr.to, false
	}
	if !tr.started {
		tr.started = true
		tr.startAt = motion.RetargetOrigin(tr.requestedAt, now)
		tr.lastAt = now
	}
	if !tr.lastAt.IsZero() && now.Before(tr.lastAt) {
		now = tr.lastAt
	} else {
		tr.lastAt = now
	}
	elapsed := now.Sub(tr.startAt)
	if elapsed <= 0 {
		return tr.from, true
	}
	if elapsed >= tr.dur {
		tr.snap(tr.to)
		return tr.to, false
	}
	return tr.from + (tr.to-tr.from)*float64(ui.EaseOut(float32(float64(elapsed)/float64(tr.dur)))), true
}

func (tr *ringTrack) animateTo(now time.Time, target float64, dur time.Duration) {
	if dur <= 0 {
		tr.snap(target)
		return
	}
	// Preserve an in-flight interpolation when unrelated reactive inputs
	// (such as color or locale) trigger an update for the same goal.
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
	tr.from, tr.to = cur, target
	tr.requestedAt, tr.startAt, tr.lastAt = now, time.Time{}, time.Time{}
	tr.dur, tr.active, tr.started = dur, true, false
}

type ringMotion struct {
	total            int
	completed        int
	inProgress       int
	gap              float64
	color            s.Color
	lastSegmentCount int
	lastDone         float64
	lastEnd          float64
	lastWave         float32
	disabled         bool
	segTracks        []ringTrack
	segLevels        []float64
	doneTrack        ringTrack
	endTrack         ringTrack

	// Cached steady-state segment batches avoid per-frame trigonometry and
	// collapse same-color segments into at most three StrokePolyline calls.
	geomCX, geomCY, geomR float32
	geomTotal             int
	geomGap               float64
	batchDone             int
	batchInProg           int
	batchValid            bool
	trackPts              [][2]float32
	activePts             [][2]float32
	donePts               [][2]float32
}

func (st *ringMotion) resizeSegments(n int) {
	if cap(st.segTracks) < n {
		st.segTracks = make([]ringTrack, n)
	} else {
		st.segTracks = st.segTracks[:n]
	}
	if cap(st.segLevels) < n {
		st.segLevels = make([]float64, n)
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

func (st *ringMotion) commit(now time.Time, cnt ringCounts, gap float64, col s.Color, instant bool) {
	var doneTarget, endTarget float64
	if cnt.total > 0 {
		doneTarget = float64(cnt.completed) / float64(cnt.total)
		endTarget = float64(cnt.completed+cnt.inProgress) / float64(cnt.total)
	}
	st.total, st.completed, st.inProgress, st.gap, st.color = cnt.total, cnt.completed, cnt.inProgress, gap, col

	if gap > 0 {
		animate := !instant && st.lastSegmentCount == cnt.total
		st.resizeSegments(cnt.total)
		for i := range cnt.total {
			target := segmentTarget(i, cnt.completed, cnt.inProgress)
			if animate {
				st.segTracks[i].animateTo(now, target, segmentDuration)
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
			st.doneTrack.animateTo(now, doneTarget, arcDuration)
			st.endTrack.animateTo(now, endTarget, arcDuration)
		}
		st.lastSegmentCount = 0
	}
	st.lastDone, st.lastEnd = doneTarget, endTarget
	if instant || (cnt.inProgress == 0 && !st.anyActive()) {
		st.lastWave = 0
	}
}

func appendArcPts(dst [][2]float32, cx, cy, radius float32, startAngle, endAngle float64) [][2]float32 {
	span := endAngle - startAngle
	if len(dst) > 0 {
		nan := float32(math.NaN())
		dst = append(dst, [2]float32{nan, nan})
	}
	steps := min(128, max(3, int(math.Ceil(span/(2*math.Pi)*128))))
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		dst = append(dst, [2]float32{cx + radius*float32(math.Cos(angle)), cy + radius*float32(math.Sin(angle))})
	}
	return dst
}

func (st *ringMotion) strokeSegments(
	p *ui.Painter,
	cx, cy, radius, stroke float32,
	track, activePaint, complete s.Color,
	transitioning bool,
) {
	step := 2 * math.Pi / float64(st.total)
	if transitioning {
		st.batchValid = false
		for i := range st.segTracks {
			start := -math.Pi/2 + float64(i)*step + st.gap/2
			end := -math.Pi/2 + float64(i+1)*step - st.gap/2
			paintutil.StrokeArc(p, cx, cy, radius, stroke, start, end, blendArcColor(st.segLevels[i], track, activePaint, complete))
		}
		return
	}
	if !st.batchValid || st.geomCX != cx || st.geomCY != cy || st.geomR != radius ||
		st.geomTotal != st.total || st.geomGap != st.gap ||
		st.batchDone != st.completed || st.batchInProg != st.inProgress {
		st.geomCX, st.geomCY, st.geomR, st.geomTotal, st.geomGap = cx, cy, radius, st.total, st.gap
		st.batchDone, st.batchInProg, st.batchValid = st.completed, st.inProgress, true
		st.trackPts, st.activePts, st.donePts = st.trackPts[:0], st.activePts[:0], st.donePts[:0]
		for i := range st.segTracks {
			start := -math.Pi/2 + float64(i)*step + st.gap/2
			end := -math.Pi/2 + float64(i+1)*step - st.gap/2
			if i < st.completed {
				st.donePts = appendArcPts(st.donePts, cx, cy, radius, start, end)
			} else if i < st.completed+st.inProgress {
				st.activePts = appendArcPts(st.activePts, cx, cy, radius, start, end)
			} else {
				st.trackPts = appendArcPts(st.trackPts, cx, cy, radius, start, end)
			}
		}
	}
	if len(st.trackPts) > 0 {
		p.StrokePolyline(st.trackPts, stroke, track)
	}
	if len(st.activePts) > 0 {
		p.StrokePolyline(st.activePts, stroke, activePaint)
	}
	if len(st.donePts) > 0 {
		p.StrokePolyline(st.donePts, stroke, complete)
	}
}

func blendArcColor(level float64, track, activePaint, complete s.Color) s.Color {
	if level <= activeLevel {
		return track.Mix(activePaint, float32(level/activeLevel))
	}
	return activePaint.Mix(complete, float32((level-activeLevel)/(1-activeLevel)))
}

func resolveStroke(diameter, strokeWidth float32) float32 {
	stroke := strokeWidth
	if stroke <= 0 || math.IsNaN(float64(stroke)) || math.IsInf(float64(stroke), 0) {
		stroke = max(2, min(4, diameter*.105))
	}
	return min(stroke, diameter*.25)
}

func resolveGeometry(size, strokeWidth float32) (diameter, stroke float32) {
	diameter = size
	if diameter <= 0 || math.IsNaN(float64(diameter)) || math.IsInf(float64(diameter), 0) {
		diameter = Large
	}
	diameter = min(max(diameter, 16), 64)
	return diameter, resolveStroke(diameter, strokeWidth)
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

func segmentTarget(i, completed, inProgress int) float64 {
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

type ringView struct {
	c               *ui.Context
	o               Options
	initDia         float32
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	ambientPace     ui.Reader[motion.FramePace]
	interactivePace ui.Reader[motion.FramePace]
	winActive       ui.Reader[bool]
	winHidden       ui.Reader[bool]
	inView          ui.Reader[bool]
	boxSize         ui.Reader[ui.Size]
	countsVer       *ui.Memo[uint64]
	curCounts       ringCounts
	hasCounts       bool
	curDia          float32
	diaVer          *ui.Memo[uint64]
	st              ringMotion
	canvas          ui.Element
	center          centerTheme
	alive           bool
	initialized     bool
	cancelFrame     func()
	pendingFPS      float32
}

func (v *ringView) stopFrame() {
	if v.cancelFrame != nil {
		v.cancelFrame()
		v.cancelFrame = nil
	}
}

func (v *ringView) diameter() float32 {
	v.diaVer.Get()
	return v.curDia
}

func mountRing(readRawTotal func() int, totalLive bool, readRawCompleted func() int, completedLive bool, o Options) ui.Element {
	c := ui.Current()
	initDiameter, initStroke := resolveGeometry(o.Size, o.StrokeWidth)
	v := &ringView{
		c:               c,
		o:               o,
		initDia:         initDiameter,
		curDia:          initDiameter,
		tokens:          theme.TokensOf(),
		reduced:         motion.Reduced(),
		ambientPace:     motion.PaceOf(motion.CadenceAmbient),
		interactivePace: motion.PaceOf(motion.CadenceInteractive),
		winActive:       c.WindowActive(),
		winHidden:       c.WindowHidden(),
		alive:           true,
	}
	v.countsVer = readers.VersionMemo(func() bool {
		total, completed, inProgress := resolveCounts(readRawTotal(), readRawCompleted(), prop.ReadInt(v.o.InProgress))
		next := ringCounts{total: total, completed: completed, inProgress: inProgress}
		if !v.hasCounts || next != v.curCounts {
			v.curCounts = next
			v.hasCounts = true
			return true
		}
		return false
	})

	box := ui.Box().Style(
		s.Width(initDiameter),
		s.Height(initDiameter),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	v.boxSize = box.Size()
	v.diaVer = readers.VersionMemo(func() bool {
		sz := v.boxSize.Get()
		next := min(sz.Width, sz.Height)
		if !(next > 0) || math.IsNaN(float64(next)) || math.IsInf(float64(next), 0) {
			next = v.initDia
		}
		if next != v.curDia {
			v.curDia = next
			return true
		}
		return false
	})
	v.inView = box.InView(ui.InViewOptions{})

	v.countsVer.Peek()
	initGap := segmentGap(v.curCounts.total, resolveMaxSegments(o.MaxSegments, initDiameter), initDiameter, initStroke)
	var initColor s.Color
	if o.Color != nil {
		readers.Untrack(func() { initColor = o.Color() })
	}
	v.st.commit(time.Time{}, v.curCounts, initGap, initColor, true)

	if o.Center != nil {
		v.center.overrideRev = ui.NewSignal[uint64](0)
		v.center.post = c.Post
	}
	ui.OnCleanup(func() {
		v.alive = false
		v.center.post = nil
		v.stopFrame()
	})

	labelText := func() string {
		if lbl := prop.ReadText(v.o.Label); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "progressRingLabel", nil)
	}

	box.Children(func() {
		// Internal paint surface keeps caller Draw/DrawOver on box untouched.
		v.canvas = ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)

		// Dedicated semantic child swaps cleanly between RoleMeter (with Range)
		// and RoleGroup (with no Range property ever written) when Total toggles
		// across zero.
		mountMeter := func() {
			meter := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleMeter)
			meter.Label(labelText)
			ui.Effect(func() {
				v.countsVer.Get()
				cnt := v.curCounts
				locale := i18n.ResolveLocaleIn(v.c)
				if !v.alive || !meter.Valid() || cnt.total <= 0 {
					return
				}
				meter.Range(0, float64(cnt.total), float64(cnt.completed)).
					Value(i18n.TextFor(locale, "progressRingCount", map[string]any{"done": cnt.completed, "total": cnt.total}))
			})
		}
		mountGroup := func() {
			grp := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleGroup).Value("0")
			grp.Label(labelText)
		}
		if totalLive {
			ui.Show(func() bool {
				v.countsVer.Get()
				return v.curCounts.total > 0
			}, mountMeter, mountGroup)
		} else if v.curCounts.total > 0 {
			mountMeter()
		} else {
			mountGroup()
		}

		if v.o.Center != nil {
			centerLive := totalLive || completedLive || v.o.InProgress != nil
			ui.Show(func() bool { return v.diameter() >= 22 }, func() {
				numOpts := motion.NumericOptions{Animation: &centerAnimation}
				var num ui.Element
				if centerLive {
					num = motion.NumericText(v.o.Center, func() float64 {
						v.countsVer.Get()
						return float64(v.curCounts.completed)
					}, numOpts)
				} else {
					num = motion.NumericText(v.o.Center, float64(v.curCounts.completed), numOpts)
				}
				num.Style(
					s.Dynamic(func() s.Attr {
						dia := v.diameter()
						inner := max(0, dia-2*resolveStroke(dia, v.o.StrokeWidth)-2)
						fontSize := max(10, min(16, dia*.41))
						if n := utf8.RuneCountInString(v.o.Center()); n > 2 && inner > 0 {
							fontSize = min(fontSize, max(8, inner/(float32(n)*.65)))
						}
						return s.Of(s.FontSize(fontSize), s.MaxWidth(inner))
					}),
					s.Overflow(s.Clip),
					s.NoWrap(true),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color {
						if ink := v.center.get(); ink.IsSet() {
							return ink
						}
						return v.tokens.Get().Text.Primary
					}),
					s.SingleLine(true),
				).AccessHidden(true)
			})
		}
	})

	paintutil.RepaintOnWindowState(v.canvas)
	// A clipped or hidden canvas may not receive Draw at all.
	readers.WatchBool(func() bool {
		return v.inView.Get() && v.winActive.Get() && !v.winHidden.Get()
	}, func(visible, _ bool) {
		if !v.alive || visible {
			return
		}
		v.stopFrame()
		if v.st.anyActive() {
			v.st.snapAll()
			v.st.lastWave = 0
			if v.canvas.Valid() {
				v.canvas.Repaint()
			}
		}
	})
	repaint := func() {
		v.cancelFrame = nil
		if v.alive && v.canvas.Valid() && v.inView.Peek() && v.winActive.Peek() && !v.winHidden.Peek() {
			v.canvas.Repaint()
		}
	}
	ui.Effect(func() {
		v.countsVer.Get()
		cnt := v.curCounts
		var col s.Color
		if v.o.Color != nil {
			col = v.o.Color()
		}
		isRed := v.reduced.Get()
		dia := v.diameter()
		_ = i18n.ResolveLocaleIn(v.c)
		_ = paintutil.TokenStamp(v.tokens.Get())
		_ = v.c.Theme()
		_ = v.ambientPace.Get()
		_ = v.interactivePace.Get()
		if !v.alive {
			return
		}
		if !v.initialized {
			v.initialized = true
			return
		}

		stroke := resolveStroke(dia, v.o.StrokeWidth)
		gap := segmentGap(cnt.total, resolveMaxSegments(v.o.MaxSegments, dia), dia, stroke)
		canAnim := v.inView.Peek() && v.winActive.Peek() && !v.winHidden.Peek()
		instant := isRed || v.st.disabled || v.c.Instant() || !canAnim
		v.st.commit(v.c.Now(), cnt, gap, col, instant)
		if v.canvas.Valid() {
			v.canvas.Repaint()
		}
	})

	v.canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		v.st.disabled = disabled

		clip := p.Visible()
		if !v.alive || !paintutil.VisibleOverlap(r, clip) {
			v.stopFrame()
			return
		}

		side := min(r.W, r.H)
		stroke := resolveStroke(side, v.o.StrokeWidth)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (side - stroke) / 2
		if radius <= 0 {
			v.stopFrame()
			return
		}

		isReduced := v.reduced.Peek() || p.ReduceMotion() || disabled || v.c.Instant()
		paintActive := paintutil.PaintActive(v.c, r, clip)
		canAnimate := !isReduced && paintActive
		if !canAnimate {
			v.st.snapAll()
			v.st.lastWave = 0
		}

		now := p.Now()
		transitioning := false
		var doneFrac, endFrac float64
		if v.st.gap > 0 {
			for i := range v.st.segTracks {
				lv, act := v.st.segTracks[i].sample(now)
				v.st.segLevels[i] = lv
				if act {
					transitioning = true
				}
			}
		} else {
			var actDone, actEnd bool
			doneFrac, actDone = v.st.doneTrack.sample(now)
			endFrac, actEnd = v.st.endTrack.sample(now)
			transitioning = actDone || actEnd
		}
		if v.st.inProgress == 0 && !transitioning {
			v.st.lastWave = 0
		}

		baseTok := v.tokens.Peek()
		nt := p.Theme()
		tok := paintutil.PaintTokens(baseTok, nt)
		if v.o.Center != nil && side >= 22 {
			if tok != baseTok {
				v.center.sample(tok.Text.Primary)
			} else {
				v.center.sample(s.Color{})
			}
		}

		// Reserve the strongest shade for completed steps. The current step
		// pulses between the two intermediate shades above the track.
		track, complete, active, activeDim := tok.Progress.Track, tok.Progress.Active, tok.Progress.ActiveDim, tok.Progress.Complete
		customColor := v.st.color
		if customColor.IsSet() && nt != nil {
			customColor = nt.Resolve(customColor)
		}
		if customColor.A != 0 {
			complete = customColor
			active = track.Mix(complete, customActivePeak)
			activeDim = track.Mix(complete, customActiveTrough)
		}

		activeVisible := true
		if v.st.gap == 0 && v.st.total > 1 {
			activeVisible = endFrac > doneFrac && (doneFrac == 0 ||
				((endFrac-doneFrac)*2*math.Pi*float64(radius) >= 0.5 && (1-doneFrac)*2*math.Pi*float64(radius) >= 0.5))
		}
		breathing := !isReduced && v.st.inProgress > 0 && activeVisible
		activePaint := active
		if breathing {
			if paintActive {
				wave := paintutil.CosinePulse(now, breathPeriod)
				v.st.lastWave = wave
				activePaint = active.Mix(activeDim, wave)
			}
		} else if !isReduced && transitioning && v.st.lastWave > 0 {
			// Hold the last painted breathing shade while settling out of
			// InProgress so transitions start smoothly from the visible tone.
			activePaint = active.Mix(activeDim, v.st.lastWave)
		}

		if canAnimate && (transitioning || breathing) {
			pace := v.ambientPace.Peek()
			if transitioning {
				pace = v.interactivePace.Peek()
			}
			fps := pace.EffectiveFPS(p.Accelerated())
			if v.cancelFrame == nil || v.pendingFPS != fps {
				v.stopFrame()
				if fps <= 0 {
					p.AnimationFrame()
				} else {
					v.pendingFPS = fps
					v.cancelFrame = v.c.After(motion.BoundedFrameDelay(fps, 0), repaint)
				}
			}
		} else {
			v.stopFrame()
		}

		if v.st.gap > 0 {
			v.st.strokeSegments(p, cx, cy, radius, stroke, track, activePaint, complete, transitioning)
			return
		}

		// Border draws inside its bounds. Match the outside of the
		// centerline-stroked arcs, including at the last frame of a fill.
		circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}

		if v.st.total == 1 {
			level := doneFrac + max(0, endFrac-doneFrac)*activeLevel
			p.Border(circle, blendArcColor(level, track, activePaint, complete), stroke, side/2)
			return
		}

		p.Border(circle, track, stroke, side/2)
		const start = -math.Pi / 2
		doneAngle := start + 2*math.Pi*doneFrac
		if endFrac > doneFrac {
			paintutil.StrokeArc(p, cx, cy, radius, stroke, doneAngle, start+2*math.Pi*endFrac, activePaint)
		}
		if doneFrac >= 1 && v.st.total > 0 && v.st.completed >= v.st.total {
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
