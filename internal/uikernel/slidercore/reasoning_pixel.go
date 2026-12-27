package slidercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Basic reasoning slider micro-pixel field grid and timing constants.
const (
	BasicPixelPitch         float32 = 4
	BasicPixelCellSize      float32 = 3
	BasicPixelMaxCols               = 512
	BasicPixelMaxRows               = 16
	BasicPixelShimmerPeriod         = 1_847_995_679 * time.Nanosecond // One turn at 3.4 radians per second.
	BasicPixelHoverRange    float32 = 28

	defaultBasicPixelFadeIn      = 180 * time.Millisecond
	defaultBasicPixelFadeOut     = 220 * time.Millisecond
	defaultBasicPixelDecayActive = 340 * time.Millisecond
	defaultBasicPixelDecayExit   = 150 * time.Millisecond
	defaultBasicPixelSurgeDur    = 460 * time.Millisecond
	defaultBasicPixelImpactDur   = 360 * time.Millisecond
	defaultBasicPixelSweepDur    = 1120 * time.Millisecond
	defaultBasicPixelEchoDur     = 260 * time.Millisecond
	defaultBasicPixelCycleLead   = 260 * time.Millisecond
	defaultBasicPixelSurgeOver   = 40 * time.Millisecond
)

// BasicPixelTiming configures the transition and physics windows for a
// BasicPixelField. Zero fields fall back to package default timings.
type BasicPixelTiming struct {
	FadeIn        time.Duration
	FadeOut       time.Duration
	DecayActive   time.Duration
	DecayExit     time.Duration
	SurgeDur      time.Duration
	ImpactDur     time.Duration
	SweepDur      time.Duration
	EchoDur       time.Duration
	ShimmerPeriod time.Duration
	RestDuration  func(cycle uint32) time.Duration
}

var defaultBasicPixelTiming = BasicPixelTiming{
	FadeIn:        defaultBasicPixelFadeIn,
	FadeOut:       defaultBasicPixelFadeOut,
	DecayActive:   defaultBasicPixelDecayActive,
	DecayExit:     defaultBasicPixelDecayExit,
	SurgeDur:      defaultBasicPixelSurgeDur,
	ImpactDur:     defaultBasicPixelImpactDur,
	SweepDur:      defaultBasicPixelSweepDur,
	EchoDur:       defaultBasicPixelEchoDur,
	ShimmerPeriod: BasicPixelShimmerPeriod,
	RestDuration:  BasicPixelRestDuration,
}

func (t BasicPixelTiming) resolved() BasicPixelTiming {
	def := defaultBasicPixelTiming
	if t.FadeIn <= 0 {
		t.FadeIn = def.FadeIn
	}
	if t.FadeOut <= 0 {
		t.FadeOut = def.FadeOut
	}
	if t.DecayActive <= 0 {
		t.DecayActive = def.DecayActive
	}
	if t.DecayExit <= 0 {
		t.DecayExit = def.DecayExit
	}
	if t.SurgeDur <= 0 {
		t.SurgeDur = def.SurgeDur
	}
	if t.ImpactDur <= 0 {
		t.ImpactDur = def.ImpactDur
	}
	if t.SweepDur <= 0 {
		t.SweepDur = def.SweepDur
	}
	if t.EchoDur <= 0 {
		t.EchoDur = def.EchoDur
	}
	if t.ShimmerPeriod <= 0 {
		t.ShimmerPeriod = def.ShimmerPeriod
	}
	if t.RestDuration == nil {
		t.RestDuration = def.RestDuration
	}
	return t
}

// BasicPixelPrepareOptions supplies cycle lead and surge overlap offsets for
// BasicPixelField.Prepare. Zero values use the default offsets.
type BasicPixelPrepareOptions struct {
	InitialCycleLead  time.Duration
	SurgeOverlap      time.Duration
	FallbackCycleLead time.Duration
}

// BasicPixelCell holds the deterministic coordinates, resting luminance, and
// transient lit energy of one pixel cell in BasicPixelField.
type BasicPixelCell struct {
	X       float32
	Y       float32
	Base    float32
	Level   float32
	Lit     float32
	Jitter  float32
	RowBias float32
}

// BasicPixelStepResult summarizes the paint and frame-scheduling result of
// stepping BasicPixelField to a paint timestamp.
type BasicPixelStepResult struct {
	Draw         bool
	RequestFrame bool
	Fade         float32
	LitFade      float32
}

// BasicPixelField simulates the neutral monochrome micro-pixel field shown
// when a basic reasoning slider is maxed out at its final stop. It reuses its
// cell buffer across frames so steady-state animation performs zero allocations.
type BasicPixelField struct {
	Timing BasicPixelTiming

	cells []BasicPixelCell
	w, h  float32

	initialized bool
	atMax       bool
	still       bool
	rtl         bool
	hovering    bool
	px, py      float32

	last        time.Time
	fade        float32
	exitStart   time.Time
	exitFade    float32
	surgeStart  time.Time
	impactStart time.Time
	impactFired bool
	cycleStart  time.Time
	cycleRest   time.Duration
	cycleIndex  uint32
	echoStart   time.Time
	echoCycle   uint32
}

// BasicPixelHash returns a deterministic hash value in [0, 1) for (a, b, c).
func BasicPixelHash(a, b, c uint32) float32 {
	x := a*374761393 + b*668265263 + c*2147483647 + 0x9e3779b9
	x = (x ^ (x >> 13)) * 1274126177
	x ^= x >> 16
	return float32(x&0xffff) / 65536
}

// BasicPixelRestDuration returns the deterministic inter-sweep rest pause for
// cycle in [360ms, 540ms).
func BasicPixelRestDuration(cycle uint32) time.Duration {
	h := BasicPixelHash(cycle, 17, 5)
	ms := 360 + int(h*180)
	return time.Duration(ms) * time.Millisecond
}

// BasicPixelBaseAlpha returns the deterministic resting alpha weight for cell
// (row, col).
func BasicPixelBaseAlpha(row, col uint32) float32 {
	roll := BasicPixelHash(row, col, 1)
	switch {
	case roll < 0.45:
		return 0.018
	case roll < 0.75:
		return 0.032
	case roll < 0.92:
		return 0.048
	default:
		return 0.066
	}
}

// BasicPixelSparkLevel returns the deterministic peak spark energy for cell
// (row, col).
func BasicPixelSparkLevel(row, col uint32) float32 {
	roll := BasicPixelHash(row, col, 2)
	switch {
	case roll < 0.38:
		return 0.14
	case roll < 0.70:
		return 0.22
	case roll < 0.90:
		return 0.30
	default:
		return 0.38
	}
}

// BasicPixelCellAlpha computes the final painted alpha for cell and reports
// whether the lit ink (true) or base ink (false) should be used.
func BasicPixelCellAlpha(cell BasicPixelCell, intensity, maxAlpha, fade, litFade float32) (alpha float32, lit bool) {
	if cell.Lit > 0.004 {
		return min((cell.Base+cell.Lit)*intensity, maxAlpha) * litFade, true
	}
	return min(cell.Base*intensity, maxAlpha) * fade, false
}

// Cells returns the current grid cells slice without copying.
func (f *BasicPixelField) Cells() []BasicPixelCell {
	return f.cells
}

// Reset clears fade, active wave timers, and per-cell lit energy while keeping
// the grid, selection, cycle phase and frame clock for reuse.
func (f *BasicPixelField) Reset() {
	f.fade = 0
	f.exitStart = time.Time{}
	f.exitFade = 0
	f.surgeStart = time.Time{}
	f.impactStart = time.Time{}
	f.impactFired = false
	f.echoStart = time.Time{}
	f.hovering = false
	for i := range f.cells {
		f.cells[i].Lit = 0
	}
}

// ShouldPaint reports whether the field is maxed or still fading out.
func (f *BasicPixelField) ShouldPaint() bool {
	return f.atMax || f.fade > 0.004
}

// Prepare updates host-owned build state for one frame without mutating the
// cell layout or advancing paint timestamps.
func (f *BasicPixelField) Prepare(
	now time.Time,
	hasSelection, atMax, still, rtl, hovering bool,
	px, py float32,
	opts BasicPixelPrepareOptions,
) {
	timing := f.Timing.resolved()
	if opts.InitialCycleLead <= 0 {
		opts.InitialCycleLead = defaultBasicPixelCycleLead
	}
	if opts.SurgeOverlap <= 0 {
		opts.SurgeOverlap = defaultBasicPixelSurgeOver
	}
	if opts.FallbackCycleLead <= 0 {
		opts.FallbackCycleLead = defaultBasicPixelCycleLead
	}

	if atMax && !f.atMax && !f.exitStart.IsZero() {
		f.advanceExitFade(now, timing)
	}
	wasInit, wasMax, wasStill := f.initialized, f.atMax, f.still
	f.initialized = true
	f.atMax = atMax
	f.still = still
	f.rtl = rtl

	if !hasSelection {
		if wasMax || f.fade > 0 {
			f.Reset()
		}
		f.last = now
		return
	}

	if still {
		f.hovering = false
		f.surgeStart = time.Time{}
		f.impactStart = time.Time{}
		f.impactFired = false
		f.echoStart = time.Time{}
		f.exitStart = time.Time{}
		f.exitFade = 0
		if atMax {
			f.fade = 1
		} else {
			f.fade = 0
		}
		if !wasStill || wasMax != atMax {
			for i := range f.cells {
				f.cells[i].Lit = 0
			}
		}
		return
	}

	if atMax {
		f.exitStart = time.Time{}
		f.exitFade = 0
		if !wasInit {
			f.fade = 1
			f.cycleIndex = 1
			f.cycleStart = now.Add(-opts.InitialCycleLead)
			f.cycleRest = timing.RestDuration(f.cycleIndex)
		} else if !wasMax || wasStill {
			f.surgeStart = now
			f.impactStart = time.Time{}
			f.impactFired = false
			f.echoStart = time.Time{}
			f.cycleIndex++
			f.cycleStart = now.Add(timing.SurgeDur - opts.SurgeOverlap)
			f.cycleRest = timing.RestDuration(f.cycleIndex)
		} else if f.cycleStart.IsZero() {
			f.cycleIndex = 1
			f.cycleStart = now.Add(-opts.FallbackCycleLead)
			f.cycleRest = timing.RestDuration(f.cycleIndex)
		}
		f.hovering = hovering && IsFinite32(px) && IsFinite32(py)
		f.px, f.py = kernelbase.FiniteOrZero32(px), kernelbase.FiniteOrZero32(py)
		return
	}

	f.hovering = false
	f.surgeStart = time.Time{}
	f.impactStart = time.Time{}
	f.impactFired = false
	f.echoStart = time.Time{}
	if wasMax && f.fade > 0.004 {
		f.exitStart = now
		f.exitFade = f.fade
	}
	f.advanceExitFade(now, timing)
}

// AdvanceExitFade updates exit fade at now when below max and reports whether
// the field still has visible alpha worth culling and painting.
func (f *BasicPixelField) AdvanceExitFade(now time.Time) bool {
	if !f.atMax {
		f.advanceExitFade(now, f.Timing.resolved())
		return f.fade > 0.004
	}
	return true
}

func (f *BasicPixelField) advanceExitFade(now time.Time, timing BasicPixelTiming) {
	if f.atMax {
		return
	}
	if f.exitStart.IsZero() {
		if f.fade > 0 {
			f.Reset()
		}
		return
	}
	elapsed := now.Sub(f.exitStart)
	if elapsed >= timing.FadeOut {
		f.Reset()
		return
	}
	if elapsed > 0 {
		frac := 1 - float32(elapsed)/float32(timing.FadeOut)
		f.fade = f.exitFade * frac
		if f.fade <= 0.004 {
			f.Reset()
		}
	}
}

// ValidPixelRects reports whether trackRect and fillRect have positive, finite
// geometry safe for BasicPixelField layout and painting.
func ValidPixelRects(trackRect, fillRect Rect) bool {
	return trackRect.W > 0 && trackRect.H > 0 && fillRect.W > 0 && fillRect.H > 0 &&
		IsFinite32(trackRect.X) && IsFinite32(trackRect.Y) && IsFinite32(trackRect.W) && IsFinite32(trackRect.H) &&
		IsFinite32(fillRect.X) && IsFinite32(fillRect.Y) && IsFinite32(fillRect.W) && IsFinite32(fillRect.H) &&
		IsFinite32(trackRect.W+trackRect.H) && IsFinite32(trackRect.X+trackRect.W) && IsFinite32(trackRect.Y+trackRect.H) &&
		IsFinite32(fillRect.X+fillRect.W) && IsFinite32(fillRect.Y+fillRect.H)
}

// Step advances cell geometry, decay, entry surge, accelerating chevron waves,
// handle bursts, shimmer, and pointer wake to now.
func (f *BasicPixelField) Step(
	now time.Time,
	trackRect, fillRect Rect,
	controlTopY float32,
	paused bool,
) BasicPixelStepResult {
	if !ValidPixelRects(trackRect, fillRect) {
		return BasicPixelStepResult{}
	}
	timing := f.Timing.resolved()
	if !f.atMax {
		f.advanceExitFade(now, timing)
		if f.fade <= 0.004 {
			return BasicPixelStepResult{}
		}
	}

	f.ensureSize(trackRect)

	if f.still || paused {
		f.last = now
		if f.atMax {
			f.applyStillSnapshot()
			return f.paintResult(false)
		}
		return BasicPixelStepResult{}
	}

	dt := float32(0)
	if !f.last.IsZero() {
		dt = float32(now.Sub(f.last).Seconds())
	}
	f.last = now
	if !IsFinite32(dt) || dt < 0 || dt > 0.1 {
		dt = 0.1
	}

	if f.atMax {
		if dt == 0 && f.fade == 0 {
			f.fade = 0.45
		} else {
			f.fade = min(float32(1), f.fade+dt/float32(timing.FadeIn.Seconds()))
		}
	}

	decayTau := timing.DecayActive.Seconds()
	if !f.atMax {
		decayTau = timing.DecayExit.Seconds()
	}
	decay := float32(math.Exp(-float64(dt) / decayTau))
	for i := range f.cells {
		f.cells[i].Lit *= decay
		if f.cells[i].Lit < 0.004 {
			f.cells[i].Lit = 0
		}
	}

	if f.atMax {
		f.animate(now, trackRect.Y-kernelbase.FiniteOrZero32(controlTopY), timing)
	}

	return f.paintResult(f.ShouldPaint())
}

func (f *BasicPixelField) paintResult(requestFrame bool) BasicPixelStepResult {
	fade := f.fade
	draw := fade > 0.004
	litFade := fade
	if f.atMax && litFade < 0.45 {
		litFade = 0.45
	}
	return BasicPixelStepResult{
		Draw:         draw,
		RequestFrame: requestFrame,
		Fade:         fade,
		LitFade:      litFade,
	}
}

func (f *BasicPixelField) ensureSize(r Rect) {
	if f.w == r.W && f.h == r.H && len(f.cells) > 0 {
		return
	}
	f.w, f.h = r.W, r.H
	f.cells = f.cells[:0]
	cols := int(min(math.Ceil(float64(f.w)/float64(BasicPixelPitch)), BasicPixelMaxCols))
	rows := int(min(math.Ceil(float64(f.h)/float64(BasicPixelPitch)), BasicPixelMaxRows))
	if cols <= 0 || rows <= 0 {
		return
	}
	pitchX := max(BasicPixelPitch, f.w/float32(cols))
	pitchY := max(BasicPixelPitch, f.h/float32(rows))
	offsetX := float32((float64(f.w) - float64(cols)*float64(pitchX) + float64(pitchX) - float64(BasicPixelCellSize)) / 2)
	offsetY := float32((float64(f.h) - float64(rows)*float64(pitchY) + float64(pitchY) - float64(BasicPixelCellSize)) / 2)
	for row := range rows {
		ny := float32(0.5)
		if rows > 1 {
			ny = float32(row) / float32(rows-1)
		}
		rowBias := 1 - float32(math.Abs(float64(2*ny-1)))
		for col := range cols {
			f.cells = append(f.cells, BasicPixelCell{
				X:       offsetX + float32(col)*pitchX,
				Y:       offsetY + float32(row)*pitchY,
				Base:    BasicPixelBaseAlpha(uint32(row), uint32(col)),
				Level:   BasicPixelSparkLevel(uint32(row), uint32(col)),
				Jitter:  BasicPixelHash(uint32(row), uint32(col), 3),
				RowBias: rowBias,
			})
		}
	}
}

func (f *BasicPixelField) applyStillSnapshot() {
	if f.w <= 0 {
		return
	}
	const frozenU float32 = 0.76
	front := frozenU * f.w
	const tail float32 = 30
	const band float32 = 5
	for i := range f.cells {
		cell := &f.cells[i]
		dist := f.distFromStart(cell.X + BasicPixelCellSize/2)
		chevronFront := front + cell.RowBias*11
		delta := dist - chevronFront
		var lit float32
		if delta <= band && delta >= -tail {
			var w float32
			if delta >= 0 {
				w = 1 - delta/band
			} else {
				w = 1 + delta/tail
			}
			w = w * w * (3 - 2*w)
			lit = cell.Level * 0.58 * w * (0.65 + 0.35*cell.Jitter)
		}
		endLift := max(float32(0), (dist/f.w-0.55)/0.45)
		cell.Lit = max(lit, cell.Level*0.18*endLift*endLift)
	}
}

func (f *BasicPixelField) animate(now time.Time, trackOffsetY float32, timing BasicPixelTiming) {
	if !f.surgeStart.IsZero() {
		age := now.Sub(f.surgeStart)
		if age >= 0 && age <= timing.SurgeDur {
			t := float32(age) / float32(timing.SurgeDur)
			u := t * t
			front := u * (f.w + 14)
			const band float32 = 6
			tail := float32(16) + 32*u
			gain := float32(0.94) + 0.34*u
			f.igniteChevronFront(front, band, tail, 6+12*u, gain, f.cycleIndex*31+7)
			if t >= 0.84 && !f.impactFired {
				f.impactFired = true
				f.impactStart = now
			}
		} else if age > timing.SurgeDur {
			f.surgeStart = time.Time{}
			if !f.impactFired {
				f.impactFired = true
				f.impactStart = now
			}
		}
	}

	if !f.impactStart.IsZero() {
		age := now.Sub(f.impactStart)
		if age >= 0 && age <= timing.ImpactDur {
			f.igniteHandleBurst(float32(age)/float32(timing.ImpactDur), 38, 1.0)
		} else if age > timing.ImpactDur {
			f.impactStart = time.Time{}
		}
	}

	if !f.cycleStart.IsZero() && !now.Before(f.cycleStart) {
		elapsed := now.Sub(f.cycleStart)
		total := timing.SweepDur + f.cycleRest
		// Account for each variable rest after missed frames. Bound the
		// catch-up cost after long suspensions by restarting a fresh sweep.
		for missed := 0; total > 0 && elapsed >= total; missed++ {
			f.cycleIndex++
			elapsed -= total
			if missed == 63 {
				elapsed = 0
			}
			f.cycleStart = now.Add(-elapsed)
			f.cycleRest = timing.RestDuration(f.cycleIndex)
			total = timing.SweepDur + f.cycleRest
		}
		if elapsed >= 0 && elapsed <= timing.SweepDur {
			t := float32(elapsed) / float32(timing.SweepDur)
			u := 0.10*t + 0.90*t*t*t
			front := u*(f.w+20) - 6
			band := float32(4.5) + 1.8*u
			tail := float32(10) + 38*u
			chevron := float32(6) + 13*u
			gain := float32(0.56) + 0.58*u
			f.igniteChevronFront(front, band, tail, chevron, gain, f.cycleIndex*17+3)
			if t >= 0.88 && f.echoCycle != f.cycleIndex {
				f.echoCycle = f.cycleIndex
				f.echoStart = now
			}
		}
	}

	if !f.echoStart.IsZero() {
		age := now.Sub(f.echoStart)
		if age >= 0 && age <= timing.EchoDur {
			f.igniteHandleBurst(float32(age)/float32(timing.EchoDur), 22, 0.62)
		} else if age > timing.EchoDur {
			f.echoStart = time.Time{}
		}
	}

	phase := kernelbase.CyclePhase64(now, timing.ShimmerPeriod)
	for i := range f.cells {
		cell := &f.cells[i]
		if cell.Level < 0.28 {
			continue
		}
		normX := f.distFromStart(cell.X+BasicPixelCellSize/2) / max(float32(1), f.w)
		if normX < 0.64 {
			continue
		}
		pulse := float32(math.Sin(2 * math.Pi * (phase + float64(cell.Jitter))))
		if pulse > 0.90 {
			endWeight := (normX - 0.64) / 0.36
			peak := (pulse - 0.90) / 0.10
			f.light(cell, cell.Level*0.52*endWeight*peak)
		}
	}

	if f.hovering {
		localY := f.py - trackOffsetY
		for i := range f.cells {
			cell := &f.cells[i]
			cx := cell.X + BasicPixelCellSize/2
			cy := cell.Y + BasicPixelCellSize/2
			near := 1 - float32(math.Hypot(float64(cx-f.px), float64(cy-localY)))/BasicPixelHoverRange
			if near <= 0 {
				continue
			}
			spark := near * near * (0.42 + 0.38*cell.Jitter)
			f.light(cell, cell.Level*spark)
		}
	}
}

func (f *BasicPixelField) igniteHandleBurst(t, maxRadius, scale float32) {
	ease := 1 - (1-t)*(1-t)
	originX := f.w - BasicReasoningTrackInset
	if f.rtl {
		originX = BasicReasoningTrackInset
	}
	originY := f.h / 2
	radius := ease * maxRadius
	for i := range f.cells {
		cell := &f.cells[i]
		cx := cell.X + BasicPixelCellSize/2
		cy := cell.Y + BasicPixelCellSize/2
		dist := float32(math.Abs(float64(cx-originX))) + float32(math.Abs(float64(cy-originY)))*1.25
		if float32(math.Abs(float64(dist-radius))) > 5.5 {
			continue
		}
		strength := scale * (1 - 0.55*t) * (0.72 + 0.28*cell.Jitter)
		f.light(cell, cell.Level*strength)
	}
}

func (f *BasicPixelField) igniteChevronFront(front, band, tail, chevron, gain float32, cycleSalt uint32) {
	for i := range f.cells {
		cell := &f.cells[i]
		dist := f.distFromStart(cell.X + BasicPixelCellSize/2)
		chevronFront := front + cell.RowBias*chevron
		delta := dist - chevronFront
		if delta > band || delta < -tail {
			continue
		}
		var w float32
		if delta >= 0 {
			w = 1 - delta/band
		} else {
			w = 1 + delta/tail
		}
		w = w * w * (3 - 2*w)
		grain := BasicPixelHash(uint32(i), cycleSalt, 9)
		if grain > 0.18+0.78*w {
			continue
		}
		spark := cell.Level * gain * w * (0.68 + 0.38*grain)
		f.light(cell, spark)
	}
}

func (f *BasicPixelField) distFromStart(cx float32) float32 {
	if f.rtl {
		return f.w - cx
	}
	return cx
}

func (f *BasicPixelField) light(cell *BasicPixelCell, value float32) {
	if value > cell.Lit {
		cell.Lit = value
	}
}
