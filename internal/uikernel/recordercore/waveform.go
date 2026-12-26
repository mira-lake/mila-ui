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
	waveformSlots                = 2 * WaveformBars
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
	// Both tracks end at the newest column and include one window of history.
	from, target     [waveformSlots]float32
	morphAt          time.Time
	morphDuration    time.Duration
	morphCount       int
	paintStart       float32
	count, pastCount int
	changed          time.Time
	duration         time.Duration
	period           time.Duration
	scrollStart      float32 // Remaining travel in sample slots, not DIPs.
	appended         bool
}

// Reset snaps the waveform immediately to next with count valid trailing slots,
// clearing any retained transition tail and cadence history.
func (m *WaveformMotion) Reset(next [WaveformBars]float32, count int, now time.Time) {
	clean, n := sanitizeWaveformArray(next, count)
	*m = WaveformMotion{
		count:   n,
		changed: now,
	}
	copy(m.target[WaveformBars:], clean[:])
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
		if kernelbase.Clamp01(next[i]) != m.target[WaveformBars+i] {
			return true
		}
	}
	return false
}

func (m *WaveformMotion) progress(now time.Time) float32 {
	return waveformProgress(now.Sub(m.changed), m.duration)
}

func waveformProgress(dt, duration time.Duration) float32 {
	if duration <= 0 || dt >= duration {
		return 1
	}
	if dt <= 0 {
		return 0
	}
	return float32(dt) / float32(duration)
}

func (m *WaveformMotion) morphAmount(now time.Time) float32 {
	if m.morphDuration <= 0 {
		return 1
	}
	t := waveformProgress(now.Sub(m.morphAt), m.morphDuration)
	return 1 - (1-t)*(1-t)
}

func (m *WaveformMotion) value(i int, amount float32) float32 {
	if amount >= 1 {
		return m.target[i]
	}
	return m.from[i] + (m.target[i]-m.from[i])*amount
}

// span returns the clip width in columns and the number of samples that
// can still enter it, including the moving left edge.
func (m *WaveformMotion) span(amount, offset float32) (columns, total int) {
	columns = m.count
	total = m.count + m.pastCount
	if amount < 1 {
		total = max(total, m.morphCount)
		columns = min(WaveformBars, max(columns, m.morphCount))
	}
	return columns, min(total, columns+int(math.Ceil(float64(offset))))
}

// Update advances the waveform toward next at time now. Overlapping histories
// scroll existing columns leftward at the observed sample cadence so older
// peaks keep their height without twitching; non-overlapping replacements
// smoothly morph column amplitudes in place.
func (m *WaveformMotion) Update(next [WaveformBars]float32, count int, now time.Time, timing WaveformTiming) {
	clean, nCount := sanitizeWaveformArray(next, count)
	curCount := m.count
	remaining := 1 - m.progress(now)
	offset := m.scrollStart * remaining
	paintOffset := m.paintStart * remaining
	amount := m.morphAmount(now)

	// An overlapping history appends new columns. Move the columns themselves;
	// interpolating every fixed slot into its neighbor makes old peaks twitch.
	shift := 0
	for n := max(1, nCount-curCount); n <= min(nCount-1, waveformMaxShift); n++ {
		overlap := nCount - n
		match := true
		for i := range overlap {
			if m.target[waveformSlots-overlap+i] != clean[WaveformBars-nCount+i] {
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
		if m.appended && m.duration > 0 && interval > 0 && maxInterval > 0 && interval <= maxInterval {
			if m.period <= 0 {
				m.period = interval / time.Duration(shift)
			} else {
				// Average roughly eight columns to absorb packet-size jitter
				// while finding the live cadence promptly after startup.
				m.period = blendPeriod(m.period, interval, int64(shift))
			}
		}
		// Shift both ends of an unfinished morph together. Incoming samples
		// already have their final height when they enter from the right.
		copy(m.target[:], m.target[shift:])
		copy(m.target[waveformSlots-shift:], clean[WaveformBars-shift:])
		if amount < 1 {
			copy(m.from[:], m.from[shift:])
			copy(m.from[waveformSlots-shift:], clean[WaveformBars-shift:])
			m.morphCount = min(waveformSlots, m.morphCount+shift)
		} else {
			m.morphDuration = 0
		}
		m.pastCount = min(WaveformBars, m.pastCount+curCount+shift-nCount)
		// Keep the packet cadence and full logical travel, but compress
		// playback to the retained history when input outruns the display.
		m.scrollStart = kernelbase.FiniteAdd32(offset, float32(shift))
		m.paintStart = min(WaveformBars, paintOffset+float32(shift))
		period := m.period
		if period <= 0 {
			period = timing.DefaultPeriod
		}
		m.duration = scaleDurationSaturating(period, float64(m.scrollStart))
	} else {
		// Align the replacement to the visible window. Drop columns still
		// beyond the right edge, carrying only the sub-column displacement.
		_, total := m.span(amount, paintOffset)
		drop := int(math.Floor(float64(paintOffset) + 0.5))
		kept := max(0, total-drop)
		// Copy newest first so a second interruption can read the old heights.
		for j := range kept {
			i := waveformSlots - 1 - j
			m.from[i] = m.value(i-drop, amount)
		}
		clear(m.from[:waveformSlots-kept])
		clear(m.target[:WaveformBars])
		copy(m.target[WaveformBars:], clean[:])
		m.morphCount = max(kept, nCount)
		m.pastCount = 0
		m.paintStart = paintOffset - float32(drop)
		m.scrollStart = m.paintStart
		m.period = 0
		m.duration = max(0, timing.MorphDuration)
		m.morphAt, m.morphDuration = now, m.duration
	}
	m.appended = shift > 0
	m.count, m.changed = nCount, now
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

	amount, offset := float32(1), float32(0)
	if !reduced && !paused {
		amount = m.morphAmount(now)
		offset = m.paintStart * (1 - m.progress(now))
	}
	columns, total := m.span(amount, offset)
	offset *= waveformStep
	dataLeft := max(left, kernelbase.FiniteSub32(rx, float32(columns)*waveformStep))
	clipW := max(float32(0), kernelbase.FiniteSub32(rx, dataLeft))
	dst.Clip = Rect{X: dataLeft, Y: bounds.Y, W: clipW, H: bounds.H}

	for i := range total {
		x := kernelbase.FiniteAdd32(kernelbase.FiniteSub32(kernelbase.FiniteSub32(rx, waveformBarWidth), float32(i)*waveformStep), offset)
		if kernelbase.FiniteAdd32(x, waveformBarWidth) <= dataLeft {
			break
		}
		index := waveformSlots - 1 - i
		value := m.value(index, amount)
		// A peak may still be growing or waiting just beyond the right edge.
		changing := offset != 0 || (amount < 1 && m.from[index] != m.target[index])
		if changing && max(value, m.target[index])*amp > waveformMinVisibleH {
			dst.NeedsFrame = true
		}
		if x >= rx {
			continue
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
