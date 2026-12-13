package recordercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// WaveformBars is the maximum number of newest amplitude columns displayed
	// in the expanding recording strip.
	WaveformBars = 56

	waveformStep         float32 = 4
	waveformBarWidth     float32 = 2
	waveformFadeSpan     float32 = 12
	waveformInkThreshold float32 = 0.22
	waveformMinVisibleH  float32 = 2
	waveformMaxShift             = WaveformBars / 2
)

// WaveformTiming supplies the caller-owned cadence and morph durations used by
// WaveformMotion.Update so timing constants remain single-sourced in the UI.
type WaveformTiming struct {
	MaxIntervalPerColumn time.Duration
	DefaultPeriod        time.Duration
	MorphDuration        time.Duration
}

// NormalizeSamples copies up to the newest WaveformBars values from samples
// right-aligned into the returned array, clamping finite values into [0, 1]
// and treating nonfinite values as silence. It never retains samples.
func NormalizeSamples(samples []float32) ([WaveformBars]float32, int) {
	var next [WaveformBars]float32
	n := min(len(samples), WaveformBars)
	base := len(samples) - n
	for i := range n {
		next[WaveformBars-n+i] = kernelbase.Clamp01(samples[base+i])
	}
	return next, n
}

// WaveformMotion tracks cadence-adaptive horizontal scrolling for appended
// amplitude histories and quadratic ease-out morphing for in-place replacements.
type WaveformMotion struct {
	from, target, past [WaveformBars]float32
	count, pastCount   int
	changed            time.Time
	duration           time.Duration
	period             time.Duration
	scrollStart        float32 // Remaining travel in sample slots, not DIPs.
	morph              bool
}

// Reset snaps the waveform immediately to next with count valid trailing slots,
// clearing any retained transition tail and cadence history.
func (m *WaveformMotion) Reset(next [WaveformBars]float32, count int, now time.Time) {
	clean, n := sanitizeWaveformArray(next, count)
	*m = WaveformMotion{
		target:  clean,
		count:   n,
		changed: now,
	}
}

// Changed reports whether the sanitized trailing count samples of next or
// count itself differ from the motion's current target.
func (m *WaveformMotion) Changed(next [WaveformBars]float32, count int) bool {
	if count < 0 {
		count = 0
	} else if count > WaveformBars {
		count = WaveformBars
	}
	if count != m.count {
		return true
	}
	start := WaveformBars - count
	for i := start; i < WaveformBars; i++ {
		if kernelbase.Clamp01(next[i]) != m.target[i] {
			return true
		}
	}
	return false
}

func (m *WaveformMotion) progress(now time.Time) float32 {
	if m.duration <= 0 {
		return 1
	}
	dt := now.Sub(m.changed)
	if dt <= 0 {
		return 0
	}
	if dt >= m.duration {
		return 1
	}
	return kernelbase.Clamp01(float32(dt) / float32(m.duration))
}

func (m *WaveformMotion) offset(now time.Time) float32 {
	if !kernelbase.PosFinite32(m.scrollStart) {
		return 0
	}
	return m.scrollStart * (1 - m.progress(now))
}

func (m *WaveformMotion) values(now time.Time) [WaveformBars]float32 {
	if !m.morph {
		return m.target
	}
	a := m.progress(now)
	a = 1 - (1-a)*(1-a)
	var values [WaveformBars]float32
	for i := range values {
		values[i] = m.from[i] + (m.target[i]-m.from[i])*a
	}
	return values
}

// Update advances the waveform toward next at time now. Overlapping histories
// scroll existing columns leftward at the observed sample cadence so older
// peaks keep their height without twitching; non-overlapping replacements
// smoothly morph column amplitudes in place.
func (m *WaveformMotion) Update(next [WaveformBars]float32, count int, now time.Time, timing WaveformTiming) {
	clean, nCount := sanitizeWaveformArray(next, count)
	curCount := min(max(m.count, 0), WaveformBars)
	curPast := min(max(m.pastCount, 0), WaveformBars)
	offset := m.offset(now)

	// An overlapping history appends new columns. Move the columns themselves;
	// interpolating every fixed slot into its neighbor makes old peaks twitch.
	shift := 0
	for n := max(1, nCount-curCount); n <= min(nCount-1, waveformMaxShift); n++ {
		overlap := nCount - n
		match := true
		for i := range overlap {
			if m.target[WaveformBars-overlap+i] != clean[WaveformBars-nCount+i] {
				match = false
				break
			}
		}
		if match {
			shift = n
			break
		}
	}

	if shift > 0 {
		// Track time per captured column, not time per arriving packet. A
		// delayed packet can contain several columns without speeding up the
		// whole trace to finish another fixed-duration tween.
		interval := now.Sub(m.changed)
		maxInterval := mulDurationSaturating(timing.MaxIntervalPerColumn, int64(shift))
		if !m.morph && m.duration > 0 && interval > 0 && maxInterval > 0 && interval <= maxInterval {
			if m.period <= 0 {
				m.period = interval / time.Duration(shift)
			} else {
				// Average roughly eight columns to absorb packet-size jitter
				// while finding the live cadence promptly after startup.
				m.period = blendPeriod(m.period, interval, int64(shift))
			}
		}
		// Keep a bounded tail until its columns leave the clipping window.
		dropped := min(curCount, max(0, curCount+shift-nCount))
		keep := min(curPast, WaveformBars-dropped)
		copy(m.past[:keep], m.past[curPast-keep:curPast])
		copy(m.past[keep:keep+dropped], m.target[WaveformBars-curCount:WaveformBars-curCount+dropped])
		clear(m.past[keep+dropped:])
		m.pastCount = keep + dropped
		m.scrollStart = kernelbase.FiniteAdd32(offset, float32(shift))
		m.morph = false
		period := m.period
		if period <= 0 {
			period = timing.DefaultPeriod
		}
		m.duration = scaleDurationSaturating(period, float64(m.scrollStart))
	} else {
		// A replacement snapshot is not a history append. Preserve the existing
		// amplitude transition for callers that edit supplied samples in place.
		m.from = m.values(now)
		clear(m.past[:])
		m.pastCount = 0
		m.scrollStart = kernelbase.ClampNonNeg32(offset)
		m.morph = true
		m.period = 0
		if timing.MorphDuration > 0 {
			m.duration = timing.MorphDuration
		} else {
			m.duration = 0
		}
	}
	m.target, m.count, m.changed = clean, nCount, now
}

// WaveformRailDot describes one stationary silence-rail dot in DIPs.
type WaveformRailDot struct {
	Rect  Rect
	Alpha float32
}

// WaveformBar describes one visible amplitude bar inside the waveform clip rect.
type WaveformBar struct {
	Rect   Rect
	InkMix float32
	Alpha  float32
}

// WaveformFrame holds the zero-allocation paint plan for one waveform pass.
type WaveformFrame struct {
	Clip       Rect
	Rail       [WaveformBars]WaveformRailDot
	RailCount  int
	Bars       [WaveformBars * 2]WaveformBar
	BarCount   int
	NeedsFrame bool
}

// BuildWaveformFrame populates dst with the silence rail, clip rectangle,
// visible amplitude bars, and frame-scheduling signal for bounds at time now.
// It performs zero heap allocations.
func BuildWaveformFrame(dst *WaveformFrame, m *WaveformMotion, bounds Rect, waveformAmp float32, now time.Time, reduced, paused bool) {
	if dst == nil {
		return
	}
	dst.Clip = Rect{}
	dst.RailCount = 0
	dst.BarCount = 0
	dst.NeedsFrame = false
	if m == nil || !kernelbase.IsFiniteRect(bounds) || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	amp := kernelbase.ClampNonNeg32(waveformAmp)
	rx := kernelbase.FiniteAdd32(bounds.X, bounds.W)
	left := max(bounds.X, kernelbase.FiniteSub32(rx, float32(WaveformBars)*waveformStep))

	fade := func(x float32) float32 {
		return kernelbase.Clamp01(kernelbase.FiniteSub32(kernelbase.FiniteAdd32(x, waveformBarWidth), left) / waveformFadeSpan)
	}

	// Silence is a stationary rail, not another row of travelling particles.
	railCount := WaveformBars
	if wPlusBar := kernelbase.FiniteAdd32(bounds.W, waveformBarWidth); wPlusBar < float32(WaveformBars)*waveformStep {
		railCount = max(0, int(wPlusBar/waveformStep))
	}
	dotY := bounds.Y + bounds.H/2 - 1
	if !kernelbase.IsFinite32(dotY) {
		dotY = kernelbase.Saturate32(float64(bounds.Y) + float64(bounds.H)/2 - 1)
	}
	for i := range railCount {
		x := kernelbase.FiniteSub32(kernelbase.FiniteSub32(rx, waveformBarWidth), float32(i)*waveformStep)
		dst.Rail[i] = WaveformRailDot{
			Rect:  Rect{X: x, Y: dotY, W: waveformBarWidth, H: waveformBarWidth},
			Alpha: fade(x),
		}
	}
	dst.RailCount = railCount

	values, offset := m.target, float32(0)
	if !paused {
		values = m.values(now)
		offset = kernelbase.Saturate32(float64(m.offset(now)) * float64(waveformStep))
	}
	columns := min(max(m.count, 0), WaveformBars)
	if m.morph {
		columns = WaveformBars
	}
	dataLeft := max(left, kernelbase.FiniteSub32(rx, float32(columns)*waveformStep))
	clipW := max(float32(0), kernelbase.FiniteSub32(rx, dataLeft))
	dst.Clip = Rect{X: dataLeft, Y: bounds.Y, W: clipW, H: bounds.H}

	pastCount := min(max(m.pastCount, 0), WaveformBars)
	total := columns + pastCount
	for i := range total {
		x := kernelbase.FiniteAdd32(kernelbase.FiniteSub32(kernelbase.FiniteSub32(rx, waveformBarWidth), float32(i)*waveformStep), offset)
		if kernelbase.FiniteAdd32(x, waveformBarWidth) <= dataLeft || x >= rx {
			continue
		}
		var value float32
		if i < columns {
			value = kernelbase.Clamp01(values[WaveformBars-1-i])
		} else {
			value = kernelbase.Clamp01(m.past[pastCount-1-(i-columns)])
		}
		height := value * amp
		if !kernelbase.IsFinite32(height) || height <= waveformMinVisibleH {
			continue
		}
		barY := bounds.Y + (bounds.H-height)/2
		if !kernelbase.IsFinite32(barY) {
			barY = kernelbase.Saturate32(float64(bounds.Y) + (float64(bounds.H)-float64(height))/2)
		}
		dst.Bars[dst.BarCount] = WaveformBar{
			Rect:   Rect{X: x, Y: barY, W: waveformBarWidth, H: height},
			InkMix: kernelbase.Clamp01(value / waveformInkThreshold),
			Alpha:  fade(x),
		}
		dst.BarCount++
	}

	dst.NeedsFrame = !reduced && !paused && m.progress(now) < 1
}

func sanitizeWaveformArray(samples [WaveformBars]float32, count int) ([WaveformBars]float32, int) {
	if count < 0 {
		count = 0
	} else if count > WaveformBars {
		count = WaveformBars
	}
	var clean [WaveformBars]float32
	start := WaveformBars - count
	for i := start; i < WaveformBars; i++ {
		clean[i] = kernelbase.Clamp01(samples[i])
	}
	return clean, count
}

func mulDurationSaturating(d time.Duration, n int64) time.Duration {
	if d <= 0 || n <= 0 {
		return 0
	}
	if int64(d) > math.MaxInt64/n {
		return math.MaxInt64
	}
	return time.Duration(int64(d) * n)
}

func blendPeriod(period, interval time.Duration, shift int64) time.Duration {
	denom := 7 + shift
	if period <= math.MaxInt64/7 && interval <= math.MaxInt64-7*period {
		return (7*period + interval) / time.Duration(denom)
	}
	blended := (7*float64(period) + float64(interval)) / float64(denom)
	if !kernelbase.IsFinite64(blended) || blended <= 0 {
		return 0
	}
	if blended >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return time.Duration(blended)
}

func scaleDurationSaturating(period time.Duration, factor float64) time.Duration {
	if period <= 0 || !kernelbase.IsFinite64(factor) || factor <= 0 {
		return 0
	}
	scaled := float64(period) * factor
	if !kernelbase.IsFinite64(scaled) || scaled <= 0 {
		return 0
	}
	if scaled >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return time.Duration(scaled)
}
